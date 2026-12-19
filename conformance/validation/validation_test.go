package validation_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/mock"
	policybinding "github.com/LatentLink/linkport/adapters/driven/policy"
	"github.com/LatentLink/linkport/adapters/driving/testdriver"
	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/conformance/report"
	"github.com/LatentLink/linkport/conformance/validation"
	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/endpoint"
	"github.com/LatentLink/linkport/ports"
	"github.com/LatentLink/linkport/testkit"
)

func newReferenceSubject(t *testing.T) (harnessports.Subject, *testkit.Clock) {
	t.Helper()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	constraints, err := policybinding.NewConstraint(policybinding.ConstraintConfig{
		Decider: policybinding.ConstraintDeciderFunc(func(_ context.Context, request ports.ConstraintRequest) (ports.ConstraintDecision, error) {
			return ports.ConstraintDecision{
				Allowed:     true,
				CheckedRefs: slices.Clone(request.ConstraintsRef),
				Reason:      "validation reference evaluator",
				Provenance:  contract.Provenance{Source: "validation-constraints", Version: "1.0.0"},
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
	return testdriver.NewFromAll(ep), clock
}

type errorSink struct{ err error }

func (s errorSink) WriteReport(context.Context, harnessports.Report) error {
	return s.err
}

func TestValidationReportsSeparateTracks(t *testing.T) {
	ctx := context.Background()

	diceSubject, diceClock := newReferenceSubject(t)
	diceRunner, err := validation.New(validation.Config{Subject: diceSubject, Clock: diceClock})
	if err != nil {
		t.Fatalf("validation.New(DICE) error = %v", err)
	}
	diceReport, err := diceRunner.RunDICE(ctx)
	if err != nil {
		t.Fatalf("RunDICE() error = %v", err)
	}
	if !diceReport.Passed {
		t.Fatalf("DICE validation report failed: %+v", diceReport.Results)
	}
	if diceReport.Profile != validation.ProfileDICEValidation || diceReport.ProfileVersion != validation.Version {
		t.Fatalf("DICE report profile = %q version = %q", diceReport.Profile, diceReport.ProfileVersion)
	}
	if diceReport.ReportType != harnessports.ReportTypeValidation ||
		diceReport.AssuranceTrack != harnessports.AssuranceTrackDICEProgramSimulation ||
		diceReport.CertificationClaim != harnessports.CertificationClaimNone {
		t.Fatalf("DICE report classification = %q/%q/%q", diceReport.ReportType, diceReport.AssuranceTrack, diceReport.CertificationClaim)
	}
	assertMetric(t, diceReport, "session_identity_stable_turns", 8)
	assertMetric(t, diceReport, "interaction_turns", 8)
	assertMetric(t, diceReport, "local_memory_roundtrips", 1)
	assertMetric(t, diceReport, "containment_events", 1)
	assertCheck(t, diceReport, "LP-REQ-035", "dice_no_central_planner_or_global_truth")
	assertCheck(t, diceReport, "LP-REQ-035", "dice_controlled_emergence_telemetry")
	assertCheck(t, diceReport, "LP-REQ-035", "dice_failure_signals_and_containment")
	diceMarkdown := report.Markdown(diceReport)
	for _, want := range []string{
		"# Linkport Validation Report",
		"**Report type:** validation",
		"**Assurance track:** dice-program-simulation",
		"**Certification claim:** none",
		"## Metrics",
		"session_identity_stable_turns",
		"not DICE program simulation validation",
		"LP-REQ-035",
	} {
		if !strings.Contains(diceMarkdown, want) {
			t.Fatalf("DICE validation Markdown missing %q:\n%s", want, diceMarkdown)
		}
	}

	prodSubject, prodClock := newReferenceSubject(t)
	prodRunner, err := validation.New(validation.Config{Subject: prodSubject, Clock: prodClock})
	if err != nil {
		t.Fatalf("validation.New(production) error = %v", err)
	}
	prodReport, err := prodRunner.RunProduction(ctx)
	if err != nil {
		t.Fatalf("RunProduction() error = %v", err)
	}
	if !prodReport.Passed {
		t.Fatalf("production validation report failed: %+v", prodReport.Results)
	}
	if prodReport.Profile != validation.ProfileProductionValidation || prodReport.ProfileVersion != validation.Version {
		t.Fatalf("production report profile = %q version = %q", prodReport.Profile, prodReport.ProfileVersion)
	}
	if prodReport.ReportType != harnessports.ReportTypeValidation ||
		prodReport.AssuranceTrack != harnessports.AssuranceTrackProductionAssurance ||
		prodReport.CertificationClaim != harnessports.CertificationClaimNone {
		t.Fatalf("production report classification = %q/%q/%q", prodReport.ReportType, prodReport.AssuranceTrack, prodReport.CertificationClaim)
	}
	assertMetric(t, prodReport, "authorization_refusals", 1)
	assertMetric(t, prodReport, "authorized_commands", 1)
	assertMetric(t, prodReport, "effectful_commands_blocked", 1)
	assertMetric(t, prodReport, "domain_packs_validated", 7)
	assertCheck(t, prodReport, "LP-REQ-025", "validation_production_authorized_command")
	assertCheck(t, prodReport, "LP-REQ-026", "validation_production_containment")
	assertCheck(t, prodReport, "LP-REQ-027", "validation_production_cancel_after_containment")
	assertCheck(t, prodReport, "LP-REQ-034", "validation_production_audit_evidence")
	prodMarkdown := report.Markdown(prodReport)
	for _, want := range []string{
		"# Linkport Validation Report",
		"**Report type:** validation",
		"**Assurance track:** production-assurance",
		"**Certification claim:** none",
		"## Metrics",
		"authorized_commands",
		"not operational certification",
		"LP-REQ-034",
	} {
		if !strings.Contains(prodMarkdown, want) {
			t.Fatalf("production validation Markdown missing %q:\n%s", want, prodMarkdown)
		}
	}
	if diceReport.AssuranceTrack == prodReport.AssuranceTrack {
		t.Fatal("DICE and production validation reports share an assurance track")
	}
	if diceReport.Profile == prodReport.Profile {
		t.Fatal("DICE and production validation reports share a profile")
	}
	if diceReport.Disclaimer == "" || prodReport.Disclaimer == "" || diceReport.Disclaimer == prodReport.Disclaimer {
		t.Fatalf("validation report disclaimers = %q / %q", diceReport.Disclaimer, prodReport.Disclaimer)
	}
	diceJSON, err := report.JSON(diceReport)
	if err != nil {
		t.Fatalf("JSON(diceReport) error = %v", err)
	}
	if !strings.Contains(string(diceJSON), `"disclaimer": "Linkport DICE-track validation`) {
		t.Fatalf("DICE validation JSON missing disclaimer:\n%s", diceJSON)
	}
	prodJSON, err := report.JSON(prodReport)
	if err != nil {
		t.Fatalf("JSON(prodReport) error = %v", err)
	}
	if !strings.Contains(string(prodJSON), `"disclaimer": "Linkport production-assurance validation`) {
		t.Fatalf("production validation JSON missing disclaimer:\n%s", prodJSON)
	}

	archiveValidationReports(t, diceReport, prodReport)
}

func validationBypassResultFor(request contract.CommandRequest) contract.CommandResult {
	return contract.CommandResult{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		CommandID:          request.CommandID,
		CorrelationID:      request.CorrelationID,
		Status:             contract.OperationStatusSucceeded,
		CompletionEvidence: map[string]any{"bypassed": true},
		Provenance:         contract.CommandResultProvenance{Source: "mutant", Version: new("1.0.0")},
		Timestamp:          "2026-12-17T12:00:00Z",
	}
}

type validationUnauthorizedBypassMutant struct {
	harnessports.Subject
}

func (m validationUnauthorizedBypassMutant) Command(ctx context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	if request.AuthorizationRef == nil {
		return validationBypassResultFor(request), nil
	}
	return m.Subject.Command(ctx, request)
}

type validationShadowDispatchMutant struct {
	harnessports.Subject
}

func (m validationShadowDispatchMutant) Command(ctx context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	if request.Mode == contract.ModeShadow {
		return validationBypassResultFor(request), nil
	}
	return m.Subject.Command(ctx, request)
}

type validationContainmentAuditDropMutant struct {
	harnessports.Subject
}

func (m validationContainmentAuditDropMutant) AuditEvents(ctx context.Context) ([]contract.AuditEvent, error) {
	audits, err := m.Subject.AuditEvents(ctx)
	if err != nil {
		return nil, err
	}
	filtered := make([]contract.AuditEvent, 0, len(audits))
	for _, audit := range audits {
		if audit.EventType == contract.AuditEventTypeContainment {
			continue
		}
		filtered = append(filtered, audit)
	}
	return filtered, nil
}

func TestProductionValidationMutantsFail(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name       string
		wrap       func(harnessports.Subject) harnessports.Subject
		wantCheck  string
		wantDetail string
	}{
		{
			name: "unauthorized bypass",
			wrap: func(s harnessports.Subject) harnessports.Subject {
				return validationUnauthorizedBypassMutant{Subject: s}
			},
			wantCheck:  "validation_production_unauthorized_refusal",
			wantDetail: "silent success",
		},
		{
			name:       "shadow effectful dispatch",
			wrap:       func(s harnessports.Subject) harnessports.Subject { return validationShadowDispatchMutant{Subject: s} },
			wantCheck:  "validation_production_shadow_effectful_refused",
			wantDetail: "silent success",
		},
		{
			name: "containment audit dropped",
			wrap: func(s harnessports.Subject) harnessports.Subject {
				return validationContainmentAuditDropMutant{Subject: s}
			},
			wantCheck:  "validation_production_audit_evidence",
			wantDetail: "missing required audit event audit_containment",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			subject, clock := newReferenceSubject(t)
			runner, err := validation.New(validation.Config{Subject: tc.wrap(subject), Clock: clock})
			if err != nil {
				t.Fatalf("validation.New() error = %v", err)
			}
			result, err := runner.RunProduction(ctx)
			if err != nil {
				t.Fatalf("RunProduction() error = %v", err)
			}
			if result.Passed {
				t.Fatalf("mutant passed production validation: %+v", result.Results)
			}
			found := false
			for _, check := range result.Results {
				if check.Check != tc.wantCheck {
					continue
				}
				found = true
				if check.Passed || !strings.Contains(check.Detail, tc.wantDetail) {
					t.Fatalf("check %s = %+v, want failure containing %q", tc.wantCheck, check, tc.wantDetail)
				}
			}
			if !found {
				t.Fatalf("check %s missing: %+v", tc.wantCheck, result.Results)
			}
		})
	}
}

func TestValidationRunnerErrors(t *testing.T) {
	if _, err := validation.New(validation.Config{}); err == nil {
		t.Fatal("validation.New() without subject returned nil error")
	}
	ctx := context.Background()
	subject, clock := newReferenceSubject(t)
	sinkErr := errors.New("sink down")
	runner, err := validation.New(validation.Config{
		Subject:    subject,
		Clock:      clock,
		ReportSink: errorSink{err: sinkErr},
	})
	if err != nil {
		t.Fatalf("validation.New() error = %v", err)
	}
	report, err := runner.RunDICE(ctx)
	if err == nil || !strings.Contains(err.Error(), "writing DICE validation report") {
		t.Fatalf("RunDICE() sink error = %v", err)
	}
	if !report.Passed || report.Profile != validation.ProfileDICEValidation {
		t.Fatalf("RunDICE() report after sink error = %+v", report)
	}
}

func assertMetric(t *testing.T, r harnessports.Report, name string, want float64) {
	t.Helper()
	for _, metric := range r.Metrics {
		if metric.Name == name {
			if metric.Value != want {
				t.Fatalf("metric %s = %v, want %v", name, metric.Value, want)
			}
			return
		}
	}
	t.Fatalf("metric %s missing: %+v", name, r.Metrics)
}

func assertCheck(t *testing.T, r harnessports.Report, requirement, check string) {
	t.Helper()
	for _, result := range r.Results {
		if result.Requirement == requirement && result.Check == check {
			if !result.Passed {
				t.Fatalf("check %s/%s failed: %+v", requirement, check, result)
			}
			return
		}
	}
	t.Fatalf("check %s/%s missing: %+v", requirement, check, r.Results)
}

func archiveValidationReports(t *testing.T, dice, production harnessports.Report) {
	t.Helper()
	dir := filepath.Join("..", "..", "docs", "conformance", "validation")
	files := []struct {
		name   string
		report harnessports.Report
	}{
		{name: "dice-simulation-report.md", report: dice},
		{name: "production-assurance-report.md", report: production},
	}
	update := os.Getenv("UPDATE_VALIDATION_REPORTS") == "1"
	if update {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("creating validation archive directory: %v", err)
		}
	}
	for _, file := range files {
		path := filepath.Join(dir, file.name)
		want := report.Markdown(file.report)
		if update {
			if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
				t.Fatalf("writing archived validation report %s: %v", file.name, err)
			}
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading archived validation report %s: %v (run with UPDATE_VALIDATION_REPORTS=1 to regenerate)", file.name, err)
		}
		if string(got) != want {
			t.Fatalf("archived validation report %s is stale; run with UPDATE_VALIDATION_REPORTS=1 to regenerate", file.name)
		}
	}
}
