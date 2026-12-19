package opendeep

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// Engine is the minimal generation surface required from an open-weight
// runtime or runtime wrapper. Deep hooks are optional and configured
// separately so engines without them still work behind the adapter. The
// minimal interface receives only input text; session/context metadata stays
// adaptor-level and is not silently forwarded to the engine.
type Engine interface {
	Generate(ctx context.Context, input string) (string, error)
}

// LogitsProvider is an optional deep hook for token logits.
type LogitsProvider interface {
	Logits(ctx context.Context, input string) ([]float64, error)
}

// ActivationProvider is an optional deep hook for hidden activations.
type ActivationProvider interface {
	Activations(ctx context.Context, input string) (map[string][]float64, error)
}

// KVProvider is an optional deep hook for KV/context inspection.
type KVProvider interface {
	KVState(ctx context.Context, sessionID string) (map[string]any, error)
}

// SteeringProvider is an optional deep hook for activation/steering requests.
type SteeringProvider interface {
	Steer(ctx context.Context, request SteeringRequest) (SteeringResult, error)
}

// SteeringRequest carries an open/deep steering request through the adapter
// hook boundary. Policy and control algorithms remain outside the adapter.
type SteeringRequest struct {
	SessionID string
	Input     string
	Target    string
	Strength  float64
}

// SteeringResult reports the outcome of a steering hook call.
type SteeringResult struct {
	Output     string
	Applied    bool
	Provenance contract.Provenance
}

// Config configures an open/deep adapter.
type Config struct {
	Engine      Engine
	Logits      LogitsProvider
	Activations ActivationProvider
	KV          KVProvider
	Steering    SteeringProvider
	Fallback    ports.CapabilityProber
	Now         func() time.Time
	Environment string
	Source      string
	Version     string
}

// Adapter adapts an open/deep engine and optional hooks to Linkport's
// southbound agent and capability-probe ports.
type Adapter struct {
	engine      Engine
	logits      LogitsProvider
	activations ActivationProvider
	kv          KVProvider
	steering    SteeringProvider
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

// New constructs an open/deep adapter. A minimal generation Engine is
// required; deep hooks are optional and declared through capability probes.
func New(config Config) (*Adapter, error) {
	if isNilConfigValue(config.Engine) {
		return nil, errors.New("opendeep: engine is required")
	}
	now := config.Now
	if now == nil {
		now = time.Now
	}
	environment := config.Environment
	if environment == "" {
		environment = "open-deep"
	}
	source := config.Source
	if source == "" {
		source = "open-deep-adapter"
	}
	version := config.Version
	if version == "" {
		version = "1.0.0"
	}
	logits := config.Logits
	if isNilConfigValue(logits) {
		logits = nil
	}
	activations := config.Activations
	if isNilConfigValue(activations) {
		activations = nil
	}
	kv := config.KV
	if isNilConfigValue(kv) {
		kv = nil
	}
	steering := config.Steering
	if isNilConfigValue(steering) {
		steering = nil
	}
	fallback := config.Fallback
	if isNilConfigValue(fallback) {
		fallback = nil
	}
	return &Adapter{
		engine:      config.Engine,
		logits:      logits,
		activations: activations,
		kv:          kv,
		steering:    steering,
		fallback:    fallback,
		now:         func() time.Time { return now().UTC() },
		environment: environment,
		source:      source,
		version:     version,
	}, nil
}

// Interact forwards input to the configured engine and attaches adapter
// provenance without leaking engine-specific types.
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
	output, err := a.engine.Generate(ctx, request.Input)
	if err != nil {
		return contract.InteractionResult{}, a.mapBackendError("agent_interaction", "OPEN_DEEP_GENERATION_ERROR", err)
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
		return errors.New("opendeep: malformed inter-agent message")
	}
	return nil
}

// ProbeCapability reports availability for agent interaction, deep hooks, and
// capability fallbacks. Deep-hook capabilities are probed from the adapter's
// configured hook boundary rather than delegated to the fallback prober.
func (a *Adapter) ProbeCapability(ctx context.Context, capability string) (contract.CapabilityProbeResult, error) {
	trimmed := strings.TrimSpace(capability)
	if trimmed == "" {
		return contract.CapabilityProbeResult{}, a.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			"capability must not be empty",
			"capability_probe",
			false,
			nil,
		)
	}
	normalized := strings.ToLower(trimmed)
	switch normalized {
	case "agent_interaction":
		return a.probeResult(capability, true, nil), nil
	case "deep_hooks":
		if a.hasDeepHooks() {
			return a.probeResult(capability, true, nil), nil
		}
		return a.probeResult(capability, false, new("no deep hooks configured")), nil
	case "logits":
		return a.probeHook(capability, a.logits != nil), nil
	case "activations":
		return a.probeHook(capability, a.activations != nil), nil
	case "kv_cache", "kv_state", "kv_context":
		return a.probeHook(capability, a.kv != nil), nil
	case "steering", "steering_hooks":
		return a.probeHook(capability, a.steering != nil), nil
	}
	if isDeepHookCapability(normalized) {
		return a.probeResult(capability, false, new("deep hook is not configured")), nil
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
	return a.probeResult(capability, false, new("capability is not provided by the open/deep adapter")), nil
}

// Logits invokes the optional logits hook.
func (a *Adapter) Logits(ctx context.Context, input string) ([]float64, error) {
	if strings.TrimSpace(input) == "" {
		return nil, a.newError(contract.ErrorCategoryMalformedInput, "MALFORMED_INPUT", "logits input must not be empty", "logits", false, nil)
	}
	if a.logits == nil {
		return nil, a.hookUnavailable("logits")
	}
	values, err := a.logits.Logits(ctx, input)
	if err != nil {
		return nil, a.mapBackendError("logits", "LOGITS_HOOK_ERROR", err)
	}
	return slices.Clone(values), nil
}

// Activations invokes the optional activations hook.
func (a *Adapter) Activations(ctx context.Context, input string) (map[string][]float64, error) {
	if strings.TrimSpace(input) == "" {
		return nil, a.newError(contract.ErrorCategoryMalformedInput, "MALFORMED_INPUT", "activations input must not be empty", "activations", false, nil)
	}
	if a.activations == nil {
		return nil, a.hookUnavailable("activations")
	}
	values, err := a.activations.Activations(ctx, input)
	if err != nil {
		return nil, a.mapBackendError("activations", "ACTIVATIONS_HOOK_ERROR", err)
	}
	cloned := maps.Clone(values)
	for name, activations := range cloned {
		cloned[name] = slices.Clone(activations)
	}
	return cloned, nil
}

// KVState invokes the optional KV/context inspection hook.
func (a *Adapter) KVState(ctx context.Context, sessionID string) (map[string]any, error) {
	if strings.TrimSpace(sessionID) == "" {
		return nil, a.newError(contract.ErrorCategoryMalformedInput, "MALFORMED_INPUT", "kv session_id must not be empty", "kv_cache", false, nil)
	}
	if a.kv == nil {
		return nil, a.hookUnavailable("kv_cache")
	}
	values, err := a.kv.KVState(ctx, sessionID)
	if err != nil {
		return nil, a.mapBackendError("kv_cache", "KV_HOOK_ERROR", err)
	}
	return maps.Clone(values), nil
}

// Steer invokes the optional steering hook.
func (a *Adapter) Steer(ctx context.Context, request SteeringRequest) (SteeringResult, error) {
	if strings.TrimSpace(request.Target) == "" {
		return SteeringResult{}, a.newError(contract.ErrorCategoryMalformedInput, "MALFORMED_INPUT", "steering target must not be empty", "steering_hooks", false, nil)
	}
	if math.IsNaN(request.Strength) || math.IsInf(request.Strength, 0) {
		return SteeringResult{}, a.newError(contract.ErrorCategoryMalformedInput, "MALFORMED_INPUT", "steering strength must be finite", "steering_hooks", false, nil)
	}
	if a.steering == nil {
		return SteeringResult{}, a.hookUnavailable("steering_hooks")
	}
	result, err := a.steering.Steer(ctx, request)
	if err != nil {
		return SteeringResult{}, a.mapBackendError("steering_hooks", "STEERING_HOOK_ERROR", err)
	}
	if result.Provenance.Source == "" {
		result.Provenance.Source = a.source
		if result.Provenance.Version == "" {
			result.Provenance.Version = a.version
		}
	}
	return result, nil
}

func (a *Adapter) hasDeepHooks() bool {
	return a.logits != nil || a.activations != nil || a.kv != nil || a.steering != nil
}

func isDeepHookCapability(capability string) bool {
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

func (a *Adapter) probeHook(capability string, available bool) contract.CapabilityProbeResult {
	if available {
		return a.probeResult(capability, true, nil)
	}
	return a.probeResult(capability, false, new("deep hook is not configured"))
}

func (a *Adapter) probeResult(capability string, available bool, reason *string) contract.CapabilityProbeResult {
	return contract.CapabilityProbeResult{
		Capability:      capability,
		Available:       available,
		Reason:          reason,
		Environment:     a.environment,
		CheckedAt:       a.now().Format(time.RFC3339),
		Evidence:        new("opendeep-hooks"),
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
}

func (a *Adapter) hookUnavailable(capability string) *contract.StructuredError {
	return a.newError(
		contract.ErrorCategoryCapabilityUnavailable,
		"DEEP_HOOK_UNAVAILABLE",
		fmt.Sprintf("open/deep hook %q is not configured", capability),
		capability,
		false,
		nil,
	)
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
		ErrorID:         fmt.Sprintf("opendeep-err-%d", a.errorSeq.Add(1)),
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
