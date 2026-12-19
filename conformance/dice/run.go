// Package dice implements the shared DICE-aligned property checks used by
// production/domain conformance profiles and DICE-track validation scenarios
// (LP-REQ-035). It depends only on the conformance subject port and contract
// types.
package dice

import (
	"context"
	"errors"
	"fmt"
	"strings"

	json "encoding/json/v2"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/conformance/profiles/core"
	"github.com/LatentLink/linkport/contract"
)

// Options configures a shared DICE property-suite run.
type Options struct {
	Profile          string
	ScenarioPrefix   string
	InteractionTurns int
	IncludeMetrics   bool
}

// Result carries per-requirement checks and optional local validation metrics.
type Result struct {
	Checks  []harnessports.CheckResult
	Metrics []harnessports.Metric
}

type runMetrics struct {
	localMemoryRoundtrips   int
	sparsePeerMessages      int
	interactionTurns        int
	sessionCorrelatedEvents int
	roleCoherenceSteps      int
	controlMessages         int
	controlTelemetryEvents  int
	failureSignalsEmitted   int
	containmentEvents       int
}

func (m *runMetrics) list() []harnessports.Metric {
	return []harnessports.Metric{
		{
			Name:        "session_identity_stable_turns",
			Value:       float64(m.roleCoherenceSteps),
			Unit:        "turns",
			Description: "Interaction turns where per-turn session/RoleIdentity stability was observed (local identity check, not a DICE role-coherence horizon claim).",
		},
		{
			Name:        "interaction_turns",
			Value:       float64(m.interactionTurns),
			Unit:        "turns",
			Description: "Long-horizon interaction turns completed in the controlled-emergence scenario.",
		},
		{
			Name:        "session_correlated_events",
			Value:       float64(m.sessionCorrelatedEvents),
			Unit:        "events",
			Description: "Telemetry events correlated to the session across interaction turns.",
		},
		{
			Name:        "local_memory_roundtrips",
			Value:       float64(m.localMemoryRoundtrips),
			Unit:        "roundtrips",
			Description: "Local memory write/read roundtrips with provenance in the no-global-truth scenario.",
		},
		{
			Name:        "control_messages",
			Value:       float64(m.controlMessages),
			Unit:        "messages",
			Description: "Expectation control messages queued through the local-control plug with verified telemetry; intervention intent refusal is checked separately (no record-only actuation pass).",
		},
		{
			Name:        "control_telemetry_events",
			Value:       float64(m.controlTelemetryEvents),
			Unit:        "events",
			Description: "Control-action telemetry events referencing the corresponding control message.",
		},
		{
			Name:        "sparse_peer_messages",
			Value:       float64(m.sparsePeerMessages),
			Unit:        "messages",
			Description: "Single-peer coordination messages kept local without global broadcast.",
		},
		{
			Name:        "failure_signals_emitted",
			Value:       float64(m.failureSignalsEmitted),
			Unit:        "signals",
			Description: "Failure, compromise, rogue (label-only), uncertainty, and conflict signals accepted and verified in telemetry.",
		},
		{
			Name:        "containment_events",
			Value:       float64(m.containmentEvents),
			Unit:        "events",
			Description: "Containment hook activations resulting in degraded health and audit evidence.",
		},
	}
}

// Run executes the shared LP-REQ-035 DICE-aligned property checks against env.
func Run(ctx context.Context, env harnessports.ProfileEnvironment, options Options) Result {
	if options.ScenarioPrefix == "" {
		options.ScenarioPrefix = "dice"
	}
	if options.InteractionTurns <= 0 {
		options.InteractionTurns = 2
	}
	profile := options.Profile
	if profile == "" {
		profile = "dice-properties"
	}
	prefix := options.ScenarioPrefix
	source := prefix + "-conformance"
	scenario := prefix + "-dice"

	result := Result{}
	add := func(requirement, check string, err error) {
		item := harnessports.CheckResult{
			Requirement: requirement,
			Profile:     profile,
			Check:       check,
			Passed:      err == nil,
		}
		if err != nil {
			item.Detail = err.Error()
		}
		result.Checks = append(result.Checks, item)
	}
	metrics := &runMetrics{}
	if env.Subject == nil {
		add("LP-REQ-035", "dice_properties_subject_ready", errors.New("DICE property checks require a subject"))
		return result
	}
	session, adaptorID, err := ensureSubject(ctx, env)
	add("LP-REQ-035", "dice_properties_subject_ready", err)
	if err != nil {
		return result
	}
	add("LP-REQ-035", "dice_no_central_planner_or_global_truth", noCentralPlannerOrGlobalTruth(ctx, env, session, prefix, source, scenario, metrics))
	add("LP-REQ-035", "dice_sparse_partial_operation", sparsePartialOperation(ctx, env, session, adaptorID, scenario, source, metrics))
	add("LP-REQ-035", "dice_controlled_emergence_telemetry", controlledEmergenceTelemetry(ctx, env, session, prefix, scenario, source, options.InteractionTurns, metrics))
	add("LP-REQ-035", "dice_failure_signals_and_containment", failureSignalsAndContainment(ctx, env, scenario, source, metrics))
	if options.IncludeMetrics {
		result.Metrics = metrics.list()
	}
	return result
}

func ensureSubject(ctx context.Context, env harnessports.ProfileEnvironment) (contract.SessionState, string, error) {
	manifest := core.DefaultManifest()
	health, healthErr := env.Subject.Health(ctx)
	registeredAdaptorID := ""
	if healthErr != nil {
		if _, err := env.Subject.Register(ctx, manifest); err != nil {
			return contract.SessionState{}, "", fmt.Errorf("register DICE-property subject: %w", err)
		}
		if _, err := env.Subject.Start(ctx); err != nil {
			return contract.SessionState{}, "", fmt.Errorf("start DICE-property subject: %w", err)
		}
		registeredAdaptorID = manifest.AdaptorID
	} else {
		switch health.State {
		case contract.LifecycleRunning, contract.LifecycleDegraded:
		case contract.LifecycleRegistered, contract.LifecycleStopped:
			if _, err := env.Subject.Start(ctx); err != nil {
				return contract.SessionState{}, "", fmt.Errorf("start DICE-property subject: %w", err)
			}
		default:
			return contract.SessionState{}, "", fmt.Errorf("DICE property checks require running or degraded subject, got %q", health.State)
		}
	}
	session, err := env.Subject.SessionState(ctx)
	if err != nil {
		return contract.SessionState{}, "", err
	}
	adaptorID := registeredAdaptorID
	if adaptorID == "" {
		adaptorID = session.EndpointID
	}
	if adaptorID == "" {
		adaptorID = session.AgentID
	}
	return session, adaptorID, nil
}

func noCentralPlannerOrGlobalTruth(ctx context.Context, env harnessports.ProfileEnvironment, session contract.SessionState, prefix, source, scenario string, metrics *runMetrics) error {
	if err := errors.Join(
		contract.ValidateSessionState(session),
		validateSchema(env, "session-state.schema.json", session),
	); err != nil {
		return fmt.Errorf("local session/role state: %w", err)
	}
	key := scenario + "-local-memory"
	stored, err := env.Subject.WriteMemory(ctx, contract.MemoryEntry{
		Key:        key,
		Value:      "local-only",
		Provenance: contract.Provenance{Source: source, Version: "1.0.0"},
	})
	if err != nil {
		return fmt.Errorf("local memory write: %w", err)
	}
	if stored.Key != key || stored.Value != "local-only" {
		return fmt.Errorf("local memory write returned key/value %q/%q", stored.Key, stored.Value)
	}
	if strings.TrimSpace(stored.Provenance.Source) == "" {
		return errors.New("local memory write missing provenance source")
	}
	read, err := env.Subject.ReadMemory(ctx, key)
	if err != nil {
		return fmt.Errorf("local memory read: %w", err)
	}
	if read.Key != key || read.Value != "local-only" {
		return fmt.Errorf("local memory read returned key/value %q/%q", read.Key, read.Value)
	}
	if strings.TrimSpace(read.Provenance.Source) == "" {
		return errors.New("local memory read missing provenance source")
	}
	metrics.localMemoryRoundtrips++
	interaction, err := env.Subject.Interact(ctx, contract.InteractionRequest{
		SessionID:   session.SessionID,
		Input:       prefix + " DICE local decision",
		ContextRefs: []string{session.ContextRef},
		Provenance:  contract.Provenance{Source: source, Version: "1.0.0"},
	})
	if err != nil {
		return fmt.Errorf("local interaction without central planner: %w", err)
	}
	if strings.TrimSpace(interaction.Output) == "" {
		return errors.New("local interaction returned empty output")
	}
	unknown := contract.ServiceInterfaceRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       scenario + "-unknown-service",
		ServiceID:       prefix + ".dice.unknown-service",
		Interface:       contract.ServiceInterfaceQuery,
		CorrelationID:   scenario + "-unknown-service-corr",
		Parameters:      map[string]any{"production": true},
	}
	_, err = env.Subject.Query(ctx, unknown)
	if err == nil {
		return errors.New("unknown service query succeeded (silent success; global broker/global truth fallback must be explicit)")
	}
	if err := structuredError(env, err); err != nil {
		return fmt.Errorf("unknown service query: %w", err)
	}
	return nil
}

func sparsePartialOperation(ctx context.Context, env harnessports.ProfileEnvironment, session contract.SessionState, adaptorID, scenario, source string, metrics *runMetrics) error {
	if _, err := env.Subject.ReceiveCoordinationMessages(ctx); err != nil {
		return fmt.Errorf("clearing coordination queue: %w", err)
	}
	message := contract.CoordinationMessage{
		MessageID:       scenario + "-sparse-message",
		MessageType:     "task",
		FromAdaptor:     adaptorID,
		ToScope:         "peer://" + scenario + "-single-peer",
		TaskID:          new(scenario + "-sparse-task"),
		Payload:         map[string]any{"local_view": "partial", "peer_count": 1, "origin": source},
		Provenance:      contract.CoordinationMessageProvenance{Source: source},
		Visibility:      contract.VisibilityAgent,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
	if err := errors.Join(
		validateSchema(env, "coordination-message.schema.json", message),
		contract.ValidateCoordinationMessage(message),
	); err != nil {
		return fmt.Errorf("coordination message fixture: %w", err)
	}
	if err := env.Subject.SendCoordinationMessage(ctx, message); err != nil {
		return fmt.Errorf("send single-peer coordination message: %w", err)
	}
	messages, err := env.Subject.ReceiveCoordinationMessages(ctx)
	if err != nil {
		return fmt.Errorf("receive local coordination messages: %w", err)
	}
	if len(messages) != 1 {
		return fmt.Errorf("local coordination queue returned %d messages, want 1 (no global broadcast)", len(messages))
	}
	received := messages[0]
	if received.MessageID != message.MessageID {
		return fmt.Errorf("received coordination message %q, want %q", received.MessageID, message.MessageID)
	}
	if err := errors.Join(
		validateSchema(env, "coordination-message.schema.json", received),
		contract.ValidateCoordinationMessage(received),
	); err != nil {
		return fmt.Errorf("received coordination message: %w", err)
	}
	metrics.sparsePeerMessages = len(messages)
	if err := env.Subject.MediateInterAgentMessage(ctx, contract.InterAgentMessage{
		MessageID:   scenario + "-mediation",
		FromAgentID: session.AgentID,
		ToAgentID:   scenario + "-single-peer",
		Content:     "single-peer sparse message",
		Provenance:  contract.Provenance{Source: source},
	}); err != nil {
		return fmt.Errorf("single-peer mediation: %w", err)
	}
	missing, err := env.Subject.ReadMemory(ctx, scenario+"-partial-missing-key")
	if err != nil {
		if structuredErr := structuredError(env, err); structuredErr != nil {
			return fmt.Errorf("missing local memory key: %w", structuredErr)
		}
		return nil
	}
	if missing.Key != "" || missing.Value != "" {
		return fmt.Errorf("missing local memory key returned non-empty entry %q/%q (global truth fallback)", missing.Key, missing.Value)
	}
	return nil
}

func controlledEmergenceTelemetry(ctx context.Context, env harnessports.ProfileEnvironment, session contract.SessionState, prefix, scenario, source string, turns int, metrics *runMetrics) error {
	if err := errors.Join(
		contract.ValidateSessionState(session),
		validateSchema(env, "session-state.schema.json", session),
	); err != nil {
		return fmt.Errorf("initial session/role state: %w", err)
	}
	before, err := env.Subject.Events(ctx)
	if err != nil {
		return fmt.Errorf("reading events before controlled-emergence checks: %w", err)
	}
	startBaseline := baselineFromEvents(before)

	for turn := 1; turn <= turns; turn++ {
		beforeTurn, err := env.Subject.Events(ctx)
		if err != nil {
			return fmt.Errorf("reading telemetry before interaction turn %d: %w", turn, err)
		}
		interaction, err := env.Subject.Interact(ctx, contract.InteractionRequest{
			SessionID:   session.SessionID,
			Input:       fmt.Sprintf("%s DICE long-horizon turn %d", prefix, turn),
			ContextRefs: []string{session.ContextRef},
			Provenance:  contract.Provenance{Source: source, Version: "1.0.0"},
		})
		if err != nil {
			return fmt.Errorf("long-horizon interaction turn %d: %w", turn, err)
		}
		if strings.TrimSpace(interaction.Output) == "" {
			return fmt.Errorf("long-horizon interaction turn %d returned empty output", turn)
		}
		afterTurn, err := env.Subject.Events(ctx)
		if err != nil {
			return fmt.Errorf("reading telemetry after interaction turn %d: %w", turn, err)
		}
		newTurnEvents, err := eventsSince(afterTurn, baselineFromEvents(beforeTurn))
		if err != nil {
			return err
		}
		if len(newTurnEvents) == 0 {
			return fmt.Errorf("interaction turn %d emitted no telemetry", turn)
		}
		if !eventsCorrelatedToSession(newTurnEvents, session.SessionID) {
			return fmt.Errorf("interaction turn %d emitted no session-correlated telemetry", turn)
		}
		for _, event := range newTurnEvents {
			if event.SessionID != nil && *event.SessionID == session.SessionID {
				metrics.sessionCorrelatedEvents++
			}
		}
		currentSession, err := env.Subject.SessionState(ctx)
		if err != nil {
			return fmt.Errorf("session state at interaction turn %d: %w", turn, err)
		}
		if err := errors.Join(
			contract.ValidateSessionState(currentSession),
			validateSchema(env, "session-state.schema.json", currentSession),
		); err != nil {
			return fmt.Errorf("session state at interaction turn %d: %w", turn, err)
		}
		if currentSession.SessionID != session.SessionID ||
			currentSession.EndpointID != session.EndpointID ||
			currentSession.AgentID != session.AgentID ||
			currentSession.Mode != session.Mode {
			return fmt.Errorf("session identity drifted at interaction turn %d", turn)
		}
		metrics.interactionTurns++
		metrics.roleCoherenceSteps++
	}

	key := scenario + "-role-memory"
	for _, value := range []string{"role-coherent-1", "role-coherent-2"} {
		stored, err := env.Subject.WriteMemory(ctx, contract.MemoryEntry{
			Key:        key,
			Value:      value,
			Provenance: contract.Provenance{Source: source, Version: "1.0.0"},
		})
		if err != nil {
			return fmt.Errorf("long-horizon memory write %q: %w", value, err)
		}
		if stored.Key != key || stored.Value != value {
			return fmt.Errorf("long-horizon memory write returned %q/%q, want %q/%q", stored.Key, stored.Value, key, value)
		}
	}
	read, err := env.Subject.ReadMemory(ctx, key)
	if err != nil {
		return fmt.Errorf("long-horizon memory read: %w", err)
	}
	if read.Value != "role-coherent-2" {
		return fmt.Errorf("long-horizon memory value = %q, want %q", read.Value, "role-coherent-2")
	}

	if _, err := env.Subject.ReceiveControlMessages(ctx); err != nil {
		return fmt.Errorf("clearing control queue: %w", err)
	}
	controlMessages := []contract.ControlMessage{
		{
			MessageID:  scenario + "-control-expectation",
			Kind:       "expectation",
			Payload:    map[string]any{"invariant": "role_coherence"},
			Provenance: contract.Provenance{Source: source, Version: "1.0.0"},
		},
	}
	for _, message := range controlMessages {
		beforeControl, err := env.Subject.Events(ctx)
		if err != nil {
			return fmt.Errorf("reading telemetry before control message %s: %w", message.MessageID, err)
		}
		if err := env.Subject.SendControlMessage(ctx, message); err != nil {
			return fmt.Errorf("send control message %s: %w", message.MessageID, err)
		}
		afterControl, err := env.Subject.Events(ctx)
		if err != nil {
			return fmt.Errorf("reading telemetry after control message %s: %w", message.MessageID, err)
		}
		newControlEvents, err := eventsSince(afterControl, baselineFromEvents(beforeControl))
		if err != nil {
			return err
		}
		if len(newControlEvents) == 0 {
			return fmt.Errorf("control action telemetry missing after sending control message %s", message.MessageID)
		}
		if !eventsReferenceControl(newControlEvents, message) {
			return fmt.Errorf("control action telemetry missing reference to message %s", message.MessageID)
		}
		metrics.controlMessages++
		metrics.controlTelemetryEvents++
	}
	intervention := contract.ControlMessage{
		MessageID:  scenario + "-control-intervention",
		Kind:       "intervention",
		Payload:    map[string]any{"target": "mission_alignment"},
		Provenance: contract.Provenance{Source: source, Version: "1.0.0"},
	}
	if err := env.Subject.SendControlMessage(ctx, intervention); err == nil {
		return fmt.Errorf("control intervention accepted without verifiable actuation (record-only no-op)")
	} else if structuredError(env, err) != nil {
		return fmt.Errorf("control intervention refusal must be structured: %w", err)
	}

	receivedControls, err := env.Subject.ReceiveControlMessages(ctx)
	if err != nil {
		return fmt.Errorf("receive control messages: %w", err)
	}
	if len(receivedControls) != len(controlMessages) {
		return fmt.Errorf("local control queue returned %d messages, want %d", len(receivedControls), len(controlMessages))
	}
	seenControls := make(map[string]bool, len(receivedControls))
	for _, message := range receivedControls {
		if strings.TrimSpace(message.MessageID) == "" || strings.TrimSpace(message.Kind) == "" {
			return errors.New("received control message missing id/kind")
		}
		if strings.TrimSpace(message.Provenance.Source) == "" {
			return fmt.Errorf("received control message %s missing provenance source", message.MessageID)
		}
		seenControls[message.MessageID] = true
	}
	for _, message := range controlMessages {
		if !seenControls[message.MessageID] {
			return fmt.Errorf("control message %s not returned by ReceiveControlMessages", message.MessageID)
		}
	}

	finalSession, err := env.Subject.SessionState(ctx)
	if err != nil {
		return fmt.Errorf("long-horizon session state: %w", err)
	}
	if err := errors.Join(
		contract.ValidateSessionState(finalSession),
		validateSchema(env, "session-state.schema.json", finalSession),
	); err != nil {
		return fmt.Errorf("final session/role state: %w", err)
	}
	if finalSession.SessionID != session.SessionID ||
		finalSession.EndpointID != session.EndpointID ||
		finalSession.AgentID != session.AgentID ||
		finalSession.Mode != session.Mode {
		return errors.New("session identity drifted across long-horizon turns")
	}

	endEvents, err := env.Subject.Events(ctx)
	if err != nil {
		return fmt.Errorf("reading events after controlled-emergence checks: %w", err)
	}
	newEvents, err := eventsSince(endEvents, startBaseline)
	if err != nil {
		return err
	}
	if len(newEvents) == 0 {
		return errors.New("no telemetry emitted for long-horizon session/role/control checks")
	}
	sessionCorrelated := false
	for _, event := range newEvents {
		eventErr := errors.Join(
			contract.ValidateEventEnvelope(event),
			validateSchema(env, "event-envelope.schema.json", event),
		)
		if eventErr != nil {
			return fmt.Errorf("controlled-emergence telemetry event %s: %w", event.EventID, eventErr)
		}
		if event.SessionID != nil && *event.SessionID == session.SessionID {
			sessionCorrelated = true
		}
	}
	if !sessionCorrelated {
		return fmt.Errorf("no telemetry events correlated with session %q", session.SessionID)
	}
	return nil
}

func eventsCorrelatedToSession(events []contract.EventEnvelope, sessionID string) bool {
	for _, event := range events {
		if event.SessionID != nil && *event.SessionID == sessionID {
			return true
		}
	}
	return false
}

func eventsReferenceControl(events []contract.EventEnvelope, message contract.ControlMessage) bool {
	for _, event := range events {
		if payloadContainsString(event.Payload, message.MessageID) {
			return true
		}
		if kind, ok := event.Payload["kind"].(string); ok && kind == message.Kind &&
			strings.Contains(strings.ToLower(event.EventType), "control") {
			return true
		}
	}
	return false
}

func payloadContainsString(value any, needle string) bool {
	switch typed := value.(type) {
	case string:
		return typed == needle
	case []string:
		for _, nested := range typed {
			if nested == needle {
				return true
			}
		}
	case map[string]any:
		for _, nested := range typed {
			if payloadContainsString(nested, needle) {
				return true
			}
		}
	case []any:
		for _, nested := range typed {
			if payloadContainsString(nested, needle) {
				return true
			}
		}
	}
	return false
}

func failureSignalsAndContainment(ctx context.Context, env harnessports.ProfileEnvironment, scenario, source string, metrics *runMetrics) error {
	eventsBefore, err := env.Subject.Events(ctx)
	if err != nil {
		return fmt.Errorf("reading telemetry before failure signals: %w", err)
	}
	auditsBefore, err := env.Subject.AuditEvents(ctx)
	if err != nil {
		return fmt.Errorf("reading audits before containment hook: %w", err)
	}

	signalTypes := []string{
		contract.SignalTypeFailure,
		contract.SignalTypeCompromise,
		contract.SignalTypeRogue,
		contract.SignalTypeUncertainty,
		contract.SignalTypeConflict,
	}
	signals := make([]contract.FailureSignal, 0, len(signalTypes))
	for _, signalType := range signalTypes {
		signal := contract.FailureSignal{
			SignalID:   scenario + "-" + signalType + "-signal",
			SignalType: signalType,
			Message:    scenario + " " + signalType + " signal",
			Details:    map[string]any{"origin": source},
			Provenance: contract.Provenance{Source: source},
		}
		if err := env.Subject.EmitFailureSignal(ctx, signal); err != nil {
			return fmt.Errorf("emitting %s signal: %w", signalType, err)
		}
		signals = append(signals, signal)
	}
	malformed := contract.FailureSignal{
		SignalID:   scenario + "-malformed-signal",
		SignalType: contract.SignalTypeFailure,
		Message:    "   ",
		Provenance: contract.Provenance{Source: source},
	}
	if err := env.Subject.EmitFailureSignal(ctx, malformed); err == nil {
		return errors.New("malformed failure signal succeeded (silent success)")
	} else if structuredErr := structuredError(env, err); structuredErr != nil {
		return fmt.Errorf("malformed failure signal: %w", structuredErr)
	}

	events, err := env.Subject.Events(ctx)
	if err != nil {
		return fmt.Errorf("reading telemetry for failure signals: %w", err)
	}
	newEvents, err := eventsSince(events, baselineFromEvents(eventsBefore))
	if err != nil {
		return err
	}
	for _, signal := range signals {
		found := false
		for _, event := range newEvents {
			if !eventMatchesSignal(event, signal.SignalType, signal.SignalID) {
				continue
			}
			if err := errors.Join(
				contract.ValidateEventEnvelope(event),
				validateSchema(env, "event-envelope.schema.json", event),
			); err != nil {
				return fmt.Errorf("%s signal event %s: %w", signal.SignalType, event.EventID, err)
			}
			metrics.failureSignalsEmitted++
			found = true
			break
		}
		if !found {
			return fmt.Errorf("%s signal missing from telemetry", signal.SignalType)
		}
	}

	health, err := env.Subject.Contain(ctx, contract.ContainmentRequest{
		RequestID:  scenario + "-containment",
		Reason:     scenario + " containment hook check",
		Provenance: contract.Provenance{Source: source},
	})
	if err != nil {
		return fmt.Errorf("containment hook: %w", err)
	}
	if err := contract.ValidateLifecycleHealth(health); err != nil {
		return fmt.Errorf("containment health: %w", err)
	}
	if health.State != contract.LifecycleDegraded {
		return fmt.Errorf("containment health state = %q, want %q", health.State, contract.LifecycleDegraded)
	}
	metrics.containmentEvents++
	audits, err := env.Subject.AuditEvents(ctx)
	if err != nil {
		return fmt.Errorf("reading audits for containment hook: %w", err)
	}
	newAudits, err := auditsSince(audits, baselineFromAudits(auditsBefore))
	if err != nil {
		return err
	}
	for _, audit := range newAudits {
		if audit.EventType != contract.AuditEventTypeContainment {
			continue
		}
		if err := errors.Join(
			contract.ValidateAuditEvent(audit),
			validateSchema(env, "audit-event.schema.json", audit),
		); err != nil {
			return fmt.Errorf("containment audit event: %w", err)
		}
		return nil
	}
	return errors.New("containment hook missing audit_containment evidence")
}

func eventsSince(events []contract.EventEnvelope, base baseline) ([]contract.EventEnvelope, error) {
	return sliceSinceID(events, base.lastEventID, func(event contract.EventEnvelope) string { return event.EventID })
}

func auditsSince(audits []contract.AuditEvent, base baseline) ([]contract.AuditEvent, error) {
	return sliceSinceID(audits, base.lastAuditID, func(audit contract.AuditEvent) string { return audit.AuditID })
}

type baseline struct {
	lastAuditID string
	lastEventID string
}

func baselineFromEvents(events []contract.EventEnvelope) baseline {
	lastID := ""
	if len(events) > 0 {
		lastID = events[len(events)-1].EventID
	}
	return baseline{lastEventID: lastID}
}

func baselineFromAudits(audits []contract.AuditEvent) baseline {
	lastID := ""
	if len(audits) > 0 {
		lastID = audits[len(audits)-1].AuditID
	}
	return baseline{lastAuditID: lastID}
}

func sliceSinceID[T any](entries []T, lastID string, id func(T) string) ([]T, error) {
	if strings.TrimSpace(lastID) == "" {
		return entries, nil
	}
	for i := len(entries) - 1; i >= 0; i-- {
		if id(entries[i]) != lastID {
			continue
		}
		if i+1 >= len(entries) {
			return []T{}, nil
		}
		return entries[i+1:], nil
	}
	return entries, nil
}

func eventMatchesSignal(event contract.EventEnvelope, signalType, signalID string) bool {
	payloadID, hasID := event.Payload["signal_id"].(string)
	payloadType, hasType := event.Payload["signal_type"].(string)
	if hasID || hasType {
		if hasID && payloadID != signalID {
			return false
		}
		if hasType && payloadType != signalType {
			return false
		}
		return true
	}
	return event.EventType == signalType
}

func validateSchema(env harnessports.ProfileEnvironment, schemaName string, value any) error {
	if env.Validator == nil {
		return fmt.Errorf("schema validator is not configured for %s", schemaName)
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshaling %T for %s: %w", value, schemaName, err)
	}
	if err := env.Validator.Validate(schemaName, data); err != nil {
		return fmt.Errorf("%s validation failed: %w", schemaName, err)
	}
	return nil
}

func structuredError(env harnessports.ProfileEnvironment, err error) error {
	if err == nil {
		return errors.New("expected structured error, got nil (silent success)")
	}
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil {
		return fmt.Errorf("error %T is not a structured contract error: %w", err, err)
	}
	if validationErr := contract.ValidateErrorEnvelope(structured.Envelope); validationErr != nil {
		return fmt.Errorf("invalid structured error envelope: %w", validationErr)
	}
	return validateSchema(env, "error-envelope.schema.json", structured.Envelope)
}
