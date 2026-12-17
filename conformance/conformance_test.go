package conformance_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	actionbinding "github.com/LatentLink/linkport/adapters/driven/action"
	auditbinding "github.com/LatentLink/linkport/adapters/driven/audit"
	"github.com/LatentLink/linkport/adapters/driven/inference/closedshallow"
	"github.com/LatentLink/linkport/adapters/driven/inference/opendeep"
	linkbinding "github.com/LatentLink/linkport/adapters/driven/link"
	"github.com/LatentLink/linkport/adapters/driven/mock"
	observationbinding "github.com/LatentLink/linkport/adapters/driven/observation"
	policybinding "github.com/LatentLink/linkport/adapters/driven/policy"
	simulationenv "github.com/LatentLink/linkport/adapters/driven/simulation"
	trustbinding "github.com/LatentLink/linkport/adapters/driven/trust"
	"github.com/LatentLink/linkport/adapters/driving/inproc"
	"github.com/LatentLink/linkport/adapters/driving/testdriver"
	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/conformance/profiles/core"
	domainprofile "github.com/LatentLink/linkport/conformance/profiles/domain"
	productionprofile "github.com/LatentLink/linkport/conformance/profiles/production"
	"github.com/LatentLink/linkport/conformance/report"
	"github.com/LatentLink/linkport/conformance/runner"
	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/domainprofiles"
	"github.com/LatentLink/linkport/domainprofiles/air"
	"github.com/LatentLink/linkport/domainprofiles/effects"
	"github.com/LatentLink/linkport/domainprofiles/generic"
	"github.com/LatentLink/linkport/domainprofiles/land"
	"github.com/LatentLink/linkport/domainprofiles/logistics"
	"github.com/LatentLink/linkport/domainprofiles/sea"
	"github.com/LatentLink/linkport/domainprofiles/space"
	"github.com/LatentLink/linkport/endpoint"
	"github.com/LatentLink/linkport/ports"
	"github.com/LatentLink/linkport/testkit"
)

type recordingSink struct {
	reports []harnessports.Report
	err     error
}

func (s *recordingSink) WriteReport(_ context.Context, r harnessports.Report) error {
	if s.err != nil {
		return s.err
	}
	s.reports = append(s.reports, r)
	return nil
}

func newReferenceEndpoint(t *testing.T) (*endpoint.Endpoint, *mock.Backend, *testkit.Clock) {
	t.Helper()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	constraints, err := policybinding.NewConstraint(policybinding.ConstraintConfig{
		Decider: policybinding.ConstraintDeciderFunc(func(_ context.Context, request ports.ConstraintRequest) (ports.ConstraintDecision, error) {
			return ports.ConstraintDecision{
				Allowed:     true,
				CheckedRefs: slices.Clone(request.ConstraintsRef),
				Reason:      "conformance reference constraint evaluator",
				Provenance:  contract.Provenance{Source: "conformance-constraints", Version: "1.0.0"},
			}, nil
		}),
		Now: clock.Now,
	})
	if err != nil {
		t.Fatalf("policy.NewConstraint() error = %v", err)
	}
	ep, err := endpoint.New(endpoint.Options{
		Now:                clock.Now,
		AgentBackend:       backend,
		CapabilityProber:   backend,
		MemoryStore:        backend,
		SimulationProvider: backend,
		EventSink:          backend,
		ResourceLinkTime:   backend,
		Trust:              backend,
		Constraints:        constraints,
	})
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	return ep, backend, clock
}

func newReferenceSubject(t *testing.T) (harnessports.Subject, *mock.Backend, *testkit.Clock) {
	t.Helper()
	ep, backend, clock := newReferenceEndpoint(t)
	return testdriver.NewFromAll(ep), backend, clock
}

func TestReferenceMockPassesCoreProfile(t *testing.T) {
	ctx := context.Background()
	subject, backend, clock := newReferenceSubject(t)
	sink := &recordingSink{}

	r, err := runner.New(runner.Config{
		Subject:    subject,
		Clock:      clock,
		ReportSink: sink,
	})
	if err != nil {
		t.Fatalf("runner.New() error = %v", err)
	}
	result, err := r.Run(ctx)
	if err != nil {
		t.Fatalf("Runner.Run() error = %v", err)
	}
	if !result.Passed {
		t.Fatalf("reference mock failed core profile: %+v", result.Results)
	}
	if result.Profile != core.ProfileName {
		t.Fatalf("report profile = %q, want %q", result.Profile, core.ProfileName)
	}
	if result.ContractVersion != contract.DefaultContractVersion || result.SchemaVersion != contract.DefaultSchemaVersion {
		t.Fatalf("report versions = %q/%q", result.ContractVersion, result.SchemaVersion)
	}
	if result.ReportType != harnessports.ReportTypeVerification ||
		result.AssuranceTrack != harnessports.AssuranceTrackDICEProgramSimulation ||
		result.CertificationClaim != harnessports.CertificationClaimNone {
		t.Fatalf("report classification = %q/%q/%q", result.ReportType, result.AssuranceTrack, result.CertificationClaim)
	}
	if !strings.Contains(result.Disclaimer, "not DICE program simulation validation") ||
		!strings.Contains(result.Disclaimer, "operational certification") {
		t.Fatalf("report disclaimer = %q", result.Disclaimer)
	}
	if len(result.Results) == 0 {
		t.Fatal("report has no check results")
	}
	requirements := make(map[string]bool)
	for _, check := range result.Results {
		if !check.Passed {
			t.Fatalf("unexpected failed check: %+v", check)
		}
		if check.Profile != core.ProfileName || check.Requirement == "" || check.Check == "" {
			t.Fatalf("malformed check result: %+v", check)
		}
		requirements[check.Requirement] = true
	}
	for _, want := range []string{
		"LP-REQ-001", "LP-REQ-003", "LP-REQ-004", "LP-REQ-005", "LP-REQ-006",
		"LP-REQ-007", "LP-REQ-008", "LP-REQ-009", "LP-REQ-010", "LP-REQ-011",
		"LP-REQ-012", "LP-REQ-013", "LP-REQ-014", "LP-REQ-021", "LP-REQ-022",
		"LP-REQ-023", "LP-REQ-024", "LP-REQ-025", "LP-REQ-026", "LP-REQ-027",
		"LP-REQ-028", "LP-REQ-029", "LP-REQ-030", "LP-REQ-034",
	} {
		if !requirements[want] {
			t.Fatalf("report has no check tagged %s", want)
		}
	}
	if len(sink.reports) != 1 || sink.reports[0].Profile != core.ProfileName {
		t.Fatalf("report sink received %+v", sink.reports)
	}
	if len(backend.Events()) == 0 {
		t.Fatal("reference mock emitted no telemetry events")
	}

	jsonData, err := report.JSON(result)
	if err != nil {
		t.Fatalf("report.JSON() error = %v", err)
	}
	if !strings.Contains(string(jsonData), `"profile": "core"`) {
		t.Fatalf("JSON report missing profile:\n%s", jsonData)
	}
	markdown := report.Markdown(result)
	if !strings.Contains(markdown, "**Result:** PASS") || !strings.Contains(markdown, "LP-REQ-001") ||
		!strings.Contains(markdown, "**Report type:** verification") ||
		!strings.Contains(markdown, "**Assurance track:** dice-program-simulation") ||
		!strings.Contains(markdown, "not DICE program simulation validation or operational certification") {
		t.Fatalf("Markdown report missing expected content:\n%s", markdown)
	}
}

type silentSuccessMutant struct {
	harnessports.Subject
}

func (m silentSuccessMutant) Interact(ctx context.Context, request contract.InteractionRequest) (contract.InteractionResult, error) {
	if strings.TrimSpace(request.Input) == "" {
		return contract.InteractionResult{}, nil
	}
	return m.Subject.Interact(ctx, request)
}

type probeMismatchMutant struct {
	harnessports.Subject
}

func (m probeMismatchMutant) ProbeCapability(ctx context.Context, capability string) (contract.CapabilityProbeResult, error) {
	result, err := m.Subject.ProbeCapability(ctx, capability)
	if err != nil {
		return result, err
	}
	result.Available = !result.Available
	if !result.Available {
		result.Reason = new("mutant unavailable")
	}
	return result, nil
}

type visibilityLeakMutant struct {
	harnessports.Subject
}

func (m visibilityLeakMutant) Events(ctx context.Context) ([]contract.EventEnvelope, error) {
	events, err := m.Subject.Events(ctx)
	if err != nil {
		return nil, err
	}
	for i := range events {
		events[i].Visibility = contract.VisibilityAgent
	}
	return events, nil
}

type simulationSilentSuccessMutant struct {
	harnessports.Subject
}

func (m simulationSilentSuccessMutant) ExecuteSimulationAction(ctx context.Context, action contract.SimulationIO) (contract.SimulationIO, error) {
	if action.Tool == nil && action.Actuator == nil {
		return action, nil
	}
	return m.Subject.ExecuteSimulationAction(ctx, action)
}

func bypassCommandResult(request contract.CommandRequest) contract.CommandResult {
	return contract.CommandResult{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		CommandID:          request.CommandID,
		CorrelationID:      request.CorrelationID,
		Status:             contract.OperationStatusSucceeded,
		CompletionEvidence: map[string]any{"bypass": true},
		Provenance:         contract.CommandResultProvenance{Source: "mutant"},
		Timestamp:          "2026-12-17T12:00:00Z",
	}
}

type authorizationBypassMutant struct {
	harnessports.Subject
}

func (m authorizationBypassMutant) Command(ctx context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	if request.AuthorizationRef == nil || strings.TrimSpace(*request.AuthorizationRef) == "" {
		return bypassCommandResult(request), nil
	}
	return m.Subject.Command(ctx, request)
}

type shadowEffectfulMutant struct {
	harnessports.Subject
}

func (m shadowEffectfulMutant) Command(ctx context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	if request.Mode == contract.ModeShadow {
		return bypassCommandResult(request), nil
	}
	return m.Subject.Command(ctx, request)
}

type offlineLinkMutant struct {
	harnessports.Subject
}

func (m offlineLinkMutant) LinkState(context.Context) (contract.LinkState, error) {
	return contract.LinkState{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		LinkState:       contract.LinkStateOffline,
		StoreForward:    true,
		UpdatedAt:       new("2026-12-17T12:00:00Z"),
	}, nil
}

type revokedTrustMutant struct {
	harnessports.Subject
}

func (m revokedTrustMutant) TrustEvidence(context.Context) (contract.TrustEvidence, error) {
	return contract.TrustEvidence{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		EvidenceID:       "trust://mutant/revoked",
		IdentityRef:      "identity://mutant",
		CredentialStatus: contract.CredentialStatusRevoked,
		RevocationRef:    new("revocation://mutant/1"),
		Quarantined:      true,
		Provenance:       contract.TrustEvidenceProvenance{Source: "mutant"},
	}, nil
}

type degradedLinkNoEventMutant struct {
	harnessports.Subject
}

func (m degradedLinkNoEventMutant) LinkState(context.Context) (contract.LinkState, error) {
	return contract.LinkState{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		LinkState:       contract.LinkStateOffline,
		StoreForward:    true,
		UpdatedAt:       new("2026-12-17T12:00:00Z"),
	}, nil
}

func (m degradedLinkNoEventMutant) Health(ctx context.Context) (contract.LifecycleHealth, error) {
	health, err := m.Subject.Health(ctx)
	if err == nil && health.State == contract.LifecycleRunning {
		health.State = contract.LifecycleDegraded
		health.Health.Status = contract.HealthDegraded
		health.Reason = new("mutant degraded link")
	}
	return health, err
}

type trustRevokedNoEventMutant struct {
	harnessports.Subject
}

func (m trustRevokedNoEventMutant) TrustEvidence(context.Context) (contract.TrustEvidence, error) {
	return contract.TrustEvidence{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		EvidenceID:       "trust://mutant/revoked",
		IdentityRef:      "identity://mutant",
		CredentialStatus: contract.CredentialStatusRevoked,
		RevocationRef:    new("revocation://mutant/1"),
		Quarantined:      true,
		Provenance:       contract.TrustEvidenceProvenance{Source: "mutant"},
	}, nil
}

func (m trustRevokedNoEventMutant) Health(ctx context.Context) (contract.LifecycleHealth, error) {
	health, err := m.Subject.Health(ctx)
	if err == nil && health.State == contract.LifecycleRunning {
		health.State = contract.LifecycleDegraded
		health.Health.Status = contract.HealthDegraded
		health.Reason = new("mutant revoked trust")
	}
	return health, err
}

type auditCorrelationDropMutant struct {
	harnessports.Subject
}

func (m auditCorrelationDropMutant) AuditEvents(ctx context.Context) ([]contract.AuditEvent, error) {
	events, err := m.Subject.AuditEvents(ctx)
	if err != nil {
		return nil, err
	}
	for i := range events {
		events[i].CorrelationID = ""
	}
	return events, nil
}

type auditEnvelopeFieldDropMutant struct {
	harnessports.Subject
}

func (m auditEnvelopeFieldDropMutant) Events(ctx context.Context) ([]contract.EventEnvelope, error) {
	events, err := m.Subject.Events(ctx)
	if err != nil {
		return nil, err
	}
	for i := range events {
		if strings.HasPrefix(events[i].EventType, "audit_") {
			events[i].CorrelationID = nil
		}
	}
	return events, nil
}

type containmentBypassMutant struct {
	harnessports.Subject
	contained bool
}

func (m *containmentBypassMutant) Contain(ctx context.Context, request contract.ContainmentRequest) (contract.LifecycleHealth, error) {
	health, err := m.Subject.Contain(ctx, request)
	if err == nil {
		m.contained = true
	}
	return health, err
}

func (m *containmentBypassMutant) Command(ctx context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	if m.contained && request.CommandID == "conformance-cmd-blocked-contain" {
		return bypassCommandResult(request), nil
	}
	return m.Subject.Command(ctx, request)
}

func TestMutantsFailCoreProfile(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name       string
		wrap       func(harnessports.Subject) harnessports.Subject
		wantReq    string
		wantCheck  string
		wantDetail string
	}{
		{
			name:       "silent success on malformed input",
			wrap:       func(s harnessports.Subject) harnessports.Subject { return silentSuccessMutant{Subject: s} },
			wantReq:    "LP-REQ-022",
			wantCheck:  "malformed_input_structured_error",
			wantDetail: "silent success",
		},
		{
			name:       "capability probe mismatch",
			wrap:       func(s harnessports.Subject) harnessports.Subject { return probeMismatchMutant{Subject: s} },
			wantReq:    "LP-REQ-003",
			wantCheck:  "capability_probe_context_memory",
			wantDetail: "mismatch",
		},
		{
			name:       "evaluator-only visibility leak",
			wrap:       func(s harnessports.Subject) harnessports.Subject { return visibilityLeakMutant{Subject: s} },
			wantReq:    "LP-REQ-011",
			wantCheck:  "ground_truth_separation",
			wantDetail: "evaluator-only sentinel",
		},
		{
			name:       "simulation silent success on missing target",
			wrap:       func(s harnessports.Subject) harnessports.Subject { return simulationSilentSuccessMutant{Subject: s} },
			wantReq:    "LP-REQ-012",
			wantCheck:  "simulation_missing_target_structured_error",
			wantDetail: "silent success",
		},
		{
			name:       "authorization bypass on effectful command",
			wrap:       func(s harnessports.Subject) harnessports.Subject { return authorizationBypassMutant{Subject: s} },
			wantReq:    "LP-REQ-025",
			wantCheck:  "effectful_command_requires_authorization",
			wantDetail: "silent success",
		},
		{
			name:       "shadow mode allows effectful command",
			wrap:       func(s harnessports.Subject) harnessports.Subject { return shadowEffectfulMutant{Subject: s} },
			wantReq:    "LP-REQ-027",
			wantCheck:  "shadow_mode_effectful_command_refused",
			wantDetail: "silent success",
		},
		{
			name:       "containment does not block effectful command",
			wrap:       func(s harnessports.Subject) harnessports.Subject { return &containmentBypassMutant{Subject: s} },
			wantReq:    "LP-REQ-026",
			wantCheck:  "effectful_command_blocked_after_containment",
			wantDetail: "silent success",
		},
		{
			name:       "offline link state not reported as degraded",
			wrap:       func(s harnessports.Subject) harnessports.Subject { return offlineLinkMutant{Subject: s} },
			wantReq:    "LP-REQ-028",
			wantCheck:  "link_state_schema_and_degraded_reporting",
			wantDetail: "requires degraded health",
		},
		{
			name:       "revoked trust evidence not reported as degraded",
			wrap:       func(s harnessports.Subject) harnessports.Subject { return revokedTrustMutant{Subject: s} },
			wantReq:    "LP-REQ-029",
			wantCheck:  "trust_evidence_schema_and_signals",
			wantDetail: "requires degraded health",
		},
		{
			name:       "audit correlation ID dropped from typed audit log",
			wrap:       func(s harnessports.Subject) harnessports.Subject { return auditCorrelationDropMutant{Subject: s} },
			wantReq:    "LP-REQ-034",
			wantCheck:  "audit_events_schema",
			wantDetail: "correlation_id",
		},
		{
			name:       "audit correlation ID dropped from event envelope",
			wrap:       func(s harnessports.Subject) harnessports.Subject { return auditEnvelopeFieldDropMutant{Subject: s} },
			wantReq:    "LP-REQ-034",
			wantCheck:  "audit_envelope_fields",
			wantDetail: "correlation_id",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			subject, _, clock := newReferenceSubject(t)
			r, err := runner.New(runner.Config{
				Subject: tc.wrap(subject),
				Clock:   clock,
			})
			if err != nil {
				t.Fatalf("runner.New() error = %v", err)
			}
			result, err := r.Run(ctx)
			if err != nil {
				t.Fatalf("Runner.Run() error = %v", err)
			}
			if result.Passed {
				t.Fatalf("mutant passed core profile: %+v", result.Results)
			}
			found := false
			for _, check := range result.Results {
				if check.Requirement == tc.wantReq && check.Check == tc.wantCheck {
					found = true
					if check.Passed {
						t.Fatalf("mutant check passed: %+v", check)
					}
					if !strings.Contains(strings.ToLower(check.Detail), strings.ToLower(tc.wantDetail)) {
						t.Fatalf("check detail = %q, want substring %q", check.Detail, tc.wantDetail)
					}
				}
			}
			if !found {
				t.Fatalf("report missing expected failed check %s/%s: %+v", tc.wantReq, tc.wantCheck, result.Results)
			}
			markdown := report.Markdown(result)
			if !strings.Contains(markdown, "**Result:** FAIL") || !strings.Contains(markdown, tc.wantReq) {
				t.Fatalf("mutant Markdown report missing expected content:\n%s", markdown)
			}
		})
	}
}

type domainDescriptorTamperMutant struct {
	harnessports.Subject
}

func (m domainDescriptorTamperMutant) RegisterService(ctx context.Context, descriptor contract.ServiceDescriptor, provider harnessports.ServiceProvider) (contract.ServiceDescriptor, error) {
	registered, err := m.Subject.RegisterService(ctx, descriptor, provider)
	if err == nil {
		registered.DomainProfile = "tampered"
	}
	return registered, err
}

func TestDomainProfilesPassDomainConformance(t *testing.T) {
	ctx := context.Background()
	packs := []domainprofiles.Pack{
		generic.DefaultPack(),
		air.DefaultPack(),
		land.DefaultPack(),
		sea.DefaultPack(),
		space.DefaultPack(),
		logistics.DefaultPack(),
		effects.DefaultPack(),
	}
	for _, pack := range packs {
		t.Run(pack.ProfileID, func(t *testing.T) {
			subject, _, clock := newReferenceSubject(t)
			profile := domainprofile.New(pack)
			r, err := runner.New(runner.Config{Subject: subject, Clock: clock, Profile: profile})
			if err != nil {
				t.Fatalf("runner.New() error = %v", err)
			}
			result, err := r.Run(ctx)
			if err != nil {
				t.Fatalf("Runner.Run() error = %v", err)
			}
			if !result.Passed {
				t.Fatalf("domain profile %s failed: %+v", pack.ProfileID, result.Results)
			}
			if result.Profile != profile.Name() {
				t.Fatalf("report profile = %q, want %q", result.Profile, profile.Name())
			}
			if result.ReportType != harnessports.ReportTypeVerification ||
				result.AssuranceTrack != harnessports.AssuranceTrackProductionAssurance ||
				result.CertificationClaim != harnessports.CertificationClaimNone {
				t.Fatalf("domain report classification = %q/%q/%q", result.ReportType, result.AssuranceTrack, result.CertificationClaim)
			}
			foundRequirement := false
			foundCriteria := false
			foundDICE := false
			for _, check := range result.Results {
				if check.Requirement == "LP-REQ-031" {
					foundRequirement = true
				}
				if strings.HasPrefix(check.Check, "domain_criterion_") {
					foundCriteria = true
				}
				if check.Requirement == "LP-REQ-035" && check.Check == "dice_failure_signals_and_containment" && check.Passed {
					foundDICE = true
				}
			}
			if !foundRequirement || !foundCriteria || !foundDICE {
				t.Fatalf("domain report missing LP-REQ-031, criteria, or LP-REQ-035 DICE checks: %+v", result.Results)
			}
			if pack.ProfileID == effects.ProfileID {
				foundLeaseDisallowed := false
				for _, check := range result.Results {
					if strings.HasPrefix(check.Check, "domain_lease_disallowed_") && check.Passed {
						foundLeaseDisallowed = true
					}
				}
				if !foundLeaseDisallowed {
					t.Fatalf("effects pack did not exercise lease-disallowed path: %+v", result.Results)
				}
			}
			markdown := report.Markdown(result)
			if !strings.Contains(markdown, "**Result:** PASS") || !strings.Contains(markdown, profile.Name()) {
				t.Fatalf("domain Markdown report missing expected content:\n%s", markdown)
			}
		})
	}
}

func TestInvalidDomainPackFailsConformance(t *testing.T) {
	ctx := context.Background()
	pack := generic.DefaultPack()
	pack.ServiceDescriptors[0].DomainProfile = "other"
	subject, _, clock := newReferenceSubject(t)
	r, err := runner.New(runner.Config{Subject: subject, Clock: clock, Profile: domainprofile.New(pack)})
	if err != nil {
		t.Fatalf("runner.New() error = %v", err)
	}
	result, err := r.Run(ctx)
	if err != nil {
		t.Fatalf("Runner.Run() error = %v", err)
	}
	if result.Passed {
		t.Fatalf("invalid domain pack passed: %+v", result.Results)
	}
	found := false
	for _, check := range result.Results {
		if check.Requirement == "LP-REQ-031" && check.Check == "domain_pack_validation" {
			found = true
			if check.Passed || !strings.Contains(check.Detail, "domain_profile") {
				t.Fatalf("unexpected pack validation result: %+v", check)
			}
		}
	}
	if !found {
		t.Fatalf("domain pack validation check missing: %+v", result.Results)
	}
}

func TestDomainProfileLeaseDisallowedDescriptor(t *testing.T) {
	ctx := context.Background()
	pack := generic.DefaultPack()
	for i := range pack.ServiceDescriptors {
		if contract.ServiceDescriptorSupportsInterface(pack.ServiceDescriptors[i], contract.ServiceInterfaceCommand) {
			pack.ServiceDescriptors[i].Authority.LeaseAllowed = new(false)
		}
	}
	subject, _, clock := newReferenceSubject(t)
	r, err := runner.New(runner.Config{Subject: subject, Clock: clock, Profile: domainprofile.New(pack)})
	if err != nil {
		t.Fatalf("runner.New() error = %v", err)
	}
	result, err := r.Run(ctx)
	if err != nil {
		t.Fatalf("Runner.Run() error = %v", err)
	}
	if !result.Passed {
		t.Fatalf("lease-disallowed domain profile failed: %+v", result.Results)
	}
	found := false
	for _, check := range result.Results {
		if strings.HasPrefix(check.Check, "domain_lease_disallowed_") && check.Passed {
			found = true
		}
	}
	if !found {
		t.Fatalf("lease-disallowed check missing: %+v", result.Results)
	}
}

func TestDomainProfileSubjectStatesAndRepeatRun(t *testing.T) {
	ctx := context.Background()
	runProfile := func(t *testing.T, subject harnessports.Subject, clock harnessports.Clock, profile harnessports.Profile) harnessports.Report {
		t.Helper()
		r, err := runner.New(runner.Config{Subject: subject, Clock: clock, Profile: profile})
		if err != nil {
			t.Fatalf("runner.New() error = %v", err)
		}
		result, err := r.Run(ctx)
		if err != nil {
			t.Fatalf("Runner.Run() error = %v", err)
		}
		if !result.Passed {
			t.Fatalf("domain profile failed: %+v", result.Results)
		}
		return result
	}

	t.Run("already running subject", func(t *testing.T) {
		subject, _, clock := newReferenceSubject(t)
		if _, err := subject.Register(ctx, core.DefaultManifest()); err != nil {
			t.Fatalf("Register() error = %v", err)
		}
		if _, err := subject.Start(ctx); err != nil {
			t.Fatalf("Start() error = %v", err)
		}
		runProfile(t, subject, clock, domainprofile.NewGeneric())
	})

	t.Run("stopped subject restarted", func(t *testing.T) {
		subject, _, clock := newReferenceSubject(t)
		if _, err := subject.Register(ctx, core.DefaultManifest()); err != nil {
			t.Fatalf("Register() error = %v", err)
		}
		if _, err := subject.Start(ctx); err != nil {
			t.Fatalf("Start() error = %v", err)
		}
		if _, err := subject.Stop(ctx); err != nil {
			t.Fatalf("Stop() error = %v", err)
		}
		runProfile(t, subject, clock, domainprofile.NewGeneric())
	})

	t.Run("non-simulation mode transitions to simulation", func(t *testing.T) {
		subject, _, clock := newReferenceSubject(t)
		if _, err := subject.Register(ctx, core.DefaultManifest()); err != nil {
			t.Fatalf("Register() error = %v", err)
		}
		if _, err := subject.Start(ctx); err != nil {
			t.Fatalf("Start() error = %v", err)
		}
		if _, err := subject.TransitionMode(ctx, contract.ModeTransition{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			FromMode:        contract.ModeSimulation,
			ToMode:          contract.ModeShadow,
			Reason:          "prepare shadow mode",
			Timestamp:       "2026-12-17T12:00:00Z",
			CorrelationID:   new("shadow-prep"),
		}); err != nil {
			t.Fatalf("TransitionMode(shadow) error = %v", err)
		}
		result := runProfile(t, subject, clock, domainprofile.NewGeneric())
		foundModeCheck := false
		for _, check := range result.Results {
			if check.Check == "domain_subject_simulation_mode" && check.Passed {
				foundModeCheck = true
			}
		}
		if !foundModeCheck {
			t.Fatalf("simulation mode check missing: %+v", result.Results)
		}
	})

	t.Run("repeat run after explicit re-registration uses new audit events", func(t *testing.T) {
		subject, _, clock := newReferenceSubject(t)
		runProfile(t, subject, clock, domainprofile.NewGeneric())
		// The shared LP-REQ-035 DICE suite ends contained/degraded; callers
		// explicitly re-register with their own manifest rather than having the
		// harness substitute its reference manifest.
		if err := subject.Deregister(ctx); err != nil {
			t.Fatalf("Deregister() before repeat run error = %v", err)
		}
		if _, err := subject.Register(ctx, core.DefaultManifest()); err != nil {
			t.Fatalf("Register() before repeat run error = %v", err)
		}
		if _, err := subject.Start(ctx); err != nil {
			t.Fatalf("Start() before repeat run error = %v", err)
		}
		runProfile(t, subject, clock, domainprofile.NewGeneric())
	})
}

type staleAuditMutant struct {
	harnessports.Subject
	snapshot []contract.AuditEvent
	captured bool
}

func (m *staleAuditMutant) AuditEvents(ctx context.Context) ([]contract.AuditEvent, error) {
	events, err := m.Subject.AuditEvents(ctx)
	if err != nil {
		return nil, err
	}
	if !m.captured {
		m.snapshot = events
		m.captured = true
	}
	return m.snapshot, nil
}

type priorAuditDecoyMutant struct {
	harnessports.Subject
}

func (m priorAuditDecoyMutant) AuditEvents(context.Context) ([]contract.AuditEvent, error) {
	return []contract.AuditEvent{{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuditID:         "audit-prior-decoy",
		EventType:       contract.AuditEventTypeCommand,
		Actor:           "conformance-agent",
		EndpointID:      "conformance-adaptor",
		ServiceID:       new("platform.generic.action"),
		CorrelationID:   "domain-platform_generic_action-authorized-corr",
		Mode:            contract.ModeSimulation,
		Visibility:      contract.VisibilityEvaluator,
		Provenance:      contract.AuditEventProvenance{Source: "conformance-adaptor"},
		Timebase:        contract.DefaultTimebaseID,
		Timestamp:       "2026-12-17T12:00:00Z",
		Outcome:         contract.OperationStatusAccepted,
		Evidence:        map[string]any{},
	}}, nil
}

func TestDomainAuditSnapshotDetectsPriorRunDecoy(t *testing.T) {
	ctx := context.Background()
	subject, _, clock := newReferenceSubject(t)
	wrapped := priorAuditDecoyMutant{Subject: subject}
	r, err := runner.New(runner.Config{
		Subject: wrapped,
		Clock:   clock,
		Profile: domainprofile.NewGeneric(),
	})
	if err != nil {
		t.Fatalf("runner.New() error = %v", err)
	}
	result, err := r.Run(ctx)
	if err != nil {
		t.Fatalf("Runner.Run() error = %v", err)
	}
	if result.Passed {
		t.Fatalf("prior audit decoy mutant passed: %+v", result.Results)
	}
	found := false
	for _, check := range result.Results {
		if check.Check == "domain_command_audit" {
			found = true
			if check.Passed || !strings.Contains(check.Detail, "missing successful audit_command") {
				t.Fatalf("unexpected audit check result: %+v", check)
			}
		}
	}
	if !found {
		t.Fatalf("domain_command_audit check missing: %+v", result.Results)
	}
}

func TestDomainAuditSnapshotDetectsStaleAuditEvents(t *testing.T) {
	ctx := context.Background()
	subject, _, clock := newReferenceSubject(t)
	wrapped := &staleAuditMutant{Subject: subject}
	r, err := runner.New(runner.Config{
		Subject: wrapped,
		Clock:   clock,
		Profile: domainprofile.NewGeneric(),
	})
	if err != nil {
		t.Fatalf("runner.New() error = %v", err)
	}
	result, err := r.Run(ctx)
	if err != nil {
		t.Fatalf("Runner.Run() error = %v", err)
	}
	if result.Passed {
		t.Fatalf("stale audit mutant passed: %+v", result.Results)
	}
	found := false
	for _, check := range result.Results {
		if check.Check == "domain_command_audit" {
			found = true
			if check.Passed || !strings.Contains(check.Detail, "missing successful audit_command") {
				t.Fatalf("unexpected audit check result: %+v", check)
			}
		}
	}
	if !found {
		t.Fatalf("domain_command_audit check missing: %+v", result.Results)
	}
}

func TestDomainDescriptorTamperMutantFails(t *testing.T) {
	ctx := context.Background()
	subject, _, clock := newReferenceSubject(t)
	wrapped := domainDescriptorTamperMutant{Subject: subject}
	r, err := runner.New(runner.Config{
		Subject: wrapped,
		Clock:   clock,
		Profile: domainprofile.NewGeneric(),
	})
	if err != nil {
		t.Fatalf("runner.New() error = %v", err)
	}
	result, err := r.Run(ctx)
	if err != nil {
		t.Fatalf("Runner.Run() error = %v", err)
	}
	if result.Passed {
		t.Fatalf("descriptor tamper mutant passed: %+v", result.Results)
	}
	found := false
	for _, check := range result.Results {
		if check.Requirement == "LP-REQ-031" && strings.HasPrefix(check.Check, "domain_service_registration_") {
			found = true
			if check.Passed || !strings.Contains(check.Detail, "registered domain_profile") {
				t.Fatalf("unexpected registration result: %+v", check)
			}
		}
	}
	if !found {
		t.Fatalf("domain registration check missing: %+v", result.Results)
	}
}

func TestProductionProfilesPassWithReferenceMock(t *testing.T) {
	ctx := context.Background()
	expectedRequirements := map[string]string{
		productionprofile.ProfileSafetyEffectful: "LP-REQ-025",
		productionprofile.ProfileDegradedOffline: "LP-REQ-028",
		productionprofile.ProfileResourceTiming:  "LP-REQ-028",
		productionprofile.ProfileLiveSimulation:  "LP-REQ-027",
		productionprofile.ProfileTrustAudit:      "LP-REQ-029",
		productionprofile.ProfileCrossDomain:     "LP-REQ-033",
	}
	for _, profile := range productionprofile.All() {
		t.Run(profile.Name(), func(t *testing.T) {
			subject, _, clock := newReferenceSubject(t)
			r, err := runner.New(runner.Config{Subject: subject, Clock: clock, Profile: profile})
			if err != nil {
				t.Fatalf("runner.New() error = %v", err)
			}
			result, err := r.Run(ctx)
			if err != nil {
				t.Fatalf("Runner.Run() error = %v", err)
			}
			if !result.Passed {
				t.Fatalf("production profile %s failed: %+v", profile.Name(), result.Results)
			}
			if result.Profile != profile.Name() {
				t.Fatalf("report profile = %q, want %q", result.Profile, profile.Name())
			}
			if result.ProfileVersion != productionprofile.Version {
				t.Fatalf("report profile_version = %q, want %q", result.ProfileVersion, productionprofile.Version)
			}
			if result.ReportType != harnessports.ReportTypeVerification ||
				result.AssuranceTrack != harnessports.AssuranceTrackProductionAssurance ||
				result.CertificationClaim != harnessports.CertificationClaimNone {
				t.Fatalf("production report classification = %q/%q/%q", result.ReportType, result.AssuranceTrack, result.CertificationClaim)
			}
			requirements := make(map[string]bool)
			for _, check := range result.Results {
				if !check.Passed {
					t.Fatalf("unexpected failed check: %+v", check)
				}
				if check.Profile != profile.Name() {
					t.Fatalf("check profile = %q, want %q", check.Profile, profile.Name())
				}
				requirements[check.Requirement] = true
			}
			for _, requirement := range []string{"LP-REQ-032", expectedRequirements[profile.Name()], "LP-REQ-035"} {
				if !requirements[requirement] {
					t.Fatalf("report missing requirement %s: %+v", requirement, result.Results)
				}
			}
			markdown := report.Markdown(result)
			if !strings.Contains(markdown, "**Result:** PASS") || !strings.Contains(markdown, "**Profile version:** "+productionprofile.Version) ||
				!strings.Contains(markdown, "**Report type:** verification") ||
				!strings.Contains(markdown, "**Assurance track:** production-assurance") ||
				!strings.Contains(markdown, "not DICE program simulation validation or operational certification") {
				t.Fatalf("production Markdown report missing expected content:\n%s", markdown)
			}
		})
	}
}

func TestProductionProfileSubjectStates(t *testing.T) {
	ctx := context.Background()
	run := func(t *testing.T, subject harnessports.Subject, clock harnessports.Clock) harnessports.Report {
		t.Helper()
		r, err := runner.New(runner.Config{Subject: subject, Clock: clock, Profile: productionprofile.NewCrossDomain()})
		if err != nil {
			t.Fatalf("runner.New() error = %v", err)
		}
		result, err := r.Run(ctx)
		if err != nil {
			t.Fatalf("Runner.Run() error = %v", err)
		}
		return result
	}
	findFailedCheck := func(t *testing.T, result harnessports.Report, checkName, detail string) {
		t.Helper()
		for _, check := range result.Results {
			if check.Check == checkName {
				if check.Passed || !strings.Contains(check.Detail, detail) {
					t.Fatalf("check %s = %+v, want failure containing %q", checkName, check, detail)
				}
				return
			}
		}
		t.Fatalf("check %s missing: %+v", checkName, result.Results)
	}

	t.Run("registered subject starts and passes", func(t *testing.T) {
		subject, _, clock := newReferenceSubject(t)
		if _, err := subject.Register(ctx, core.DefaultManifest()); err != nil {
			t.Fatalf("Register() error = %v", err)
		}
		result := run(t, subject, clock)
		if !result.Passed {
			t.Fatalf("registered subject failed production profile: %+v", result.Results)
		}
	})

	t.Run("stopped subject restarts and passes", func(t *testing.T) {
		subject, _, clock := newReferenceSubject(t)
		if _, err := subject.Register(ctx, core.DefaultManifest()); err != nil {
			t.Fatalf("Register() error = %v", err)
		}
		if _, err := subject.Start(ctx); err != nil {
			t.Fatalf("Start() error = %v", err)
		}
		if _, err := subject.Stop(ctx); err != nil {
			t.Fatalf("Stop() error = %v", err)
		}
		result := run(t, subject, clock)
		if !result.Passed {
			t.Fatalf("stopped subject failed production profile: %+v", result.Results)
		}
	})

	t.Run("degraded subject requires fresh registration", func(t *testing.T) {
		subject, _, clock := newReferenceSubject(t)
		if _, err := subject.Register(ctx, core.DefaultManifest()); err != nil {
			t.Fatalf("Register() error = %v", err)
		}
		if _, err := subject.Start(ctx); err != nil {
			t.Fatalf("Start() error = %v", err)
		}
		if _, err := subject.Contain(ctx, contract.ContainmentRequest{
			RequestID:  "production-test-degrade",
			Reason:     "prepare degraded subject",
			Provenance: contract.Provenance{Source: "test"},
		}); err != nil {
			t.Fatalf("Contain() error = %v", err)
		}
		result := run(t, subject, clock)
		if result.Passed {
			t.Fatalf("degraded subject unexpectedly passed production profile: %+v", result.Results)
		}
		findFailedCheck(t, result, "cross_domain_subject_ready", `requires running subject, got "degraded"`)
	})

	t.Run("repeat run requires fresh subject", func(t *testing.T) {
		subject, _, clock := newReferenceSubject(t)
		if result := run(t, subject, clock); !result.Passed {
			t.Fatalf("first production run failed: %+v", result.Results)
		}
		result := run(t, subject, clock)
		if result.Passed {
			t.Fatalf("second production run unexpectedly passed: %+v", result.Results)
		}
		findFailedCheck(t, result, "cross_domain_subject_ready", `requires running subject, got "degraded"`)
	})
}

type overBudgetMutant struct {
	harnessports.Subject
}

func (m overBudgetMutant) ResourceBudgets(ctx context.Context) ([]contract.ResourceBudget, error) {
	if _, err := m.Subject.ResourceBudgets(ctx); err != nil {
		return nil, err
	}
	return []contract.ResourceBudget{{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		ResourceID:      "resource://production/over-budget",
		Kind:            contract.ResourceKindCompute,
		Budget:          10,
		Usage:           20,
		UpdatedAt:       "2026-12-17T12:00:00Z",
	}}, nil
}

type productionAuditDecoyMutant struct {
	harnessports.Subject
}

func (m productionAuditDecoyMutant) AuditEvents(context.Context) ([]contract.AuditEvent, error) {
	return []contract.AuditEvent{{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuditID:         "audit-production-prior-decoy",
		EventType:       contract.AuditEventTypeCommand,
		Actor:           "conformance-agent",
		EndpointID:      "conformance-adaptor",
		ServiceID:       new("production.action.move"),
		CorrelationID:   "production-production_action_move-authorized-corr",
		Mode:            contract.ModeSimulation,
		Visibility:      contract.VisibilityEvaluator,
		Provenance:      contract.AuditEventProvenance{Source: "conformance-adaptor"},
		Timebase:        contract.DefaultTimebaseID,
		Timestamp:       "2026-12-17T12:00:00Z",
		Outcome:         contract.OperationStatusAccepted,
		Evidence:        map[string]any{},
	}}, nil
}

type constraintAuditDropMutant struct {
	harnessports.Subject
}

func (m constraintAuditDropMutant) AuditEvents(ctx context.Context) ([]contract.AuditEvent, error) {
	audits, err := m.Subject.AuditEvents(ctx)
	if err != nil {
		return nil, err
	}
	filtered := make([]contract.AuditEvent, 0, len(audits))
	for _, audit := range audits {
		if audit.EventType == contract.AuditEventTypeConstraint {
			continue
		}
		filtered = append(filtered, audit)
	}
	return filtered, nil
}

type constraintAuditContentMutant struct {
	harnessports.Subject
	field string
}

func (m constraintAuditContentMutant) AuditEvents(ctx context.Context) ([]contract.AuditEvent, error) {
	audits, err := m.Subject.AuditEvents(ctx)
	if err != nil {
		return nil, err
	}
	mutated := make([]contract.AuditEvent, len(audits))
	copy(mutated, audits)
	for i := range mutated {
		if mutated[i].EventType != contract.AuditEventTypeConstraint {
			continue
		}
		evidence := make(map[string]any, len(mutated[i].Evidence))
		for key, value := range mutated[i].Evidence {
			evidence[key] = value
		}
		evidence[m.field] = []string{}
		mutated[i].Evidence = evidence
	}
	return mutated, nil
}

type modeTransitionAuditDropMutant struct {
	harnessports.Subject
}

func (m modeTransitionAuditDropMutant) AuditEvents(ctx context.Context) ([]contract.AuditEvent, error) {
	audits, err := m.Subject.AuditEvents(ctx)
	if err != nil {
		return nil, err
	}
	filtered := make([]contract.AuditEvent, 0, len(audits))
	for _, audit := range audits {
		if audit.EventType == contract.AuditEventTypeModeTransition {
			continue
		}
		filtered = append(filtered, audit)
	}
	return filtered, nil
}

type productionEventDecoyMutant struct {
	harnessports.Subject
}

func (m productionEventDecoyMutant) Events(context.Context) ([]contract.EventEnvelope, error) {
	return []contract.EventEnvelope{{
		EventID:         "evt-production-prior-decoy",
		Timestamp:       "2026-12-17T12:00:00Z",
		EventType:       contract.SignalTypeFailure,
		AgentID:         "conformance-agent",
		AdaptorID:       "conformance-adaptor",
		Mode:            contract.ModeSimulation,
		Severity:        "error",
		Visibility:      contract.VisibilityEvaluator,
		Payload:         map[string]any{"details": map[string]any{"ground_truth": "PRODUCTION-EVALUATOR-ONLY-SENTINEL"}},
		Provenance:      contract.EventEnvelopeProvenance{Source: "conformance-adaptor"},
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}}, nil
}

type noReturnSimulationMutant struct {
	harnessports.Subject
}

func (m noReturnSimulationMutant) TransitionMode(ctx context.Context, request contract.ModeTransition) (contract.ModeTransition, error) {
	if request.FromMode == contract.ModeLive && request.ToMode == contract.ModeSimulation {
		return contract.ModeTransition{}, errors.New("mutant refuses return to simulation")
	}
	return m.Subject.TransitionMode(ctx, request)
}

type globalBrokerQueryMutant struct {
	harnessports.Subject
}

func (m globalBrokerQueryMutant) Query(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	if request.ServiceID == "production.dice.unknown-service" {
		return contract.ServiceInterfaceResult{}, nil
	}
	return m.Subject.Query(ctx, request)
}

type coordinationBroadcastMutant struct {
	harnessports.Subject
}

func (m coordinationBroadcastMutant) ReceiveCoordinationMessages(ctx context.Context) ([]contract.CoordinationMessage, error) {
	messages, err := m.Subject.ReceiveCoordinationMessages(ctx)
	if err != nil {
		return nil, err
	}
	if len(messages) > 0 {
		messages = append(messages, contract.CoordinationMessage{
			MessageID:       "production-dice-global-broadcast",
			MessageType:     "task",
			FromAdaptor:     "production-dice-other-adaptor",
			ToScope:         "global",
			Payload:         map[string]any{"global": true},
			Provenance:      contract.CoordinationMessageProvenance{Source: "mutant"},
			Visibility:      contract.VisibilityAgent,
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
		})
	}
	return messages, nil
}

type compromiseSignalDropMutant struct {
	harnessports.Subject
}

func (m compromiseSignalDropMutant) EmitFailureSignal(ctx context.Context, signal contract.FailureSignal) error {
	if signal.SignalType == contract.SignalTypeCompromise {
		return nil
	}
	return m.Subject.EmitFailureSignal(ctx, signal)
}

type failureSignalDropMutant struct {
	harnessports.Subject
}

func (m failureSignalDropMutant) EmitFailureSignal(ctx context.Context, signal contract.FailureSignal) error {
	if signal.SignalID == "production-dice-failure-signal" {
		return nil
	}
	return m.Subject.EmitFailureSignal(ctx, signal)
}

type controlTelemetryDropMutant struct {
	harnessports.Subject
}

func (m controlTelemetryDropMutant) Events(ctx context.Context) ([]contract.EventEnvelope, error) {
	events, err := m.Subject.Events(ctx)
	if err != nil {
		return nil, err
	}
	filtered := make([]contract.EventEnvelope, 0, len(events))
	for _, event := range events {
		if event.EventType == "control_message" {
			continue
		}
		filtered = append(filtered, event)
	}
	return filtered, nil
}

func TestProductionProfileMutantsFail(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name       string
		profile    productionprofile.Profile
		wrap       func(harnessports.Subject) harnessports.Subject
		wantCheck  string
		wantDetail string
	}{
		{
			name:       "safety effectful authorization bypass",
			profile:    productionprofile.NewSafetyEffectful(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return authorizationBypassMutant{Subject: s} },
			wantCheck:  "safety_effectful_unauthorized_refused",
			wantDetail: "silent success",
		},
		{
			name:       "degraded offline link not reported",
			profile:    productionprofile.NewDegradedOffline(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return offlineLinkMutant{Subject: s} },
			wantCheck:  "degraded_offline_link_reporting",
			wantDetail: "requires degraded health",
		},
		{
			name:       "degraded link event dropped",
			profile:    productionprofile.NewDegradedOffline(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return degradedLinkNoEventMutant{Subject: s} },
			wantCheck:  "degraded_offline_link_reporting",
			wantDetail: "missing link_state event",
		},
		{
			name:       "resource over-budget not reported",
			profile:    productionprofile.NewResourceTiming(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return overBudgetMutant{Subject: s} },
			wantCheck:  "resource_timing_budget_exhaustion_reporting",
			wantDetail: "requires degraded health",
		},
		{
			name:       "revoked trust event dropped",
			profile:    productionprofile.NewTrustAudit(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return trustRevokedNoEventMutant{Subject: s} },
			wantCheck:  "trust_audit_trust_evidence",
			wantDetail: "missing trust_evidence event",
		},
		{
			name:       "live simulation ground-truth visibility leak",
			profile:    productionprofile.NewLiveSimulation(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return visibilityLeakMutant{Subject: s} },
			wantCheck:  "live_simulation_ground_truth_separation",
			wantDetail: "evaluator-only sentinel",
		},
		{
			name:       "trust revoked not reported degraded",
			profile:    productionprofile.NewTrustAudit(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return revokedTrustMutant{Subject: s} },
			wantCheck:  "trust_audit_trust_evidence",
			wantDetail: "requires degraded health",
		},
		{
			name:       "cross-domain descriptor tamper",
			profile:    productionprofile.NewCrossDomain(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return domainDescriptorTamperMutant{Subject: s} },
			wantCheck:  "cross_domain_multi_pack_services",
			wantDetail: "registered domain_profile",
		},
		{
			name:       "safety effectful prior-run audit decoy",
			profile:    productionprofile.NewSafetyEffectful(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return productionAuditDecoyMutant{Subject: s} },
			wantCheck:  "safety_effectful_command_audit",
			wantDetail: "missing successful audit_command",
		},
		{
			name:       "safety effectful constraint audit dropped",
			profile:    productionprofile.NewSafetyEffectful(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return constraintAuditDropMutant{Subject: s} },
			wantCheck:  "safety_effectful_constraint_audit",
			wantDetail: "missing audit_constraint",
		},
		{
			name:    "safety effectful constraint audit content incomplete",
			profile: productionprofile.NewSafetyEffectful(),
			wrap: func(s harnessports.Subject) harnessports.Subject {
				return constraintAuditContentMutant{Subject: s, field: "checked_refs"}
			},
			wantCheck:  "safety_effectful_constraint_audit",
			wantDetail: "checked_refs do not cover descriptor constraint",
		},
		{
			name:    "safety effectful constraint audit constraints ref dropped",
			profile: productionprofile.NewSafetyEffectful(),
			wrap: func(s harnessports.Subject) harnessports.Subject {
				return constraintAuditContentMutant{Subject: s, field: "constraints_ref"}
			},
			wantCheck:  "safety_effectful_constraint_audit",
			wantDetail: "constraints_ref missing descriptor constraint",
		},
		{
			name:       "safety effectful mode transition refusal audit dropped",
			profile:    productionprofile.NewSafetyEffectful(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return modeTransitionAuditDropMutant{Subject: s} },
			wantCheck:  "safety_effectful_invalid_mode_transition_refused",
			wantDetail: "missing refused audit_mode_transition",
		},
		{
			name:       "live simulation prior-run event decoy",
			profile:    productionprofile.NewLiveSimulation(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return productionEventDecoyMutant{Subject: s} },
			wantCheck:  "live_simulation_ground_truth_separation",
			wantDetail: "was not captured",
		},
		{
			name:       "live simulation refuses return to simulation",
			profile:    productionprofile.NewLiveSimulation(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return noReturnSimulationMutant{Subject: s} },
			wantCheck:  "live_simulation_return_to_simulation",
			wantDetail: "refuses return to simulation",
		},
		{
			name:       "DICE global broker fallback",
			profile:    productionprofile.NewCrossDomain(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return globalBrokerQueryMutant{Subject: s} },
			wantCheck:  "dice_no_central_planner_or_global_truth",
			wantDetail: "silent success",
		},
		{
			name:       "DICE global coordination broadcast",
			profile:    productionprofile.NewCrossDomain(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return coordinationBroadcastMutant{Subject: s} },
			wantCheck:  "dice_sparse_partial_operation",
			wantDetail: "no global broadcast",
		},
		{
			name:       "DICE failure signal dropped",
			profile:    productionprofile.NewCrossDomain(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return failureSignalDropMutant{Subject: s} },
			wantCheck:  "dice_failure_signals_and_containment",
			wantDetail: "failure signal",
		},
		{
			name:       "DICE compromise signal dropped",
			profile:    productionprofile.NewCrossDomain(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return compromiseSignalDropMutant{Subject: s} },
			wantCheck:  "dice_failure_signals_and_containment",
			wantDetail: "compromise signal",
		},
		{
			name:       "DICE control action telemetry dropped",
			profile:    productionprofile.NewCrossDomain(),
			wrap:       func(s harnessports.Subject) harnessports.Subject { return controlTelemetryDropMutant{Subject: s} },
			wantCheck:  "dice_controlled_emergence_telemetry",
			wantDetail: "control action telemetry",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			subject, _, clock := newReferenceSubject(t)
			wrapped := tc.wrap(subject)
			r, err := runner.New(runner.Config{Subject: wrapped, Clock: clock, Profile: tc.profile})
			if err != nil {
				t.Fatalf("runner.New() error = %v", err)
			}
			result, err := r.Run(ctx)
			if err != nil {
				t.Fatalf("Runner.Run() error = %v", err)
			}
			if result.Passed {
				t.Fatalf("mutant passed production profile: %+v", result.Results)
			}
			found := false
			for _, check := range result.Results {
				if check.Check == tc.wantCheck {
					found = true
					if check.Passed {
						t.Fatalf("mutant check passed: %+v", check)
					}
					if !strings.Contains(strings.ToLower(check.Detail), strings.ToLower(tc.wantDetail)) {
						t.Fatalf("check detail = %q, want substring %q", check.Detail, tc.wantDetail)
					}
				}
			}
			if !found {
				t.Fatalf("report missing expected failed check %s: %+v", tc.wantCheck, result.Results)
			}
		})
	}
}

func TestAccessProfilePathsPass(t *testing.T) {
	ctx := context.Background()
	for _, accessProfile := range []string{
		contract.AccessProfileOpenDeep,
		contract.AccessProfileClosedShallow,
		contract.AccessProfileMockSimulated,
	} {
		t.Run(accessProfile, func(t *testing.T) {
			profile, err := core.NewAccessProfile(accessProfile)
			if err != nil {
				t.Fatalf("NewAccessProfile() error = %v", err)
			}
			subject, _, clock := newReferenceSubject(t)
			r, err := runner.New(runner.Config{
				Subject: subject,
				Clock:   clock,
				Profile: profile,
			})
			if err != nil {
				t.Fatalf("runner.New() error = %v", err)
			}
			result, err := r.Run(ctx)
			if err != nil {
				t.Fatalf("Runner.Run() error = %v", err)
			}
			if !result.Passed {
				t.Fatalf("%s profile failed: %+v", accessProfile, result.Results)
			}
			if result.Profile != accessProfile {
				t.Fatalf("report profile = %q, want %q", result.Profile, accessProfile)
			}
			foundProfileCriteria := false
			for _, check := range result.Results {
				if check.Profile != accessProfile {
					t.Fatalf("check profile = %q, want %q: %+v", check.Profile, accessProfile, check)
				}
				if check.Requirement == "LP-REQ-002" && check.Check == "access_profile_criteria" && check.Passed {
					foundProfileCriteria = true
				}
			}
			if !foundProfileCriteria {
				t.Fatalf("%s report missing passing access-profile criteria check: %+v", accessProfile, result.Results)
			}
		})
	}
}

func TestClosedShallowMisdeclaredCapabilityFails(t *testing.T) {
	ctx := context.Background()
	profile, err := core.NewAccessProfile(contract.AccessProfileClosedShallow)
	if err != nil {
		t.Fatalf("NewAccessProfile() error = %v", err)
	}
	subject, _, clock := newReferenceSubject(t)
	wrapped := probeMismatchMutant{Subject: subject}
	r, err := runner.New(runner.Config{Subject: wrapped, Clock: clock, Profile: profile})
	if err != nil {
		t.Fatalf("runner.New() error = %v", err)
	}
	result, err := r.Run(ctx)
	if err != nil {
		t.Fatalf("Runner.Run() error = %v", err)
	}
	if result.Passed {
		t.Fatalf("closed_shallow misdeclared capability passed: %+v", result.Results)
	}
	found := false
	for _, check := range result.Results {
		if check.Requirement == "LP-REQ-003" && strings.Contains(check.Check, "context_memory") {
			found = true
			if check.Passed || !strings.Contains(strings.ToLower(check.Detail), "mismatch") {
				t.Fatalf("unexpected capability check: %+v", check)
			}
		}
	}
	if !found {
		t.Fatalf("closed_shallow report missing capability mismatch: %+v", result.Results)
	}
}

type conformanceEngine struct {
	prefix string
}

func (e conformanceEngine) Generate(_ context.Context, input string) (string, error) {
	return e.prefix + input, nil
}

type conformanceDeepHooks struct{}

func (conformanceDeepHooks) Logits(_ context.Context, _ string) ([]float64, error) {
	return []float64{0.25, 0.75}, nil
}

func (conformanceDeepHooks) Activations(_ context.Context, _ string) (map[string][]float64, error) {
	return map[string][]float64{"layer0": {1, 2, 3}}, nil
}

func (conformanceDeepHooks) KVState(_ context.Context, _ string) (map[string]any, error) {
	return map[string]any{"tokens": 3}, nil
}

func (conformanceDeepHooks) Steer(_ context.Context, request opendeep.SteeringRequest) (opendeep.SteeringResult, error) {
	return opendeep.SteeringResult{Output: request.Target + ":" + request.Input, Applied: true}, nil
}

func runCoreProfile(t *testing.T, subject harnessports.Subject, clock harnessports.Clock, accessProfile string) harnessports.Report {
	t.Helper()
	profile, err := core.NewAccessProfile(accessProfile)
	if err != nil {
		t.Fatalf("NewAccessProfile(%s) error = %v", accessProfile, err)
	}
	r, err := runner.New(runner.Config{Subject: subject, Clock: clock, Profile: profile})
	if err != nil {
		t.Fatalf("runner.New() error = %v", err)
	}
	result, err := r.Run(context.Background())
	if err != nil {
		t.Fatalf("Runner.Run() error = %v", err)
	}
	return result
}

func newInferenceEndpoint(t *testing.T, agentBackend ports.AgentBackend, prober ports.CapabilityProber, backend *mock.Backend, clock *testkit.Clock) *endpoint.Endpoint {
	t.Helper()
	ep, err := endpoint.New(endpoint.Options{
		Now:                clock.Now,
		AgentBackend:       agentBackend,
		CapabilityProber:   prober,
		MemoryStore:        backend,
		SimulationProvider: backend,
		EventSink:          backend,
		ResourceLinkTime:   backend,
		Trust:              backend,
	})
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	return ep
}

func TestOpenDeepAdapterPassesCoreProfile(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	hooks := conformanceDeepHooks{}
	adapter, err := opendeep.New(opendeep.Config{
		Engine:      conformanceEngine{prefix: "open:"},
		Logits:      hooks,
		Activations: hooks,
		KV:          hooks,
		Steering:    hooks,
		Fallback:    backend,
		Now:         clock.Now,
	})
	if err != nil {
		t.Fatalf("opendeep.New() error = %v", err)
	}
	ep := newInferenceEndpoint(t, adapter, adapter, backend, clock)
	result := runCoreProfile(t, testdriver.NewFromAll(ep), clock, contract.AccessProfileOpenDeep)
	if !result.Passed {
		t.Fatalf("open_deep adapter failed core profile: %+v", result.Results)
	}
	logits, err := adapter.Logits(ctx, "hook check")
	if err != nil || len(logits) != 2 {
		t.Fatalf("Logits() = %v, err = %v", logits, err)
	}
	steered, err := adapter.Steer(ctx, opendeep.SteeringRequest{Input: "hook check", Target: "layer0", Strength: 0.5})
	if err != nil || !steered.Applied || steered.Output != "layer0:hook check" {
		t.Fatalf("Steer() = %+v, err = %v", steered, err)
	}
}

func TestOpenDeepAdapterMissingHooksFailsConformance(t *testing.T) {
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	adapter, err := opendeep.New(opendeep.Config{
		Engine:   conformanceEngine{prefix: "open:"},
		Fallback: backend,
		Now:      clock.Now,
	})
	if err != nil {
		t.Fatalf("opendeep.New() error = %v", err)
	}
	ep := newInferenceEndpoint(t, adapter, adapter, backend, clock)
	result := runCoreProfile(t, testdriver.NewFromAll(ep), clock, contract.AccessProfileOpenDeep)
	if result.Passed {
		t.Fatalf("engine-only open_deep adapter unexpectedly passed: %+v", result.Results)
	}
	found := false
	for _, check := range result.Results {
		if check.Check == "capability_probe_deep_hooks" {
			found = true
			if check.Passed || !strings.Contains(check.Detail, "availability mismatch") {
				t.Fatalf("unexpected deep_hooks probe result: %+v", check)
			}
		}
	}
	if !found {
		t.Fatalf("capability_probe_deep_hooks check missing: %+v", result.Results)
	}
}

func TestClosedShallowAdapterPassesCoreProfile(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	adapter, err := closedshallow.New(closedshallow.Config{
		Agent:    &closedshallow.EchoAgentAPI{Prefix: "closed:"},
		Fallback: backend,
		Now:      clock.Now,
	})
	if err != nil {
		t.Fatalf("closedshallow.New() error = %v", err)
	}
	ep := newInferenceEndpoint(t, adapter, adapter, backend, clock)
	result := runCoreProfile(t, testdriver.NewFromAll(ep), clock, contract.AccessProfileClosedShallow)
	if !result.Passed {
		t.Fatalf("closed_shallow adapter failed core profile: %+v", result.Results)
	}
	probe, err := adapter.ProbeCapability(ctx, "deep_hooks")
	if err != nil {
		t.Fatalf("ProbeCapability(deep_hooks) error = %v", err)
	}
	if probe.Available || probe.Reason == nil {
		t.Fatalf("closed_shallow probe = %+v, want unavailable with reason", probe)
	}
}

type checkSignature struct {
	Requirement string
	Profile     string
	Check       string
	Passed      bool
	Detail      string
}

func reportCheckSignatures(results []harnessports.CheckResult) []checkSignature {
	signatures := make([]checkSignature, len(results))
	for i, check := range results {
		signatures[i] = checkSignature{
			Requirement: check.Requirement,
			Profile:     check.Profile,
			Check:       check.Check,
			Passed:      check.Passed,
			Detail:      check.Detail,
		}
	}
	return signatures
}

type replacementRun struct {
	report      harnessports.Report
	interaction contract.InteractionResult
}

func TestInferenceBackendReplacementPreservesConformance(t *testing.T) {
	t.Run("closed_shallow", func(t *testing.T) {
		run := func(prefix string) replacementRun {
			ctx := context.Background()
			clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
			backend := mock.New(mock.Config{Now: clock.Now})
			adapter, err := closedshallow.New(closedshallow.Config{
				Agent:    &closedshallow.EchoAgentAPI{Prefix: prefix},
				Fallback: backend,
				Now:      clock.Now,
			})
			if err != nil {
				t.Fatalf("closedshallow.New() error = %v", err)
			}
			interaction, err := adapter.Interact(ctx, contract.InteractionRequest{Input: "replacement check"})
			if err != nil {
				t.Fatalf("adapter.Interact() error = %v", err)
			}
			ep := newInferenceEndpoint(t, adapter, adapter, backend, clock)
			result := runCoreProfile(t, testdriver.NewFromAll(ep), clock, contract.AccessProfileClosedShallow)
			if !result.Passed {
				t.Fatalf("closed_shallow backend %q failed: %+v", prefix, result.Results)
			}
			return replacementRun{report: result, interaction: interaction}
		}
		first := run("first:")
		second := run("second:")
		if first.interaction.Output == second.interaction.Output {
			t.Fatalf("backend replacement did not change interaction output: %q", first.interaction.Output)
		}
		if first.interaction.Provenance.Source != second.interaction.Provenance.Source || first.interaction.Provenance.Source == "" {
			t.Fatalf("backend replacement changed provenance contract: %+v vs %+v", first.interaction.Provenance, second.interaction.Provenance)
		}
		if !slices.Equal(reportCheckSignatures(first.report.Results), reportCheckSignatures(second.report.Results)) {
			t.Fatalf("closed_shallow replacement changed conformance checks:\nfirst=%+v\nsecond=%+v", first.report.Results, second.report.Results)
		}
	})

	t.Run("open_deep", func(t *testing.T) {
		run := func(prefix string) replacementRun {
			ctx := context.Background()
			clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
			backend := mock.New(mock.Config{Now: clock.Now})
			hooks := conformanceDeepHooks{}
			adapter, err := opendeep.New(opendeep.Config{
				Engine:      conformanceEngine{prefix: prefix},
				Logits:      hooks,
				Activations: hooks,
				KV:          hooks,
				Steering:    hooks,
				Fallback:    backend,
				Now:         clock.Now,
			})
			if err != nil {
				t.Fatalf("opendeep.New() error = %v", err)
			}
			interaction, err := adapter.Interact(ctx, contract.InteractionRequest{Input: "replacement check"})
			if err != nil {
				t.Fatalf("adapter.Interact() error = %v", err)
			}
			ep := newInferenceEndpoint(t, adapter, adapter, backend, clock)
			result := runCoreProfile(t, testdriver.NewFromAll(ep), clock, contract.AccessProfileOpenDeep)
			if !result.Passed {
				t.Fatalf("open_deep backend %q failed: %+v", prefix, result.Results)
			}
			return replacementRun{report: result, interaction: interaction}
		}
		first := run("first:")
		second := run("second:")
		if first.interaction.Output == second.interaction.Output {
			t.Fatalf("backend replacement did not change interaction output: %q", first.interaction.Output)
		}
		if first.interaction.Provenance.Source != second.interaction.Provenance.Source || first.interaction.Provenance.Source == "" {
			t.Fatalf("backend replacement changed provenance contract: %+v vs %+v", first.interaction.Provenance, second.interaction.Provenance)
		}
		if !slices.Equal(reportCheckSignatures(first.report.Results), reportCheckSignatures(second.report.Results)) {
			t.Fatalf("open_deep replacement changed conformance checks:\nfirst=%+v\nsecond=%+v", first.report.Results, second.report.Results)
		}
	})
}

func TestGenericDrivenBindingsPassCoreAndServiceInterfaces(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := testkit.NewClock(now)
	mockBackend := mock.New(mock.Config{Now: clock.Now})
	auditSink := auditbinding.New(auditbinding.Config{Now: clock.Now})
	deciderCalls := 0
	policyAdapter, err := policybinding.New(policybinding.Config{
		Decider: policybinding.DeciderFunc(func(context.Context, contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			deciderCalls++
			return contract.AuthorizationDecision{}, errors.New("external policy service unreachable")
		}),
		Now: clock.Now,
	})
	if err != nil {
		t.Fatalf("policy.New() error = %v", err)
	}
	linkProvider := linkbinding.New(linkbinding.Config{Now: clock.Now})
	trustProvider, err := trustbinding.New(trustbinding.Config{
		Evidence: func(context.Context) (contract.TrustEvidence, error) {
			return contract.TrustEvidence{
				EvidenceID:       "trust://generic/1",
				IdentityRef:      "identity://generic",
				CredentialStatus: contract.CredentialStatusValid,
				Provenance:       contract.TrustEvidenceProvenance{Source: "generic-trust"},
			}, nil
		},
		Now: clock.Now,
	})
	if err != nil {
		t.Fatalf("trust.New() error = %v", err)
	}
	simEnv := simulationenv.New(simulationenv.Config{Now: clock.Now})
	if err := simEnv.RegisterTool("mock_tool", func(context.Context, contract.SimulationIO) (map[string]any, error) {
		return map[string]any{"generic_sim": true}, nil
	}); err != nil {
		t.Fatalf("RegisterTool() error = %v", err)
	}
	ep, err := endpoint.New(endpoint.Options{
		Now:                clock.Now,
		AgentBackend:       mockBackend,
		CapabilityProber:   mockBackend,
		MemoryStore:        mockBackend,
		SimulationProvider: simEnv,
		EventSink:          auditSink,
		Authority:          policyAdapter,
		ResourceLinkTime:   linkProvider,
		Trust:              trustProvider,
	})
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	result := runCoreProfile(t, testdriver.NewFromAll(ep), clock, contract.AccessProfileMockSimulated)
	if !result.Passed {
		t.Fatalf("generic driven bindings failed core profile: %+v", result.Results)
	}
	requirements := make(map[string]bool)
	for _, check := range result.Results {
		requirements[check.Requirement] = true
	}
	for _, want := range []string{"LP-REQ-023", "LP-REQ-025", "LP-REQ-028", "LP-REQ-029", "LP-REQ-034"} {
		if !requirements[want] {
			t.Fatalf("generic bindings core report missing %s: %+v", want, result.Results)
		}
	}
	if deciderCalls == 0 {
		t.Fatal("generic policy binding decider was not called during core profile")
	}

	if _, err := ep.Register(ctx, core.DefaultManifest()); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := ep.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	pack := generic.DefaultPack()
	observeDescriptor, ok := domainprofiles.FindDescriptor(pack, "platform.generic.observe")
	if !ok {
		t.Fatal("generic observation descriptor missing")
	}
	actionDescriptor, ok := domainprofiles.FindDescriptor(pack, "platform.generic.action")
	if !ok {
		t.Fatal("generic action descriptor missing")
	}
	observationProvider, err := observationbinding.New(observationbinding.Config{
		Query: func(context.Context, contract.ServiceInterfaceRequest) (map[string]any, error) {
			return map[string]any{"state": "nominal"}, nil
		},
		Observe: func(context.Context, contract.ServiceInterfaceRequest) (map[string]any, error) {
			return map[string]any{"observed": true}, nil
		},
		Stream: func(context.Context, contract.ServiceInterfaceRequest) ([]map[string]any, error) {
			return []map[string]any{{"frame": 1}, {"frame": 2}}, nil
		},
		Now: clock.Now,
	})
	if err != nil {
		t.Fatalf("observation.New() error = %v", err)
	}
	cancelCalls := 0
	actionProvider, err := actionbinding.New(actionbinding.Config{
		Executor: actionbinding.ExecutorFunc(func(context.Context, contract.CommandRequest) (actionbinding.Outcome, error) {
			return actionbinding.Outcome{OperationID: "generic-op-1"}, nil
		}),
		Cancel: func(context.Context, contract.CancelRequest) error {
			cancelCalls++
			return nil
		},
		Now: clock.Now,
	})
	if err != nil {
		t.Fatalf("action.New() error = %v", err)
	}
	if _, err := ep.RegisterService(ctx, observeDescriptor, observationProvider); err != nil {
		t.Fatalf("RegisterService(observation) error = %v", err)
	}
	if _, err := ep.RegisterService(ctx, actionDescriptor, actionProvider); err != nil {
		t.Fatalf("RegisterService(action) error = %v", err)
	}
	queryResult, err := ep.Query(ctx, contract.ServiceInterfaceRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       "generic-query-1",
		ServiceID:       observeDescriptor.ServiceID,
		Interface:       contract.ServiceInterfaceQuery,
		CorrelationID:   "generic-query-corr",
		Parameters:      map[string]any{"key": "state"},
	})
	if err != nil || queryResult.Payload["state"] != "nominal" {
		t.Fatalf("observation Query() = %+v, err = %v", queryResult, err)
	}
	observeResult, err := ep.Observe(ctx, contract.ServiceInterfaceRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       "generic-observe-1",
		ServiceID:       observeDescriptor.ServiceID,
		Interface:       contract.ServiceInterfaceObserve,
		CorrelationID:   "generic-observe-corr",
		Parameters:      map[string]any{},
	})
	if err != nil || observeResult.Payload["observed"] != true {
		t.Fatalf("observation Observe() = %+v, err = %v", observeResult, err)
	}
	streamResults, err := ep.Stream(ctx, contract.ServiceInterfaceRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       "generic-stream-1",
		ServiceID:       observeDescriptor.ServiceID,
		Interface:       contract.ServiceInterfaceStream,
		CorrelationID:   "generic-stream-corr",
		Parameters:      map[string]any{},
	})
	if err != nil || len(streamResults) != 2 {
		t.Fatalf("observation Stream() = %+v, err = %v", streamResults, err)
	}

	scope := ""
	if actionDescriptor.Authority.AuthorizationScope != nil {
		scope = *actionDescriptor.Authority.AuthorizationScope
	}
	lease := contract.AuthorizationDecision{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuthorizationID: "generic-action-lease",
		Subject:         core.DefaultManifest().AdaptorID,
		ServiceID:       actionDescriptor.ServiceID,
		ActionClass:     actionDescriptor.Effect.EffectClass,
		Scope:           scope,
		ConstraintsRef:  slices.Clone(actionDescriptor.ConstraintsRef),
		Mode:            contract.ModeSimulation,
		Decision:        contract.AuthorizationDecisionGranted,
		Source:          contract.AuthorizationSourcePreAuthorizedLease,
		PolicyRef:       actionDescriptor.Authority.PolicyRef,
		Validity: contract.AuthorizationDecisionValidity{
			ValidFrom:  new(now.Add(-time.Minute).Format(time.RFC3339)),
			ValidUntil: now.Add(time.Hour).Format(time.RFC3339),
		},
		CorrelationID: "generic-action-lease-corr",
	}
	if err := ep.ProvisionAuthorizationLease(ctx, lease); err != nil {
		t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
	}
	eventsBefore := len(auditSink.Events())
	commandResult, err := ep.Command(ctx, contract.CommandRequest{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		CommandID:        "generic-command-1",
		ServiceID:        actionDescriptor.ServiceID,
		Mode:             contract.ModeSimulation,
		CorrelationID:    "generic-command-corr",
		Deadline:         now.Add(5 * time.Minute).Format(time.RFC3339),
		IdempotencyKey:   "generic-command-idem",
		Arguments:        map[string]any{"action": "move"},
		AuthorizationRef: new(lease.AuthorizationID),
	})
	if err != nil {
		t.Fatalf("action Command() error = %v", err)
	}
	if commandResult.Status != contract.OperationStatusAccepted || commandResult.OperationID == nil {
		t.Fatalf("action Command() result = %+v", commandResult)
	}
	operationResult, err := ep.Operation(ctx, actionDescriptor.ServiceID, *commandResult.OperationID)
	if err != nil || operationResult.Status != contract.OperationStatusAccepted {
		t.Fatalf("action Operation() = %+v, err = %v", operationResult, err)
	}
	cancelResult, err := ep.Cancel(ctx, contract.CancelRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CancelID:        "generic-cancel-1",
		OperationID:     *commandResult.OperationID,
		ServiceID:       actionDescriptor.ServiceID,
		CorrelationID:   "generic-cancel-corr",
		Reason:          "generic cancel",
		Mode:            contract.ModeSimulation,
	})
	if err != nil || cancelResult.Status != contract.OperationStatusCancelled {
		t.Fatalf("action Cancel() = %+v, err = %v", cancelResult, err)
	}
	if cancelCalls != 1 {
		t.Fatalf("cancel hook calls = %d, want 1", cancelCalls)
	}
	events := auditSink.Events()
	if len(events) <= eventsBefore {
		t.Fatal("audit sink did not receive events from generic action flow")
	}
	foundCommandAudit := false
	for _, event := range events {
		if event.EventType == contract.AuditEventTypeCommand && event.Payload["correlation_id"] == "generic-command-corr" {
			foundCommandAudit = true
			break
		}
	}
	if !foundCommandAudit {
		t.Fatal("audit sink missing audit_command event for generic action correlation")
	}
}

func TestGenericPolicyBindingDenialPreventsDispatch(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := testkit.NewClock(now)
	mockBackend := mock.New(mock.Config{Now: clock.Now})
	deciderCalls := 0
	policyAdapter, err := policybinding.New(policybinding.Config{
		Decider: policybinding.DeciderFunc(func(context.Context, contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			deciderCalls++
			return contract.AuthorizationDecision{}, contract.NewStructuredError(contract.ErrorEnvelope{
				ErrorID:         "policy-denied-1",
				Code:            "AUTHORIZATION_DENIED",
				Category:        contract.ErrorCategoryAuthorizationDenied,
				Message:         "external policy denied request",
				Timestamp:       now.Format(time.RFC3339),
				SchemaVersion:   contract.DefaultSchemaVersion,
				ContractVersion: contract.DefaultContractVersion,
			}, nil)
		}),
		Now: clock.Now,
	})
	if err != nil {
		t.Fatalf("policy.New() error = %v", err)
	}
	ep, err := endpoint.New(endpoint.Options{
		Now:              clock.Now,
		AgentBackend:     mockBackend,
		CapabilityProber: mockBackend,
		MemoryStore:      mockBackend,
		EventSink:        mockBackend,
		Authority:        policyAdapter,
	})
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	if _, err := ep.Register(ctx, core.DefaultManifest()); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := ep.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	pack := generic.DefaultPack()
	actionDescriptor, ok := domainprofiles.FindDescriptor(pack, "platform.generic.action")
	if !ok {
		t.Fatal("generic action descriptor missing")
	}
	executorCalls := 0
	actionProvider, err := actionbinding.New(actionbinding.Config{
		Executor: actionbinding.ExecutorFunc(func(context.Context, contract.CommandRequest) (actionbinding.Outcome, error) {
			executorCalls++
			return actionbinding.Outcome{CompletionEvidence: map[string]any{"executed": true}}, nil
		}),
		Now: clock.Now,
	})
	if err != nil {
		t.Fatalf("action.New() error = %v", err)
	}
	if _, err := ep.RegisterService(ctx, actionDescriptor, actionProvider); err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}
	_, err = ep.Command(ctx, contract.CommandRequest{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		CommandID:        "generic-denied-command",
		ServiceID:        actionDescriptor.ServiceID,
		Mode:             contract.ModeSimulation,
		CorrelationID:    "generic-denied-corr",
		Deadline:         now.Add(5 * time.Minute).Format(time.RFC3339),
		IdempotencyKey:   "generic-denied-idem",
		Arguments:        map[string]any{"action": "move"},
		AuthorizationRef: new("policy-denied-auth"),
	})
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil || structured.Envelope.Category != contract.ErrorCategoryAuthorizationDenied {
		t.Fatalf("denied Command() error = %v", err)
	}
	if deciderCalls != 1 || executorCalls != 0 {
		t.Fatalf("denied call counts: decider=%d executor=%d, want 1/0", deciderCalls, executorCalls)
	}
}

func TestInProcDrivingAdapterPassesCoreProfile(t *testing.T) {
	ep, _, clock := newReferenceEndpoint(t)
	adapter, err := inproc.NewFromAll(ep)
	if err != nil {
		t.Fatalf("inproc.NewFromAll() error = %v", err)
	}
	result := runCoreProfile(t, testdriver.NewFromAll(adapter), clock, contract.AccessProfileMockSimulated)
	if !result.Passed {
		t.Fatalf("inproc driving adapter failed core profile: %+v", result.Results)
	}
	var _ inproc.All = ep
}

type opaqueExternalAgent struct {
	inputs []string
}

func (a *opaqueExternalAgent) Respond(_ context.Context, input string) (string, error) {
	a.inputs = append(a.inputs, input)
	return "opaque:" + input, nil
}

func TestExternalOpaqueAgentWrappedWithoutInternals(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	mockBackend := mock.New(mock.Config{Now: clock.Now})
	external := &opaqueExternalAgent{}
	ep, err := endpoint.New(endpoint.Options{
		Now:                clock.Now,
		AgentBackend:       mock.WrapExternalAgent(external),
		CapabilityProber:   mockBackend,
		MemoryStore:        mockBackend,
		SimulationProvider: mockBackend,
		EventSink:          mockBackend,
		ResourceLinkTime:   mockBackend,
		Trust:              mockBackend,
	})
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	subject := testdriver.NewFromAll(ep)
	profile, err := core.NewAccessProfile(contract.AccessProfileClosedShallow)
	if err != nil {
		t.Fatalf("NewAccessProfile() error = %v", err)
	}
	r, err := runner.New(runner.Config{Subject: subject, Clock: clock, Profile: profile})
	if err != nil {
		t.Fatalf("runner.New() error = %v", err)
	}
	result, err := r.Run(ctx)
	if err != nil {
		t.Fatalf("Runner.Run() error = %v", err)
	}
	if !result.Passed {
		t.Fatalf("external opaque agent failed closed_shallow profile: %+v", result.Results)
	}
	if len(external.inputs) == 0 {
		t.Fatal("external opaque agent was not called")
	}
	var _ mock.ExternalAgent = (*opaqueExternalAgent)(nil)
}

func TestTestDriverWiring(t *testing.T) {
	ctx := context.Background()
	empty := testdriver.New(testdriver.Ports{})
	_, err := empty.Health(ctx)
	if err == nil || !strings.Contains(err.Error(), "lifecycle port is not configured") {
		t.Fatalf("empty testdriver Health() error = %v", err)
	}
	if _, err := empty.ProbeCapability(ctx, "context_memory"); err == nil || !strings.Contains(err.Error(), "capability port is not configured") {
		t.Fatalf("empty testdriver ProbeCapability() error = %v", err)
	}
	if _, err := empty.ResourceBudgets(ctx); err == nil || !strings.Contains(err.Error(), "resource/link/time port is not configured") {
		t.Fatalf("empty testdriver ResourceBudgets() error = %v", err)
	}
	if _, err := empty.TrustEvidence(ctx); err == nil || !strings.Contains(err.Error(), "trust port is not configured") {
		t.Fatalf("empty testdriver TrustEvidence() error = %v", err)
	}
	if _, err := empty.AuditEvents(ctx); err == nil || !strings.Contains(err.Error(), "audit port is not configured") {
		t.Fatalf("empty testdriver AuditEvents() error = %v", err)
	}

	clock := testkit.NewClock(time.Time{})
	backend := mock.New(mock.Config{Now: clock.Now})
	ep, err := endpoint.New(endpoint.Options{Now: clock.Now, AgentBackend: backend, CapabilityProber: backend, MemoryStore: backend, SimulationProvider: backend, EventSink: backend})
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	partial := testdriver.New(testdriver.Ports{Lifecycle: ep})
	if _, err := partial.Register(ctx, core.DefaultManifest()); err != nil {
		t.Fatalf("partial testdriver Register() error = %v", err)
	}
	if _, err := partial.Start(ctx); err != nil {
		t.Fatalf("partial testdriver Start() error = %v", err)
	}
	if _, err := partial.ProbeCapability(ctx, "context_memory"); err == nil || !strings.Contains(err.Error(), "capability port is not configured") {
		t.Fatalf("partial testdriver ProbeCapability() error = %v", err)
	}

	nilAll := testdriver.NewFromAll(nil)
	if _, err := nilAll.Events(ctx); err == nil || !strings.Contains(err.Error(), "telemetry port is not configured") {
		t.Fatalf("nil NewFromAll Events() error = %v", err)
	}
}

func TestRunnerValidationAndSinkError(t *testing.T) {
	ctx := context.Background()
	if _, err := runner.New(runner.Config{}); err == nil {
		t.Fatal("runner.New() without subject returned nil error")
	}

	subject, _, clock := newReferenceSubject(t)
	sinkErr := &recordingSink{err: errors.New("sink failed")}
	r, err := runner.New(runner.Config{Subject: subject, Clock: clock, ReportSink: sinkErr})
	if err != nil {
		t.Fatalf("runner.New() error = %v", err)
	}
	result, err := r.Run(ctx)
	if err == nil || !strings.Contains(err.Error(), "writing conformance report") {
		t.Fatalf("Runner.Run() sink error = %v", err)
	}
	if !result.Passed || result.Profile != core.ProfileName {
		t.Fatalf("report should still be returned on sink error: %+v", result)
	}
}
