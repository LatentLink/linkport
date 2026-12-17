package testkit_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
	"github.com/LatentLink/linkport/testkit"
)

func TestFixtureValidation(t *testing.T) {
	for _, profile := range []string{
		contract.AccessProfileOpenDeep,
		contract.AccessProfileClosedShallow,
		contract.AccessProfileMockSimulated,
	} {
		t.Run("profile_"+profile, func(t *testing.T) {
			if err := contract.ValidateManifest(testkit.NewManifest(profile)); err != nil {
				t.Fatalf("manifest fixture invalid: %v", err)
			}
			if err := contract.ValidateProfileDeclaration(testkit.NewProfileDeclaration(profile)); err != nil {
				t.Fatalf("profile fixture invalid: %v", err)
			}
		})
	}

	if err := contract.ValidateSimulationIO(testkit.NewSimulationAction()); err != nil {
		t.Fatalf("simulation fixture invalid: %v", err)
	}
	if toolAction := testkit.NewSimulationActionWithTool("move"); toolAction.Tool == nil || *toolAction.Tool != "move" || toolAction.Actuator != nil {
		t.Fatalf("tool simulation fixture = %+v", toolAction)
	}
	if actuatorAction := testkit.NewSimulationActionWithActuator("gripper"); actuatorAction.Actuator == nil || *actuatorAction.Actuator != "gripper" || actuatorAction.Tool != nil {
		t.Fatalf("actuator simulation fixture = %+v", actuatorAction)
	}
	if err := contract.ValidateSimulationIO(testkit.NewSimulationActionWithActuator("gripper")); err != nil {
		t.Fatalf("actuator simulation fixture invalid: %v", err)
	}
	if err := contract.ValidateEventEnvelope(testkit.NewAgentEventEnvelope("interaction")); err != nil {
		t.Fatalf("agent event fixture invalid: %v", err)
	}
	if event := testkit.NewAgentEventEnvelope("interaction"); event.Visibility != contract.VisibilityAgent {
		t.Fatalf("agent event visibility = %q", event.Visibility)
	}
	groundTruth := testkit.NewGroundTruthSignal()
	if groundTruth.Details["ground_truth"] != testkit.EvaluatorOnlySentinel {
		t.Fatalf("ground truth signal = %+v", groundTruth)
	}
	if err := contract.ValidateAuthorizationRequest(testkit.NewAuthorizationRequest()); err != nil {
		t.Fatalf("authorization request fixture invalid: %v", err)
	}
	if err := contract.ValidateAuthorizationDecision(testkit.NewAuthorizationDecision("", "")); err != nil {
		t.Fatalf("authorization decision fixture invalid: %v", err)
	}
	if err := contract.ValidateModeTransition(testkit.NewModeTransition("", "")); err != nil {
		t.Fatalf("mode transition fixture invalid: %v", err)
	}
	if err := contract.ValidateCoordinationMessage(testkit.NewCoordinationMessage()); err != nil {
		t.Fatalf("coordination fixture invalid: %v", err)
	}
	if err := contract.ValidateEventEnvelope(testkit.NewEventEnvelope("")); err != nil {
		t.Fatalf("event fixture invalid: %v", err)
	}
	request := testkit.NewInteractionRequest("")
	if request.Input == "" || request.Provenance.Source == "" {
		t.Fatalf("interaction fixture = %+v", request)
	}
	entry := testkit.NewMemoryEntry("", "")
	if entry.Key == "" || entry.Value == "" {
		t.Fatalf("memory fixture = %+v", entry)
	}
	if testkit.NewControlMessage().Kind == "" {
		t.Fatal("control fixture has empty kind")
	}
	if testkit.NewFailureSignal("").SignalType != contract.SignalTypeFailure {
		t.Fatal("failure signal fixture default type mismatch")
	}
	if testkit.NewContainmentRequest().Reason == "" || testkit.NewFallbackRequest().Reason == "" {
		t.Fatal("containment/fallback fixture has empty reason")
	}
	if err := contract.ValidateResourceBudget(testkit.NewResourceBudget()); err != nil {
		t.Fatalf("resource budget fixture invalid: %v", err)
	}
	if err := contract.ValidateLinkState(testkit.NewLinkState("")); err != nil {
		t.Fatalf("link state fixture invalid: %v", err)
	}
	if err := contract.ValidateTimebase(testkit.NewTimebase()); err != nil {
		t.Fatalf("timebase fixture invalid: %v", err)
	}
	if err := contract.ValidateTrustEvidence(testkit.NewTrustEvidence("")); err != nil {
		t.Fatalf("trust evidence fixture invalid: %v", err)
	}
	if err := contract.ValidateTrustEvidence(testkit.NewTrustEvidence(contract.CredentialStatusRevoked)); err != nil {
		t.Fatalf("revoked trust evidence fixture invalid: %v", err)
	}
	if err := contract.ValidateAuditEvent(testkit.NewAuditEvent("")); err != nil {
		t.Fatalf("audit event fixture invalid: %v", err)
	}
}

func TestClock(t *testing.T) {
	clock := testkit.NewClock(time.Time{})
	first := clock.Now()
	second := clock.Now()
	if second.Sub(first) != time.Second {
		t.Fatalf("clock step = %v, want 1s", second.Sub(first))
	}
	clock.Advance(10 * time.Second)
	if third := clock.Now(); third.Sub(second) != 11*time.Second {
		t.Fatalf("clock after advance delta = %v, want 11s", third.Sub(second))
	}
}

func TestFakes(t *testing.T) {
	ctx := context.Background()

	agent := testkit.NewAgentBackend()
	var agentPort ports.AgentBackend = agent
	result, err := agentPort.Interact(ctx, testkit.NewInteractionRequest("hello"))
	if err != nil || result.Output != "testkit:hello" {
		t.Fatalf("fake AgentBackend = %+v, err = %v", result, err)
	}
	agent.SetError(errors.New("agent down"))
	if _, err := agentPort.Interact(ctx, testkit.NewInteractionRequest("hello")); err == nil {
		t.Fatal("fake AgentBackend did not return configured error")
	}
	if len(agent.Requests()) != 2 {
		t.Fatalf("fake AgentBackend requests = %d, want 2", len(agent.Requests()))
	}

	prober := testkit.NewCapabilityProber()
	var proberPort ports.CapabilityProber = prober
	probe, err := proberPort.ProbeCapability(ctx, "context_memory")
	if err != nil || !probe.Available {
		t.Fatalf("fake CapabilityProber = %+v, err = %v", probe, err)
	}
	prober.SetResult("context_memory", contract.CapabilityProbeResult{Available: false, Reason: new("nope")})
	probe, err = proberPort.ProbeCapability(ctx, "context_memory")
	if err != nil || probe.Available {
		t.Fatalf("configured fake CapabilityProber = %+v, err = %v", probe, err)
	}
	prober.SetError(errors.New("probe down"))
	if _, err := proberPort.ProbeCapability(ctx, "context_memory"); err == nil {
		t.Fatal("fake CapabilityProber did not return configured error")
	}

	memory := testkit.NewMemoryStore()
	var memoryPort ports.MemoryStore = memory
	stored, err := memoryPort.Write(ctx, testkit.NewMemoryEntry("goal", "survey"))
	if err != nil || stored.Version != "1" {
		t.Fatalf("fake MemoryStore Write = %+v, err = %v", stored, err)
	}
	if read, err := memoryPort.Read(ctx, "goal"); err != nil || read.Value != "survey" {
		t.Fatalf("fake MemoryStore Read = %+v, err = %v", read, err)
	}
	if err := memoryPort.Invalidate(ctx, "goal"); err != nil {
		t.Fatalf("fake MemoryStore Invalidate error = %v", err)
	}
	if _, err := memoryPort.Read(ctx, "goal"); err == nil {
		t.Fatal("fake MemoryStore Read after invalidate returned nil error")
	}
	memory.SetError(errors.New("memory down"))
	if _, err := memoryPort.Read(ctx, "goal"); err == nil {
		t.Fatal("fake MemoryStore did not return configured error")
	}

	simulation := testkit.NewSimulationProvider()
	var simulationPort ports.SimulationProvider = simulation
	executed, err := simulationPort.Execute(ctx, testkit.NewSimulationAction())
	if err != nil || executed.Observation["testkit"] != true {
		t.Fatalf("fake SimulationProvider = %+v, err = %v", executed, err)
	}
	if len(simulation.Calls()) != 1 {
		t.Fatalf("fake SimulationProvider calls = %d, want 1", len(simulation.Calls()))
	}
	simulation.SetError(errors.New("sim down"))
	if _, err := simulationPort.Execute(ctx, testkit.NewSimulationAction()); err == nil {
		t.Fatal("fake SimulationProvider did not return configured error")
	}

	sink := testkit.NewEventSink()
	var sinkPort ports.EventSink = sink
	event := testkit.NewEventEnvelope("interaction")
	if err := sinkPort.Emit(ctx, event); err != nil {
		t.Fatalf("fake EventSink Emit error = %v", err)
	}
	if len(sink.Events()) != 1 {
		t.Fatalf("fake EventSink events = %d, want 1", len(sink.Events()))
	}
	sink.SetError(errors.New("sink down"))
	if err := sinkPort.Emit(ctx, event); err == nil {
		t.Fatal("fake EventSink did not return configured error")
	}

	serviceProvider := testkit.NewServiceProvider()
	var servicePort ports.ServiceProvider = serviceProvider
	queryRequest := contract.ServiceInterfaceRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       "req-001",
		ServiceID:       "test.service",
		Interface:       contract.ServiceInterfaceQuery,
		CorrelationID:   "corr-001",
		Parameters:      map[string]any{},
	}
	if queryResult, err := servicePort.Query(ctx, queryRequest); err != nil || queryResult.Payload["testkit"] != true {
		t.Fatalf("fake ServiceProvider Query = %+v, err = %v", queryResult, err)
	}
	if frames, err := servicePort.Stream(ctx, queryRequest); err != nil || len(frames) != 2 {
		t.Fatalf("fake ServiceProvider Stream = %+v, err = %v", frames, err)
	}
	if commandResult, err := servicePort.Command(ctx, contract.CommandRequest{CommandID: "cmd-001", CorrelationID: "corr-001"}); err != nil || commandResult.Status != contract.OperationStatusSucceeded {
		t.Fatalf("fake ServiceProvider Command = %+v, err = %v", commandResult, err)
	}
	if len(serviceProvider.CommandRequests()) != 1 {
		t.Fatalf("fake ServiceProvider command requests = %d, want 1", len(serviceProvider.CommandRequests()))
	}
	serviceProvider.SetError(errors.New("service down"))
	if _, err := servicePort.Query(ctx, queryRequest); err == nil {
		t.Fatal("fake ServiceProvider did not return configured error")
	}

	authority := testkit.NewAuthority()
	var authorityPort ports.AuthorityPort = authority
	if _, err := authorityPort.Authorize(ctx, testkit.NewAuthorizationRequest()); err == nil {
		t.Fatal("fake Authority without configured decision returned nil error")
	}
	decision := testkit.NewAuthorizationDecision("", "")
	authority.SetDecision(decision)
	got, err := authorityPort.Authorize(ctx, testkit.NewAuthorizationRequest())
	if err != nil || got.Decision != contract.AuthorizationDecisionGranted {
		t.Fatalf("fake Authority = %+v, err = %v", got, err)
	}
	if len(authority.Requests()) != 2 {
		t.Fatalf("fake Authority requests = %d, want 2", len(authority.Requests()))
	}
	authority.SetError(errors.New("unreachable"))
	if _, err := authorityPort.Authorize(ctx, testkit.NewAuthorizationRequest()); err == nil {
		t.Fatal("fake Authority did not return configured error")
	}
}
