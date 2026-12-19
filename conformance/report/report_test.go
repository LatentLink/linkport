package report_test

import (
	"strings"
	"testing"
	"time"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/conformance/report"
)

func TestOptionalProfileVersionOmitted(t *testing.T) {
	r := harnessports.Report{
		ContractVersion: "0.1.0",
		SchemaVersion:   "1.0.0",
		Profile:         "core",
		GeneratedAt:     time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC),
		Passed:          true,
		Results:         []harnessports.CheckResult{{Requirement: "LP-REQ-001", Profile: "core", Check: "manifest", Passed: true}},
	}
	data, err := report.JSON(r)
	if err != nil {
		t.Fatalf("JSON() error = %v", err)
	}
	if strings.Contains(string(data), "profile_version") {
		t.Fatalf("JSON report unexpectedly contains profile_version:\n%s", data)
	}
	markdown := report.Markdown(r)
	if strings.Contains(markdown, "Profile version") {
		t.Fatalf("Markdown report unexpectedly contains Profile version:\n%s", markdown)
	}
}

func TestVerificationDisclaimer(t *testing.T) {
	t.Parallel()
	disclaimer := report.VerificationDisclaimer()
	if !strings.Contains(disclaimer, "contract verification only") ||
		!strings.Contains(disclaimer, "not DICE program simulation validation") ||
		!strings.Contains(disclaimer, "operational certification") {
		t.Fatalf("VerificationDisclaimer() = %q", disclaimer)
	}
}

func TestRenderValidationReport(t *testing.T) {
	generated := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name           string
		track          string
		wantTitle      string
		wantDisclaimer string
	}{
		{
			name:           "dice track",
			track:          harnessports.AssuranceTrackDICEProgramSimulation,
			wantTitle:      "# Linkport Validation Report",
			wantDisclaimer: "not DICE program simulation validation",
		},
		{
			name:           "production track",
			track:          harnessports.AssuranceTrackProductionAssurance,
			wantTitle:      "# Linkport Validation Report",
			wantDisclaimer: "not operational certification",
		},
		{
			name:           "unknown track fallback",
			track:          "unknown-track",
			wantTitle:      "# Linkport Validation Report",
			wantDisclaimer: "not DICE program simulation validation",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := harnessports.Report{
				ContractVersion:    "0.1.0",
				SchemaVersion:      "1.0.0",
				Profile:            "validation-scenario",
				ProfileVersion:     "1.0.0",
				ReportType:         harnessports.ReportTypeValidation,
				AssuranceTrack:     tc.track,
				CertificationClaim: harnessports.CertificationClaimNone,
				Disclaimer:         report.ValidationDisclaimer(tc.track),
				GeneratedAt:        generated,
				Passed:             true,
				Results:            []harnessports.CheckResult{{Requirement: "LP-REQ-035", Profile: "validation-scenario", Check: "dice_check", Passed: true}},
				Metrics:            []harnessports.Metric{{Name: "session_identity_stable_turns", Value: 8, Unit: "steps", Description: "preserved role steps"}},
			}
			data, err := report.JSON(r)
			if err != nil {
				t.Fatalf("JSON() error = %v", err)
			}
			jsonText := string(data)
			for _, want := range []string{
				`"report_type": "validation"`,
				`"assurance_track": "` + tc.track + `"`,
				`"certification_claim": "none"`,
				`"disclaimer":`,
				`"metrics":`,
				`"name": "session_identity_stable_turns"`,
				`"value": 8`,
			} {
				if !strings.Contains(jsonText, want) {
					t.Fatalf("validation JSON missing %q:\n%s", want, jsonText)
				}
			}
			markdown := report.Markdown(r)
			for _, want := range []string{
				tc.wantTitle,
				"**Report type:** validation",
				"**Assurance track:** " + tc.track,
				"## Metrics",
				"session_identity_stable_turns",
				"preserved role steps",
				tc.wantDisclaimer,
			} {
				if !strings.Contains(markdown, want) {
					t.Fatalf("validation Markdown missing %q:\n%s", want, markdown)
				}
			}
			if strings.Contains(markdown, "# Linkport Conformance Report") {
				t.Fatalf("validation Markdown used conformance title:\n%s", markdown)
			}
		})
	}
}

func TestRender(t *testing.T) {
	generated := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	r := harnessports.Report{
		ContractVersion:    "0.1.0",
		SchemaVersion:      "1.0.0",
		Profile:            "production-safety-effectful",
		ProfileVersion:     "1.0.0",
		ReportType:         harnessports.ReportTypeVerification,
		AssuranceTrack:     harnessports.AssuranceTrackProductionAssurance,
		CertificationClaim: harnessports.CertificationClaimNone,
		GeneratedAt:        generated,
		Passed:             false,
		Results: []harnessports.CheckResult{
			{Requirement: "LP-REQ-001", Profile: "core", Check: "manifest_schema", Passed: true},
			{Requirement: "LP-REQ-022", Profile: "core", Check: "malformed_input", Passed: false, Detail: "silent\nsuccess | bad"},
		},
	}

	data, err := report.JSON(r)
	if err != nil {
		t.Fatalf("JSON() error = %v", err)
	}
	jsonText := string(data)
	for _, want := range []string{
		`"contract_version": "0.1.0"`,
		`"schema_version": "1.0.0"`,
		`"profile": "production-safety-effectful"`,
		`"profile_version": "1.0.0"`,
		`"report_type": "verification"`,
		`"assurance_track": "production-assurance"`,
		`"certification_claim": "none"`,
		`"passed": false`,
		`"requirement": "LP-REQ-022"`,
	} {
		if !strings.Contains(jsonText, want) {
			t.Fatalf("JSON report missing %q:\n%s", want, jsonText)
		}
	}
	if !strings.HasSuffix(jsonText, "\n") {
		t.Fatal("JSON report has no trailing newline")
	}

	markdown := report.Markdown(r)
	for _, want := range []string{
		"# Linkport Conformance Report",
		"**Profile:** production-safety-effectful",
		"**Profile version:** 1.0.0",
		"**Report type:** verification",
		"**Assurance track:** production-assurance",
		"**Certification claim:** none",
		"not DICE program simulation validation or operational certification",
		"**Result:** FAIL",
		"LP-REQ-001",
		"PASS",
		"FAIL",
		`silent success \| bad`,
	} {
		if !strings.Contains(markdown, want) {
			t.Fatalf("Markdown report missing %q:\n%s", want, markdown)
		}
	}
}
