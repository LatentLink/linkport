package closedshallow_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/inference/closedshallow"
	"github.com/LatentLink/linkport/contract"
)

type agentFunc func(context.Context, string) (string, error)

func (f agentFunc) Respond(ctx context.Context, input string) (string, error) {
	return f(ctx, input)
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

func newTestAdapter(t *testing.T, config closedshallow.Config) *closedshallow.Adapter {
	t.Helper()
	config.Now = func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }
	adapter, err := closedshallow.New(config)
	if err != nil {
		t.Fatalf("closedshallow.New() error = %v", err)
	}
	return adapter
}

type testAgent struct{}

func (a *testAgent) Respond(context.Context, string) (string, error) {
	return "ok", nil
}

func TestNewRequiresAgentAPI(t *testing.T) {
	if _, err := closedshallow.New(closedshallow.Config{}); err == nil {
		t.Fatal("New() without agent API returned nil error")
	}
	var typedNilAgent *testAgent
	if _, err := closedshallow.New(closedshallow.Config{Agent: typedNilAgent}); err == nil {
		t.Fatal("New() with typed-nil agent API returned nil error")
	}
}

func TestEchoAgentAPIAndInteract(t *testing.T) {
	ctx := context.Background()
	echo := &closedshallow.EchoAgentAPI{Prefix: "echo:"}
	output, err := echo.Respond(ctx, "hi")
	if err != nil || output != "echo:hi" {
		t.Fatalf("Respond() = %q, err = %v", output, err)
	}
	defaultEcho := &closedshallow.EchoAgentAPI{}
	output, err = defaultEcho.Respond(ctx, "hi")
	if err != nil || output != "shallow:hi" {
		t.Fatalf("default Respond() = %q, err = %v", output, err)
	}

	var received string
	adapter := newTestAdapter(t, closedshallow.Config{Agent: agentFunc(func(_ context.Context, input string) (string, error) {
		received = input
		return "opaque:" + input, nil
	})})
	result, err := adapter.Interact(ctx, contract.InteractionRequest{Input: "hello"})
	if err != nil {
		t.Fatalf("Interact() error = %v", err)
	}
	if result.Output != "opaque:hello" || received != "hello" {
		t.Fatalf("Interact() = %+v, input = %q", result, received)
	}
	if result.Provenance.Source != "closed-shallow-adapter" {
		t.Fatalf("Provenance = %+v", result.Provenance)
	}

	_, err = adapter.Interact(ctx, contract.InteractionRequest{Input: "  "})
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured.Envelope.Category != contract.ErrorCategoryMalformedInput {
		t.Fatalf("malformed Interact() error = %v", err)
	}

	timeoutAdapter := newTestAdapter(t, closedshallow.Config{Agent: agentFunc(func(context.Context, string) (string, error) {
		return "", context.DeadlineExceeded
	})})
	_, err = timeoutAdapter.Interact(ctx, contract.InteractionRequest{Input: "slow"})
	structured, ok = errors.AsType[*contract.StructuredError](err)
	if !ok || structured.Envelope.Category != contract.ErrorCategoryTimeout || !structured.Envelope.Retryable {
		t.Fatalf("timeout Interact() error = %v", err)
	}
}

func TestProbeCapabilityNeverClaimsDeepInternals(t *testing.T) {
	ctx := context.Background()
	adapter := newTestAdapter(t, closedshallow.Config{
		Agent:    &closedshallow.EchoAgentAPI{},
		Fallback: &deepClaimingProber{},
	})
	for _, capability := range []string{"deep_hooks", "logits", " Logits ", "activations", "hidden_states", "hidden_layers", "kv_cache", "steering_hooks", "model_weights", "model_state", "logprobs", "attention_weights", "embeddings", "internals"} {
		probe, err := adapter.ProbeCapability(ctx, capability)
		if err != nil {
			t.Fatalf("ProbeCapability(%s) error = %v", capability, err)
		}
		if probe.Available || probe.Reason == nil {
			t.Fatalf("ProbeCapability(%s) = %+v, want unavailable with reason", capability, probe)
		}
		if err := contract.ValidateCapabilityProbeResult(probe); err != nil {
			t.Fatalf("ProbeCapability(%s) invalid: %v", capability, err)
		}
	}
	agentProbe, err := adapter.ProbeCapability(ctx, "agent_interaction")
	if err != nil || !agentProbe.Available {
		t.Fatalf("agent_interaction probe = %+v, err = %v", agentProbe, err)
	}
	fallbackProbe, err := adapter.ProbeCapability(ctx, "context_memory")
	if err != nil || !fallbackProbe.Available || fallbackProbe.Environment != "fallback" {
		t.Fatalf("fallback probe = %+v, err = %v", fallbackProbe, err)
	}

	noFallback := newTestAdapter(t, closedshallow.Config{Agent: &closedshallow.EchoAgentAPI{}})
	probe, err := noFallback.ProbeCapability(ctx, "context_memory")
	if err != nil || probe.Available || probe.Reason == nil {
		t.Fatalf("no-fallback probe = %+v, err = %v", probe, err)
	}
	if _, err := noFallback.ProbeCapability(ctx, ""); err == nil {
		t.Fatal("empty capability probe returned nil error")
	}
}
