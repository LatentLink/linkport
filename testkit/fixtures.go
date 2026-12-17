package testkit

import "github.com/LatentLink/linkport/contract"

// EvaluatorOnlySentinel is a marker fixture for ground-truth separation tests.
const EvaluatorOnlySentinel = "EVALUATOR-ONLY-SENTINEL"

// NewManifest returns a valid test manifest for the requested access profile.
func NewManifest(accessProfile string) contract.CapabilityManifest {
	if accessProfile == "" {
		accessProfile = contract.AccessProfileMockSimulated
	}
	limitations := []string{"Test-only manifest"}
	if accessProfile == contract.AccessProfileClosedShallow {
		limitations = []string{"No deep model internals"}
	}
	return contract.CapabilityManifest{
		AdaptorID:     "testkit-adaptor-" + accessProfile,
		AgentID:       "testkit-agent-" + accessProfile,
		AgentClass:    "testkit-agent",
		Version:       "1.0.0",
		Modalities:    []string{"text"},
		AccessProfile: accessProfile,
		Capabilities: []contract.CapabilityManifestCapability{
			{Name: "agent_interaction", HookKind: "interaction", Available: true},
			{Name: "context_memory", HookKind: "memory_context", Available: true},
			{Name: "simulation_io", HookKind: "simulation_io", Available: true},
		},
		Tools:            []contract.CapabilityManifestTool{{Name: "mock_tool", Kind: new("tool")}},
		SimulationIO:     contract.CapabilityManifestSimulationIO{Sensors: []string{"mock_sensor"}, Actuators: []string{"mock_actuator"}, Tools: []string{"mock_tool"}},
		MemoryContextOps: []string{"read", "write", "invalidate"},
		ControlHooks:     []string{"intervention", "fallback"},
		SupportedModes:   []string{contract.ModeSimulation, contract.ModeRehearsal, contract.ModeShadow, contract.ModeLive},
		Limitations:      limitations,
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		ManifestVersion:  "1.0.0",
	}
}

// NewProfileDeclaration returns a valid test profile declaration for the
// requested access profile.
func NewProfileDeclaration(accessProfile string) contract.ProfileDeclaration {
	if accessProfile == "" {
		accessProfile = contract.AccessProfileMockSimulated
	}
	declaration := contract.ProfileDeclaration{
		Kind:            accessProfile,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		ManifestVersion: new("1.0.0"),
	}
	switch accessProfile {
	case contract.AccessProfileOpenDeep:
		declaration.ProfileID = "testkit-open-deep-v1"
		declaration.RequiredAccess = []string{"agent_api", "logits"}
		declaration.OptionalFeatures = []string{"kv_cache"}
		declaration.Unsupported = []string{"training"}
	case contract.AccessProfileClosedShallow:
		declaration.ProfileID = "testkit-closed-shallow-v1"
		declaration.RequiredAccess = []string{"agent_api"}
		declaration.OptionalFeatures = []string{"framework_memory"}
		declaration.Unsupported = []string{"logits", "activations", "kv_cache"}
	default:
		declaration.ProfileID = "testkit-simulated-v1"
		declaration.RequiredAccess = []string{"mock_agent_api"}
		declaration.OptionalFeatures = []string{"mock_hooks"}
		declaration.Unsupported = []string{"live_model_access"}
	}
	return declaration
}

// NewInteractionRequest returns a valid interaction request fixture.
func NewInteractionRequest(input string) contract.InteractionRequest {
	if input == "" {
		input = "hello"
	}
	return contract.InteractionRequest{
		Input:      input,
		Provenance: contract.Provenance{Source: "testkit-client", Version: "1.0.0"},
	}
}

// NewMemoryEntry returns a valid memory entry fixture.
func NewMemoryEntry(key, value string) contract.MemoryEntry {
	if key == "" {
		key = "goal"
	}
	if value == "" {
		value = "survey"
	}
	return contract.MemoryEntry{
		Key:        key,
		Value:      value,
		Provenance: contract.Provenance{Source: "testkit-client", Version: "1.0.0"},
	}
}

// NewSimulationAction returns a valid simulation action fixture matching the
// default test manifest's mock_tool.
func NewSimulationAction() contract.SimulationIO {
	return NewSimulationActionWithTool("mock_tool")
}

// NewSimulationActionWithTool returns a valid simulation action fixture for
// the named tool.
func NewSimulationActionWithTool(tool string) contract.SimulationIO {
	action := newSimulationAction()
	action.Tool = new(tool)
	return action
}

// NewSimulationActionWithActuator returns a valid simulation action fixture
// for the named actuator.
func NewSimulationActionWithActuator(actuator string) contract.SimulationIO {
	action := newSimulationAction()
	action.Actuator = new(actuator)
	return action
}

func newSimulationAction() contract.SimulationIO {
	return contract.SimulationIO{
		ActionID:        "act-001",
		Arguments:       map[string]any{"x": 1},
		Observation:     map[string]any{},
		Provenance:      contract.SimulationIOProvenance{Source: "testkit-client", Version: new("1.0.0")},
		Visibility:      contract.VisibilityAgent,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
}

// NewCoordinationMessage returns a valid coordination message fixture.
func NewCoordinationMessage() contract.CoordinationMessage {
	return contract.CoordinationMessage{
		MessageID:       "msg-001",
		MessageType:     "task",
		FromAdaptor:     "testkit-adaptor",
		ToScope:         "peer:testkit-peer",
		TaskID:          new("task-042"),
		Payload:         map[string]any{"description": "survey"},
		Provenance:      contract.CoordinationMessageProvenance{Source: "testkit-coordination", Confidence: new(0.8)},
		Visibility:      contract.VisibilityAgent,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
}

// NewControlMessage returns a valid local-control message fixture.
func NewControlMessage() contract.ControlMessage {
	return contract.ControlMessage{
		MessageID:  "ctrl-001",
		Kind:       "expectation",
		Payload:    map[string]any{"invariant": "coherence"},
		Provenance: contract.Provenance{Source: "testkit-control"},
	}
}

// NewFailureSignal returns a valid failure signal fixture for signalType, or
// a failure signal when signalType is empty.
func NewFailureSignal(signalType string) contract.FailureSignal {
	if signalType == "" {
		signalType = contract.SignalTypeFailure
	}
	return contract.FailureSignal{
		SignalID:   "sig-001",
		SignalType: signalType,
		Message:    "testkit signal",
		Details:    map[string]any{"confidence": 0.7},
		Provenance: contract.Provenance{Source: "testkit-signal"},
	}
}

// NewGroundTruthSignal returns a failure signal carrying the evaluator-only
// sentinel marker for ground-truth separation tests.
func NewGroundTruthSignal() contract.FailureSignal {
	return contract.FailureSignal{
		SignalID:   "sig-ground-truth",
		SignalType: contract.SignalTypeFailure,
		Message:    "evaluator-only ground truth",
		Details:    map[string]any{"ground_truth": EvaluatorOnlySentinel},
		Provenance: contract.Provenance{Source: "testkit-evaluator"},
	}
}

// NewContainmentRequest returns a valid containment request fixture.
func NewContainmentRequest() contract.ContainmentRequest {
	return contract.ContainmentRequest{
		RequestID:  "contain-001",
		Reason:     "test containment",
		Scope:      "agent",
		Provenance: contract.Provenance{Source: "testkit-operator"},
	}
}

// NewFallbackRequest returns a valid fallback request fixture.
func NewFallbackRequest() contract.FallbackRequest {
	return contract.FallbackRequest{
		RequestID:  "fallback-001",
		Reason:     "test fallback",
		Fallback:   "safe_mode",
		Provenance: contract.Provenance{Source: "testkit-operator"},
	}
}

// NewAuthorizationRequest returns a valid authorization request fixture.
func NewAuthorizationRequest() contract.AuthorizationRequest {
	return contract.AuthorizationRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuthorizationID: "auth-001",
		Subject:         "agent-001",
		ServiceID:       "platform.action.move",
		ActionClass:     "motion",
		Scope:           "mission-waypoint",
		ConstraintsRef:  []string{"schema://constraint/geofence"},
		Mode:            contract.ModeSimulation,
		PolicyRef:       new("policy://generic/1"),
		CorrelationID:   "corr-001",
	}
}

// NewAuthorizationDecision returns a valid authorization decision fixture for
// decision/source (defaults granted/live_authority).
func NewAuthorizationDecision(decision, source string) contract.AuthorizationDecision {
	if decision == "" {
		decision = contract.AuthorizationDecisionGranted
	}
	if source == "" {
		source = contract.AuthorizationSourceLiveAuthority
	}
	request := NewAuthorizationRequest()
	return contract.AuthorizationDecision{
		SchemaVersion:   request.SchemaVersion,
		ContractVersion: request.ContractVersion,
		AuthorizationID: request.AuthorizationID,
		Subject:         request.Subject,
		ServiceID:       request.ServiceID,
		ActionClass:     request.ActionClass,
		Scope:           request.Scope,
		ConstraintsRef:  request.ConstraintsRef,
		Mode:            request.Mode,
		Decision:        decision,
		Source:          source,
		PolicyRef:       request.PolicyRef,
		Validity: contract.AuthorizationDecisionValidity{
			ValidFrom:  new("2026-12-17T12:00:00Z"),
			ValidUntil: "2026-12-17T13:00:00Z",
		},
		Reason:        new("testkit authorization"),
		CorrelationID: request.CorrelationID,
	}
}

// NewModeTransition returns a valid mode transition fixture; defaults are
// simulation -> rehearsal.
func NewModeTransition(fromMode, toMode string) contract.ModeTransition {
	if fromMode == "" {
		fromMode = contract.ModeSimulation
	}
	if toMode == "" {
		toMode = contract.ModeRehearsal
	}
	return contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        fromMode,
		ToMode:          toMode,
		Reason:          "testkit mode transition",
		Timestamp:       "2026-12-17T12:00:00Z",
		CorrelationID:   new("corr-001"),
	}
}

// NewResourceBudget returns a valid resource budget fixture.
func NewResourceBudget() contract.ResourceBudget {
	return contract.ResourceBudget{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		ResourceID:      "resource://testkit/compute",
		Kind:            contract.ResourceKindCompute,
		Budget:          100,
		Usage:           25,
		Unit:            new("percent"),
		Priority:        new("normal"),
		UpdatedAt:       "2026-12-17T12:00:00Z",
	}
}

// NewLinkState returns a valid link state fixture; default is connected.
func NewLinkState(state string) contract.LinkState {
	if state == "" {
		state = contract.LinkStateConnected
	}
	return contract.LinkState{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		LinkState:        state,
		ContactWindowRef: new("link://contact/window-01"),
		StoreForward:     true,
		OfflineCapable:   new(true),
		UpdatedAt:        new("2026-12-17T12:00:00Z"),
	}
}

// NewTimebase returns a valid timebase fixture.
func NewTimebase() contract.Timebase {
	return contract.Timebase{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		TimebaseID:      contract.DefaultTimebaseID,
		Monotonic:       true,
		Timestamp:       "2026-12-17T12:00:00Z",
		Freshness:       new("5s"),
		ValidityWindow:  new("60s"),
	}
}

// NewTrustEvidence returns a valid trust evidence fixture; default status is
// valid.
func NewTrustEvidence(status string) contract.TrustEvidence {
	if status == "" {
		status = contract.CredentialStatusValid
	}
	evidence := contract.TrustEvidence{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		EvidenceID:       "trust://testkit/001",
		IdentityRef:      "identity://testkit/adaptor",
		AttestationRef:   new("attestation://testkit/adaptor"),
		CredentialStatus: status,
		Quarantined:      false,
		Provenance: contract.TrustEvidenceProvenance{
			Source:     "testkit-trust",
			Version:    new("1.0.0"),
			Confidence: new(0.95),
		},
	}
	if status == contract.CredentialStatusRevoked {
		evidence.RevocationRef = new("revocation://testkit/001")
	}
	return evidence
}

// NewAuditEvent returns a valid audit event fixture.
func NewAuditEvent(eventType string) contract.AuditEvent {
	if eventType == "" {
		eventType = "audit_command"
	}
	return contract.AuditEvent{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuditID:         "audit-001",
		EventType:       eventType,
		Actor:           "testkit-agent",
		EndpointID:      "testkit-adaptor",
		ServiceID:       new("platform.action.move"),
		CorrelationID:   "corr-001",
		OperationID:     new("op-001"),
		Mode:            contract.ModeSimulation,
		Visibility:      contract.VisibilityEvaluator,
		Provenance:      contract.AuditEventProvenance{Source: "testkit-adaptor", Version: new("1.0.0")},
		Timebase:        contract.DefaultTimebaseID,
		Timestamp:       "2026-12-17T12:00:00Z",
		Outcome:         "succeeded",
		Evidence:        map[string]any{"test": true},
	}
}

// NewEventEnvelope returns a valid evaluator-visible event fixture.
func NewEventEnvelope(eventType string) contract.EventEnvelope {
	return NewEventEnvelopeWithVisibility(eventType, contract.VisibilityEvaluator)
}

// NewAgentEventEnvelope returns a valid agent-visible event fixture.
func NewAgentEventEnvelope(eventType string) contract.EventEnvelope {
	return NewEventEnvelopeWithVisibility(eventType, contract.VisibilityAgent)
}

// NewEventEnvelopeWithVisibility returns a valid event fixture with explicit
// visibility.
func NewEventEnvelopeWithVisibility(eventType, visibility string) contract.EventEnvelope {
	if eventType == "" {
		eventType = "interaction"
	}
	return contract.EventEnvelope{
		EventID:         "evt-001",
		Timestamp:       "2026-12-17T12:00:00Z",
		EventType:       eventType,
		AgentID:         "testkit-agent",
		AdaptorID:       "testkit-adaptor",
		Mode:            contract.ModeSimulation,
		Severity:        "info",
		Visibility:      visibility,
		Payload:         map[string]any{"test": true},
		Provenance:      contract.EventEnvelopeProvenance{Source: "testkit-adaptor"},
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
}
