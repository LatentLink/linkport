package closedshallow

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync/atomic"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// AgentAPI is the minimal standard agentic API required from an externally
// provided or vendor-controlled agent. No model, wrapper, or engine internals
// are assumed (LP-REQ-019). The minimal interface receives only input text;
// session/context metadata stays adaptor-level and is not silently forwarded
// to the agent API.
type AgentAPI interface {
	Respond(ctx context.Context, input string) (string, error)
}

// EchoAgentAPI is a deterministic reference agent API for tests and examples.
type EchoAgentAPI struct {
	Prefix string
}

// Respond echoes input with the configured prefix.
func (a *EchoAgentAPI) Respond(ctx context.Context, input string) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}
	prefix := a.Prefix
	if prefix == "" {
		prefix = "shallow:"
	}
	return prefix + input, nil
}

// Config configures a closed/shallow adapter.
type Config struct {
	Agent       AgentAPI
	Fallback    ports.CapabilityProber
	Now         func() time.Time
	Environment string
	Source      string
	Version     string
}

// Adapter adapts a standard agent API to Linkport's southbound agent and
// capability-probe ports without requiring model internals.
type Adapter struct {
	agent       AgentAPI
	fallback    ports.CapabilityProber
	now         func() time.Time
	environment string
	source      string
	version     string
	errorSeq    atomic.Uint64
}

var (
	_ ports.AgentBackend          = (*Adapter)(nil)
	_ ports.InterAgentMessageSink = (*Adapter)(nil)
	_ ports.CapabilityProber      = (*Adapter)(nil)
)

// New constructs a closed/shallow adapter. An AgentAPI is required.
func New(config Config) (*Adapter, error) {
	if isNilConfigValue(config.Agent) {
		return nil, errors.New("closedshallow: agent API is required")
	}
	now := config.Now
	if now == nil {
		now = time.Now
	}
	environment := config.Environment
	if environment == "" {
		environment = "closed-shallow"
	}
	source := config.Source
	if source == "" {
		source = "closed-shallow-adapter"
	}
	version := config.Version
	if version == "" {
		version = "1.0.0"
	}
	fallback := config.Fallback
	if isNilConfigValue(fallback) {
		fallback = nil
	}
	return &Adapter{
		agent:       config.Agent,
		fallback:    fallback,
		now:         func() time.Time { return now().UTC() },
		environment: environment,
		source:      source,
		version:     version,
	}, nil
}

// Interact forwards input to the minimal agent API and attaches adapter
// provenance.
func (a *Adapter) Interact(ctx context.Context, request contract.InteractionRequest) (contract.InteractionResult, error) {
	if strings.TrimSpace(request.Input) == "" {
		return contract.InteractionResult{}, a.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			"interaction input must not be empty",
			"agent_interaction",
			false,
			nil,
		)
	}
	output, err := a.agent.Respond(ctx, request.Input)
	if err != nil {
		return contract.InteractionResult{}, a.mapBackendError("agent_interaction", "CLOSED_AGENT_API_ERROR", err)
	}
	return contract.InteractionResult{
		Output:     output,
		Provenance: contract.Provenance{Source: a.source, Version: a.version},
	}, nil
}

// DeliverInterAgentMessage accepts a validated mediated inter-agent message at
// the adapter boundary (LP-REQ-004). It does not expose model internals.
func (a *Adapter) DeliverInterAgentMessage(_ context.Context, message contract.InterAgentMessage) error {
	if strings.TrimSpace(message.MessageID) == "" || strings.TrimSpace(message.FromAgentID) == "" || strings.TrimSpace(message.ToAgentID) == "" || strings.TrimSpace(message.Content) == "" {
		return errors.New("closedshallow: malformed inter-agent message")
	}
	return nil
}

// ProbeCapability reports agent interaction and fallback capabilities. Deep
// model internals are always reported unavailable, even if a fallback prober
// claims otherwise, because closed/shallow adapters must not require them.
func (a *Adapter) ProbeCapability(ctx context.Context, capability string) (contract.CapabilityProbeResult, error) {
	if strings.TrimSpace(capability) == "" {
		return contract.CapabilityProbeResult{}, a.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			"capability must not be empty",
			"capability_probe",
			false,
			nil,
		)
	}
	if isDeepCapability(capability) {
		return a.probeResult(capability, false, new("closed/shallow profile does not expose deep model internals")), nil
	}
	if strings.EqualFold(strings.TrimSpace(capability), "agent_interaction") {
		return a.probeResult(capability, true, nil), nil
	}
	if a.fallback != nil {
		result, err := a.fallback.ProbeCapability(ctx, capability)
		if err != nil {
			return contract.CapabilityProbeResult{}, a.mapBackendError("capability_probe", "CAPABILITY_PROBE_ERROR", err)
		}
		if result.Capability == "" {
			result.Capability = capability
		}
		if result.CheckedAt == "" {
			result.CheckedAt = a.now().Format(time.RFC3339)
		}
		if result.Environment == "" {
			result.Environment = a.environment
		}
		if result.SchemaVersion == "" {
			result.SchemaVersion = contract.DefaultSchemaVersion
		}
		if result.ContractVersion == "" {
			result.ContractVersion = contract.DefaultContractVersion
		}
		if !result.Available && (result.Reason == nil || strings.TrimSpace(*result.Reason) == "") {
			result.Reason = new("fallback prober reported capability unavailable")
		}
		return result, nil
	}
	return a.probeResult(capability, false, new("capability is not provided by the closed/shallow adapter")), nil
}

func (a *Adapter) probeResult(capability string, available bool, reason *string) contract.CapabilityProbeResult {
	return contract.CapabilityProbeResult{
		Capability:      capability,
		Available:       available,
		Reason:          reason,
		Environment:     a.environment,
		CheckedAt:       a.now().Format(time.RFC3339),
		Evidence:        new("closed-shallow-agent-api"),
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
}

func isDeepCapability(capability string) bool {
	normalized := strings.ToLower(strings.TrimSpace(capability))
	switch normalized {
	case "deep_hooks", "logits", "logprobs", "log_probs", "activations", "hidden_states", "hidden_layers", "attention", "attention_weights", "embeddings", "kv", "kv_cache", "kv_state", "kv_context", "steering", "steering_hooks", "model_internals", "model_weights", "model_state", "weights", "gradients", "internals", "token_probabilities":
		return true
	}
	for _, token := range []string{
		"logit",
		"logprob",
		"log_prob",
		"activation",
		"hidden_state",
		"hidden_layer",
		"attention",
		"embedding",
		"kv_cache",
		"kv_state",
		"kv_context",
		"steering",
		"model_internal",
		"model_weight",
		"model_state",
		"gradient",
		"token_probabilities",
		"weights",
		"internals",
	} {
		if strings.Contains(normalized, token) {
			return true
		}
	}
	return false
}

func isNilConfigValue(value any) bool {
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

func (a *Adapter) mapBackendError(capability, code string, err error) *contract.StructuredError {
	if structured, ok := errors.AsType[*contract.StructuredError](err); ok && structured != nil {
		return structured
	}
	category := contract.ErrorCategoryBackendError
	retryable := false
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		category = contract.ErrorCategoryTimeout
		retryable = true
	case errors.Is(err, context.Canceled):
		category = contract.ErrorCategoryTimeout
	}
	return a.newError(category, code, err.Error(), capability, retryable, err)
}

func (a *Adapter) newError(category, code, message, capability string, retryable bool, cause error) *contract.StructuredError {
	details := map[string]any{}
	if cause != nil {
		details["cause"] = cause.Error()
	}
	envelope := contract.ErrorEnvelope{
		ErrorID:         fmt.Sprintf("closedshallow-err-%d", a.errorSeq.Add(1)),
		Code:            code,
		Category:        category,
		Message:         message,
		Retryable:       retryable,
		Details:         details,
		Timestamp:       a.now().Format(time.RFC3339),
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
	if capability != "" {
		envelope.Capability = new(capability)
	}
	return contract.NewStructuredError(envelope, cause)
}
