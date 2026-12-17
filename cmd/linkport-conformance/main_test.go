package main

import (
	"bytes"
	"context"
	json "encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/conformance/profiles/core"
	"github.com/LatentLink/linkport/conformance/profiles/production"
)

func TestListProfiles(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	if code := run(t.Context(), []string{"--list-profiles"}, &stdout, &stderr); code != 0 {
		t.Fatalf("run() exit code = %d, stderr = %q", code, stderr.String())
	}
	output := stdout.String()
	for _, want := range []string{
		"core",
		"core-open-deep",
		"core-closed-shallow",
		"production-safety-effectful",
		"production-degraded-offline",
		"production-resource-timing",
		"production-live-simulation",
		"production-trust-audit",
		"production-cross-domain",
		"domain-generic",
		"domain-air",
		"domain-land",
		"domain-sea",
		"domain-space",
		"domain-logistics",
		"domain-effects",
		"all",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("list output missing %q:\n%s", want, output)
		}
	}
}

func TestInvalidUsage(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
	}{
		{name: "unknown profile", args: []string{"--profile", "missing"}},
		{name: "invalid format", args: []string{"--format", "xml"}},
		{name: "unexpected argument", args: []string{"extra"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var stdout, stderr bytes.Buffer
			if code := run(t.Context(), tt.args, &stdout, &stderr); code != 2 {
				t.Fatalf("run() exit code = %d, want 2", code)
			}
			if strings.TrimSpace(stderr.String()) == "" {
				t.Fatal("expected error output on stderr")
			}
		})
	}
}

func TestExecuteReportsAndFailureExit(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	passedReport := harnessports.Report{
		ContractVersion:    "0.1.0",
		SchemaVersion:      "1.0.0",
		Profile:            "core",
		ReportType:         harnessports.ReportTypeVerification,
		AssuranceTrack:     harnessports.AssuranceTrackDICEProgramSimulation,
		CertificationClaim: harnessports.CertificationClaimNone,
		GeneratedAt:        now,
		Passed:             true,
		Results: []harnessports.CheckResult{{
			Requirement: "LP-REQ-001",
			Profile:     "core",
			Check:       "test_check",
			Passed:      true,
		}},
	}

	var stdout, stderr bytes.Buffer
	code := execute(t.Context(), config{profile: "core", format: "json"}, &stdout, &stderr,
		func(context.Context, harnessports.Profile) (harnessports.Report, error) {
			return passedReport, nil
		})
	if code != 0 {
		t.Fatalf("execute() exit code = %d, stderr = %q", code, stderr.String())
	}
	var decoded harnessports.Report
	if err := json.Unmarshal(stdout.Bytes(), &decoded); err != nil {
		t.Fatalf("unmarshal report: %v", err)
	}
	if !decoded.Passed || decoded.CertificationClaim != harnessports.CertificationClaimNone {
		t.Fatalf("decoded report = %+v", decoded)
	}

	stdout.Reset()
	stderr.Reset()
	failedReport := passedReport
	failedReport.Passed = false
	code = execute(t.Context(), config{profile: "core", format: "markdown"}, &stdout, &stderr,
		func(context.Context, harnessports.Profile) (harnessports.Report, error) {
			return failedReport, nil
		})
	if code != 1 {
		t.Fatalf("failed execute() exit code = %d, want 1", code)
	}
	if !strings.Contains(stdout.String(), "FAIL") {
		t.Fatalf("markdown output missing FAIL:\n%s", stdout.String())
	}
}

func TestExecuteAllUsesDistinctProfiles(t *testing.T) {
	t.Parallel()
	var seen []string
	var stdout, stderr bytes.Buffer
	code := execute(t.Context(), config{profile: "all", format: "json"}, &stdout, &stderr,
		func(_ context.Context, profile harnessports.Profile) (harnessports.Report, error) {
			name := profile.Name()
			seen = append(seen, name)
			return harnessports.Report{
				Profile:            name,
				ReportType:         harnessports.ReportTypeVerification,
				CertificationClaim: harnessports.CertificationClaimNone,
				GeneratedAt:        time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC),
				Passed:             true,
			}, nil
		})
	if code != 0 {
		t.Fatalf("execute() exit code = %d, stderr = %q", code, stderr.String())
	}
	if len(seen) != len(profileSpecs()) {
		t.Fatalf("profile runs = %d, want %d", len(seen), len(profileSpecs()))
	}
	if !slices.Contains(seen, "core") || !slices.Contains(seen, "domain-effects") {
		t.Fatalf("unexpected profile names: %v", seen)
	}
	var reports []harnessports.Report
	if err := json.Unmarshal(stdout.Bytes(), &reports); err != nil {
		t.Fatalf("unmarshal reports array: %v", err)
	}
	if len(reports) != len(profileSpecs()) {
		t.Fatalf("reports = %d, want %d", len(reports), len(profileSpecs()))
	}
}

func TestExecuteWritesOutFile(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "report.json")
	var stdout, stderr bytes.Buffer
	code := execute(t.Context(), config{profile: "core", format: "json", out: path}, &stdout, &stderr,
		func(context.Context, harnessports.Profile) (harnessports.Report, error) {
			return harnessports.Report{
				Profile:            "core",
				ReportType:         harnessports.ReportTypeVerification,
				CertificationClaim: harnessports.CertificationClaimNone,
				GeneratedAt:        time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC),
				Passed:             true,
			}, nil
		})
	if code != 0 {
		t.Fatalf("execute() exit code = %d, stderr = %q", code, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty when --out set", stdout.String())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	if len(data) == 0 || data[len(data)-1] != '\n' {
		t.Fatalf("output file content = %q", data)
	}
}

func TestRunReferenceProfileCore(t *testing.T) {
	t.Parallel()
	rep, err := runReferenceProfile(t.Context(), core.New())
	if err != nil {
		t.Fatalf("runReferenceProfile() error = %v", err)
	}
	if !rep.Passed {
		t.Fatalf("reference core report failed: %+v", rep.Results)
	}
	if rep.CertificationClaim != harnessports.CertificationClaimNone || rep.ReportType != harnessports.ReportTypeVerification {
		t.Fatalf("classification = %q/%q", rep.ReportType, rep.CertificationClaim)
	}
	if !strings.Contains(rep.Disclaimer, "not DICE program simulation validation") ||
		!strings.Contains(rep.Disclaimer, "operational certification") {
		t.Fatalf("disclaimer = %q", rep.Disclaimer)
	}
}

func TestRunReferenceProfileSafetyEffectfulUsesConstraintEvaluator(t *testing.T) {
	t.Parallel()
	rep, err := runReferenceProfile(t.Context(), production.NewSafetyEffectful())
	if err != nil {
		t.Fatalf("runReferenceProfile() error = %v", err)
	}
	if !rep.Passed {
		t.Fatalf("reference safety profile failed: %+v", rep.Results)
	}
}

func TestRenderReportsMultipleFormats(t *testing.T) {
	t.Parallel()
	reports := []harnessports.Report{
		{Profile: "core", Passed: true, GeneratedAt: time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)},
		{Profile: "domain-generic", Passed: true, GeneratedAt: time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)},
	}
	markdown, err := renderReports("markdown", reports)
	if err != nil {
		t.Fatalf("renderReports(markdown) error = %v", err)
	}
	if !strings.Contains(markdown, "core") || !strings.Contains(markdown, "domain-generic") {
		t.Fatalf("markdown output missing profiles:\n%s", markdown)
	}
	jsonText, err := renderReports("json", reports)
	if err != nil {
		t.Fatalf("renderReports(json) error = %v", err)
	}
	var decoded []harnessports.Report
	if err := json.Unmarshal([]byte(jsonText), &decoded); err != nil {
		t.Fatalf("unmarshal json output: %v", err)
	}
	if len(decoded) != 2 {
		t.Fatalf("decoded reports = %d, want 2", len(decoded))
	}
}
