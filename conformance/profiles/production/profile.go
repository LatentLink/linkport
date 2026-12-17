// Package production implements production conformance profiles: safety and
// effectful gating, degraded/offline operation, resource/timing, live/
// simulation separation, trust/audit, and cross-domain compatibility.
package production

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
)

// Version is the production profile suite version reported in conformance
// reports.
const Version = "1.0.0"

// Production profile names.
const (
	ProfileSafetyEffectful = "production-safety-effectful"
	ProfileDegradedOffline = "production-degraded-offline"
	ProfileResourceTiming  = "production-resource-timing"
	ProfileLiveSimulation  = "production-live-simulation"
	ProfileTrustAudit      = "production-trust-audit"
	ProfileCrossDomain     = "production-cross-domain"
)

const (
	kindSafetyEffectful = "safety-effectful"
	kindDegradedOffline = "degraded-offline"
	kindResourceTiming  = "resource-timing"
	kindLiveSimulation  = "live-simulation"
	kindTrustAudit      = "trust-audit"
	kindCrossDomain     = "cross-domain"
)

// Profile executes one production conformance profile category.
type Profile struct {
	kind string
}

// NewSafetyEffectful constructs the safety/effectful production profile.
func NewSafetyEffectful() Profile { return Profile{kind: kindSafetyEffectful} }

// NewDegradedOffline constructs the degraded/offline production profile.
func NewDegradedOffline() Profile { return Profile{kind: kindDegradedOffline} }

// NewResourceTiming constructs the resource/timing production profile.
func NewResourceTiming() Profile { return Profile{kind: kindResourceTiming} }

// NewLiveSimulation constructs the live/simulation-separation production profile.
func NewLiveSimulation() Profile { return Profile{kind: kindLiveSimulation} }

// NewTrustAudit constructs the trust/audit production profile.
func NewTrustAudit() Profile { return Profile{kind: kindTrustAudit} }

// NewCrossDomain constructs the cross-domain production profile.
func NewCrossDomain() Profile { return Profile{kind: kindCrossDomain} }

// All returns the six production profiles in deterministic order. Each profile
// expects a fresh, running, registered, or stopped subject; every production
// profile run ends degraded/contained, so use a fresh subject (or re-register)
// between profile runs.
func All() []Profile {
	return []Profile{
		NewSafetyEffectful(),
		NewDegradedOffline(),
		NewResourceTiming(),
		NewLiveSimulation(),
		NewTrustAudit(),
		NewCrossDomain(),
	}
}

// Name returns the production profile name.
func (p Profile) Name() string {
	if p.kind == "" {
		return "production"
	}
	return "production-" + p.kind
}

// Version returns the production profile suite version.
func (p Profile) Version() string { return Version }

// Classification classifies production profile reports as production-assurance
// contract verification.
func (p Profile) Classification() harnessports.ProfileClassification {
	return harnessports.ProfileClassification{
		ReportType:     harnessports.ReportTypeVerification,
		AssuranceTrack: harnessports.AssuranceTrackProductionAssurance,
	}
}

// Kind returns the profile category identifier.
func (p Profile) Kind() string { return p.kind }

// Run executes the selected production profile checks.
func (p Profile) Run(ctx context.Context, env harnessports.ProfileEnvironment) []harnessports.CheckResult {
	rec := &checkRecorder{profile: p.Name()}
	rec.add("LP-REQ-032", "production_profile_metadata", profileMetadataError(p))
	switch p.kind {
	case kindSafetyEffectful:
		p.runSafetyEffectful(ctx, env, rec)
	case kindDegradedOffline:
		p.runDegradedOffline(ctx, env, rec)
	case kindResourceTiming:
		p.runResourceTiming(ctx, env, rec)
	case kindLiveSimulation:
		p.runLiveSimulation(ctx, env, rec)
	case kindTrustAudit:
		p.runTrustAudit(ctx, env, rec)
	case kindCrossDomain:
		p.runCrossDomain(ctx, env, rec)
	default:
		rec.add("LP-REQ-032", "production_profile_name", fmt.Errorf("unknown production profile %q", p.kind))
	}
	diceResult := dice.Run(ctx, env, dice.Options{
		Profile:          p.Name(),
		ScenarioPrefix:   "production",
		InteractionTurns: 2,
	})
	rec.results = append(rec.results, diceResult.Checks...)
	return rec.results
}

func profileMetadataError(p Profile) error {
	if strings.TrimSpace(p.kind) == "" {
		return errors.New("production profile kind must not be empty")
	}
	if strings.TrimSpace(p.Name()) == "" || strings.TrimSpace(p.Version()) == "" {
		return errors.New("production profile name/version must not be empty")
	}
	return nil
}

type checkRecorder struct {
	profile string
	results []harnessports.CheckResult
}

func (r *checkRecorder) add(requirement, check string, err error) {
	result := harnessports.CheckResult{
		Requirement: requirement,
		Profile:     r.profile,
		Check:       check,
		Passed:      err == nil,
	}
	if err != nil {
		result.Detail = err.Error()
	}
	r.results = append(r.results, result)
}

func ensureProductionSubject(ctx context.Context, env harnessports.ProfileEnvironment) (contract.SessionState, string, error) {
	manifest := core.DefaultManifest()
	health, healthErr := env.Subject.Health(ctx)
	registeredAdaptorID := ""
	if healthErr != nil {
		if _, err := env.Subject.Register(ctx, manifest); err != nil {
			return contract.SessionState{}, "", fmt.Errorf("register production subject: %w", err)
		}
		if _, err := env.Subject.Start(ctx); err != nil {
			return contract.SessionState{}, "", fmt.Errorf("start production subject: %w", err)
		}
		registeredAdaptorID = manifest.AdaptorID
	} else {
		switch health.State {
		case contract.LifecycleRunning:
		case contract.LifecycleRegistered, contract.LifecycleStopped:
			if _, err := env.Subject.Start(ctx); err != nil {
				return contract.SessionState{}, "", fmt.Errorf("start production subject: %w", err)
			}
		default:
			return contract.SessionState{}, "", fmt.Errorf("production profile requires running subject, got %q", health.State)
		}
	}
	session, err := env.Subject.SessionState(ctx)
	if err != nil {
		return contract.SessionState{}, "", err
	}
	if session.Mode != contract.ModeSimulation {
		if _, err := env.Subject.TransitionMode(ctx, contract.ModeTransition{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			FromMode:        session.Mode,
			ToMode:          contract.ModeSimulation,
			Reason:          "production profile requires simulation baseline",
			Timestamp:       clockTime(env).Format(time.RFC3339),
			CorrelationID:   new("production-baseline-mode"),
		}); err != nil {
			return contract.SessionState{}, "", fmt.Errorf("transition production subject to simulation: %w", err)
		}
		session.Mode = contract.ModeSimulation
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

func effectfulDescriptor(profileName string) contract.ServiceDescriptor {
	d := core.DefaultEffectfulServiceDescriptor()
	d.ServiceID = "production.action.move"
	d.ConformanceProfile = profileName
	d.Link = contract.ServiceDescriptorLink{
		RequiredConnectivity: contract.LinkStateIntermittent,
		OfflineCapable:       true,
		StoreForward:         new(true),
		DelayTolerance:       new("60s"),
	}
	d.Timing.Freshness = new("5s")
	d.Timing.ValidityWindow = new("60s")
	d.Resources = contract.ServiceDescriptorResources{
		BudgetRef: new("schema://budget/production-action"),
		Cost:      map[string]any{"compute": 1, "energy": 1},
	}
	d.Telemetry.Events = []string{"command", "authorization", "mode_transition", "cancel", "fallback", "abort", "audit"}
	d.Telemetry.Visibility = []string{contract.VisibilityAgent, contract.VisibilityEvaluator}
	d.Telemetry.Provenance = new(true)
	d.Telemetry.Replay = new(true)
	d.Trust = contract.ServiceDescriptorTrust{
		IdentityRequired:   true,
		AttestationRef:     new("attestation://production/endpoint"),
		RevocationHandling: new("quarantine"),
	}
	d.Limitations = []string{"Production conformance profile fixture; illustrative metadata"}
	return d
}

func evaluatorDescriptor(profileName string) contract.ServiceDescriptor {
	d := core.DefaultEvaluatorOnlyServiceDescriptor()
	d.ServiceID = "production.service.evaluator"
	d.ConformanceProfile = profileName
	d.Limitations = []string{"Production evaluator-only service fixture"}
	return d
}

func leaseFor(descriptor contract.ServiceDescriptor, authorizationID, adaptorID, mode string, now time.Time) contract.AuthorizationDecision {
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
		CorrelationID: "corr-" + authorizationID,
	}
}

func interfaceRequest(descriptor contract.ServiceDescriptor, interfaceMode, suffix string) contract.ServiceInterfaceRequest {
	name := checkName(descriptor.ServiceID)
	return contract.ServiceInterfaceRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       "production-" + name + "-" + suffix,
		ServiceID:       descriptor.ServiceID,
		Interface:       interfaceMode,
		CorrelationID:   "production-" + name + "-" + suffix + "-corr",
		Parameters:      map[string]any{"production": true},
	}
}

func commandRequest(descriptor contract.ServiceDescriptor, mode, suffix string, env harnessports.ProfileEnvironment) contract.CommandRequest {
	name := checkName(descriptor.ServiceID)
	now := clockTime(env)
	return contract.CommandRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CommandID:       "production-" + name + "-" + suffix,
		ServiceID:       descriptor.ServiceID,
		Mode:            mode,
		CorrelationID:   "production-" + name + "-" + suffix + "-corr",
		Deadline:        now.Add(time.Minute).Format(time.RFC3339),
		IdempotencyKey:  "production-" + name + "-" + suffix + "-idem",
		Arguments:       map[string]any{"production": true},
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

func authorizationError(env harnessports.ProfileEnvironment, err error) error {
	if err := structuredError(env, err); err != nil {
		return err
	}
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil {
		return fmt.Errorf("error %T is not a structured contract error", err)
	}
	if !strings.HasPrefix(structured.Envelope.Category, "authorization") {
		return fmt.Errorf("expected authorization error category, got %q", structured.Envelope.Category)
	}
	return nil
}

func structuredErrorWithCode(env harnessports.ProfileEnvironment, err error, wantCode string) error {
	if err := structuredError(env, err); err != nil {
		return err
	}
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil {
		return fmt.Errorf("error %T is not a structured contract error", err)
	}
	if structured.Envelope.Code != wantCode {
		return fmt.Errorf("structured error code = %q, want %q", structured.Envelope.Code, wantCode)
	}
	return nil
}

func hasEventType(events []contract.EventEnvelope, eventType string) bool {
	for _, event := range events {
		if event.EventType == eventType {
			return true
		}
	}
	return false
}

func hasEventTypeWithPayloadValue(events []contract.EventEnvelope, eventType, payloadKey, want string) bool {
	for _, event := range events {
		if event.EventType != eventType {
			continue
		}
		if got, ok := event.Payload[payloadKey].(string); ok && got == want {
			return true
		}
	}
	return false
}

func registerProductionService(ctx context.Context, env harnessports.ProfileEnvironment, descriptor contract.ServiceDescriptor, provider harnessports.ServiceProvider) error {
	descriptorErr := errors.Join(
		validateSchema(env, "service-descriptor.schema.json", descriptor),
		contract.ValidateServiceDescriptor(descriptor),
	)
	if descriptorErr != nil {
		return descriptorErr
	}
	registered, err := env.Subject.RegisterService(ctx, descriptor, provider)
	if err != nil {
		return err
	}
	registrationErr := errors.Join(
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
	return registrationErr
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

type baseline struct {
	lastAuditID string
	lastEventID string
}

func captureBaseline(ctx context.Context, env harnessports.ProfileEnvironment) (baseline, error) {
	audits, auditErr := env.Subject.AuditEvents(ctx)
	if auditErr != nil {
		return baseline{}, fmt.Errorf("snapshot audit events: %w", auditErr)
	}
	events, eventsErr := env.Subject.Events(ctx)
	if eventsErr != nil {
		return baseline{}, fmt.Errorf("snapshot telemetry events: %w", eventsErr)
	}
	return baseline{lastAuditID: lastAuditID(audits), lastEventID: lastEventID(events)}, nil
}

func lastEventID(events []contract.EventEnvelope) string {
	if len(events) == 0 {
		return ""
	}
	return events[len(events)-1].EventID
}

func lastAuditID(audits []contract.AuditEvent) string {
	if len(audits) == 0 {
		return ""
	}
	return audits[len(audits)-1].AuditID
}

func eventsSince(events []contract.EventEnvelope, base baseline) ([]contract.EventEnvelope, error) {
	return sliceSinceID(events, base.lastEventID, func(event contract.EventEnvelope) string { return event.EventID })
}

func auditsSince(audits []contract.AuditEvent, base baseline) ([]contract.AuditEvent, error) {
	return sliceSinceID(audits, base.lastAuditID, func(audit contract.AuditEvent) string { return audit.AuditID })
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
	// Bounded retention may have evicted the baseline entry; all retained
	// entries are then newer than the baseline.
	return entries, nil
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

func verifySuccessfulCommandAudit(ctx context.Context, env harnessports.ProfileEnvironment, base baseline, serviceID, correlationID string) error {
	audits, err := env.Subject.AuditEvents(ctx)
	if err != nil {
		return err
	}
	newAudits, err := auditsSince(audits, base)
	if err != nil {
		return err
	}
	for _, audit := range newAudits {
		if audit.EventType != contract.AuditEventTypeCommand {
			continue
		}
		if audit.ServiceID != nil && *audit.ServiceID == serviceID &&
			audit.CorrelationID == correlationID && audit.Outcome != "refused" {
			return validateSchema(env, "audit-event.schema.json", audit)
		}
	}
	return fmt.Errorf("missing successful audit_command for service %q correlation %q", serviceID, correlationID)
}

func verifyConstraintAudit(ctx context.Context, env harnessports.ProfileEnvironment, base baseline, descriptor contract.ServiceDescriptor, correlationID string) error {
	audits, err := env.Subject.AuditEvents(ctx)
	if err != nil {
		return err
	}
	newAudits, err := auditsSince(audits, base)
	if err != nil {
		return err
	}
	matched := false
	for _, audit := range newAudits {
		if audit.EventType != contract.AuditEventTypeConstraint {
			continue
		}
		if audit.ServiceID == nil || *audit.ServiceID != descriptor.ServiceID || audit.CorrelationID != correlationID {
			continue
		}
		matched = true
		for _, constraint := range descriptor.ConstraintsRef {
			if !payloadContainsString(audit.Evidence["constraints_ref"], constraint) {
				return fmt.Errorf("constraint audit constraints_ref missing descriptor constraint %q", constraint)
			}
		}
		outcome, _ := audit.Evidence["outcome"].(string)
		switch outcome {
		case "allowed":
			for _, constraint := range descriptor.ConstraintsRef {
				if !payloadContainsString(audit.Evidence["checked_refs"], constraint) {
					return fmt.Errorf("constraint audit checked_refs do not cover descriptor constraint %q", constraint)
				}
			}
		case "delegated":
		default:
			return fmt.Errorf("constraint audit outcome = %q, want allowed or delegated", outcome)
		}
		if err := validateSchema(env, "audit-event.schema.json", audit); err != nil {
			return err
		}
	}
	if !matched {
		return fmt.Errorf("missing audit_constraint for service %q correlation %q", descriptor.ServiceID, correlationID)
	}
	return nil
}

func verifyModeTransitionRefusalAudit(ctx context.Context, env harnessports.ProfileEnvironment, base baseline, correlationID, wantCode string) error {
	audits, err := env.Subject.AuditEvents(ctx)
	if err != nil {
		return err
	}
	newAudits, err := auditsSince(audits, base)
	if err != nil {
		return err
	}
	matched := false
	for _, audit := range newAudits {
		if audit.EventType != contract.AuditEventTypeModeTransition ||
			audit.CorrelationID != correlationID ||
			audit.Outcome != "refused" {
			continue
		}
		matched = true
		if audit.Evidence["code"] != wantCode {
			return fmt.Errorf("mode-transition refusal audit code = %v, want %q", audit.Evidence["code"], wantCode)
		}
		if err := validateSchema(env, "audit-event.schema.json", audit); err != nil {
			return err
		}
	}
	if !matched {
		return fmt.Errorf("missing refused audit_mode_transition correlation %q", correlationID)
	}
	return nil
}
