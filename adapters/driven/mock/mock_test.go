package mock_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/mock"
	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

func TestDefaultProfiles(t *testing.T) {
	profiles := []string{
		contract.AccessProfileOpenDeep,
		contract.AccessProfileClosedShallow,
		contract.AccessProfileMockSimulated,
	}
	for _, profile := range profiles {
		t.Run(profile, func(t *testing.T) {
			manifest := mock.DefaultManifest(profile)
			if manifest.AccessProfile != profile {
				t.Fatalf("manifest access profile = %q, want %q", manifest.AccessProfile, profile)
			}
			if err := contract.ValidateManifest(manifest); err != nil {
				t.Fatalf("mock manifest invalid: %v", err)
			}
			declaration := mock.DefaultProfileDeclaration(profile)
			if declaration.Kind != profile {
				t.Fatalf("profile kind = %q, want %q", declaration.Kind, profile)
			}
			if err := contract.ValidateProfileDeclaration(declaration); err != nil {
				t.Fatalf("mock profile declaration invalid: %v", err)
			}
		})
	}
	if manifest := mock.DefaultManifest(""); manifest.AccessProfile != contract.AccessProfileMockSimulated {
		t.Fatalf("empty profile manifest = %q, want mock_simulated", manifest.AccessProfile)
	}
}

type opaqueTestAgent struct {
	input  string
	output string
	err    error
}

func (a *opaqueTestAgent) Respond(_ context.Context, input string) (string, error) {
	a.input = input
	if a.err != nil {
		return "", a.err
	}
	if a.output != "" {
		return a.output, nil
	}
	return "opaque:" + input, nil
}

func TestWrapExternalAgent(t *testing.T) {
	ctx := context.Background()
	agent := &opaqueTestAgent{}
	wrapped := mock.WrapExternalAgent(agent)
	var backend ports.AgentBackend = wrapped
	result, err := backend.Interact(ctx, contract.InteractionRequest{Input: "hello"})
	if err != nil {
		t.Fatalf("wrapped Interact() error = %v", err)
	}
	if result.Output != "opaque:hello" || agent.input != "hello" {
		t.Fatalf("wrapped result = %+v, input = %q", result, agent.input)
	}
	if result.Provenance.Source != "external-agent-adapter" {
		t.Fatalf("wrapped provenance = %+v", result.Provenance)
	}

	agent.err = errors.New("opaque failure")
	if _, err := backend.Interact(ctx, contract.InteractionRequest{Input: "fail"}); err == nil || !strings.Contains(err.Error(), "external agent") {
		t.Fatalf("wrapped error = %v", err)
	}
	if _, err := mock.WrapExternalAgent(nil).Interact(ctx, contract.InteractionRequest{Input: "nil"}); err == nil {
		t.Fatal("WrapExternalAgent(nil) returned nil error")
	}
	var _ mock.ExternalAgent = (*opaqueTestAgent)(nil)
}

func TestBackendBehaviorAndFaults(t *testing.T) {
	ctx := context.Background()
	now := func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }
	var backend ports.AgentBackend = mock.New(mock.Config{Now: now})
	result, err := backend.Interact(ctx, contract.InteractionRequest{Input: "hello"})
	if err != nil {
		t.Fatalf("Interact() error = %v", err)
	}
	if result.Output != "mock:hello" {
		t.Fatalf("Interact() output = %q", result.Output)
	}

	var b = backend.(*mock.Backend)
	b.SetFaults(mock.Faults{Interaction: errors.New("mock failure")})
	if _, err := backend.Interact(ctx, contract.InteractionRequest{Input: "fail"}); err == nil || err.Error() != "mock failure" {
		t.Fatalf("faulted Interact() error = %v", err)
	}
	if len(b.Requests()) != 2 {
		t.Fatalf("recorded requests = %d, want 2", len(b.Requests()))
	}
	b.SetFaults(mock.Faults{})

	prober := mock.New(mock.Config{Now: now, Environment: "ci"})
	probe, err := prober.ProbeCapability(ctx, "context_memory")
	if err != nil || !probe.Available || probe.Environment != "ci" {
		t.Fatalf("ProbeCapability() = %+v, err = %v", probe, err)
	}
	if err := contract.ValidateCapabilityProbeResult(probe); err != nil {
		t.Fatalf("probe result invalid: %v", err)
	}
	prober.SetProbeResult("context_memory", contract.CapabilityProbeResult{Available: false, Reason: new("disabled")})
	probe, err = prober.ProbeCapability(ctx, "context_memory")
	if err != nil || probe.Available || probe.Reason == nil || *probe.Reason != "disabled" {
		t.Fatalf("configured ProbeCapability() = %+v, err = %v", probe, err)
	}

	store := mock.New(mock.Config{})
	stored, err := store.Write(ctx, contract.MemoryEntry{Key: "goal", Value: "survey"})
	if err != nil || stored.Version != "1" {
		t.Fatalf("Write() = %+v, err = %v", stored, err)
	}
	read, err := store.Read(ctx, "goal")
	if err != nil || read.Value != "survey" {
		t.Fatalf("Read() = %+v, err = %v", read, err)
	}
	if err := store.Invalidate(ctx, "goal"); err != nil {
		t.Fatalf("Invalidate() error = %v", err)
	}
	if _, err := store.Read(ctx, "goal"); err == nil {
		t.Fatal("Read() after invalidate returned nil error")
	}
	store.SetFaults(mock.Faults{Memory: errors.New("memory down")})
	if _, err := store.Read(ctx, "goal"); err == nil || err.Error() != "memory down" {
		t.Fatalf("faulted Read() error = %v", err)
	}

	sim := mock.New(mock.Config{})
	action := contract.SimulationIO{
		ActionID:        "act-001",
		Tool:            new("mock_tool"),
		Arguments:       map[string]any{"x": 1},
		Observation:     map[string]any{},
		Provenance:      contract.SimulationIOProvenance{Source: "test"},
		Visibility:      contract.VisibilityAgent,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
	executed, err := sim.Execute(ctx, action)
	if err != nil || executed.Observation["mock"] != true {
		t.Fatalf("Execute() = %+v, err = %v", executed, err)
	}
	if len(sim.SimulationCalls()) != 1 {
		t.Fatalf("SimulationCalls() = %d, want 1", len(sim.SimulationCalls()))
	}
	sim.SetFaults(mock.Faults{Simulation: errors.New("sim down")})
	if _, err := sim.Execute(ctx, action); err == nil || err.Error() != "sim down" {
		t.Fatalf("faulted Execute() error = %v", err)
	}

	events := mock.New(mock.Config{})
	event := contract.EventEnvelope{
		EventID:         "evt-001",
		Timestamp:       "2026-12-17T12:00:00Z",
		EventType:       "interaction",
		AgentID:         "agent-001",
		AdaptorID:       "adaptor-001",
		Mode:            contract.ModeSimulation,
		Severity:        "info",
		Visibility:      contract.VisibilityEvaluator,
		Payload:         map[string]any{"ok": true},
		Provenance:      contract.EventEnvelopeProvenance{Source: "mock-backend"},
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
	if err := events.Emit(ctx, event); err != nil {
		t.Fatalf("Emit() error = %v", err)
	}
	if len(events.Events()) != 1 {
		t.Fatalf("Events() = %d, want 1", len(events.Events()))
	}
	events.SetFaults(mock.Faults{EventSink: errors.New("sink down")})
	if err := events.Emit(ctx, event); err == nil || err.Error() != "sink down" {
		t.Fatalf("faulted Emit() error = %v", err)
	}
}
