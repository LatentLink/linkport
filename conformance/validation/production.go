package validation

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	json "encoding/json/v2"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/conformance/profiles/core"
	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/domainprofiles"
	"github.com/LatentLink/linkport/domainprofiles/air"
	"github.com/LatentLink/linkport/domainprofiles/effects"
	"github.com/LatentLink/linkport/domainprofiles/generic"
	"github.com/LatentLink/linkport/domainprofiles/land"
	"github.com/LatentLink/linkport/domainprofiles/logistics"
	"github.com/LatentLink/linkport/domainprofiles/sea"
	"github.com/LatentLink/linkport/domainprofiles/space"
)

type productionMetrics struct {
	authorizationRefusals    int
	authorizedCommands       int
	modeTransitions          int
	effectfulCommandsBlocked int
	containmentEvents        int
	cancelSafetyActions      int
	auditEventsObserved      int
	domainPacksValidated     int
}

func (m *productionMetrics) list() []harnessports.Metric {
	return []harnessports.Metric{
		{
			Name:        "authorization_refusals",
			Value:       float64(m.authorizationRefusals),
			Unit:        "commands",
			Description: "Unauthorized effectful commands refused with structured errors and zero provider dispatch.",
		},
		{
			Name:        "authorized_commands",
			Value:       float64(m.authorizedCommands),
			Unit:        "commands",
			Description: "Lease-authorized effectful commands executed through the production-assurance scenario.",
		},
		{
			Name:        "mode_transitions",
			Value:       float64(m.modeTransitions),
			Unit:        "transitions",
			Description: "Simulation/shadow transitions exercised with effectful refusal in shadow mode (audit evidence checked separately).",
		},
		{
			Name:        "effectful_commands_blocked",
			Value:       float64(m.effectfulCommandsBlocked),
			Unit:        "commands",
			Description: "Effectful commands refused after containment latching.",
		},
		{
			Name:        "containment_events",
			Value:       float64(m.containmentEvents),
			Unit:        "events",
			Description: "Containment hooks producing degraded health and audited containment evidence.",
		},
		{
			Name:        "cancel_safety_actions",
			Value:       float64(m.cancelSafetyActions),
			Unit:        "actions",
			Description: "Cancellation safety actions completed after containment without an authorization reference.",
		},
		{
			Name:        "audit_events_observed",
			Value:       float64(m.auditEventsObserved),
			Unit:        "events",
			Description: "Validated typed audit events observed during the production-assurance scenario.",
		},
		{
			Name:        "domain_packs_validated",
			Value:       float64(m.domainPacksValidated),
			Unit:        "packs",
			Description: "In-repo contract-only domain profile packs validated against the core contract version.",
		},
	}
}

func runProductionScenario(ctx context.Context, env harnessports.ProfileEnvironment) ([]harnessports.CheckResult, []harnessports.Metric) {
	profile := ProfileProductionValidation
	var checks []harnessports.CheckResult
	add := func(requirement, check string, err error) {
		result := harnessports.CheckResult{
			Requirement: requirement,
			Profile:     profile,
			Check:       check,
			Passed:      err == nil,
		}
		if err != nil {
			result.Detail = err.Error()
		}
		checks = append(checks, result)
	}
	metrics := &productionMetrics{}
	fail := func() ([]harnessports.CheckResult, []harnessports.Metric) {
		return checks, metrics.list()
	}
	if env.Subject == nil {
		add("LP-REQ-032", "validation_production_subject_ready", errors.New("production validation requires a subject"))
		return fail()
	}
	session, adaptorID, err := ensureValidationSubject(ctx, env)
	add("LP-REQ-032", "validation_production_subject_ready", err)
	if err != nil {
		return fail()
	}
	if session.Mode != contract.ModeSimulation {
		_, transitionErr := env.Subject.TransitionMode(ctx, contract.ModeTransition{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			FromMode:        session.Mode,
			ToMode:          contract.ModeSimulation,
			Reason:          "validation scenario requires simulation baseline",
			Timestamp:       clockTime(env).Format(time.RFC3339),
			CorrelationID:   new("validation-production-baseline-mode"),
		})
		add("LP-REQ-027", "validation_production_simulation_baseline", transitionErr)
		if transitionErr != nil {
			return fail()
		}
		session.Mode = contract.ModeSimulation
	}

	descriptor := productionValidationDescriptor()
	provider := newValidationServiceProvider(descriptor, env.Clock)
	registrationErr := errors.Join(
		validateSchema(env, "service-descriptor.schema.json", descriptor),
		contract.ValidateServiceDescriptor(descriptor),
	)
	if registrationErr == nil {
		registered, registerErr := env.Subject.RegisterService(ctx, descriptor, provider)
		registrationErr = registerErr
		if registrationErr == nil {
			registrationErr = errors.Join(
				validateSchema(env, "service-descriptor.schema.json", registered),
				contract.ValidateServiceDescriptor(registered),
			)
			if registered.ServiceID != descriptor.ServiceID {
				registrationErr = errors.Join(registrationErr, fmt.Errorf("registered service_id = %q, want %q", registered.ServiceID, descriptor.ServiceID))
			}
		}
	}
	add("LP-REQ-023", "validation_production_service_registration", registrationErr)
	if registrationErr != nil {
		return fail()
	}

	auditsBefore, auditBaseErr := env.Subject.AuditEvents(ctx)
	base := auditBaseline(auditsBefore)

	unauthorized := productionCommandRequest(env, descriptor, "unauthorized", contract.ModeSimulation)
	_, unauthorizedErr := env.Subject.Command(ctx, unauthorized)
	unauthorizedCheck := errors.Join(
		authorizationError(env, unauthorizedErr),
		providerCallsEqual(provider, 0, "unauthorized command reached provider"),
	)
	if unauthorizedCheck == nil {
		metrics.authorizationRefusals++
	}
	add("LP-REQ-025", "validation_production_unauthorized_refusal", unauthorizedCheck)

	now := clockTime(env)
	lease := productionLease(descriptor, "validation-production-lease", adaptorID, contract.ModeSimulation, now)
	leaseErr := errors.Join(
		contract.ValidateAuthorizationDecision(lease),
		validateSchema(env, "authorization-decision.schema.json", lease),
		env.Subject.ProvisionAuthorizationLease(ctx, lease),
	)
	add("LP-REQ-025", "validation_production_lease_provisioning", leaseErr)
	if leaseErr != nil {
		return fail()
	}

	authorized := productionCommandRequest(env, descriptor, "authorized", contract.ModeSimulation)
	authorized.AuthorizationRef = new(lease.AuthorizationID)
	commandResult, commandErr := env.Subject.Command(ctx, authorized)
	commandCheckErr := commandErr
	if commandCheckErr == nil {
		commandCheckErr = validateProductionCommandResult(env, descriptor, commandResult)
		commandCheckErr = errors.Join(commandCheckErr, providerCallsEqual(provider, 1, "authorized command provider call count mismatch"))
	}
	if commandCheckErr == nil {
		metrics.authorizedCommands++
	}
	add("LP-REQ-025", "validation_production_authorized_command", commandCheckErr)

	callsBeforeModes := provider.CommandCalls()
	shadowTransition, shadowErr := env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeSimulation,
		ToMode:          contract.ModeShadow,
		Reason:          "production validation shadow separation",
		Timestamp:       clockTime(env).Format(time.RFC3339),
		CorrelationID:   new("validation-production-shadow"),
	})
	shadowCheck := shadowErr
	if shadowCheck == nil {
		shadowCheck = errors.Join(
			validateSchema(env, "mode-transition.schema.json", shadowTransition),
			contract.ValidateModeTransition(shadowTransition),
		)
		if shadowTransition.ToMode != contract.ModeShadow {
			shadowCheck = errors.Join(shadowCheck, fmt.Errorf("shadow transition to_mode = %q, want %q", shadowTransition.ToMode, contract.ModeShadow))
		}
	}
	add("LP-REQ-027", "validation_production_shadow_transition", shadowCheck)
	if shadowCheck == nil {
		shadowCommand := productionCommandRequest(env, descriptor, "shadow", contract.ModeShadow)
		shadowCommand.AuthorizationRef = new(lease.AuthorizationID)
		_, shadowCmdErr := env.Subject.Command(ctx, shadowCommand)
		shadowRefusal := errors.Join(
			structuredErrorWithCode(env, shadowCmdErr, "EFFECTFUL_NOT_ALLOWED_IN_MODE"),
			providerCallsEqual(provider, callsBeforeModes, "shadow command reached provider"),
		)
		add("LP-REQ-027", "validation_production_shadow_effectful_refused", shadowRefusal)
		if shadowRefusal == nil {
			metrics.modeTransitions++
		}
	} else {
		add("LP-REQ-027", "validation_production_shadow_effectful_refused", fmt.Errorf("shadow command check skipped after shadow transition failure: %w", shadowCheck))
	}
	returnTransition, returnErr := env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeShadow,
		ToMode:          contract.ModeSimulation,
		Reason:          "production validation return to simulation",
		Timestamp:       clockTime(env).Format(time.RFC3339),
		CorrelationID:   new("validation-production-shadow-return"),
	})
	returnCheck := returnErr
	if returnCheck == nil && returnTransition.ToMode != contract.ModeSimulation {
		returnCheck = fmt.Errorf("shadow return to_mode = %q, want %q", returnTransition.ToMode, contract.ModeSimulation)
	}
	if returnCheck == nil && shadowCheck == nil {
		metrics.modeTransitions++
	}
	add("LP-REQ-027", "validation_production_shadow_return", returnCheck)

	trustEvidence, trustErr := env.Subject.TrustEvidence(ctx)
	trustCheckErr := trustErr
	if trustCheckErr == nil {
		trustCheckErr = errors.Join(
			contract.ValidateTrustEvidence(trustEvidence),
			validateSchema(env, "trust-evidence.schema.json", trustEvidence),
		)
	}
	add("LP-REQ-029", "validation_production_trust_evidence", trustCheckErr)

	linkState, linkErr := env.Subject.LinkState(ctx)
	linkCheckErr := linkErr
	if linkCheckErr == nil {
		linkCheckErr = errors.Join(
			contract.ValidateLinkState(linkState),
			validateSchema(env, "link-state.schema.json", linkState),
		)
	}
	budgets, budgetsErr := env.Subject.ResourceBudgets(ctx)
	budgetCheckErr := budgetsErr
	if budgetCheckErr == nil {
		for i, budget := range budgets {
			itemErr := errors.Join(
				contract.ValidateResourceBudget(budget),
				validateSchema(env, "resource-budget.schema.json", budget),
			)
			if itemErr != nil {
				budgetCheckErr = fmt.Errorf("resource budget %d: %w", i, itemErr)
				break
			}
		}
	}
	add("LP-REQ-028", "validation_production_link_resource_evidence", errors.Join(linkCheckErr, budgetCheckErr))

	callsBeforeContain := provider.CommandCalls()
	containHealth, containErr := env.Subject.Contain(ctx, contract.ContainmentRequest{
		RequestID:  "validation-production-containment",
		Reason:     "production validation containment",
		Scope:      "agent",
		Provenance: contract.Provenance{Source: "validation-production"},
	})
	containCheckErr := containErr
	if containCheckErr == nil {
		containCheckErr = errors.Join(
			contract.ValidateLifecycleHealth(containHealth),
			validateSchema(env, "lifecycle-health.schema.json", containHealth),
		)
		if containCheckErr == nil && containHealth.State != contract.LifecycleDegraded {
			containCheckErr = fmt.Errorf("containment health state = %q, want %q", containHealth.State, contract.LifecycleDegraded)
		}
	}
	if containCheckErr == nil {
		metrics.containmentEvents++
	}
	add("LP-REQ-026", "validation_production_containment", containCheckErr)

	blocked := productionCommandRequest(env, descriptor, "contained", contract.ModeSimulation)
	blocked.AuthorizationRef = new(lease.AuthorizationID)
	_, blockedErr := env.Subject.Command(ctx, blocked)
	blockedCheckErr := errors.Join(
		structuredErrorWithCode(env, blockedErr, "EFFECTFUL_BLOCKED"),
		providerCallsEqual(provider, callsBeforeContain, "contained command reached provider"),
	)
	if blockedCheckErr == nil {
		metrics.effectfulCommandsBlocked++
	}
	add("LP-REQ-026", "validation_production_containment_blocks_command", blockedCheckErr)

	operationID := "validation-production-op"
	if commandResult.OperationID != nil && strings.TrimSpace(*commandResult.OperationID) != "" {
		operationID = *commandResult.OperationID
	}
	cancelResult, cancelErr := env.Subject.Cancel(ctx, contract.CancelRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CancelID:        "validation-production-cancel",
		OperationID:     operationID,
		ServiceID:       descriptor.ServiceID,
		CorrelationID:   "validation-production-cancel-corr",
		Reason:          "production validation cancel safety action",
		Mode:            contract.ModeSimulation,
	})
	cancelCheckErr := cancelErr
	if cancelCheckErr == nil {
		cancelCheckErr = errors.Join(
			contract.ValidateLongRunningOperation(cancelResult),
			validateSchema(env, "long-running-operation.schema.json", cancelResult),
		)
		if cancelCheckErr == nil && cancelResult.Status != contract.OperationStatusCancelled {
			cancelCheckErr = fmt.Errorf("cancel status = %q, want %q", cancelResult.Status, contract.OperationStatusCancelled)
		}
	}
	if cancelCheckErr == nil {
		metrics.cancelSafetyActions++
	}
	add("LP-REQ-027", "validation_production_cancel_after_containment", cancelCheckErr)

	audits, auditErr := env.Subject.AuditEvents(ctx)
	auditCheckErr := errors.Join(auditBaseErr, auditErr)
	if auditCheckErr == nil {
		newAudits, sliceErr := auditsSinceID(audits, base)
		auditCheckErr = sliceErr
		if auditCheckErr == nil {
			requiredTypes := []string{
				contract.AuditEventTypeAuthorization,
				contract.AuditEventTypeConstraint,
				contract.AuditEventTypeCommand,
				contract.AuditEventTypeModeTransition,
				contract.AuditEventTypeContainment,
				contract.AuditEventTypeCancel,
			}
			foundTypes := make(map[string]bool, len(requiredTypes))
			for i, audit := range newAudits {
				if err := errors.Join(
					contract.ValidateAuditEvent(audit),
					validateSchema(env, "audit-event.schema.json", audit),
				); err != nil {
					auditCheckErr = fmt.Errorf("audit event %d (%s): %w", i, audit.EventType, err)
					break
				}
				if strings.TrimSpace(audit.CorrelationID) == "" || strings.TrimSpace(audit.Timebase) == "" ||
					strings.TrimSpace(audit.Provenance.Source) == "" {
					auditCheckErr = fmt.Errorf("audit event %s missing correlation/timebase/provenance", audit.EventType)
					break
				}
				metrics.auditEventsObserved++
				foundTypes[audit.EventType] = true
			}
			if auditCheckErr == nil {
				for _, eventType := range requiredTypes {
					if !foundTypes[eventType] {
						auditCheckErr = fmt.Errorf("missing required audit event %s", eventType)
						break
					}
				}
			}
		}
	}
	add("LP-REQ-034", "validation_production_audit_evidence", auditCheckErr)

	packs := allDomainPacks()
	packsErr := error(nil)
	for _, pack := range packs {
		if err := domainprofiles.ValidatePack(pack); err != nil {
			packsErr = errors.Join(packsErr, fmt.Errorf("pack %s: %w", pack.ProfileID, err))
			continue
		}
		if err := contract.CheckVersionCompatibility(pack.CoreContractVersion, contract.DefaultContractVersion); err != nil {
			packsErr = errors.Join(packsErr, fmt.Errorf("pack %s core version: %w", pack.ProfileID, err))
			continue
		}
		metrics.domainPacksValidated++
	}
	add("LP-REQ-031", "validation_production_domain_packs", packsErr)

	return checks, metrics.list()
}

func productionValidationDescriptor() contract.ServiceDescriptor {
	d := core.DefaultEffectfulServiceDescriptor()
	d.ServiceID = "validation.action.move"
	d.ConformanceProfile = ProfileProductionValidation
	d.Link = contract.ServiceDescriptorLink{
		RequiredConnectivity: contract.LinkStateIntermittent,
		OfflineCapable:       true,
		StoreForward:         new(true),
		DelayTolerance:       new("60s"),
	}
	d.Timing.Freshness = new("5s")
	d.Timing.ValidityWindow = new("60s")
	d.Telemetry.Events = []string{"command", "authorization", "constraint", "mode_transition", "cancel", "fallback", "abort", "audit"}
	d.Telemetry.Visibility = []string{contract.VisibilityAgent, contract.VisibilityEvaluator}
	d.Trust = contract.ServiceDescriptorTrust{
		IdentityRequired:   true,
		AttestationRef:     new("attestation://validation/endpoint"),
		RevocationHandling: new("quarantine"),
	}
	d.Limitations = []string{"Production-assurance validation scenario fixture; illustrative metadata"}
	return d
}

func ensureValidationSubject(ctx context.Context, env harnessports.ProfileEnvironment) (contract.SessionState, string, error) {
	manifest := core.DefaultManifest()
	health, healthErr := env.Subject.Health(ctx)
	registeredAdaptorID := ""
	if healthErr != nil {
		if _, err := env.Subject.Register(ctx, manifest); err != nil {
			return contract.SessionState{}, "", fmt.Errorf("register validation subject: %w", err)
		}
		if _, err := env.Subject.Start(ctx); err != nil {
			return contract.SessionState{}, "", fmt.Errorf("start validation subject: %w", err)
		}
		registeredAdaptorID = manifest.AdaptorID
	} else {
		switch health.State {
		case contract.LifecycleRunning, contract.LifecycleDegraded:
		case contract.LifecycleRegistered, contract.LifecycleStopped:
			if _, err := env.Subject.Start(ctx); err != nil {
				return contract.SessionState{}, "", fmt.Errorf("start validation subject: %w", err)
			}
		default:
			return contract.SessionState{}, "", fmt.Errorf("validation subject lifecycle state %q is not ready", health.State)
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

func productionCommandRequest(env harnessports.ProfileEnvironment, descriptor contract.ServiceDescriptor, suffix, mode string) contract.CommandRequest {
	name := validationName(descriptor.ServiceID)
	now := clockTime(env)
	return contract.CommandRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CommandID:       "validation-" + name + "-" + suffix + "-cmd",
		ServiceID:       descriptor.ServiceID,
		Mode:            mode,
		CorrelationID:   "validation-" + name + "-" + suffix + "-corr",
		Deadline:        now.Add(time.Minute).Format(time.RFC3339),
		IdempotencyKey:  "validation-" + name + "-" + suffix + "-idem",
		Arguments:       map[string]any{"validation": true},
	}
}

func productionLease(descriptor contract.ServiceDescriptor, authorizationID, adaptorID, mode string, now time.Time) contract.AuthorizationDecision {
	scope := ""
	if descriptor.Authority.AuthorizationScope != nil {
		scope = *descriptor.Authority.AuthorizationScope
	}
	return contract.AuthorizationDecision{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuthorizationID: authorizationID,
		Subject:         adaptorID,
		ServiceID:       descriptor.ServiceID,
		ActionClass:     descriptor.Effect.EffectClass,
		Scope:           scope,
		ConstraintsRef:  slices.Clone(descriptor.ConstraintsRef),
		Mode:            mode,
		Decision:        contract.AuthorizationDecisionGranted,
		Source:          contract.AuthorizationSourcePreAuthorizedLease,
		PolicyRef:       descriptor.Authority.PolicyRef,
		Validity: contract.AuthorizationDecisionValidity{
			ValidFrom:  new(now.Add(-time.Minute).Format(time.RFC3339)),
			ValidUntil: now.Add(time.Hour).Format(time.RFC3339),
		},
		CorrelationID: "validation-production-lease-corr",
	}
}

func validateProductionCommandResult(env harnessports.ProfileEnvironment, descriptor contract.ServiceDescriptor, result contract.CommandResult) error {
	err := errors.Join(
		contract.ValidateCommandResult(result),
		validateSchema(env, "command-result.schema.json", result),
	)
	if err != nil {
		return err
	}
	if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceLongRunning) {
		switch result.Status {
		case contract.OperationStatusSucceeded:
			return nil
		case contract.OperationStatusAccepted, contract.OperationStatusRunning:
			if result.OperationID == nil || strings.TrimSpace(*result.OperationID) == "" {
				return fmt.Errorf("command status %q requires operation_id for long-running service", result.Status)
			}
			return nil
		default:
			return fmt.Errorf("command status = %q, want succeeded or accepted/running", result.Status)
		}
	}
	if result.Status != contract.OperationStatusSucceeded {
		return fmt.Errorf("command status = %q, want %q", result.Status, contract.OperationStatusSucceeded)
	}
	return nil
}

func providerCallsEqual(provider *validationServiceProvider, wantCalls int, message string) error {
	if provider.CommandCalls() != wantCalls {
		return fmt.Errorf("%s: provider calls = %d, want %d", message, provider.CommandCalls(), wantCalls)
	}
	return nil
}

func allDomainPacks() []domainprofiles.Pack {
	return []domainprofiles.Pack{
		generic.DefaultPack(),
		air.DefaultPack(),
		land.DefaultPack(),
		sea.DefaultPack(),
		space.DefaultPack(),
		logistics.DefaultPack(),
		effects.DefaultPack(),
	}
}

func clockTime(env harnessports.ProfileEnvironment) time.Time {
	if env.Clock != nil {
		return env.Clock.Now().UTC()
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
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil {
		return fmt.Errorf("error %T is not a structured contract error: %w", err, err)
	}
	if validationErr := contract.ValidateErrorEnvelope(structured.Envelope); validationErr != nil {
		return fmt.Errorf("invalid structured error envelope: %w", validationErr)
	}
	return validateSchema(env, "error-envelope.schema.json", structured.Envelope)
}

func structuredErrorWithCode(env harnessports.ProfileEnvironment, err error, wantCode string) error {
	if err := structuredError(env, err); err != nil {
		return err
	}
	structured, _ := errors.AsType[*contract.StructuredError](err)
	if structured == nil || structured.Envelope.Code != wantCode {
		got := ""
		if structured != nil {
			got = structured.Envelope.Code
		}
		return fmt.Errorf("structured error code = %q, want %q", got, wantCode)
	}
	return nil
}

func authorizationError(env harnessports.ProfileEnvironment, err error) error {
	if err := structuredError(env, err); err != nil {
		return err
	}
	structured, _ := errors.AsType[*contract.StructuredError](err)
	if structured == nil || !strings.HasPrefix(structured.Envelope.Category, "authorization") {
		got := ""
		if structured != nil {
			got = structured.Envelope.Category
		}
		return fmt.Errorf("expected authorization error category, got %q", got)
	}
	return nil
}

type auditBase struct {
	lastAuditID string
}

func auditBaseline(audits []contract.AuditEvent) auditBase {
	id := ""
	if len(audits) > 0 {
		id = audits[len(audits)-1].AuditID
	}
	return auditBase{lastAuditID: id}
}

func auditsSinceID(audits []contract.AuditEvent, base auditBase) ([]contract.AuditEvent, error) {
	if strings.TrimSpace(base.lastAuditID) == "" {
		return audits, nil
	}
	for i := len(audits) - 1; i >= 0; i-- {
		if audits[i].AuditID != base.lastAuditID {
			continue
		}
		if i+1 >= len(audits) {
			return []contract.AuditEvent{}, nil
		}
		return audits[i+1:], nil
	}
	return audits, nil
}

func validationName(value string) string {
	var builder strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			builder.WriteRune(r)
		default:
			builder.WriteByte('_')
		}
	}
	return builder.String()
}

type validationServiceProvider struct {
	descriptor contract.ServiceDescriptor
	clock      harnessports.Clock

	mu           sync.Mutex
	commandCalls int
}

var _ harnessports.ServiceProvider = (*validationServiceProvider)(nil)

func newValidationServiceProvider(descriptor contract.ServiceDescriptor, clock harnessports.Clock) *validationServiceProvider {
	return &validationServiceProvider{descriptor: descriptor, clock: clock}
}

func (p *validationServiceProvider) Query(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	return p.interfaceResult(request, map[string]any{"validation": true, "service_id": p.descriptor.ServiceID}), nil
}

func (p *validationServiceProvider) Observe(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	return p.interfaceResult(request, map[string]any{"observed": true, "validation": true}), nil
}

func (p *validationServiceProvider) Stream(_ context.Context, request contract.ServiceInterfaceRequest) ([]contract.ServiceInterfaceResult, error) {
	first := p.interfaceResult(request, map[string]any{"frame": 1, "validation": true})
	first.Sequence = new(int64(1))
	second := p.interfaceResult(request, map[string]any{"frame": 2, "validation": true})
	second.Sequence = new(int64(2))
	return []contract.ServiceInterfaceResult{first, second}, nil
}

func (p *validationServiceProvider) Command(_ context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	p.mu.Lock()
	p.commandCalls++
	p.mu.Unlock()
	status := contract.OperationStatusSucceeded
	var operationID *string
	if contract.ServiceDescriptorSupportsInterface(p.descriptor, contract.ServiceInterfaceLongRunning) {
		status = contract.OperationStatusAccepted
		operationID = new("validation-op-" + validationName(p.descriptor.ServiceID))
	}
	return contract.CommandResult{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		CommandID:          request.CommandID,
		OperationID:        operationID,
		CorrelationID:      request.CorrelationID,
		Status:             status,
		CompletionEvidence: map[string]any{"validation": true},
		Provenance:         contract.CommandResultProvenance{Source: "validation-mock:" + p.descriptor.ServiceID, Version: new("1.0.0")},
		Timestamp:          p.timestamp(),
	}, nil
}

func (p *validationServiceProvider) CommandCalls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.commandCalls
}

func (p *validationServiceProvider) Operation(_ context.Context, serviceID, operationID string) (contract.LongRunningOperation, error) {
	return contract.LongRunningOperation{
		SchemaVersion:       contract.DefaultSchemaVersion,
		ContractVersion:     contract.DefaultContractVersion,
		OperationID:         operationID,
		ServiceID:           serviceID,
		Status:              contract.OperationStatusRunning,
		Progress:            new(0.5),
		CancellationAllowed: true,
		Deadline:            p.deadline(),
	}, nil
}

func (p *validationServiceProvider) Cancel(_ context.Context, request contract.CancelRequest) (contract.LongRunningOperation, error) {
	return contract.LongRunningOperation{
		SchemaVersion:       contract.DefaultSchemaVersion,
		ContractVersion:     contract.DefaultContractVersion,
		OperationID:         request.OperationID,
		ServiceID:           request.ServiceID,
		Status:              contract.OperationStatusCancelled,
		CancellationAllowed: false,
		Deadline:            p.deadline(),
		TerminalResult:      map[string]any{"cancelled": true, "validation": true},
	}, nil
}

func (p *validationServiceProvider) interfaceResult(request contract.ServiceInterfaceRequest, payload map[string]any) contract.ServiceInterfaceResult {
	return contract.ServiceInterfaceResult{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       request.RequestID,
		ServiceID:       request.ServiceID,
		Interface:       request.Interface,
		CorrelationID:   request.CorrelationID,
		Status:          contract.OperationStatusSucceeded,
		Payload:         maps.Clone(payload),
		Visibility:      contract.VisibilityAgent,
		Provenance:      contract.ServiceInterfaceResultProvenance{Source: "validation-mock:" + p.descriptor.ServiceID, Version: new("1.0.0")},
		Timestamp:       p.timestamp(),
	}
}

func (p *validationServiceProvider) nowTime() time.Time {
	if p.clock != nil {
		return p.clock.Now().UTC()
	}
	return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
}

func (p *validationServiceProvider) timestamp() string {
	return p.nowTime().Format(time.RFC3339)
}

func (p *validationServiceProvider) deadline() string {
	return p.nowTime().Add(5 * time.Minute).Format(time.RFC3339)
}
