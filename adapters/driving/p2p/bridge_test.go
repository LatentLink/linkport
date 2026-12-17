package p2p_test

import (
	"context"
	json "encoding/json/v2"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driving/p2p"
	"github.com/LatentLink/linkport/contract"
)

type fakeCoordination struct {
	mu           sync.Mutex
	queue        []contract.CoordinationMessage
	enqueueCalls int
	dequeueCalls int
	sendErr      error
	receiveErr   error
}

func (f *fakeCoordination) SendCoordinationMessage(_ context.Context, message contract.CoordinationMessage) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.enqueueCalls++
	if f.sendErr != nil {
		return f.sendErr
	}
	f.queue = append(f.queue, message)
	return nil
}

func (f *fakeCoordination) ReceiveCoordinationMessages(context.Context) ([]contract.CoordinationMessage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.dequeueCalls++
	if f.receiveErr != nil {
		return nil, f.receiveErr
	}
	queued := f.queue
	f.queue = nil
	return slices.Clone(queued), nil
}

func (f *fakeCoordination) queued() []contract.CoordinationMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.queue)
}

func (f *fakeCoordination) setQueue(messages ...contract.CoordinationMessage) {
	f.mu.Lock()
	f.queue = slices.Clone(messages)
	f.mu.Unlock()
}

type fakeInteraction struct {
	mu       sync.Mutex
	messages []contract.InterAgentMessage
	err      error
}

func (f *fakeInteraction) Interact(context.Context, contract.InteractionRequest) (contract.InteractionResult, error) {
	return contract.InteractionResult{}, errors.New("not used")
}

func (f *fakeInteraction) MediateInterAgentMessage(_ context.Context, message contract.InterAgentMessage) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.messages = append(f.messages, message)
	return nil
}

func (f *fakeInteraction) mediated() []contract.InterAgentMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.messages)
}

type sentFrame struct {
	peerID  string
	payload []byte
}

type fakeTransport struct {
	mu      sync.Mutex
	sent    []sentFrame
	inbound []p2p.Frame
	sendErr error
	recvErr error
}

func (f *fakeTransport) Send(_ context.Context, peerID string, frame []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.sendErr != nil {
		return f.sendErr
	}
	f.sent = append(f.sent, sentFrame{peerID: peerID, payload: slices.Clone(frame)})
	return nil
}

func (f *fakeTransport) Receive(context.Context) (p2p.Frame, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.recvErr != nil {
		return p2p.Frame{}, f.recvErr
	}
	if len(f.inbound) == 0 {
		return p2p.Frame{}, errors.New("no inbound frames")
	}
	frame := f.inbound[0]
	f.inbound = f.inbound[1:]
	frame.Payload = slices.Clone(frame.Payload)
	return frame, nil
}

func (f *fakeTransport) sentFrames() []sentFrame {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.sent)
}

func newTestBridge(t *testing.T, coordination *fakeCoordination, interaction *fakeInteraction, transport *fakeTransport) *p2p.Bridge {
	t.Helper()
	bridge, err := p2p.New(p2p.Config{
		Coordination:   coordination,
		Interaction:    interaction,
		Transport:      transport,
		Codec:          p2p.JSONCodec{},
		LocalAdaptorID: "adaptor-local",
		Now: func() time.Time {
			return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
		},
	})
	if err != nil {
		t.Fatalf("p2p.New() error = %v", err)
	}
	return bridge
}

func coordinationMessage(from, scope string) contract.CoordinationMessage {
	return contract.CoordinationMessage{
		MessageID:       "msg-1",
		MessageType:     "task",
		FromAdaptor:     from,
		ToScope:         scope,
		Payload:         map[string]any{"task": "demo"},
		Provenance:      contract.CoordinationMessageProvenance{Source: "p2p-test"},
		Visibility:      contract.VisibilityAgent,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
}

func mustEncodeCoordination(t *testing.T, message contract.CoordinationMessage) []byte {
	t.Helper()
	data, err := p2p.JSONCodec{}.EncodeCoordination(message)
	if err != nil {
		t.Fatalf("EncodeCoordination() error = %v", err)
	}
	return data
}

func TestNewValidatesConfig(t *testing.T) {
	t.Parallel()
	coordination := &fakeCoordination{}
	interaction := &fakeInteraction{}
	transport := &fakeTransport{}
	tests := []struct {
		name   string
		config p2p.Config
	}{
		{name: "missing coordination", config: p2p.Config{Interaction: interaction, Transport: transport, Codec: p2p.JSONCodec{}, LocalAdaptorID: "a"}},
		{name: "missing interaction", config: p2p.Config{Coordination: coordination, Transport: transport, Codec: p2p.JSONCodec{}, LocalAdaptorID: "a"}},
		{name: "missing transport", config: p2p.Config{Coordination: coordination, Interaction: interaction, Codec: p2p.JSONCodec{}, LocalAdaptorID: "a"}},
		{name: "missing codec", config: p2p.Config{Coordination: coordination, Interaction: interaction, Transport: transport, LocalAdaptorID: "a"}},
		{name: "empty local id", config: p2p.Config{Coordination: coordination, Interaction: interaction, Transport: transport, Codec: p2p.JSONCodec{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := p2p.New(tt.config); err == nil {
				t.Fatal("p2p.New() returned nil error")
			}
		})
	}
}

func TestHandleInboundCoordinationEnqueuesLocalInbox(t *testing.T) {
	t.Parallel()
	coordination := &fakeCoordination{}
	interaction := &fakeInteraction{}
	transport := &fakeTransport{}
	bridge := newTestBridge(t, coordination, interaction, transport)
	message := coordinationMessage("peer-a", "peer://peer-a")
	message.MessageID = "inbound-1"

	if err := bridge.HandleFrame(t.Context(), p2p.Frame{
		PeerID:  "peer-a",
		Kind:    p2p.FrameCoordination,
		Payload: mustEncodeCoordination(t, message),
	}); err != nil {
		t.Fatalf("HandleFrame() error = %v", err)
	}
	queued := coordination.queued()
	if len(queued) != 1 || queued[0].MessageID != "inbound-1" {
		t.Fatalf("queued messages = %+v", queued)
	}
	if sent := transport.sentFrames(); len(sent) != 0 {
		t.Fatalf("inbound frame was echoed to transport: %+v", sent)
	}
}

func TestHandleInboundInterAgentMediatesOnly(t *testing.T) {
	t.Parallel()
	coordination := &fakeCoordination{}
	interaction := &fakeInteraction{}
	transport := &fakeTransport{}
	bridge := newTestBridge(t, coordination, interaction, transport)
	message := contract.InterAgentMessage{
		MessageID:   "inter-1",
		FromAgentID: "peer-agent",
		ToAgentID:   "local-agent",
		Content:     "hello peer",
		Provenance:  contract.Provenance{Source: "p2p-test"},
	}
	data, err := json.Marshal(message)
	if err != nil {
		t.Fatalf("marshal inter-agent message: %v", err)
	}
	if err := bridge.HandleFrame(t.Context(), p2p.Frame{
		PeerID:  "peer-a",
		Kind:    p2p.FrameInterAgent,
		Payload: data,
	}); err != nil {
		t.Fatalf("HandleFrame() error = %v", err)
	}
	if mediated := interaction.mediated(); len(mediated) != 1 || mediated[0].MessageID != "inter-1" {
		t.Fatalf("mediated messages = %+v", mediated)
	}
	if len(coordination.queued()) != 0 {
		t.Fatalf("inter-agent frame enqueued coordination messages: %+v", coordination.queued())
	}
	if len(transport.sentFrames()) != 0 {
		t.Fatalf("inter-agent frame was forwarded to transport: %+v", transport.sentFrames())
	}
}

func TestHandleInboundRejectsInvalidFrames(t *testing.T) {
	t.Parallel()
	coordination := &fakeCoordination{}
	interaction := &fakeInteraction{}
	transport := &fakeTransport{}
	bridge := newTestBridge(t, coordination, interaction, transport)
	evaluatorMessage := coordinationMessage("peer-a", "peer://peer-a")
	evaluatorMessage.Visibility = contract.VisibilityEvaluator
	evaluatorData := mustEncodeCoordination(t, evaluatorMessage)

	tests := []struct {
		name     string
		frame    p2p.Frame
		wantCode string
	}{
		{name: "malformed coordination", frame: p2p.Frame{Kind: p2p.FrameCoordination, Payload: []byte("{")}, wantCode: "P2P_FRAME_DECODE_ERROR"},
		{name: "malformed inter-agent", frame: p2p.Frame{Kind: p2p.FrameInterAgent, Payload: []byte("{")}, wantCode: "P2P_FRAME_DECODE_ERROR"},
		{name: "evaluator visibility", frame: p2p.Frame{Kind: p2p.FrameCoordination, Payload: evaluatorData}, wantCode: "EVALUATOR_ONLY_FRAME"},
		{name: "unsupported kind", frame: p2p.Frame{Kind: "other"}, wantCode: "UNSUPPORTED_P2P_FRAME"},
		{name: "invalid inter-agent", frame: p2p.Frame{Kind: p2p.FrameInterAgent, Payload: []byte(`{"message_id":"id"}`)}, wantCode: "P2P_INVALID_INTER_AGENT_MESSAGE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := bridge.HandleFrame(t.Context(), tt.frame)
			structured, ok := errors.AsType[*contract.StructuredError](err)
			if !ok || structured == nil {
				t.Fatalf("error = %v, want structured contract error", err)
			}
			if structured.Envelope.Code != tt.wantCode {
				t.Fatalf("error code = %q, want %q", structured.Envelope.Code, tt.wantCode)
			}
		})
	}
	if len(coordination.queued()) != 0 {
		t.Fatalf("invalid frames enqueued coordination messages: %+v", coordination.queued())
	}
	if len(interaction.mediated()) != 0 {
		t.Fatalf("invalid frames mediated messages: %+v", interaction.mediated())
	}
	if len(transport.sentFrames()) != 0 {
		t.Fatalf("invalid frames sent to transport: %+v", transport.sentFrames())
	}
}

func TestPumpOutboundRoutesToSinglePeer(t *testing.T) {
	t.Parallel()
	coordination := &fakeCoordination{}
	interaction := &fakeInteraction{}
	transport := &fakeTransport{}
	bridge := newTestBridge(t, coordination, interaction, transport)
	outbound := coordinationMessage("adaptor-local", "peer://peer-b")
	coordination.setQueue(outbound)

	sentCount, err := bridge.PumpOutbound(t.Context())
	if err != nil {
		t.Fatalf("PumpOutbound() error = %v", err)
	}
	if sentCount != 1 {
		t.Fatalf("PumpOutbound() sent = %d, want 1", sentCount)
	}
	frames := transport.sentFrames()
	if len(frames) != 1 || frames[0].peerID != "peer-b" {
		t.Fatalf("sent frames = %+v", frames)
	}
	decoded, err := p2p.JSONCodec{}.DecodeCoordination(frames[0].payload)
	if err != nil {
		t.Fatalf("decode sent frame: %v", err)
	}
	if decoded.MessageID != outbound.MessageID || decoded.ToScope != outbound.ToScope {
		t.Fatalf("decoded outbound = %+v", decoded)
	}
	if len(coordination.queued()) != 0 {
		t.Fatalf("local outbound message was left queued: %+v", coordination.queued())
	}
}

func TestPumpOutboundRejectsBroadcastAndRequeues(t *testing.T) {
	t.Parallel()
	coordination := &fakeCoordination{}
	interaction := &fakeInteraction{}
	transport := &fakeTransport{}
	bridge := newTestBridge(t, coordination, interaction, transport)
	invalid := coordinationMessage("adaptor-local", "broadcast")
	coordination.setQueue(invalid)

	sentCount, err := bridge.PumpOutbound(t.Context())
	if sentCount != 0 {
		t.Fatalf("PumpOutbound() sent = %d, want 0", sentCount)
	}
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil || structured.Envelope.Code != "INVALID_PEER_SCOPE" {
		t.Fatalf("error = %v, want INVALID_PEER_SCOPE structured error", err)
	}
	if len(transport.sentFrames()) != 0 {
		t.Fatalf("broadcast message was sent: %+v", transport.sentFrames())
	}
	requeued := coordination.queued()
	if len(requeued) != 1 || requeued[0].MessageID != invalid.MessageID {
		t.Fatalf("requeued messages = %+v", requeued)
	}
}

func TestPumpOutboundIgnoresNonLocalMessagesNoEcho(t *testing.T) {
	t.Parallel()
	coordination := &fakeCoordination{}
	interaction := &fakeInteraction{}
	transport := &fakeTransport{}
	bridge := newTestBridge(t, coordination, interaction, transport)
	inbound := coordinationMessage("peer-a", "peer://adaptor-local")
	inbound.MessageID = "peer-owned"
	coordination.setQueue(inbound)

	sentCount, err := bridge.PumpOutbound(t.Context())
	if err != nil {
		t.Fatalf("PumpOutbound() error = %v", err)
	}
	if sentCount != 0 {
		t.Fatalf("PumpOutbound() sent = %d, want 0", sentCount)
	}
	if frames := transport.sentFrames(); len(frames) != 0 {
		t.Fatalf("non-local message was echoed to transport: %+v", frames)
	}
	queued := coordination.queued()
	if len(queued) != 1 || queued[0].MessageID != "peer-owned" {
		t.Fatalf("non-local message was not preserved in local queue: %+v", queued)
	}
}

func TestPumpOutboundRejectsEvaluatorVisibilityAndSendFailure(t *testing.T) {
	t.Parallel()
	t.Run("evaluator visibility", func(t *testing.T) {
		t.Parallel()
		coordination := &fakeCoordination{}
		interaction := &fakeInteraction{}
		transport := &fakeTransport{}
		bridge := newTestBridge(t, coordination, interaction, transport)
		message := coordinationMessage("adaptor-local", "peer://peer-b")
		message.Visibility = contract.VisibilityEvaluator
		coordination.setQueue(message)
		sent, err := bridge.PumpOutbound(t.Context())
		if sent != 0 {
			t.Fatalf("sent = %d, want 0", sent)
		}
		structured, ok := errors.AsType[*contract.StructuredError](err)
		if !ok || structured == nil || structured.Envelope.Code != "EVALUATOR_ONLY_FRAME" {
			t.Fatalf("error = %v, want EVALUATOR_ONLY_FRAME", err)
		}
		if len(transport.sentFrames()) != 0 {
			t.Fatalf("evaluator-only message was sent: %+v", transport.sentFrames())
		}
	})
	t.Run("transport send failure", func(t *testing.T) {
		t.Parallel()
		coordination := &fakeCoordination{}
		interaction := &fakeInteraction{}
		transport := &fakeTransport{sendErr: errors.New("overlay unavailable")}
		bridge := newTestBridge(t, coordination, interaction, transport)
		message := coordinationMessage("adaptor-local", "peer://peer-b")
		coordination.setQueue(message)
		sent, err := bridge.PumpOutbound(t.Context())
		if sent != 0 {
			t.Fatalf("sent = %d, want 0", sent)
		}
		structured, ok := errors.AsType[*contract.StructuredError](err)
		if !ok || structured == nil || structured.Envelope.Code != "P2P_TRANSPORT_SEND_ERROR" {
			t.Fatalf("error = %v, want P2P_TRANSPORT_SEND_ERROR", err)
		}
		if queued := coordination.queued(); len(queued) != 1 {
			t.Fatalf("failed message was not requeued: %+v", queued)
		}
	})
}

func TestEncodeErrorRoundTrip(t *testing.T) {
	t.Parallel()
	coordination := &fakeCoordination{}
	interaction := &fakeInteraction{}
	transport := &fakeTransport{}
	bridge := newTestBridge(t, coordination, interaction, transport)
	handleErr := bridge.HandleFrame(t.Context(), p2p.Frame{Kind: p2p.FrameCoordination, Payload: []byte("{")})
	data, err := bridge.EncodeError(handleErr)
	if err != nil {
		t.Fatalf("EncodeError() error = %v", err)
	}
	var envelope contract.ErrorEnvelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		t.Fatalf("unmarshal error envelope: %v", err)
	}
	if envelope.Code != "P2P_FRAME_DECODE_ERROR" || envelope.Category != contract.ErrorCategoryMalformedInput {
		t.Fatalf("error envelope = %+v", envelope)
	}
	if envelope.Capability == nil || *envelope.Capability != "p2p" {
		t.Fatalf("error capability = %v", envelope.Capability)
	}
	unstructuredData, err := bridge.EncodeError(errors.New("unstructured failure"))
	if err != nil {
		t.Fatalf("EncodeError(unstructured) error = %v", err)
	}
	var wrapped contract.ErrorEnvelope
	if err := json.Unmarshal(unstructuredData, &wrapped); err != nil {
		t.Fatalf("unmarshal wrapped envelope: %v", err)
	}
	if wrapped.Code != "P2P_FRAME_ERROR" || !strings.Contains(wrapped.Message, "unstructured failure") {
		t.Fatalf("wrapped envelope = %+v", wrapped)
	}
}

func TestReceiveAndHandle(t *testing.T) {
	t.Parallel()
	coordination := &fakeCoordination{}
	interaction := &fakeInteraction{}
	transport := &fakeTransport{}
	bridge := newTestBridge(t, coordination, interaction, transport)
	message := coordinationMessage("peer-a", "peer://peer-a")
	transport.inbound = []p2p.Frame{{
		PeerID:  "peer-a",
		Kind:    p2p.FrameCoordination,
		Payload: mustEncodeCoordination(t, message),
	}}
	if err := bridge.ReceiveAndHandle(t.Context()); err != nil {
		t.Fatalf("ReceiveAndHandle() error = %v", err)
	}
	if len(coordination.queued()) != 1 {
		t.Fatalf("queued messages = %+v", coordination.queued())
	}
	if err := bridge.ReceiveAndHandle(t.Context()); err == nil {
		t.Fatal("ReceiveAndHandle() on empty transport returned nil error")
	} else if structured, ok := errors.AsType[*contract.StructuredError](err); !ok || structured == nil || structured.Envelope.Code != "P2P_TRANSPORT_RECEIVE_ERROR" {
		t.Fatalf("receive error = %v, want P2P_TRANSPORT_RECEIVE_ERROR", err)
	}
}

func TestCustomPeerResolver(t *testing.T) {
	t.Parallel()
	coordination := &fakeCoordination{}
	interaction := &fakeInteraction{}
	transport := &fakeTransport{}
	bridge, err := p2p.New(p2p.Config{
		Coordination:   coordination,
		Interaction:    interaction,
		Transport:      transport,
		Codec:          p2p.JSONCodec{},
		LocalAdaptorID: "adaptor-local",
		PeerResolver: func(contract.CoordinationMessage) (string, error) {
			return "peer-custom", nil
		},
	})
	if err != nil {
		t.Fatalf("p2p.New() error = %v", err)
	}
	coordination.setQueue(coordinationMessage("adaptor-local", "anything"))
	sent, err := bridge.PumpOutbound(t.Context())
	if err != nil || sent != 1 {
		t.Fatalf("PumpOutbound() = %d, %v", sent, err)
	}
	frames := transport.sentFrames()
	if len(frames) != 1 || frames[0].peerID != "peer-custom" {
		t.Fatalf("sent frames = %+v", frames)
	}
}
