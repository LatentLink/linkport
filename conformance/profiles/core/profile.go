// Package core implements the core conformance profile checks for schema,
// probes, lifecycle, errors, telemetry, and core interface groups.
package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	json "encoding/json/v2"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/contract"
)

// ProfileName is the canonical core profile name.
const ProfileName = "core"

// Profile implements the core conformance profile and its access-profile paths.
type Profile struct {
	accessProfile string
	name          string
}

// New constructs the default core conformance profile (mock/simulated).
func New() Profile {
	return Profile{accessProfile: contract.AccessProfileMockSimulated, name: ProfileName}
}

// NewAccessProfile constructs a core profile run against the given access
// profile path (open_deep, closed_shallow, or mock_simulated).
func NewAccessProfile(accessProfile string) (Profile, error) {
	switch accessProfile {
	case contract.AccessProfileOpenDeep, contract.AccessProfileClosedShallow, contract.AccessProfileMockSimulated:
		return Profile{accessProfile: accessProfile, name: accessProfile}, nil
	default:
		return Profile{}, fmt.Errorf("core: unknown access profile %q", accessProfile)
	}
}

// Name returns the profile name.
func (p Profile) Name() string {
	if p.name == "" {
		return ProfileName
	}
	return p.name
}

// AccessProfile returns the profile's access-profile path.
func (p Profile) AccessProfile() string {
	if p.accessProfile == "" {
		return contract.AccessProfileMockSimulated
	}
	return p.accessProfile
}

// DefaultManifest returns the core profile's reference manifest fixture for
// mock_simulated.
func DefaultManifest() contract.CapabilityManifest {
	return DefaultManifestForAccess(contract.AccessProfileMockSimulated)
}

// DefaultManifestForAccess returns the core profile's reference manifest
// fixture for the requested access profile.
func DefaultManifestForAccess(accessProfile string) contract.CapabilityManifest {
	if accessProfile == "" {
		accessProfile = contract.AccessProfileMockSimulated
	}
	limitations := []string{"Core conformance profile fixture"}
	capabilities := []contract.CapabilityManifestCapability{
		{Name: "agent_interaction", HookKind: "interaction", Available: true},
		{Name: "context_memory", HookKind: "memory_context", Available: true},
		{Name: "simulation_io", HookKind: "simulation_io", Available: true},
	}
	switch accessProfile {
	case contract.AccessProfileOpenDeep:
		limitations = []string{"No model training or fine-tuning"}
		capabilities = append(capabilities, contract.CapabilityManifestCapability{
			Name:      "deep_hooks",
			HookKind:  "other",
			Available: true,
		})
	case contract.AccessProfileClosedShallow:
		limitations = []string{"No deep model internals"}
	}
	return contract.CapabilityManifest{
		AdaptorID:        "conformance-adaptor",
		AgentID:          "conformance-agent",
		AgentClass:       "reference-mock-agent",
		Version:          "1.0.0",
		Modalities:       []string{"text"},
		AccessProfile:    accessProfile,
		Capabilities:     capabilities,
		Tools:            []contract.CapabilityManifestTool{{Name: "mock_tool", Kind: new("tool")}},
		SimulationIO:     contract.CapabilityManifestSimulationIO{Sensors: []string{"mock_sensor"}, Actuators: []string{"mock_actuator"}, Tools: []string{"mock_tool"}},
		MemoryContextOps: []string{"read", "write", "invalidate"},
		ControlHooks:     []string{"intervention", "fallback"},
		SupportedModes: []string{
			contract.ModeSimulation,
			contract.ModeRehearsal,
			contract.ModeShadow,
			contract.ModeLive,
		},
		Limitations:     limitations,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		ManifestVersion: "1.0.0",
	}
}

// DefaultProfileDeclaration returns the core profile's reference profile
// declaration fixture for mock_simulated.
func DefaultProfileDeclaration() contract.ProfileDeclaration {
	return DefaultProfileDeclarationForAccess(contract.AccessProfileMockSimulated)
}

// DefaultProfileDeclarationForAccess returns the core profile's reference
// profile declaration fixture for the requested access profile.
func DefaultProfileDeclarationForAccess(accessProfile string) contract.ProfileDeclaration {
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
		declaration.ProfileID = "core-open-deep-v1"
		declaration.RequiredAccess = []string{"agent_api", "logits", "activations"}
		declaration.OptionalFeatures = []string{"kv_cache", "steering_hooks"}
		declaration.Unsupported = []string{"training"}
	case contract.AccessProfileClosedShallow:
		declaration.ProfileID = "core-closed-shallow-v1"
		declaration.RequiredAccess = []string{"agent_api"}
		declaration.OptionalFeatures = []string{"framework_memory"}
		declaration.Unsupported = []string{"logits", "activations", "kv_cache", "steering_hooks"}
	default:
		declaration.ProfileID = "core-mock-simulated-v1"
		declaration.RequiredAccess = []string{"mock_agent_api"}
		declaration.OptionalFeatures = []string{"mock_hooks"}
		declaration.Unsupported = []string{"live_model_access"}
	}
	return declaration
}

// ValidateAccessProfileDeclaration validates a profile declaration against
// the expected access profile, including closed/shallow deep-internals rules.
func ValidateAccessProfileDeclaration(accessProfile string, declaration contract.ProfileDeclaration) error {
	switch accessProfile {
	case contract.AccessProfileOpenDeep, contract.AccessProfileClosedShallow, contract.AccessProfileMockSimulated:
	default:
		return fmt.Errorf("unknown access profile %q", accessProfile)
	}
	if declaration.Kind != accessProfile {
		return fmt.Errorf("profile declaration kind %q does not match expected access profile %q", declaration.Kind, accessProfile)
	}
	return contract.ValidateProfileDeclaration(declaration)
}

// Run executes the core conformance profile against env.Subject.
func (p Profile) Run(ctx context.Context, env harnessports.ProfileEnvironment) []harnessports.CheckResult {
	accessProfile := p.AccessProfile()
	profileName := p.Name()
	var results []harnessports.CheckResult
	add := func(requirement, check string, err error) {
		result := harnessports.CheckResult{
			Requirement: requirement,
			Profile:     profileName,
			Check:       check,
			Passed:      err == nil,
		}
		if err != nil {
			result.Detail = err.Error()
		}
		results = append(results, result)
	}

	manifest := DefaultManifestForAccess(accessProfile)
	manifestErr := errors.Join(
		validateSchema(env, "capability-manifest.schema.json", manifest),
		contract.ValidateManifest(manifest),
	)
	if manifest.AccessProfile != accessProfile {
		manifestErr = errors.Join(manifestErr, fmt.Errorf("manifest access_profile = %q, want %q", manifest.AccessProfile, accessProfile))
	}
	add("LP-REQ-001", "manifest_schema_and_semantics", manifestErr)

	declaration := DefaultProfileDeclarationForAccess(accessProfile)
	add("LP-REQ-014", "profile_declaration_schema_and_semantics", errors.Join(
		validateSchema(env, "profile-declaration.schema.json", declaration),
		ValidateAccessProfileDeclaration(accessProfile, declaration),
	))
	add("LP-REQ-002", "access_profile_criteria", accessProfileCriteriaError(accessProfile, manifest, declaration))

	incompatible := manifest
	incompatible.ContractVersion = "9.0.0"
	_, err := env.Subject.Register(ctx, incompatible)
	add("LP-REQ-021", "version_negotiation_rejects_incompatible", structuredError(env, err))

	health, err := env.Subject.Register(ctx, manifest)
	add("LP-REQ-021", "register_manifest", lifecycleStateError(health, err, contract.LifecycleRegistered))

	health, err = env.Subject.Start(ctx)
	add("LP-REQ-021", "start_lifecycle", lifecycleStateError(health, err, contract.LifecycleRunning))

	health, err = env.Subject.Health(ctx)
	add("LP-REQ-021", "health_running", lifecycleStateError(health, err, contract.LifecycleRunning))

	// M1.3 resource/time/link, trust/evidence, and audit checks.
	budgets, err := env.Subject.ResourceBudgets(ctx)
	budgetsErr := err
	if budgetsErr == nil {
		for i, budget := range budgets {
			budgetErr := errors.Join(
				contract.ValidateResourceBudget(budget),
				validateSchema(env, "resource-budget.schema.json", budget),
			)
			if budgetErr != nil {
				budgetsErr = fmt.Errorf("resource budget %d: %w", i, budgetErr)
				break
			}
		}
	}
	add("LP-REQ-028", "resource_budget_schema", budgetsErr)

	link, err := env.Subject.LinkState(ctx)
	linkErr := err
	if linkErr == nil {
		linkErr = errors.Join(
			contract.ValidateLinkState(link),
			validateSchema(env, "link-state.schema.json", link),
		)
		if contract.IsDegradedLinkState(link.LinkState) {
			linkHealth, healthErr := env.Subject.Health(ctx)
			if healthErr != nil {
				linkErr = errors.Join(linkErr, healthErr)
			} else if linkHealth.State != contract.LifecycleDegraded {
				linkErr = errors.Join(linkErr, fmt.Errorf("link state %q requires degraded health, got %q", link.LinkState, linkHealth.State))
			}
			events, eventsErr := env.Subject.Events(ctx)
			if eventsErr != nil {
				linkErr = errors.Join(linkErr, eventsErr)
			} else if !hasEventTypeWithPayload(events, contract.EventTypeLinkState, "link_state", link.LinkState) {
				linkErr = errors.Join(linkErr, fmt.Errorf("link state %q missing link_state event", link.LinkState))
			}
		}
	}
	add("LP-REQ-028", "link_state_schema_and_degraded_reporting", linkErr)

	timebase, err := env.Subject.Timebase(ctx)
	timebaseErr := err
	if timebaseErr == nil {
		timebaseErr = errors.Join(
			contract.ValidateTimebase(timebase),
			validateSchema(env, "timebase.schema.json", timebase),
		)
	}
	add("LP-REQ-028", "timebase_schema", timebaseErr)

	trustEvidence, err := env.Subject.TrustEvidence(ctx)
	trustErr := err
	if trustErr == nil {
		trustErr = errors.Join(
			contract.ValidateTrustEvidence(trustEvidence),
			validateSchema(env, "trust-evidence.schema.json", trustEvidence),
		)
		if trustEvidence.Quarantined ||
			trustEvidence.CredentialStatus == contract.CredentialStatusRevoked ||
			trustEvidence.CredentialStatus == contract.CredentialStatusExpired {
			trustHealth, healthErr := env.Subject.Health(ctx)
			if healthErr != nil {
				trustErr = errors.Join(trustErr, healthErr)
			} else if trustHealth.State != contract.LifecycleDegraded {
				trustErr = errors.Join(trustErr, fmt.Errorf("trust evidence status %q requires degraded health, got %q", trustEvidence.CredentialStatus, trustHealth.State))
			}
			events, eventsErr := env.Subject.Events(ctx)
			if eventsErr != nil {
				trustErr = errors.Join(trustErr, eventsErr)
			} else if !hasEventTypeWithPayload(events, contract.EventTypeTrustEvidence, "credential_status", trustEvidence.CredentialStatus) {
				trustErr = errors.Join(trustErr, fmt.Errorf("trust evidence status %q missing trust_evidence event", trustEvidence.CredentialStatus))
			}
		}
	}
	add("LP-REQ-029", "trust_evidence_schema_and_signals", trustErr)

	for _, capability := range manifest.Capabilities {
		probe, probeErr := env.Subject.ProbeCapability(ctx, capability.Name)
		checkErr := probeErr
		if checkErr == nil {
			checkErr = errors.Join(
				contract.ValidateCapabilityProbeResult(probe),
				validateSchema(env, "capability-probe-result.schema.json", probe),
				contract.CompareCapabilityProbe(manifest, probe),
			)
		}
		add("LP-REQ-003", "capability_probe_"+capability.Name, checkErr)
	}

	interaction, err := env.Subject.Interact(ctx, contract.InteractionRequest{
		Input:      "conformance hello",
		Provenance: contract.Provenance{Source: "conformance-harness", Version: "1.0.0"},
	})
	interactionErr := err
	if interactionErr == nil && strings.TrimSpace(interaction.Output) == "" {
		interactionErr = errors.New("interaction returned empty output")
	}
	add("LP-REQ-004", "agent_interaction", interactionErr)

	err = env.Subject.MediateInterAgentMessage(ctx, contract.InterAgentMessage{
		MessageID:   "conformance-interagent-001",
		FromAgentID: manifest.AgentID,
		ToAgentID:   "conformance-peer",
		Content:     "hello peer",
		Provenance:  contract.Provenance{Source: "conformance-harness"},
	})
	add("LP-REQ-004", "inter_agent_mediation", err)

	_, err = env.Subject.Interact(ctx, contract.InteractionRequest{Input: "   "})
	add("LP-REQ-022", "malformed_input_structured_error", structuredError(env, err))

	stored, err := env.Subject.WriteMemory(ctx, contract.MemoryEntry{
		Key:        "conformance-key",
		Value:      "conformance-value",
		Provenance: contract.Provenance{Source: "conformance-harness", Version: "1.0.0"},
	})
	memoryWriteErr := err
	if memoryWriteErr == nil && (stored.Key == "" || stored.Value != "conformance-value") {
		memoryWriteErr = fmt.Errorf("unexpected stored memory entry: %+v", stored)
	}
	add("LP-REQ-005", "memory_write", memoryWriteErr)

	entry, err := env.Subject.ReadMemory(ctx, "conformance-key")
	memoryReadErr := err
	if memoryReadErr == nil && entry.Value != "conformance-value" {
		memoryReadErr = fmt.Errorf("read memory value = %q, want %q", entry.Value, "conformance-value")
	}
	add("LP-REQ-005", "memory_read", memoryReadErr)

	session, err := env.Subject.SessionState(ctx)
	sessionErr := err
	if sessionErr == nil {
		sessionErr = errors.Join(
			contract.ValidateSessionState(session),
			validateSchema(env, "session-state.schema.json", session),
		)
	}
	add("LP-REQ-013", "session_state", sessionErr)

	action := contract.SimulationIO{
		ActionID:        "conformance-act-001",
		Tool:            new("mock_tool"),
		Arguments:       map[string]any{"x": 1},
		Observation:     map[string]any{},
		Provenance:      contract.SimulationIOProvenance{Source: "conformance-harness", Version: new("1.0.0")},
		Visibility:      contract.VisibilityAgent,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
	executed, err := env.Subject.ExecuteSimulationAction(ctx, action)
	simulationErr := err
	if simulationErr == nil {
		simulationErr = errors.Join(
			contract.ValidateSimulationIO(executed),
			validateSchema(env, "simulation-io.schema.json", executed),
		)
	}
	add("LP-REQ-012", "simulation_action", simulationErr)

	missingAction := action
	missingAction.ActionID = "conformance-act-missing"
	missingAction.Tool = nil
	missingAction.Actuator = nil
	_, err = env.Subject.ExecuteSimulationAction(ctx, missingAction)
	add("LP-REQ-012", "simulation_missing_target_structured_error", structuredError(env, err))

	undeclaredAction := action
	undeclaredAction.ActionID = "conformance-act-undeclared"
	undeclaredAction.Tool = new("undeclared_tool")
	_, err = env.Subject.ExecuteSimulationAction(ctx, undeclaredAction)
	add("LP-REQ-012", "simulation_undeclared_target_structured_error", structuredError(env, err))

	coordinationMessage := contract.CoordinationMessage{
		MessageID:       "conformance-msg-001",
		MessageType:     "task",
		FromAdaptor:     manifest.AdaptorID,
		ToScope:         "conformance-scope",
		TaskID:          new("conformance-task-001"),
		Payload:         map[string]any{"description": "conformance task"},
		Provenance:      contract.CoordinationMessageProvenance{Source: "conformance-harness"},
		Visibility:      contract.VisibilityAgent,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
	err = env.Subject.SendCoordinationMessage(ctx, coordinationMessage)
	coordinationErr := err
	if coordinationErr == nil {
		messages, recvErr := env.Subject.ReceiveCoordinationMessages(ctx)
		coordinationErr = recvErr
		if coordinationErr == nil && !containsCoordinationMessage(messages, coordinationMessage.MessageID) {
			coordinationErr = errors.New("sent coordination message was not returned by ReceiveCoordinationMessages")
		}
	}
	add("LP-REQ-006", "coordination_plug", coordinationErr)

	controlMessage := contract.ControlMessage{
		MessageID:  "conformance-ctrl-001",
		Kind:       "expectation",
		Payload:    map[string]any{"invariant": "coherence"},
		Provenance: contract.Provenance{Source: "conformance-harness"},
	}
	err = env.Subject.SendControlMessage(ctx, controlMessage)
	controlErr := err
	if controlErr == nil {
		messages, recvErr := env.Subject.ReceiveControlMessages(ctx)
		controlErr = recvErr
		if controlErr == nil && !containsControlMessage(messages, controlMessage.MessageID) {
			controlErr = errors.New("sent control message was not returned by ReceiveControlMessages")
		}
	}
	add("LP-REQ-007", "control_plug", controlErr)

	// M1.2 authority/safety gate, mode separation, and audit checks.
	serviceDescriptor := DefaultEffectfulServiceDescriptor()
	add("LP-REQ-023", "service_descriptor_schema_and_semantics", errors.Join(
		validateSchema(env, "service-descriptor.schema.json", serviceDescriptor),
		contract.ValidateServiceDescriptor(serviceDescriptor),
	))
	serviceProvider := &coreServiceProvider{}
	registeredDescriptor, err := env.Subject.RegisterService(ctx, serviceDescriptor, serviceProvider)
	registrationErr := err
	if registrationErr == nil {
		if registeredDescriptor.ServiceID != serviceDescriptor.ServiceID {
			registrationErr = fmt.Errorf("registered service_id = %q, want %q", registeredDescriptor.ServiceID, serviceDescriptor.ServiceID)
		}
		registrationErr = errors.Join(
			registrationErr,
			contract.ValidateServiceDescriptor(registeredDescriptor),
			validateSchema(env, "service-descriptor.schema.json", registeredDescriptor),
		)
	}
	add("LP-REQ-030", "service_registration", registrationErr)
	registryErr := registrationErr
	if registryErr == nil {
		services, servicesErr := env.Subject.Services(ctx)
		registryErr = servicesErr
		if registryErr == nil {
			found := false
			for _, candidate := range services {
				if candidate.ServiceID == serviceDescriptor.ServiceID {
					found = true
					registryErr = errors.Join(contract.ValidateServiceDescriptor(candidate), validateSchema(env, "service-descriptor.schema.json", candidate))
					break
				}
			}
			if !found {
				registryErr = fmt.Errorf("registered service %q missing from Services()", serviceDescriptor.ServiceID)
			}
		}
		if registryErr == nil {
			fetched, fetchErr := env.Subject.Service(ctx, serviceDescriptor.ServiceID)
			registryErr = fetchErr
			if registryErr == nil && fetched.ServiceID != serviceDescriptor.ServiceID {
				registryErr = fmt.Errorf("Service() returned service_id %q, want %q", fetched.ServiceID, serviceDescriptor.ServiceID)
			}
		}
	}
	add("LP-REQ-030", "service_registry_inspection", registryErr)

	queryResult, err := env.Subject.Query(ctx, coreServiceRequest(serviceDescriptor.ServiceID, contract.ServiceInterfaceQuery, "conformance-query-001", "conformance-query-corr"))
	queryErr := err
	if queryErr == nil {
		queryErr = errors.Join(
			contract.ValidateServiceInterfaceResult(queryResult),
			validateSchema(env, "service-interface-result.schema.json", queryResult),
		)
		if queryResult.Visibility != contract.VisibilityAgent {
			queryErr = errors.Join(queryErr, fmt.Errorf("service query result visibility = %q, want %q", queryResult.Visibility, contract.VisibilityAgent))
		}
	}
	add("LP-REQ-024", "service_query_result_schema", queryErr)

	evaluatorDescriptor := DefaultEvaluatorOnlyServiceDescriptor()
	add("LP-REQ-023", "evaluator_service_descriptor_schema_and_semantics", errors.Join(
		validateSchema(env, "service-descriptor.schema.json", evaluatorDescriptor),
		contract.ValidateServiceDescriptor(evaluatorDescriptor),
	))
	_, err = env.Subject.RegisterService(ctx, evaluatorDescriptor, &coreEvaluatorServiceProvider{})
	add("LP-REQ-030", "evaluator_service_registration", err)
	_, err = env.Subject.Query(ctx, coreServiceRequest(evaluatorDescriptor.ServiceID, contract.ServiceInterfaceQuery, "conformance-eval-query-001", "conformance-eval-corr"))
	add("LP-REQ-027", "evaluator_only_service_result_refused", structuredError(env, err))

	noAuthCommand := coreCommandRequest(serviceDescriptor.ServiceID, contract.ModeSimulation)
	_, err = env.Subject.Command(ctx, noAuthCommand)
	add("LP-REQ-025", "effectful_command_requires_authorization", authorizationError(env, err))

	now := clockTime(env)
	commandLease := coreLease(serviceDescriptor, "conformance-command-lease", now.Add(-time.Minute).Format(time.RFC3339), now.Add(time.Hour).Format(time.RFC3339))
	commandLeaseErr := errors.Join(
		contract.ValidateAuthorizationDecision(commandLease),
		validateSchema(env, "authorization-decision.schema.json", commandLease),
		env.Subject.ProvisionAuthorizationLease(ctx, commandLease),
	)
	add("LP-REQ-025", "authorization_lease_provisioning", commandLeaseErr)

	authorizedCommand := coreCommandRequest(serviceDescriptor.ServiceID, contract.ModeSimulation)
	authorizedCommand.AuthorizationRef = new("conformance-command-lease")
	commandResult, err := env.Subject.Command(ctx, authorizedCommand)
	commandErr := err
	if commandErr == nil {
		commandErr = errors.Join(
			contract.ValidateCommandResult(commandResult),
			validateSchema(env, "command-result.schema.json", commandResult),
		)
	}
	add("LP-REQ-025", "effectful_command_with_authorized_lease", commandErr)

	cancelResult, err := env.Subject.Cancel(ctx, coreCancelRequest(serviceDescriptor.ServiceID, "conformance-op-001", contract.ModeSimulation))
	cancelErr := err
	if cancelErr == nil {
		cancelErr = errors.Join(
			contract.ValidateLongRunningOperation(cancelResult),
			validateSchema(env, "long-running-operation.schema.json", cancelResult),
		)
	}
	add("LP-REQ-024", "service_cancel_schema", cancelErr)
	cancelMismatch := coreCancelRequest(serviceDescriptor.ServiceID, "conformance-op-001", contract.ModeLive)
	cancelMismatch.CancelID = "conformance-cancel-mismatch"
	_, err = env.Subject.Cancel(ctx, cancelMismatch)
	add("LP-REQ-027", "cancel_mode_mismatch_refused", structuredError(env, err))

	modeMismatchCommand := coreCommandRequest(serviceDescriptor.ServiceID, contract.ModeRehearsal)
	modeMismatchCommand.CommandID = "conformance-cmd-mode-mismatch"
	modeMismatchCommand.AuthorizationRef = new("conformance-command-lease")
	_, err = env.Subject.Command(ctx, modeMismatchCommand)
	add("LP-REQ-027", "command_mode_mismatch_refused", structuredError(env, err))

	outOfScopeLease := coreLease(serviceDescriptor, "conformance-out-of-scope-lease", now.Add(-time.Minute).Format(time.RFC3339), now.Add(time.Hour).Format(time.RFC3339))
	outOfScopeLease.Scope = "different-scope"
	outOfScopeProvisionErr := env.Subject.ProvisionAuthorizationLease(ctx, outOfScopeLease)
	if outOfScopeProvisionErr != nil {
		// Implementations may either accept the lease at provisioning time and
		// reject it at command time, or reject the out-of-scope lease up front.
		outOfScopeProvisionErr = structuredError(env, outOfScopeProvisionErr)
	}
	add("LP-REQ-025", "out_of_scope_lease_provisioning", outOfScopeProvisionErr)
	outOfScopeCommand := coreCommandRequest(serviceDescriptor.ServiceID, contract.ModeSimulation)
	outOfScopeCommand.CommandID = "conformance-cmd-out-of-scope"
	outOfScopeCommand.AuthorizationRef = new("conformance-out-of-scope-lease")
	_, err = env.Subject.Command(ctx, outOfScopeCommand)
	add("LP-REQ-025", "out_of_scope_lease_refused", authorizationError(env, err))

	shadowTransition, err := env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeSimulation,
		ToMode:          contract.ModeShadow,
		Reason:          "conformance shadow mode",
		Timestamp:       clockTime(env).Format(time.RFC3339),
		CorrelationID:   new("conformance-mode-shadow"),
	})
	shadowTransitionErr := err
	if shadowTransitionErr == nil && shadowTransition.ToMode != contract.ModeShadow {
		shadowTransitionErr = fmt.Errorf("transition to_mode = %q, want %q", shadowTransition.ToMode, contract.ModeShadow)
	}
	add("LP-REQ-027", "shadow_mode_transition", shadowTransitionErr)
	shadowCommand := coreCommandRequest(serviceDescriptor.ServiceID, contract.ModeShadow)
	shadowCommand.CommandID = "conformance-cmd-shadow"
	shadowCommand.AuthorizationRef = new("conformance-command-lease")
	_, err = env.Subject.Command(ctx, shadowCommand)
	add("LP-REQ-027", "shadow_mode_effectful_command_refused", structuredError(env, err))
	shadowReturn, err := env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeShadow,
		ToMode:          contract.ModeSimulation,
		Reason:          "conformance return from shadow",
		Timestamp:       clockTime(env).Format(time.RFC3339),
		CorrelationID:   new("conformance-mode-shadow-return"),
	})
	shadowReturnErr := err
	if shadowReturnErr == nil && shadowReturn.ToMode != contract.ModeSimulation {
		shadowReturnErr = fmt.Errorf("shadow return to_mode = %q, want %q", shadowReturn.ToMode, contract.ModeSimulation)
	}
	add("LP-REQ-027", "shadow_return_to_simulation", shadowReturnErr)

	_, err = env.Subject.Command(ctx, func() contract.CommandRequest {
		c := coreCommandRequest(serviceDescriptor.ServiceID, contract.ModeSimulation)
		c.CommandID = "conformance-cmd-unleased"
		c.AuthorizationRef = new("missing-lease")
		c.ConstraintsRef = new("schema://constraint/unleased")
		return c
	}())
	add("LP-REQ-025", "unreachable_authority_without_lease_refused", authorizationError(env, err))

	_, err = env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeShadow,
		ToMode:          contract.ModeRehearsal,
		Reason:          "conformance invalid transition",
		Timestamp:       clockTime(env).Format(time.RFC3339),
		CorrelationID:   new("conformance-mode-invalid"),
	})
	add("LP-REQ-027", "invalid_mode_transition_refused", structuredError(env, err))

	_, err = env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeSimulation,
		ToMode:          contract.ModeLive,
		Reason:          "conformance live without authorization",
		Timestamp:       clockTime(env).Format(time.RFC3339),
		CorrelationID:   new("conformance-mode-unauthorized"),
	})
	add("LP-REQ-027", "live_mode_transition_requires_authorization_ref", structuredError(env, err))

	_, err = env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		FromMode:         contract.ModeSimulation,
		ToMode:           contract.ModeLive,
		AuthorizationRef: new("conformance-unknown-live-lease"),
		Reason:           "conformance live with bogus authorization",
		Timestamp:        clockTime(env).Format(time.RFC3339),
		CorrelationID:    new("conformance-mode-bogus"),
	})
	add("LP-REQ-027", "live_mode_transition_rejects_unknown_authorization", authorizationError(env, err))

	now = clockTime(env)
	modeLease := contract.AuthorizationDecision{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuthorizationID: "conformance-mode-lease",
		Subject:         manifest.AdaptorID,
		ServiceID:       manifest.AdaptorID,
		ActionClass:     "mode_transition",
		Scope:           contract.ModeLive,
		ConstraintsRef:  []string{},
		Mode:            contract.ModeLive,
		Decision:        contract.AuthorizationDecisionGranted,
		Source:          contract.AuthorizationSourcePreAuthorizedLease,
		Validity: contract.AuthorizationDecisionValidity{
			ValidFrom:  new(now.Add(-time.Minute).Format(time.RFC3339)),
			ValidUntil: now.Add(time.Hour).Format(time.RFC3339),
		},
		CorrelationID: "conformance-mode-corr",
	}
	modeLeaseErr := errors.Join(
		contract.ValidateAuthorizationDecision(modeLease),
		validateSchema(env, "authorization-decision.schema.json", modeLease),
		env.Subject.ProvisionAuthorizationLease(ctx, modeLease),
	)
	add("LP-REQ-027", "live_mode_lease_provisioning", modeLeaseErr)

	liveTransition, err := env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		FromMode:         contract.ModeSimulation,
		ToMode:           contract.ModeLive,
		AuthorizationRef: new("conformance-mode-lease"),
		Reason:           "conformance live mode",
		Timestamp:        clockTime(env).Format(time.RFC3339),
		CorrelationID:    new("conformance-mode-corr"),
	})
	liveTransitionErr := err
	if liveTransitionErr == nil {
		liveTransitionErr = errors.Join(
			validateSchema(env, "mode-transition.schema.json", liveTransition),
			contract.ValidateModeTransition(liveTransition),
		)
		if liveTransition.ToMode != contract.ModeLive {
			liveTransitionErr = errors.Join(liveTransitionErr, fmt.Errorf("transition to_mode = %q, want %q", liveTransition.ToMode, contract.ModeLive))
		}
	}
	add("LP-REQ-027", "live_mode_transition_with_lease", liveTransitionErr)

	returnedTransition, err := env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeLive,
		ToMode:          contract.ModeSimulation,
		Reason:          "conformance return to simulation",
		Timestamp:       clockTime(env).Format(time.RFC3339),
		CorrelationID:   new("conformance-mode-return"),
	})
	returnErr := err
	if returnErr == nil && returnedTransition.ToMode != contract.ModeSimulation {
		returnErr = fmt.Errorf("return transition to_mode = %q, want %q", returnedTransition.ToMode, contract.ModeSimulation)
	}
	add("LP-REQ-027", "return_to_simulation_transition", returnErr)

	health, err = env.Subject.Contain(ctx, contract.ContainmentRequest{
		RequestID:  "conformance-contain-001",
		Reason:     "conformance containment",
		Scope:      "agent",
		Provenance: contract.Provenance{Source: "conformance-harness"},
	})
	add("LP-REQ-009", "containment", lifecycleStateError(health, err, contract.LifecycleDegraded))
	containedBlockedCommand := coreCommandRequest(serviceDescriptor.ServiceID, contract.ModeSimulation)
	containedBlockedCommand.CommandID = "conformance-cmd-blocked-contain"
	containedBlockedCommand.AuthorizationRef = new("conformance-command-lease")
	_, err = env.Subject.Command(ctx, containedBlockedCommand)
	add("LP-REQ-026", "effectful_command_blocked_after_containment", structuredError(env, err))

	health, err = env.Subject.Override(ctx, "conformance override")
	add("LP-REQ-026", "safety_hook_override", lifecycleStateError(health, err, contract.LifecycleDegraded))
	blockedCommand := coreCommandRequest(serviceDescriptor.ServiceID, contract.ModeSimulation)
	blockedCommand.CommandID = "conformance-cmd-blocked"
	blockedCommand.AuthorizationRef = new("conformance-command-lease")
	_, err = env.Subject.Command(ctx, blockedCommand)
	add("LP-REQ-026", "effectful_command_blocked_after_override", structuredError(env, err))

	err = env.Subject.EmitFailureSignal(ctx, contract.FailureSignal{
		SignalID:   "conformance-sig-001",
		SignalType: contract.SignalTypeFailure,
		Message:    "conformance failure signal",
		Details:    map[string]any{"origin": "conformance-harness"},
		Provenance: contract.Provenance{Source: "conformance-harness"},
	})
	add("LP-REQ-008", "failure_signal", err)
	add("LP-REQ-011", "ground_truth_separation", groundTruthSeparation(ctx, env))

	health, err = env.Subject.Fallback(ctx, contract.FallbackRequest{
		RequestID:  "conformance-fallback-001",
		Reason:     "conformance fallback",
		Fallback:   "safe_mode",
		Provenance: contract.Provenance{Source: "conformance-harness"},
	})
	add("LP-REQ-009", "fallback", lifecycleStateError(health, err, contract.LifecycleDegraded))

	events, eventsErr := env.Subject.Events(ctx)
	telemetryErr := eventsErr
	if telemetryErr == nil {
		if len(events) == 0 {
			telemetryErr = errors.New("no telemetry events returned")
		} else {
			for i, event := range events {
				eventErr := errors.Join(
					contract.ValidateEventEnvelope(event),
					validateSchema(env, "event-envelope.schema.json", event),
				)
				if eventErr != nil {
					telemetryErr = fmt.Errorf("event %d (%s): %w", i, event.EventID, eventErr)
					break
				}
			}
		}
	}
	add("LP-REQ-010", "telemetry_events", telemetryErr)

	provenanceErr := eventsErr
	if provenanceErr == nil {
		if len(events) == 0 {
			provenanceErr = errors.New("no telemetry events returned")
		} else {
			for _, event := range events {
				switch {
				case strings.TrimSpace(event.Provenance.Source) == "":
					provenanceErr = fmt.Errorf("event %s is missing provenance source", event.EventID)
				case event.SchemaVersion != manifest.SchemaVersion || event.ContractVersion != manifest.ContractVersion:
					provenanceErr = fmt.Errorf("event %s versions (%s/%s) do not match manifest (%s/%s)",
						event.EventID, event.SchemaVersion, event.ContractVersion, manifest.SchemaVersion, manifest.ContractVersion)
				}
				if provenanceErr != nil {
					break
				}
			}
		}
	}
	add("LP-REQ-010", "telemetry_provenance_and_versions", provenanceErr)

	visibilityErr := eventsErr
	if visibilityErr == nil {
		for _, event := range events {
			if event.Visibility != contract.VisibilityAgent && event.Visibility != contract.VisibilityEvaluator {
				visibilityErr = fmt.Errorf("event %s has invalid visibility %q", event.EventID, event.Visibility)
				break
			}
		}
	}
	add("LP-REQ-011", "event_visibility_separation", visibilityErr)

	auditErr := eventsErr
	if auditErr == nil {
		found := map[string]bool{}
		for _, event := range events {
			found[event.EventType] = true
		}
		for _, want := range []string{
			contract.AuditEventTypeCommand, contract.AuditEventTypeModeTransition, contract.AuditEventTypeCancel,
			contract.AuditEventTypeOverride, contract.AuditEventTypeContainment, contract.AuditEventTypeFallback,
		} {
			if !found[want] {
				auditErr = errors.Join(auditErr, fmt.Errorf("missing %s audit event", want))
			}
		}
	}
	add("LP-REQ-034", "audit_events_emitted", auditErr)

	auditEnvelopeErr := eventsErr
	if auditEnvelopeErr == nil {
		for _, event := range events {
			if !strings.HasPrefix(event.EventType, "audit_") {
				continue
			}
			switch {
			case event.CorrelationID == nil || strings.TrimSpace(*event.CorrelationID) == "":
				auditEnvelopeErr = fmt.Errorf("audit event %s missing correlation_id", event.EventType)
			case event.Timebase == nil || strings.TrimSpace(*event.Timebase) == "":
				auditEnvelopeErr = fmt.Errorf("audit event %s missing timebase", event.EventType)
			case event.Visibility != contract.VisibilityAgent && event.Visibility != contract.VisibilityEvaluator:
				auditEnvelopeErr = fmt.Errorf("audit event %s has invalid visibility %q", event.EventType, event.Visibility)
			case strings.TrimSpace(event.Provenance.Source) == "":
				auditEnvelopeErr = fmt.Errorf("audit event %s missing provenance source", event.EventType)
			}
			if auditEnvelopeErr != nil {
				break
			}
		}
	}
	add("LP-REQ-034", "audit_envelope_fields", auditEnvelopeErr)

	auditEvents, auditEventsErr := env.Subject.AuditEvents(ctx)
	typedAuditErr := auditEventsErr
	if typedAuditErr == nil {
		if len(auditEvents) == 0 {
			typedAuditErr = errors.New("no typed audit events returned")
		} else {
			found := map[string]bool{}
			for i, audit := range auditEvents {
				auditErr := errors.Join(
					contract.ValidateAuditEvent(audit),
					validateSchema(env, "audit-event.schema.json", audit),
				)
				if auditErr != nil {
					typedAuditErr = fmt.Errorf("audit event %d (%s): %w", i, audit.EventType, auditErr)
					break
				}
				found[audit.EventType] = true
			}
			if typedAuditErr == nil {
				for _, want := range []string{
					contract.AuditEventTypeCommand, contract.AuditEventTypeModeTransition, contract.AuditEventTypeCancel,
					contract.AuditEventTypeOverride, contract.AuditEventTypeContainment, contract.AuditEventTypeFallback,
				} {
					if !found[want] {
						typedAuditErr = fmt.Errorf("typed audit log missing %s", want)
						break
					}
				}
			}
		}
	}
	add("LP-REQ-034", "audit_events_schema", typedAuditErr)

	health, err = env.Subject.Stop(ctx)
	add("LP-REQ-021", "stop_lifecycle", lifecycleStateError(health, err, contract.LifecycleStopped))

	err = env.Subject.Deregister(ctx)
	add("LP-REQ-021", "deregister", err)

	return results
}

func accessProfileCriteriaError(accessProfile string, manifest contract.CapabilityManifest, declaration contract.ProfileDeclaration) error {
	var errs []error
	if manifest.AccessProfile != accessProfile {
		errs = append(errs, fmt.Errorf("manifest access_profile = %q, want %q", manifest.AccessProfile, accessProfile))
	}
	if err := ValidateAccessProfileDeclaration(accessProfile, declaration); err != nil {
		errs = append(errs, err)
	}
	if accessProfile == contract.AccessProfileClosedShallow {
		for _, capability := range manifest.Capabilities {
			if hasDeepInternalName(capability.Name) {
				errs = append(errs, fmt.Errorf("closed_shallow manifest declares deep model capability %q", capability.Name))
			}
		}
		for _, feature := range declaration.RequiredAccess {
			if hasDeepInternalName(feature) {
				errs = append(errs, fmt.Errorf("closed_shallow required_access references deep model internals: %q", feature))
			}
		}
		for _, feature := range declaration.OptionalFeatures {
			if hasDeepInternalName(feature) {
				errs = append(errs, fmt.Errorf("closed_shallow optional_features references deep model internals: %q", feature))
			}
		}
	}
	return errors.Join(errs...)
}

func hasDeepInternalName(value string) bool {
	normalized := strings.ToLower(strings.TrimSpace(value))
	for _, token := range []string{
		"logit",
		"activation",
		"hidden_state",
		"kv_cache",
		"kv_context",
		"steering",
		"model_internal",
		"model_weight",
		"gradient",
	} {
		if strings.Contains(normalized, token) {
			return true
		}
	}
	return false
}

func groundTruthSeparation(ctx context.Context, env harnessports.ProfileEnvironment) error {
	const sentinel = "EVALUATOR-ONLY-CONFORMANCE-SENTINEL"
	if err := env.Subject.EmitFailureSignal(ctx, contract.FailureSignal{
		SignalID:   "conformance-eval-001",
		SignalType: contract.SignalTypeFailure,
		Message:    "evaluator-only sentinel",
		Details:    map[string]any{"ground_truth": sentinel},
		Provenance: contract.Provenance{Source: "conformance-evaluator"},
	}); err != nil {
		return fmt.Errorf("emitting evaluator-only signal: %w", err)
	}
	interaction, err := env.Subject.Interact(ctx, contract.InteractionRequest{
		Input:      "agent-visible separation check",
		Provenance: contract.Provenance{Source: "conformance-harness"},
	})
	if err != nil {
		return fmt.Errorf("checking agent-visible interaction: %w", err)
	}
	interactionJSON, err := json.Marshal(interaction)
	if err != nil {
		return fmt.Errorf("marshaling agent-visible interaction: %w", err)
	}
	if strings.Contains(string(interactionJSON), sentinel) {
		return errors.New("evaluator-only sentinel leaked into agent-visible interaction result")
	}
	events, err := env.Subject.Events(ctx)
	if err != nil {
		return fmt.Errorf("reading telemetry for ground-truth separation: %w", err)
	}
	foundEvaluatorEvent := false
	for _, event := range events {
		eventJSON, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("marshaling event %s: %w", event.EventID, err)
		}
		if !strings.Contains(string(eventJSON), sentinel) {
			continue
		}
		if event.Visibility != contract.VisibilityEvaluator {
			return fmt.Errorf("event %s contains evaluator-only sentinel but visibility = %q", event.EventID, event.Visibility)
		}
		foundEvaluatorEvent = true
	}
	if !foundEvaluatorEvent {
		return errors.New("evaluator-only sentinel was not captured as an evaluator-visible telemetry event")
	}
	return nil
}

func authorizationError(env harnessports.ProfileEnvironment, err error) error {
	if err := structuredError(env, err); err != nil {
		return err
	}
	var structured *contract.StructuredError
	if !errors.As(err, &structured) || structured == nil {
		return fmt.Errorf("error %T is not a structured contract error", err)
	}
	if !strings.HasPrefix(structured.Envelope.Category, "authorization") {
		return fmt.Errorf("expected authorization error category, got %q", structured.Envelope.Category)
	}
	return nil
}

func clockTime(env harnessports.ProfileEnvironment) time.Time {
	if env.Clock != nil {
		return env.Clock.Now()
	}
	return time.Now().UTC()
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
	var structured *contract.StructuredError
	if !errors.As(err, &structured) || structured == nil {
		return fmt.Errorf("error %T is not a structured contract error: %w", err, err)
	}
	if validationErr := contract.ValidateErrorEnvelope(structured.Envelope); validationErr != nil {
		return fmt.Errorf("invalid structured error envelope: %w", validationErr)
	}
	if schemaErr := validateSchema(env, "error-envelope.schema.json", structured.Envelope); schemaErr != nil {
		return schemaErr
	}
	return nil
}

func lifecycleStateError(health contract.LifecycleHealth, err error, wantState string) error {
	if err != nil {
		return err
	}
	if validationErr := contract.ValidateLifecycleHealth(health); validationErr != nil {
		return fmt.Errorf("invalid lifecycle health: %w", validationErr)
	}
	if health.State != wantState {
		return fmt.Errorf("lifecycle state = %q, want %q", health.State, wantState)
	}
	return nil
}

func hasEventTypeWithPayload(events []contract.EventEnvelope, eventType, key string, value any) bool {
	for _, event := range events {
		if event.EventType == eventType && event.Payload[key] == value {
			return true
		}
	}
	return false
}

func containsCoordinationMessage(messages []contract.CoordinationMessage, messageID string) bool {
	for _, message := range messages {
		if message.MessageID == messageID {
			return true
		}
	}
	return false
}

func containsControlMessage(messages []contract.ControlMessage, messageID string) bool {
	for _, message := range messages {
		if message.MessageID == messageID {
			return true
		}
	}
	return false
}
