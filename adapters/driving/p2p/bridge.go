package p2p

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync/atomic"
	"time"

	json "encoding/json/v2"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

const capabilityP2P = "p2p"

// FrameKind identifies the contract message family carried by a peer frame.
type FrameKind string

const (
	FrameCoordination FrameKind = "coordination"
	FrameInterAgent   FrameKind = "inter_agent"
)

// Frame is one inbound peer frame delivered by an external overlay transport.
// PeerID is transport-level peer attribution; Payload is opaque to the bridge
// until decoded by Codec.
type Frame struct {
	PeerID  string
	Kind    FrameKind
	Payload []byte
}

// Transport is the minimal peer-targeted overlay interface. Implementations
// must not add an implicit broadcast/all-peers path behind Send.
type Transport interface {
	Send(ctx context.Context, peerID string, frame []byte) error
	Receive(ctx context.Context) (Frame, error)
}

// Codec translates contract messages to/from an overlay's opaque frame bytes.
// Linkport prescribes no wire format; JSONCodec is a reference example only.
type Codec interface {
	DecodeCoordination([]byte) (contract.CoordinationMessage, error)
	EncodeCoordination(contract.CoordinationMessage) ([]byte, error)
	DecodeInterAgent([]byte) (contract.InterAgentMessage, error)
	EncodeError(contract.ErrorEnvelope) ([]byte, error)
}

// JSONCodec is a reference codec using the contract JSON tags. Do not treat
// its encoding as a mandated Linkport wire format.
type JSONCodec struct{}

// DecodeCoordination decodes a coordination message.
func (JSONCodec) DecodeCoordination(data []byte) (contract.CoordinationMessage, error) {
	var message contract.CoordinationMessage
	if err := json.Unmarshal(data, &message); err != nil {
		return contract.CoordinationMessage{}, err
	}
	return message, nil
}

// EncodeCoordination encodes a coordination message.
func (JSONCodec) EncodeCoordination(message contract.CoordinationMessage) ([]byte, error) {
	return json.Marshal(message)
}

// DecodeInterAgent decodes an inter-agent message.
func (JSONCodec) DecodeInterAgent(data []byte) (contract.InterAgentMessage, error) {
	var message contract.InterAgentMessage
	if err := json.Unmarshal(data, &message); err != nil {
		return contract.InterAgentMessage{}, err
	}
	return message, nil
}

// EncodeError encodes a structured contract error envelope.
func (JSONCodec) EncodeError(envelope contract.ErrorEnvelope) ([]byte, error) {
	return json.Marshal(envelope)
}

// PeerResolver maps a coordination message to exactly one peer ID. Returning
// an error must fail closed; implementations must not resolve to multiple
// peers or a broadcast scope.
type PeerResolver func(message contract.CoordinationMessage) (string, error)

// Config configures a Bridge.
type Config struct {
	Coordination   ports.CoordinationPort
	Interaction    ports.AgentInteractionPort
	Transport      Transport
	Codec          Codec
	LocalAdaptorID string
	PeerResolver   PeerResolver
	Now            func() time.Time
}

// Bridge maps inbound P2P frames into local driving ports and drains
// local-adaptor-owned outbound coordination messages to explicit peers.
type Bridge struct {
	coordination   ports.CoordinationPort
	interaction    ports.AgentInteractionPort
	transport      Transport
	codec          Codec
	localAdaptorID string
	peerResolver   PeerResolver
	now            func() time.Time
	errorSeq       atomic.Uint64
}

// New constructs a Bridge. All ports, transport, codec, and local adaptor ID
// are required; PeerResolver defaults to explicit peer://<id> scopes.
func New(config Config) (*Bridge, error) {
	if isNilValue(config.Coordination) {
		return nil, errors.New("p2p: coordination port is required")
	}
	if isNilValue(config.Interaction) {
		return nil, errors.New("p2p: interaction port is required")
	}
	if isNilValue(config.Transport) {
		return nil, errors.New("p2p: transport is required")
	}
	if isNilValue(config.Codec) {
		return nil, errors.New("p2p: codec is required")
	}
	if strings.TrimSpace(config.LocalAdaptorID) == "" {
		return nil, errors.New("p2p: local adaptor ID must not be empty")
	}
	now := config.Now
	if now == nil {
		now = time.Now
	}
	return &Bridge{
		coordination:   config.Coordination,
		interaction:    config.Interaction,
		transport:      config.Transport,
		codec:          config.Codec,
		localAdaptorID: strings.TrimSpace(config.LocalAdaptorID),
		peerResolver:   config.PeerResolver,
		now:            func() time.Time { return now().UTC() },
	}, nil
}

// ReceiveAndHandle reads one inbound frame from the transport and handles it.
func (b *Bridge) ReceiveAndHandle(ctx context.Context) error {
	frame, err := b.transport.Receive(ctx)
	if err != nil {
		return b.mapPortError("P2P_TRANSPORT_RECEIVE_ERROR", err)
	}
	return b.HandleFrame(ctx, frame)
}

// HandleFrame maps one inbound peer frame into the local driving ports.
// Coordination frames become local inbox messages via SendCoordinationMessage;
// inter-agent frames are mediated through MediateInterAgentMessage only.
func (b *Bridge) HandleFrame(ctx context.Context, frame Frame) error {
	switch frame.Kind {
	case FrameCoordination:
		message, err := b.codec.DecodeCoordination(frame.Payload)
		if err != nil {
			return b.newError(contract.ErrorCategoryMalformedInput, "P2P_FRAME_DECODE_ERROR", "decoding coordination frame: "+err.Error(), err)
		}
		if err := contract.ValidateCoordinationMessage(message); err != nil {
			return b.newError(contract.ErrorCategoryMalformedInput, "P2P_INVALID_COORDINATION_MESSAGE", err.Error(), err)
		}
		if message.Visibility == contract.VisibilityEvaluator {
			return b.newError(contract.ErrorCategoryNotSupported, "EVALUATOR_ONLY_FRAME", "evaluator-only coordination messages must not be sent to peers", nil)
		}
		if err := b.coordination.SendCoordinationMessage(ctx, message); err != nil {
			return b.mapPortError("P2P_COORDINATION_INBOX_ERROR", err)
		}
		return nil
	case FrameInterAgent:
		message, err := b.codec.DecodeInterAgent(frame.Payload)
		if err != nil {
			return b.newError(contract.ErrorCategoryMalformedInput, "P2P_FRAME_DECODE_ERROR", "decoding inter-agent frame: "+err.Error(), err)
		}
		if err := validateInterAgentMessage(message); err != nil {
			return b.newError(contract.ErrorCategoryMalformedInput, "P2P_INVALID_INTER_AGENT_MESSAGE", err.Error(), err)
		}
		if err := b.interaction.MediateInterAgentMessage(ctx, message); err != nil {
			return b.mapPortError("P2P_INTER_AGENT_MEDIATION_ERROR", err)
		}
		return nil
	default:
		return b.newError(contract.ErrorCategoryMalformedInput, "UNSUPPORTED_P2P_FRAME", fmt.Sprintf("unsupported P2P frame kind %q", frame.Kind), nil)
	}
}

// PumpOutbound drains the local coordination queue. Only messages whose
// from_adaptor equals the configured LocalAdaptorID are forwarded; messages
// owned by other adaptors are requeued for the local coordinator and are never
// echoed back onto the wire.
func (b *Bridge) PumpOutbound(ctx context.Context) (int, error) {
	messages, err := b.coordination.ReceiveCoordinationMessages(ctx)
	if err != nil {
		return 0, b.mapPortError("P2P_COORDINATION_QUEUE_ERROR", err)
	}
	sent := 0
	var errs []error
	for _, message := range messages {
		if message.FromAdaptor != b.localAdaptorID {
			if requeueErr := b.coordination.SendCoordinationMessage(ctx, message); requeueErr != nil {
				errs = append(errs, b.mapPortError("P2P_COORDINATION_REQUEUE_ERROR", requeueErr))
			}
			continue
		}
		peerID, err := b.validateOutboundMessage(message)
		if err != nil {
			errs = append(errs, err)
			errs = append(errs, b.requeue(ctx, message)...)
			continue
		}
		payload, err := b.codec.EncodeCoordination(message)
		if err != nil {
			errs = append(errs, b.newError(contract.ErrorCategoryBackendError, "P2P_FRAME_ENCODE_ERROR", err.Error(), err))
			errs = append(errs, b.requeue(ctx, message)...)
			continue
		}
		if err := b.transport.Send(ctx, peerID, payload); err != nil {
			errs = append(errs, b.mapPortError("P2P_TRANSPORT_SEND_ERROR", err))
			errs = append(errs, b.requeue(ctx, message)...)
			continue
		}
		sent++
	}
	return sent, errors.Join(errs...)
}

// OutboundOutcome classifies the result of one SendOutbound call.
type OutboundOutcome string

const (
	// OutboundSent means the message was encoded and sent to PeerID.
	OutboundSent OutboundOutcome = "sent"
	// OutboundEgressDenied means the allow gate returned false; the message was
	// not sent and was not requeued.
	OutboundEgressDenied OutboundOutcome = "egress_denied"
	// OutboundNonLocal means the message is not owned by LocalAdaptorID; it was
	// not sent and was not requeued, and the caller decides local delivery/drop.
	OutboundNonLocal OutboundOutcome = "non_local"
)

// OutboundResult reports what SendOutbound did with one message. PeerID is
// populated for OutboundSent and OutboundEgressDenied.
type OutboundResult struct {
	Outcome OutboundOutcome
	PeerID  string
}

// SendOutbound validates and sends one outbound coordination message using the
// same bridge rules as PumpOutbound without draining or mutating the local
// queue. A nil allow gate is refused fail-closed before any validation or side
// effect. Messages not owned by LocalAdaptorID return OutboundNonLocal without
// sending or requeueing (never echoed); callers decide local delivery/drop and
// avoid an internal drain/requeue loop. Evaluator-only, malformed,
// unresolved-scope, encode, and transport failures return structured errors
// without requeueing; the caller decides requeue or drop policy.
//
// allow is the composition-root egress gate. It receives the message and the
// resolved PeerID once for each valid local-owned message after ownership,
// visibility, validation, and single-peer resolution, and before
// encoding/sending. The callback receives a message with a cloned top-level
// payload map and must not mutate nested values. Returning false fails closed:
// the outcome is OutboundEgressDenied, nothing is sent or requeued, and the
// caller can audit the outcome. Nil errors accompanied by OutboundSent,
// OutboundEgressDenied, or OutboundNonLocal are all successful classifications;
// a non-nil error means no send occurred and the caller owns requeue/drop
// policy. PumpOutbound keeps its reference queue-draining/requeue behavior.
func (b *Bridge) SendOutbound(ctx context.Context, message contract.CoordinationMessage, allow func(contract.CoordinationMessage, string) bool) (OutboundResult, error) {
	if allow == nil {
		return OutboundResult{}, b.newError(contract.ErrorCategoryNotSupported, "P2P_EGRESS_GATE_REQUIRED", "outbound egress gate must not be nil", nil)
	}
	if message.FromAdaptor != b.localAdaptorID {
		return OutboundResult{Outcome: OutboundNonLocal}, nil
	}
	peerID, err := b.validateOutboundMessage(message)
	if err != nil {
		return OutboundResult{}, err
	}
	gateMessage := cloneCoordinationMessageDeep(message)
	if !allow(gateMessage, peerID) {
		return OutboundResult{Outcome: OutboundEgressDenied, PeerID: peerID}, nil
	}
	payload, err := b.codec.EncodeCoordination(message)
	if err != nil {
		return OutboundResult{}, b.newError(contract.ErrorCategoryBackendError, "P2P_FRAME_ENCODE_ERROR", err.Error(), err)
	}
	if err := b.transport.Send(ctx, peerID, payload); err != nil {
		return OutboundResult{}, b.mapPortError("P2P_TRANSPORT_SEND_ERROR", err)
	}
	return OutboundResult{Outcome: OutboundSent, PeerID: peerID}, nil
}

func (b *Bridge) validateOutboundMessage(message contract.CoordinationMessage) (string, error) {
	if message.Visibility == contract.VisibilityEvaluator {
		return "", b.newError(contract.ErrorCategoryNotSupported, "EVALUATOR_ONLY_FRAME", "evaluator-only coordination messages must not be sent to peers", nil)
	}
	if err := contract.ValidateCoordinationMessage(message); err != nil {
		return "", b.newError(contract.ErrorCategoryMalformedInput, "P2P_INVALID_COORDINATION_MESSAGE", err.Error(), err)
	}
	return b.resolvePeer(message)
}

// EncodeError translates a bridge or port error into a codec-encoded wire
// error envelope. Unstructured errors are wrapped as P2P_FRAME_ERROR.
func (b *Bridge) EncodeError(err error) ([]byte, error) {
	if err == nil {
		return nil, errors.New("p2p: error must not be nil")
	}
	var envelope contract.ErrorEnvelope
	if structured, ok := errors.AsType[*contract.StructuredError](err); ok && structured != nil {
		envelope = structured.Envelope
	} else {
		envelope = b.newError(contract.ErrorCategoryBackendError, "P2P_FRAME_ERROR", err.Error(), err).Envelope
	}
	data, encodeErr := b.codec.EncodeError(envelope)
	if encodeErr != nil {
		return nil, b.newError(contract.ErrorCategoryBackendError, "P2P_ERROR_ENCODE_ERROR", encodeErr.Error(), encodeErr)
	}
	return data, nil
}

func (b *Bridge) resolvePeer(message contract.CoordinationMessage) (string, error) {
	if b.peerResolver != nil {
		peerID, err := b.peerResolver(message)
		if err != nil {
			if structured, ok := errors.AsType[*contract.StructuredError](err); ok && structured != nil {
				return "", structured
			}
			return "", b.newError(contract.ErrorCategoryMalformedInput, "INVALID_PEER_SCOPE", err.Error(), err)
		}
		return b.validateResolvedPeerID(peerID)
	}
	peerID, ok := strings.CutPrefix(strings.TrimSpace(message.ToScope), "peer://")
	if !ok {
		return "", b.newError(contract.ErrorCategoryMalformedInput, "INVALID_PEER_SCOPE", fmt.Sprintf("to_scope %q must resolve to exactly one peer (peer://<id>)", message.ToScope), nil)
	}
	return b.validateResolvedPeerID(peerID)
}

func (b *Bridge) validateResolvedPeerID(peerID string) (string, error) {
	validated, err := validatePeerID(peerID)
	if err != nil {
		return "", b.newError(contract.ErrorCategoryMalformedInput, "INVALID_PEER_SCOPE", err.Error(), err)
	}
	return validated, nil
}

func validatePeerID(peerID string) (string, error) {
	trimmed := strings.TrimSpace(peerID)
	if trimmed == "" || trimmed != peerID {
		return "", errors.New("peer ID must identify exactly one non-empty peer")
	}
	for _, r := range trimmed {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' || r == ':' || r == '@' {
			continue
		}
		return "", errors.New("peer ID contains unsupported characters")
	}
	return trimmed, nil
}

func cloneCoordinationMessageDeep(message contract.CoordinationMessage) contract.CoordinationMessage {
	message.Payload = cloneAnyMapDeep(message.Payload)
	return message
}

func cloneAnyMapDeep(value map[string]any) map[string]any {
	if value == nil {
		return nil
	}
	out := make(map[string]any, len(value))
	for key, item := range value {
		out[key] = cloneAnyDeep(item)
	}
	return out
}

func cloneAnyDeep(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return cloneAnyMapDeep(typed)
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = cloneAnyDeep(item)
		}
		return out
	case []string:
		return append([]string(nil), typed...)
	default:
		return value
	}
}

func (b *Bridge) requeue(ctx context.Context, message contract.CoordinationMessage) []error {
	if err := b.coordination.SendCoordinationMessage(ctx, message); err != nil {
		return []error{b.mapPortError("P2P_COORDINATION_REQUEUE_ERROR", err)}
	}
	return nil
}

func validateInterAgentMessage(message contract.InterAgentMessage) error {
	switch {
	case strings.TrimSpace(message.MessageID) == "":
		return errors.New("message_id must not be empty")
	case strings.TrimSpace(message.FromAgentID) == "":
		return errors.New("from_agent_id must not be empty")
	case strings.TrimSpace(message.ToAgentID) == "":
		return errors.New("to_agent_id must not be empty")
	case strings.TrimSpace(message.Content) == "":
		return errors.New("content must not be empty")
	default:
		return nil
	}
}

func (b *Bridge) mapPortError(code string, err error) *contract.StructuredError {
	if structured, ok := errors.AsType[*contract.StructuredError](err); ok && structured != nil {
		return structured
	}
	return b.newError(contract.ErrorCategoryBackendError, code, err.Error(), err)
}

func (b *Bridge) newError(category, code, message string, cause error) *contract.StructuredError {
	details := map[string]any{}
	if cause != nil {
		details["cause"] = cause.Error()
	}
	return contract.NewStructuredError(contract.ErrorEnvelope{
		ErrorID:         fmt.Sprintf("p2p-err-%d", b.errorSeq.Add(1)),
		Code:            code,
		Category:        category,
		Message:         message,
		Retryable:       false,
		Details:         details,
		Timestamp:       b.now().Format(time.RFC3339),
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		Capability:      new(capabilityP2P),
	}, cause)
}

func isNilValue(value any) bool {
	if value == nil {
		return true
	}
	typed := reflect.ValueOf(value)
	switch typed.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return typed.IsNil()
	default:
		return false
	}
}
