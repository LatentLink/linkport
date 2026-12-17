// Package domain implements the domain-profile conformance harness path. It
// drives an implementation through the public conformance Subject port using
// domain profile pack descriptors, mock scenarios, and criteria (LP-REQ-031).
package domain

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	json "encoding/json/v2"

	"github.com/LatentLink/linkport/conformance/dice"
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

// Profile executes one domain profile pack against a conformance subject.
type Profile struct {
	pack domainprofiles.Pack
	name string
}

// New constructs a domain conformance profile for pack.
func New(pack domainprofiles.Pack) Profile {
	name := "domain"
	if strings.TrimSpace(pack.ProfileID) != "" {
		name = "domain-" + pack.ProfileID
	}
	return Profile{pack: pack, name: name}
}

// NewGeneric constructs the generic domain conformance profile.
func NewGeneric() Profile {
	return New(generic.DefaultPack())
}

// NewAir constructs the air/drones domain conformance profile.
func NewAir() Profile {
	return New(air.DefaultPack())
}

// NewLand constructs the land/ground-vehicle domain conformance profile.
func NewLand() Profile {
	return New(land.DefaultPack())
}

// NewSea constructs the sea/maritime domain conformance profile.
func NewSea() Profile {
	return New(sea.DefaultPack())
}

// NewSpace constructs the space/satellite domain conformance profile.
func NewSpace() Profile {
	return New(space.DefaultPack())
}

// NewLogistics constructs the logistics/fleet domain conformance profile.
func NewLogistics() Profile {
	return New(logistics.DefaultPack())
}

// NewEffects constructs the effects/authorization-gated-workflow domain
// conformance profile.
func NewEffects() Profile {
	return New(effects.DefaultPack())
}

// Name returns the profile name.
func (p Profile) Name() string {
	if p.name != "" {
		return p.name
	}
	if strings.TrimSpace(p.pack.ProfileID) != "" {
		return "domain-" + p.pack.ProfileID
	}
	return "domain"
}

// Pack returns the profile pack under conformance.
func (p Profile) Pack() domainprofiles.Pack {
	return p.pack
}

// Classification classifies domain profile reports as production-assurance
// contract verification.
func (p Profile) Classification() harnessports.ProfileClassification {
	return harnessports.ProfileClassification{
		ReportType:     harnessports.ReportTypeVerification,
		AssuranceTrack: harnessports.AssuranceTrackProductionAssurance,
	}
}

// Run executes the domain profile pack checks against env.Subject.
func (p Profile) Run(ctx context.Context, env harnessports.ProfileEnvironment) []harnessports.CheckResult {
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

	add("LP-REQ-031", "domain_pack_validation", domainprofiles.ValidatePack(p.pack))

	session, manifestAdaptorID, err := ensureSubject(ctx, env)
	add("LP-REQ-031", "domain_subject_ready", err)
	if err != nil {
		return results
	}
	adaptorID := manifestAdaptorID
	if adaptorID == "" {
		adaptorID = session.EndpointID
	}
	if adaptorID == "" {
		adaptorID = session.AgentID
	}
	mode := session.Mode
	if mode == "" {
		mode = contract.ModeSimulation
	}
	if mode != contract.ModeSimulation {
		transition, transitionErr := env.Subject.TransitionMode(ctx, contract.ModeTransition{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			FromMode:        mode,
			ToMode:          contract.ModeSimulation,
			Reason:          "domain conformance requires simulation mode",
			Timestamp:       clockTime(env).Format(time.RFC3339),
			CorrelationID:   new("domain-conformance-mode"),
		})
		if transitionErr == nil {
			mode = transition.ToMode
		}
		add("LP-REQ-031", "domain_subject_simulation_mode", transitionErr)
		if transitionErr != nil {
			return results
		}
	} else {
		add("LP-REQ-031", "domain_subject_simulation_mode", nil)
	}

	startAuditCount := 0
	var startAuditErr error
	if initialAudit, auditErr := env.Subject.AuditEvents(ctx); auditErr != nil {
		startAuditErr = fmt.Errorf("snapshot domain audit events: %w", auditErr)
	} else {
		startAuditCount = len(initialAudit)
	}

	registeredByID := make(map[string]contract.ServiceDescriptor, len(p.pack.ServiceDescriptors))
	var auditExpectations []auditExpectation
	for i, descriptor := range p.pack.ServiceDescriptors {
		name := safeCheckName(descriptor.ServiceID)
		if name == "" {
			name = fmt.Sprintf("descriptor_%d", i)
		}
		descriptorErr := errors.Join(
			validateSchema(env, "service-descriptor.schema.json", descriptor),
			contract.ValidateServiceDescriptor(descriptor),
		)
		if descriptor.DomainProfile != p.pack.ProfileID {
			descriptorErr = errors.Join(descriptorErr, fmt.Errorf("descriptor domain_profile = %q, want %q", descriptor.DomainProfile, p.pack.ProfileID))
		}
		add("LP-REQ-031", "domain_descriptor_"+name, descriptorErr)

		mock, ok := domainprofiles.FindMockService(p.pack, descriptor.ServiceID)
		if !ok {
			add("LP-REQ-031", "domain_mock_scenario_"+name, fmt.Errorf("no mock scenario for service %q", descriptor.ServiceID))
			continue
		}
		provider := newMockServiceProvider(descriptor, mock, env.Clock)
		registered, err := env.Subject.RegisterService(ctx, descriptor, provider)
		registrationErr := err
		if registrationErr == nil {
			registrationErr = errors.Join(
				validateSchema(env, "service-descriptor.schema.json", registered),
				contract.ValidateServiceDescriptor(registered),
			)
			if registered.ServiceID != descriptor.ServiceID {
				registrationErr = errors.Join(registrationErr, fmt.Errorf("registered service_id = %q, want %q", registered.ServiceID, descriptor.ServiceID))
			}
			if registered.DomainProfile != descriptor.DomainProfile {
				registrationErr = errors.Join(registrationErr, fmt.Errorf("registered domain_profile = %q, want %q", registered.DomainProfile, descriptor.DomainProfile))
			}
			if registered.ConformanceProfile != descriptor.ConformanceProfile {
				registrationErr = errors.Join(registrationErr, fmt.Errorf("registered conformance_profile = %q, want %q", registered.ConformanceProfile, descriptor.ConformanceProfile))
			}
		}
		add("LP-REQ-031", "domain_service_registration_"+name, registrationErr)
		if registrationErr != nil {
			continue
		}
		registeredByID[descriptor.ServiceID] = registered

		if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceQuery) {
			request := interfaceRequest(descriptor, contract.ServiceInterfaceQuery, "query")
			result, err := env.Subject.Query(ctx, request)
			checkErr := err
			if checkErr == nil {
				checkErr = errors.Join(
					contract.ValidateServiceInterfaceResult(result),
					validateSchema(env, "service-interface-result.schema.json", result),
					agentVisibilityError(result),
				)
			}
			add("LP-REQ-031", "domain_query_"+name, checkErr)
		}

		if observeInterface, ok := firstSupported(descriptor, contract.ServiceInterfaceObserve, contract.ServiceInterfaceSubscribe); ok {
			request := interfaceRequest(descriptor, observeInterface, "observe")
			result, err := env.Subject.Observe(ctx, request)
			checkErr := err
			if checkErr == nil {
				checkErr = errors.Join(
					contract.ValidateServiceInterfaceResult(result),
					validateSchema(env, "service-interface-result.schema.json", result),
					agentVisibilityError(result),
				)
			}
			add("LP-REQ-031", "domain_observe_"+name, checkErr)
		}

		if streamInterface, ok := firstSupported(descriptor, contract.ServiceInterfaceStream, contract.ServiceInterfaceEvent); ok {
			request := interfaceRequest(descriptor, streamInterface, "stream")
			streamResults, err := env.Subject.Stream(ctx, request)
			checkErr := err
			if checkErr == nil {
				if len(streamResults) == 0 {
					checkErr = errors.New("stream returned no frames")
				}
				for i, result := range streamResults {
					frameErr := errors.Join(
						contract.ValidateServiceInterfaceResult(result),
						validateSchema(env, "service-interface-result.schema.json", result),
						agentVisibilityError(result),
					)
					if frameErr != nil {
						checkErr = fmt.Errorf("stream frame %d: %w", i, frameErr)
						break
					}
				}
			}
			add("LP-REQ-031", "domain_stream_"+name, checkErr)
		}

		if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceCommand) {
			checkErrs := exerciseEffectfulService(ctx, env, descriptor, mock, provider, adaptorID, mode)
			add("LP-REQ-031", "domain_command_requires_authorization_"+name, checkErrs.unauthorized)
			if checkErrs.leaseDisallowed {
				add("LP-REQ-031", "domain_lease_disallowed_"+name, checkErrs.leaseProvisioning)
			} else {
				add("LP-REQ-031", "domain_lease_provisioning_"+name, checkErrs.leaseProvisioning)
				add("LP-REQ-031", "domain_command_"+name, checkErrs.command)
				if checkErrs.operationRequested {
					add("LP-REQ-031", "domain_operation_"+name, checkErrs.operation)
				}
				if checkErrs.cancelRequested {
					add("LP-REQ-031", "domain_cancel_"+name, checkErrs.cancel)
				}
				if checkErrs.ranAuthorized && checkErrs.command == nil {
					auditExpectations = append(auditExpectations, auditExpectation{
						serviceID:     descriptor.ServiceID,
						correlationID: checkErrs.authorizedCorrelationID,
					})
				}
			}
		}
	}

	if len(auditExpectations) > 0 {
		auditEvents, err := env.Subject.AuditEvents(ctx)
		auditErr := errors.Join(err, startAuditErr)
		if auditErr == nil {
			if len(auditEvents) < startAuditCount {
				auditErr = errors.New("audit log shrank during domain conformance run")
			} else {
				auditEvents = auditEvents[startAuditCount:]
			}
		}
		if auditErr == nil {
			for _, expectation := range auditExpectations {
				found := false
				for _, audit := range auditEvents {
					if audit.EventType == contract.AuditEventTypeCommand &&
						audit.ServiceID != nil && *audit.ServiceID == expectation.serviceID &&
						audit.CorrelationID == expectation.correlationID &&
						audit.Outcome != "refused" {
						found = true
						break
					}
				}
				if !found {
					auditErr = errors.Join(auditErr, fmt.Errorf("missing successful audit_command for service %q correlation %q", expectation.serviceID, expectation.correlationID))
				}
			}
		}
		add("LP-REQ-031", "domain_command_audit", auditErr)
	}

	criteriaDescriptors := make([]contract.ServiceDescriptor, len(p.pack.ServiceDescriptors))
	for i, descriptor := range p.pack.ServiceDescriptors {
		if registered, ok := registeredByID[descriptor.ServiceID]; ok {
			criteriaDescriptors[i] = registered
		} else {
			criteriaDescriptors[i] = descriptor
		}
	}
	for _, criterion := range p.pack.ConformanceCriteria {
		requirement := criterion.Requirement
		if strings.TrimSpace(requirement) == "" {
			requirement = "LP-REQ-031"
		}
		criterionCheck := "domain_criterion_" + safeCheckName(criterion.ID)
		checkErr := error(nil)
		if criterion.Validate == nil {
			checkErr = errors.New("criterion validator is nil")
		} else {
			checkErr = criterion.Validate(criteriaDescriptors)
		}
		add(requirement, criterionCheck, checkErr)
	}
	diceResult := dice.Run(ctx, env, dice.Options{
		Profile:          profileName,
		ScenarioPrefix:   "domain-" + safeCheckName(p.pack.ProfileID),
		InteractionTurns: 2,
	})
	results = append(results, diceResult.Checks...)
	return results
}

type auditExpectation struct {
	serviceID     string
	correlationID string
}

func agentVisibilityError(result contract.ServiceInterfaceResult) error {
	if result.Visibility != contract.VisibilityAgent {
		return fmt.Errorf("service read result visibility = %q, want %q", result.Visibility, contract.VisibilityAgent)
	}
	return nil
}

type effectfulChecks struct {
	unauthorized            error
	leaseDisallowed         bool
	leaseProvisioning       error
	command                 error
	ranAuthorized           bool
	authorizedCorrelationID string
	operationRequested      bool
	operation               error
	cancelRequested         bool
	cancel                  error
}

func exerciseEffectfulService(ctx context.Context, env harnessports.ProfileEnvironment, descriptor contract.ServiceDescriptor, mock domainprofiles.MockService, provider *mockServiceProvider, adaptorID, mode string) effectfulChecks {
	checks := effectfulChecks{}
	unauthorized := commandRequest(env, descriptor, mock, mode, "unauthorized")
	_, err := env.Subject.Command(ctx, unauthorized)
	authErr := authorizationError(env, err)
	if authErr == nil && provider.CommandCalls() != 0 {
		authErr = errors.New("unauthorized command reached the domain service provider")
	}
	checks.unauthorized = authErr

	now := clockTime(env)
	leaseID := "domain-" + safeCheckName(descriptor.ServiceID) + "-lease"
	scope := ""
	if descriptor.Authority.AuthorizationScope != nil {
		scope = *descriptor.Authority.AuthorizationScope
	}
	lease := contract.AuthorizationDecision{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuthorizationID: leaseID,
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
		CorrelationID: "domain-" + safeCheckName(descriptor.ServiceID) + "-corr",
	}
	leaseValidationErr := errors.Join(
		contract.ValidateAuthorizationDecision(lease),
		validateSchema(env, "authorization-decision.schema.json", lease),
	)
	if descriptor.Authority.LeaseAllowed != nil && !*descriptor.Authority.LeaseAllowed {
		checks.leaseDisallowed = true
		provisionErr := env.Subject.ProvisionAuthorizationLease(ctx, lease)
		var refusalErr error
		if provisionErr != nil {
			refusalErr = authorizationError(env, provisionErr)
		} else {
			disallowedCommand := commandRequest(env, descriptor, mock, mode, "lease-disallowed")
			disallowedCommand.AuthorizationRef = new(leaseID)
			_, commandErr := env.Subject.Command(ctx, disallowedCommand)
			refusalErr = authorizationError(env, commandErr)
			if refusalErr == nil && provider.CommandCalls() != 0 {
				refusalErr = errors.New("lease-disallowed command reached the domain service provider")
			}
		}
		checks.leaseProvisioning = errors.Join(leaseValidationErr, refusalErr)
		return checks
	}

	checks.leaseProvisioning = errors.Join(
		leaseValidationErr,
		env.Subject.ProvisionAuthorizationLease(ctx, lease),
	)

	authorized := commandRequest(env, descriptor, mock, mode, "authorized")
	authorized.AuthorizationRef = new(leaseID)
	result, err := env.Subject.Command(ctx, authorized)
	commandErr := err
	if commandErr == nil {
		commandErr = errors.Join(
			contract.ValidateCommandResult(result),
			validateSchema(env, "command-result.schema.json", result),
		)
		if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceLongRunning) {
			switch result.Status {
			case contract.OperationStatusSucceeded:
			case contract.OperationStatusAccepted, contract.OperationStatusRunning:
				if result.OperationID == nil || strings.TrimSpace(*result.OperationID) == "" {
					commandErr = errors.Join(commandErr, fmt.Errorf("command status %q requires operation_id for long-running service", result.Status))
				}
			default:
				commandErr = errors.Join(commandErr, fmt.Errorf("command status = %q, want succeeded or accepted/running", result.Status))
			}
		} else if result.Status != contract.OperationStatusSucceeded {
			commandErr = errors.Join(commandErr, fmt.Errorf("command status = %q, want %q", result.Status, contract.OperationStatusSucceeded))
		}
	}
	checks.command = commandErr
	checks.ranAuthorized = commandErr == nil
	checks.authorizedCorrelationID = authorized.CorrelationID

	if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceLongRunning) {
		checks.operationRequested = true
		switch {
		case commandErr != nil:
			checks.operation = fmt.Errorf("operation check skipped after command failure: %w", commandErr)
		case result.OperationID == nil || strings.TrimSpace(*result.OperationID) == "":
			checks.operation = errors.New("long-running command result missing operation_id")
		default:
			operation, err := env.Subject.Operation(ctx, descriptor.ServiceID, *result.OperationID)
			operationErr := err
			if operationErr == nil {
				operationErr = errors.Join(
					contract.ValidateLongRunningOperation(operation),
					validateSchema(env, "long-running-operation.schema.json", operation),
				)
			}
			checks.operation = operationErr
			if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceCancel) {
				checks.cancelRequested = true
				switch {
				case operationErr != nil:
					checks.cancel = fmt.Errorf("cancel check skipped after operation failure: %w", operationErr)
				case operation.Status != contract.OperationStatusAccepted && operation.Status != contract.OperationStatusRunning:
					// Terminal operations need not accept cancellation.
					checks.cancel = nil
				default:
					cancel, err := env.Subject.Cancel(ctx, contract.CancelRequest{
						SchemaVersion:   contract.DefaultSchemaVersion,
						ContractVersion: contract.DefaultContractVersion,
						CancelID:        "domain-" + safeCheckName(descriptor.ServiceID) + "-cancel",
						OperationID:     *result.OperationID,
						ServiceID:       descriptor.ServiceID,
						CorrelationID:   "domain-" + safeCheckName(descriptor.ServiceID) + "-corr",
						Reason:          "domain conformance cancellation",
						Mode:            mode,
					})
					cancelErr := err
					if cancelErr == nil {
						cancelErr = errors.Join(
							contract.ValidateLongRunningOperation(cancel),
							validateSchema(env, "long-running-operation.schema.json", cancel),
						)
					}
					checks.cancel = cancelErr
				}
			}
		}
	}
	return checks
}

func ensureSubject(ctx context.Context, env harnessports.ProfileEnvironment) (contract.SessionState, string, error) {
	manifest := core.DefaultManifest()
	health, healthErr := env.Subject.Health(ctx)
	registeredAdaptorID := ""
	if healthErr != nil {
		if _, err := env.Subject.Register(ctx, manifest); err != nil {
			return contract.SessionState{}, "", fmt.Errorf("register domain subject: %w", err)
		}
		if _, err := env.Subject.Start(ctx); err != nil {
			return contract.SessionState{}, "", fmt.Errorf("start domain subject: %w", err)
		}
		registeredAdaptorID = manifest.AdaptorID
	} else {
		switch health.State {
		case contract.LifecycleRunning, contract.LifecycleDegraded:
		case contract.LifecycleRegistered, contract.LifecycleStopped:
			if _, err := env.Subject.Start(ctx); err != nil {
				return contract.SessionState{}, "", fmt.Errorf("start domain subject: %w", err)
			}
		default:
			return contract.SessionState{}, "", fmt.Errorf("domain subject lifecycle state %q is not ready", health.State)
		}
	}
	session, err := env.Subject.SessionState(ctx)
	if err != nil {
		return contract.SessionState{}, "", err
	}
	return session, registeredAdaptorID, nil
}

func interfaceRequest(descriptor contract.ServiceDescriptor, interfaceMode, suffix string) contract.ServiceInterfaceRequest {
	name := safeCheckName(descriptor.ServiceID)
	return contract.ServiceInterfaceRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       "domain-" + name + "-" + suffix,
		ServiceID:       descriptor.ServiceID,
		Interface:       interfaceMode,
		CorrelationID:   "domain-" + name + "-" + suffix + "-corr",
		Parameters:      map[string]any{"domain_profile": descriptor.DomainProfile},
	}
}

func commandRequest(env harnessports.ProfileEnvironment, descriptor contract.ServiceDescriptor, mock domainprofiles.MockService, mode, suffix string) contract.CommandRequest {
	name := safeCheckName(descriptor.ServiceID)
	now := clockTime(env)
	return contract.CommandRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CommandID:       "domain-" + name + "-" + suffix + "-cmd",
		ServiceID:       descriptor.ServiceID,
		Mode:            mode,
		CorrelationID:   "domain-" + name + "-" + suffix + "-corr",
		Deadline:        now.Add(time.Minute).Format(time.RFC3339),
		IdempotencyKey:  "domain-" + name + "-" + suffix + "-idem",
		Arguments:       cloneMap(mock.Arguments),
	}
}

func firstSupported(descriptor contract.ServiceDescriptor, candidates ...string) (string, bool) {
	for _, candidate := range candidates {
		if contract.ServiceDescriptorSupportsInterface(descriptor, candidate) {
			return candidate, true
		}
	}
	return "", false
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
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok {
		return fmt.Errorf("error %T is not a structured contract error: %w", err, err)
	}
	if validationErr := contract.ValidateErrorEnvelope(structured.Envelope); validationErr != nil {
		return fmt.Errorf("invalid structured error envelope: %w", validationErr)
	}
	return validateSchema(env, "error-envelope.schema.json", structured.Envelope)
}

func authorizationError(env harnessports.ProfileEnvironment, err error) error {
	if err := structuredError(env, err); err != nil {
		return err
	}
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok {
		return fmt.Errorf("error %T is not a structured contract error", err)
	}
	if !strings.HasPrefix(structured.Envelope.Category, "authorization") {
		return fmt.Errorf("expected authorization error category, got %q", structured.Envelope.Category)
	}
	return nil
}

func safeCheckName(value string) string {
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
