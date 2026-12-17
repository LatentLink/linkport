package endpoint_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/mock"
	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/endpoint"
	"github.com/LatentLink/linkport/testkit"
)

func clockStart() time.Time {
	return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
}

func newReferenceMockEndpoint(t *testing.T, backend *mock.Backend, clock *testkit.Clock) *endpoint.Endpoint {
	t.Helper()
	ep, err := endpoint.New(endpoint.Options{
		Now:                clock.Now,
		AgentBackend:       backend,
		CapabilityProber:   backend,
		MemoryStore:        backend,
		SimulationProvider: backend,
		EventSink:          backend,
	})
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	return ep
}

func TestReferenceMockEndpointProfiles(t *testing.T) {
	ctx := context.Background()
	profiles := []string{
		contract.AccessProfileOpenDeep,
		contract.AccessProfileClosedShallow,
		contract.AccessProfileMockSimulated,
	}
	for _, profile := range profiles {
		t.Run(profile, func(t *testing.T) {
			clock := testkit.NewClock(clockStart())
			backend := mock.New(mock.Config{Now: clock.Now})
			ep := newReferenceMockEndpoint(t, backend, clock)
			manifest := mock.DefaultManifest(profile)
			if err := contract.ValidateManifest(manifest); err != nil {
				t.Fatalf("mock manifest invalid: %v", err)
			}
			if err := contract.ValidateProfileDeclaration(mock.DefaultProfileDeclaration(profile)); err != nil {
				t.Fatalf("mock profile declaration invalid: %v", err)
			}

			health, err := ep.Register(ctx, manifest)
			if err != nil {
				t.Fatalf("Register() error = %v", err)
			}
			if err := contract.ValidateLifecycleHealth(health); err != nil {
				t.Fatalf("registered health invalid: %v", err)
			}
			probe, err := ep.ProbeCapability(ctx, "context_memory")
			if err != nil || !probe.Available {
				t.Fatalf("ProbeCapability() = %+v, err = %v", probe, err)
			}
			if _, err := ep.Start(ctx); err != nil {
				t.Fatalf("Start() error = %v", err)
			}

			result, err := ep.Interact(ctx, testkit.NewInteractionRequest("hello"))
			if err != nil || result.Output != "mock:hello" {
				t.Fatalf("Interact() = %+v, err = %v", result, err)
			}
			if result.Provenance.Source == "" || result.Provenance.Version == "" {
				t.Fatalf("interaction provenance = %+v", result.Provenance)
			}

			stored, err := ep.WriteMemory(ctx, testkit.NewMemoryEntry("goal", "survey"))
			if err != nil || stored.Version == "" {
				t.Fatalf("WriteMemory() = %+v, err = %v", stored, err)
			}
			read, err := ep.ReadMemory(ctx, "goal")
			if err != nil || read.Value != "survey" {
				t.Fatalf("ReadMemory() = %+v, err = %v", read, err)
			}

			executed, err := ep.ExecuteSimulationAction(ctx, testkit.NewSimulationAction())
			if err != nil || executed.Observation["mock"] != true {
				t.Fatalf("ExecuteSimulationAction() = %+v, err = %v", executed, err)
			}

			if err := ep.SendCoordinationMessage(ctx, testkit.NewCoordinationMessage()); err != nil {
				t.Fatalf("SendCoordinationMessage() error = %v", err)
			}
			coordination, err := ep.ReceiveCoordinationMessages(ctx)
			if err != nil || len(coordination) != 1 {
				t.Fatalf("ReceiveCoordinationMessages() = %+v, err = %v", coordination, err)
			}
			if err := ep.SendControlMessage(ctx, testkit.NewControlMessage()); err != nil {
				t.Fatalf("SendControlMessage() error = %v", err)
			}
			control, err := ep.ReceiveControlMessages(ctx)
			if err != nil || len(control) != 1 {
				t.Fatalf("ReceiveControlMessages() = %+v, err = %v", control, err)
			}

			if err := ep.EmitFailureSignal(ctx, testkit.NewFailureSignal(contract.SignalTypeConflict)); err != nil {
				t.Fatalf("EmitFailureSignal() error = %v", err)
			}
			degraded, err := ep.Contain(ctx, testkit.NewContainmentRequest())
			if err != nil || degraded.State != contract.LifecycleDegraded {
				t.Fatalf("Contain() = %+v, err = %v", degraded, err)
			}
			fallback, err := ep.Fallback(ctx, testkit.NewFallbackRequest())
			if err != nil || fallback.State != contract.LifecycleDegraded || fallback.Reason == nil || !strings.Contains(*fallback.Reason, "safe_mode") {
				t.Fatalf("Fallback() = %+v, err = %v", fallback, err)
			}

			session, err := ep.SessionState(ctx)
			if err != nil {
				t.Fatalf("SessionState() error = %v", err)
			}
			if err := contract.ValidateSessionState(session); err != nil {
				t.Fatalf("session state invalid: %v", err)
			}
			events, err := ep.Events(ctx)
			if err != nil {
				t.Fatalf("Events() error = %v", err)
			}
			validateEvents(t, events)
			if len(backend.Events()) != len(events) {
				t.Fatalf("backend events = %d, endpoint events = %d", len(backend.Events()), len(events))
			}
		})
	}
}

func TestReferenceMockEndpointFailureAndTimeout(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(clockStart())
	backend := mock.New(mock.Config{Now: clock.Now})
	ep := newReferenceMockEndpoint(t, backend, clock)
	registerAndStartMock(t, ep)

	backend.SetFaults(mock.Faults{Interaction: errors.New("mock backend failure")})
	_, err := ep.Interact(ctx, testkit.NewInteractionRequest("fail"))
	ce := requireCode(t, err, "AGENT_INTERACTION_ERROR")
	if ce.Envelope.Category != contract.ErrorCategoryBackendError {
		t.Fatalf("category = %q", ce.Envelope.Category)
	}
	events, err := ep.Events(ctx)
	if err != nil {
		t.Fatalf("Events() error = %v", err)
	}
	validateEvents(t, events)
	foundFailure := false
	for _, event := range events {
		if event.EventType == "failure" {
			foundFailure = true
		}
	}
	if !foundFailure {
		t.Fatal("missing failure event after backend fault")
	}

	backend.SetFaults(mock.Faults{Interaction: context.DeadlineExceeded})
	_, err = ep.Interact(ctx, testkit.NewInteractionRequest("timeout"))
	ce = requireCode(t, err, "AGENT_INTERACTION_ERROR")
	if ce.Envelope.Category != contract.ErrorCategoryTimeout || !ce.Envelope.Retryable {
		t.Fatalf("timeout error envelope = %+v", ce.Envelope)
	}

	backend.SetFaults(mock.Faults{Simulation: errors.New("mock simulation failure")})
	_, err = ep.ExecuteSimulationAction(ctx, testkit.NewSimulationAction())
	requireCode(t, err, "SIMULATION_EXECUTION_ERROR")
}

func registerAndStartMock(t *testing.T, ep *endpoint.Endpoint) {
	t.Helper()
	if _, err := ep.Register(context.Background(), mock.DefaultManifest(contract.AccessProfileMockSimulated)); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := ep.Start(context.Background()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
}
