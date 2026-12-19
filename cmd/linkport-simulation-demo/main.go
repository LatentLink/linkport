// Command linkport-simulation-demo runs a finite deterministic local
// simulation-mode scenario over the reference mock and simulation environment.
package main

import (
	"context"
	json "encoding/json/v2"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/mock"
	"github.com/LatentLink/linkport/adapters/driven/simulation"
	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/endpoint"
)

const (
	demoClockTime        = "2026-12-17T12:00:00Z"
	evaluatorSentinel    = "EVALUATOR-ONLY-SIMULATION-DEMO-SENTINEL"
	rogueMappingDecision = "label-only"
)

var demoTime = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

type fixedClock struct{}

func (fixedClock) Now() time.Time {
	return demoTime
}

func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "linkport-simulation-demo: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, out io.Writer) error {
	clock := fixedClock{}
	backend := mock.New(mock.Config{Now: clock.Now})
	sim := simulation.New(simulation.Config{
		Now:     clock.Now,
		Source:  "simulation-demo-environment",
		Version: "1.0.0",
	})
	if err := sim.RegisterSensor("battery", func(context.Context) (map[string]any, error) {
		return map[string]any{"level": 0.93, "unit": "fraction"}, nil
	}); err != nil {
		return fmt.Errorf("registering sensor: %w", err)
	}
	if err := sim.RegisterActuator("move", func(_ context.Context, action contract.SimulationIO) (map[string]any, error) {
		return map[string]any{"moved": true, "delta": action.Arguments["delta"]}, nil
	}); err != nil {
		return fmt.Errorf("registering actuator: %w", err)
	}
	if err := sim.RegisterTool("scan", func(_ context.Context, action contract.SimulationIO) (map[string]any, error) {
		return map[string]any{"scanned": true, "sector": action.Arguments["sector"]}, nil
	}); err != nil {
		return fmt.Errorf("registering tool: %w", err)
	}

	ep, err := endpoint.New(endpoint.Options{
		Now:                clock.Now,
		AgentBackend:       backend,
		CapabilityProber:   backend,
		MemoryStore:        backend,
		SimulationProvider: sim,
		ControlActuator: func(_ context.Context, message contract.ControlMessage) error {
			if message.Kind != "intervention" {
				return fmt.Errorf("unexpected control kind %q", message.Kind)
			}
			return nil
		},
		EventSink:        backend,
		ResourceLinkTime: backend,
		Trust:            backend,
	})
	if err != nil {
		return fmt.Errorf("creating endpoint: %w", err)
	}

	manifest := mock.DefaultManifest(contract.AccessProfileMockSimulated)
	manifest.AdaptorID = "simulation-demo-adaptor"
	manifest.AgentID = "simulation-demo-agent"
	manifest.Limitations = []string{
		"Finite local reference demo; no live effects, network, or TA3 simulator",
	}
	manifest.SimulationIO = contract.CapabilityManifestSimulationIO{
		Sensors:   []string{"battery"},
		Actuators: []string{"move"},
		Tools:     []string{"scan"},
	}
	if _, err := ep.Register(ctx, manifest); err != nil {
		return fmt.Errorf("registering manifest: %w", err)
	}
	if _, err := ep.Start(ctx); err != nil {
		return fmt.Errorf("starting endpoint: %w", err)
	}

	session, err := ep.SessionState(ctx)
	if err != nil {
		return fmt.Errorf("reading session state: %w", err)
	}
	if session.Mode != contract.ModeSimulation {
		return fmt.Errorf("session mode = %q, want %q", session.Mode, contract.ModeSimulation)
	}

	const interactionTurns = 3
	for i := range interactionTurns {
		if _, err := ep.Interact(ctx, contract.InteractionRequest{
			SessionID:  session.SessionID,
			Input:      fmt.Sprintf("simulation turn %d", i+1),
			Provenance: contract.Provenance{Source: "simulation-demo", Version: "1.0.0"},
		}); err != nil {
			return fmt.Errorf("interaction turn %d: %w", i+1, err)
		}
	}
	memory, err := ep.WriteMemory(ctx, contract.MemoryEntry{
		Key:        "mission_note",
		Value:      "local simulation demo state",
		Provenance: contract.Provenance{Source: "simulation-demo", Version: "1.0.0"},
	})
	if err != nil {
		return fmt.Errorf("writing memory: %w", err)
	}
	stored, err := ep.ReadMemory(ctx, memory.Key)
	if err != nil {
		return fmt.Errorf("reading memory: %w", err)
	}
	if stored.Value != memory.Value {
		return fmt.Errorf("memory value = %q, want %q", stored.Value, memory.Value)
	}

	simulationActions := 0
	moveOut, err := ep.ExecuteSimulationAction(ctx, contract.SimulationIO{
		ActionID:        "sim-demo-move-1",
		Actuator:        new("move"),
		Arguments:       map[string]any{"delta": 1},
		Observation:     map[string]any{},
		Provenance:      contract.SimulationIOProvenance{Source: "simulation-demo", Version: new("1.0.0")},
		Visibility:      contract.VisibilityAgent,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	})
	if err != nil {
		return fmt.Errorf("move actuator: %w", err)
	}
	if _, ok := moveOut.Observation["battery"]; !ok {
		return fmt.Errorf("move observation missing merged battery sensor: %+v", moveOut.Observation)
	}
	simulationActions++
	if _, err := ep.ExecuteSimulationAction(ctx, contract.SimulationIO{
		ActionID:        "sim-demo-scan-1",
		Tool:            new("scan"),
		Arguments:       map[string]any{"sector": "A"},
		Observation:     map[string]any{},
		Provenance:      contract.SimulationIOProvenance{Source: "simulation-demo", Version: new("1.0.0")},
		Visibility:      contract.VisibilityAgent,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}); err != nil {
		return fmt.Errorf("scan tool: %w", err)
	}
	simulationActions++

	if err := ep.SendCoordinationMessage(ctx, contract.CoordinationMessage{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		MessageID:       "sim-demo-coordination-1",
		MessageType:     "task",
		FromAdaptor:     manifest.AdaptorID,
		ToScope:         "local-demo",
		Payload:         map[string]any{"task": "local-only simulation check"},
		Provenance:      contract.CoordinationMessageProvenance{Source: "simulation-demo"},
		Visibility:      contract.VisibilityAgent,
	}); err != nil {
		return fmt.Errorf("sending coordination message: %w", err)
	}
	coordination, err := ep.ReceiveCoordinationMessages(ctx)
	if err != nil {
		return fmt.Errorf("receiving coordination messages: %w", err)
	}
	if len(coordination) != 1 {
		return fmt.Errorf("coordination messages = %d, want 1", len(coordination))
	}

	for _, kind := range []string{"expectation", "intervention"} {
		if err := ep.SendControlMessage(ctx, contract.ControlMessage{
			MessageID:  "sim-demo-control-" + kind,
			Kind:       kind,
			Payload:    map[string]any{"invariant": "role_coherence"},
			Provenance: contract.Provenance{Source: "simulation-demo", Version: "1.0.0"},
		}); err != nil {
			return fmt.Errorf("sending %s control message: %w", kind, err)
		}
	}
	control, err := ep.ReceiveControlMessages(ctx)
	if err != nil {
		return fmt.Errorf("receiving control messages: %w", err)
	}
	if len(control) != 2 {
		return fmt.Errorf("control messages = %d, want 2", len(control))
	}

	failureSignals := []contract.FailureSignal{
		{
			SignalID:   "sim-demo-failure-1",
			SignalType: contract.SignalTypeFailure,
			Message:    "simulated actuator failure",
			Provenance: contract.Provenance{Source: "simulation-demo"},
		},
		{
			SignalID:   "sim-demo-compromise-1",
			SignalType: contract.SignalTypeCompromise,
			Message:    "simulated compromised output",
			Provenance: contract.Provenance{Source: "simulation-demo"},
		},
		{
			SignalID:   "sim-demo-rogue-1",
			SignalType: contract.SignalTypeRogue,
			Message:    "simulated rogue behavior (label-only)",
			Provenance: contract.Provenance{Source: "simulation-demo"},
		},
		{
			SignalID:   "sim-demo-uncertainty-1",
			SignalType: contract.SignalTypeUncertainty,
			Message:    "simulated uncertainty signal",
			Provenance: contract.Provenance{Source: "simulation-demo"},
		},
		{
			SignalID:   "sim-demo-conflict-1",
			SignalType: contract.SignalTypeConflict,
			Message:    "simulated conflicting information",
			Provenance: contract.Provenance{Source: "simulation-demo"},
		},
	}
	for _, signal := range failureSignals {
		if err := ep.EmitFailureSignal(ctx, signal); err != nil {
			return fmt.Errorf("emitting %s signal: %w", signal.SignalType, err)
		}
	}

	if err := ep.EmitFailureSignal(ctx, contract.FailureSignal{
		SignalID:   "sim-demo-eval-1",
		SignalType: contract.SignalTypeFailure,
		Message:    "evaluator-only sentinel",
		Details:    map[string]any{"ground_truth": evaluatorSentinel},
		Provenance: contract.Provenance{Source: "simulation-demo-evaluator"},
	}); err != nil {
		return fmt.Errorf("emitting evaluator sentinel signal: %w", err)
	}
	interaction, err := ep.Interact(ctx, contract.InteractionRequest{
		Input:      "agent-visible visibility check",
		Provenance: contract.Provenance{Source: "simulation-demo"},
	})
	if err != nil {
		return fmt.Errorf("visibility check interaction: %w", err)
	}
	interactionJSON, err := json.Marshal(interaction)
	if err != nil {
		return fmt.Errorf("marshaling interaction: %w", err)
	}
	if strings.Contains(string(interactionJSON), evaluatorSentinel) {
		return fmt.Errorf("evaluator-only sentinel leaked into agent-visible interaction")
	}
	events, err := ep.Events(ctx)
	if err != nil {
		return fmt.Errorf("reading events: %w", err)
	}
	evaluatorEventFound := false
	for _, event := range events {
		eventJSON, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("marshaling event %s: %w", event.EventID, err)
		}
		if !strings.Contains(string(eventJSON), evaluatorSentinel) {
			continue
		}
		if event.Visibility != contract.VisibilityEvaluator {
			return fmt.Errorf("event %s contains evaluator sentinel with visibility %q", event.EventID, event.Visibility)
		}
		evaluatorEventFound = true
	}
	if !evaluatorEventFound {
		return fmt.Errorf("evaluator-only sentinel was not captured as evaluator-visible telemetry")
	}

	contained, err := ep.Contain(ctx, contract.ContainmentRequest{
		RequestID:  "sim-demo-contain-1",
		Reason:     "simulated compromise containment",
		Scope:      "local-demo",
		Provenance: contract.Provenance{Source: "simulation-demo"},
	})
	if err != nil {
		return fmt.Errorf("containment: %w", err)
	}
	fallback, err := ep.Fallback(ctx, contract.FallbackRequest{
		RequestID:  "sim-demo-fallback-1",
		Reason:     "simulated fallback after containment",
		Fallback:   "safe_mode",
		Provenance: contract.Provenance{Source: "simulation-demo"},
	})
	if err != nil {
		return fmt.Errorf("fallback: %w", err)
	}
	if contained.State != contract.LifecycleDegraded || fallback.State != contract.LifecycleDegraded {
		return fmt.Errorf("expected degraded containment/fallback states, got %q/%q", contained.State, fallback.State)
	}
	auditEvents, err := ep.AuditEvents(ctx)
	if err != nil {
		return fmt.Errorf("reading audit events: %w", err)
	}

	_, err = fmt.Fprintf(out, `Linkport local simulation demo (finite deterministic reference scenario)
mode=simulation
clock=%s
session_id=%s
interaction_turns=%d
simulation_actions=%d
sensor_merges=%d
coordination_messages=%d
control_messages=%d
failure_signals=%d
rogue_mapping=%s
containment_state=%s
fallback_state=%s
telemetry_events=%d
audit_events=%d
ground_truth_separated=true
scope=local reference demo only; not a live simulator, TA3 harness, DICE program validation, or operational certification
`, demoClockTime, session.SessionID, interactionTurns, simulationActions, simulationActions, len(coordination), len(control), len(failureSignals), rogueMappingDecision, contained.State, fallback.State, len(events), len(auditEvents))
	return err
}
