package opendeep_test

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/inference/opendeep"
	"github.com/LatentLink/linkport/contract"
)

type engineFunc func(context.Context, string) (string, error)

func (f engineFunc) Generate(ctx context.Context, input string) (string, error) {
	return f(ctx, input)
}

type logitsFunc func(context.Context, string) ([]float64, error)

func (f logitsFunc) Logits(ctx context.Context, input string) ([]float64, error) {
	return f(ctx, input)
}

type activationsFunc func(context.Context, string) (map[string][]float64, error)

func (f activationsFunc) Activations(ctx context.Context, input string) (map[string][]float64, error) {
	return f(ctx, input)
}

type kvFunc func(context.Context, string) (map[string]any, error)

func (f kvFunc) KVState(ctx context.Context, sessionID string) (map[string]any, error) {
	return f(ctx, sessionID)
}

type steeringFunc func(context.Context, opendeep.SteeringRequest) (opendeep.SteeringResult, error)

func (f steeringFunc) Steer(ctx context.Context, request opendeep.SteeringRequest) (opendeep.SteeringResult, error) {
	return f(ctx, request)
}

type fixedProber struct {
	result contract.CapabilityProbeResult
	err    error
}

func (p *fixedProber) ProbeCapability(_ context.Context, capability string) (contract.CapabilityProbeResult, error) {
	if p.err != nil {
		return contract.CapabilityProbeResult{}, p.err
	}
	if p.result.Capability == "" {
		p.result.Capability = capability
	}
	return p.result, nil
}

type deepClaimingProber struct{}

func (p *deepClaimingProber) ProbeCapability(_ context.Context, capability string) (contract.CapabilityProbeResult, error) {
	return contract.CapabilityProbeResult{
		Capability:      capability,
		Available:       true,
		Environment:     "fallback",
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}, nil
}

func newTestAdapter(t *testing.T, config opendeep.Config) *opendeep.Adapter {
	t.Helper()
	config.Now = func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }
	adapter, err := opendeep.New(config)
	if err != nil {
		t.Fatalf("opendeep.New() error = %v", err)
	}
	return adapter
}

func TestNewRequiresEngine(t *testing.T) {
	if _, err := opendeep.New(opendeep.Config{}); err == nil {
		t.Fatal("New() without engine returned nil error")
	}
	var typedNilEngine *testEngine
	if _, err := opendeep.New(opendeep.Config{Engine: typedNilEngine}); err == nil {
		t.Fatal("New() with typed-nil engine returned nil error")
	}
}

type testEngine struct{}

func (e *testEngine) Generate(context.Context, string) (string, error) {
	return "ok", nil
}

func TestInteractAndStructuredErrors(t *testing.T) {
	ctx := context.Background()
	var received string
	adapter := newTestAdapter(t, opendeep.Config{Engine: engineFunc(func(_ context.Context, input string) (string, error) {
		received = input
		return "open:" + input, nil
	})})

	result, err := adapter.Interact(ctx, contract.InteractionRequest{Input: "hello"})
	if err != nil {
		t.Fatalf("Interact() error = %v", err)
	}
	if result.Output != "open:hello" || received != "hello" {
		t.Fatalf("Interact() = %+v, input = %q", result, received)
	}
	if result.Provenance.Source != "open-deep-adapter" {
		t.Fatalf("Provenance = %+v", result.Provenance)
	}

	_, err = adapter.Interact(ctx, contract.InteractionRequest{Input: "   "})
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured.Envelope.Category != contract.ErrorCategoryMalformedInput {
		t.Fatalf("malformed Interact() error = %v", err)
	}

	timeoutAdapter := newTestAdapter(t, opendeep.Config{Engine: engineFunc(func(context.Context, string) (string, error) {
		return "", context.DeadlineExceeded
	})})
	_, err = timeoutAdapter.Interact(ctx, contract.InteractionRequest{Input: "slow"})
	structured, ok = errors.AsType[*contract.StructuredError](err)
	if !ok || structured.Envelope.Category != contract.ErrorCategoryTimeout || !structured.Envelope.Retryable {
		t.Fatalf("timeout Interact() error = %v", err)
	}
}

func TestProbeCapabilityHonesty(t *testing.T) {
	ctx := context.Background()
	allHooks := newTestAdapter(t, opendeep.Config{
		Engine: engineFunc(func(context.Context, string) (string, error) { return "ok", nil }),
		Logits: logitsFunc(func(context.Context, string) ([]float64, error) { return []float64{1}, nil }),
		Activations: activationsFunc(func(context.Context, string) (map[string][]float64, error) {
			return map[string][]float64{"h": {1}}, nil
		}),
		KV: kvFunc(func(context.Context, string) (map[string]any, error) { return map[string]any{"k": 1}, nil }),
		Steering: steeringFunc(func(context.Context, opendeep.SteeringRequest) (opendeep.SteeringResult, error) {
			return opendeep.SteeringResult{Output: "steered"}, nil
		}),
		Fallback: &fixedProber{result: contract.CapabilityProbeResult{
			Available: true, Environment: "fallback",
		}},
	})
	for _, capability := range []string{"agent_interaction", "deep_hooks", "logits", "activations", "kv_cache", "steering_hooks"} {
		probe, err := allHooks.ProbeCapability(ctx, capability)
		if err != nil {
			t.Fatalf("ProbeCapability(%s) error = %v", capability, err)
		}
		if !probe.Available {
			t.Fatalf("ProbeCapability(%s) = %+v, want available", capability, probe)
		}
		if err := contract.ValidateCapabilityProbeResult(probe); err != nil {
			t.Fatalf("ProbeCapability(%s) invalid: %v", capability, err)
		}
	}
	fallbackProbe, err := allHooks.ProbeCapability(ctx, "context_memory")
	if err != nil || !fallbackProbe.Available || fallbackProbe.Environment != "fallback" {
		t.Fatalf("fallback ProbeCapability() = %+v, err = %v", fallbackProbe, err)
	}

	engineOnly := newTestAdapter(t, opendeep.Config{
		Engine:   engineFunc(func(context.Context, string) (string, error) { return "ok", nil }),
		Fallback: &deepClaimingProber{},
	})
	probe, err := engineOnly.ProbeCapability(ctx, "deep_hooks")
	if err != nil || probe.Available || probe.Reason == nil {
		t.Fatalf("engine-only deep_hooks probe = %+v, err = %v", probe, err)
	}
	for _, capability := range []string{"logits", "Logits", " LOGITS ", "deep_hooks", "hidden_states", "logprobs", "attention_weights", "model_state", "embeddings"} {
		probe, err := engineOnly.ProbeCapability(ctx, capability)
		if err != nil || probe.Available || probe.Reason == nil {
			t.Fatalf("engine-only %q probe = %+v, err = %v", capability, probe, err)
		}
	}
	probe, err = engineOnly.ProbeCapability(ctx, "context_memory")
	if err != nil || !probe.Available || probe.Environment != "fallback" {
		t.Fatalf("fallback context_memory probe = %+v, err = %v", probe, err)
	}
	if _, err := engineOnly.ProbeCapability(ctx, ""); err == nil {
		t.Fatal("empty capability probe returned nil error")
	}
}

func TestDeepHooksAndUnavailableErrors(t *testing.T) {
	ctx := context.Background()
	sharedLogits := []float64{0.25, 0.75}
	sharedActivations := map[string][]float64{"layer0": {1, 2}}
	sharedKV := map[string]any{"tokens": 2}
	adapter := newTestAdapter(t, opendeep.Config{
		Engine:      engineFunc(func(context.Context, string) (string, error) { return "ok", nil }),
		Logits:      logitsFunc(func(context.Context, string) ([]float64, error) { return sharedLogits, nil }),
		Activations: activationsFunc(func(context.Context, string) (map[string][]float64, error) { return sharedActivations, nil }),
		KV:          kvFunc(func(context.Context, string) (map[string]any, error) { return sharedKV, nil }),
		Steering: steeringFunc(func(_ context.Context, request opendeep.SteeringRequest) (opendeep.SteeringResult, error) {
			if request.Target == "fail" {
				return opendeep.SteeringResult{}, context.Canceled
			}
			return opendeep.SteeringResult{Output: "steered", Applied: true}, nil
		}),
	})

	logits, err := adapter.Logits(ctx, "hello")
	if err != nil || len(logits) != 2 {
		t.Fatalf("Logits() = %v, err = %v", logits, err)
	}
	logits[0] = 99
	if sharedLogits[0] != 0.25 {
		t.Fatal("Logits() mutated provider slice")
	}
	activations, err := adapter.Activations(ctx, "hello")
	if err != nil || activations["layer0"][0] != 1 {
		t.Fatalf("Activations() = %v, err = %v", activations, err)
	}
	activations["layer0"][0] = 99
	if sharedActivations["layer0"][0] != 1 {
		t.Fatal("Activations() mutated provider slice")
	}
	kv, err := adapter.KVState(ctx, "session-1")
	if err != nil || kv["tokens"] != 2 {
		t.Fatalf("KVState() = %v, err = %v", kv, err)
	}
	kv["tokens"] = 99
	if sharedKV["tokens"] != 2 {
		t.Fatal("KVState() mutated provider map")
	}
	steered, err := adapter.Steer(ctx, opendeep.SteeringRequest{Target: "layer0"})
	if err != nil || !steered.Applied || steered.Output != "steered" || steered.Provenance.Source == "" {
		t.Fatalf("Steer() = %+v, err = %v", steered, err)
	}
	if _, err := adapter.Steer(ctx, opendeep.SteeringRequest{Target: "fail"}); err == nil {
		t.Fatal("failing Steer() returned nil error")
	}

	engineOnly := newTestAdapter(t, opendeep.Config{Engine: engineFunc(func(context.Context, string) (string, error) { return "ok", nil })})
	_, err = engineOnly.Logits(ctx, "hello")
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured.Envelope.Category != contract.ErrorCategoryCapabilityUnavailable || structured.Envelope.Code != "DEEP_HOOK_UNAVAILABLE" {
		t.Fatalf("unavailable Logits() error = %v", err)
	}
	if _, err := engineOnly.Steer(ctx, opendeep.SteeringRequest{Target: ""}); err == nil {
		t.Fatal("malformed Steer() returned nil error")
	}
	if _, err := adapter.Steer(ctx, opendeep.SteeringRequest{Target: "layer0", Strength: math.NaN()}); err == nil {
		t.Fatal("non-finite steering strength returned nil error")
	}
}
