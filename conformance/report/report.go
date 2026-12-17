// Package report renders conformance reports as machine-readable JSON and
// human-readable Markdown derived from the JSON source model.
package report

import (
	"fmt"
	"strings"

	"encoding/json/jsontext"
	json "encoding/json/v2"

	"github.com/LatentLink/linkport/conformance/harnessports"
)

// Report, CheckResult, and Metric are aliases of the harness report model.
type (
	Report      = harnessports.Report
	CheckResult = harnessports.CheckResult
	Metric      = harnessports.Metric
)

// JSON renders the report as indented JSON with a trailing newline.
func JSON(r Report) ([]byte, error) {
	data, err := json.Marshal(r, jsontext.WithIndent("  "))
	if err != nil {
		return nil, fmt.Errorf("marshaling conformance report: %w", err)
	}
	return append(data, '\n'), nil
}

// Markdown renders the report as a human-readable Markdown table.
func Markdown(r Report) string {
	var b strings.Builder
	b.WriteString(reportTitle(r))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "- **Profile:** %s\n", markdownCell(r.Profile))
	if r.ProfileVersion != "" {
		fmt.Fprintf(&b, "- **Profile version:** %s\n", markdownCell(r.ProfileVersion))
	}
	if r.ReportType != "" {
		fmt.Fprintf(&b, "- **Report type:** %s\n", markdownCell(r.ReportType))
	}
	if r.AssuranceTrack != "" {
		fmt.Fprintf(&b, "- **Assurance track:** %s\n", markdownCell(r.AssuranceTrack))
	}
	if r.CertificationClaim != "" {
		fmt.Fprintf(&b, "- **Certification claim:** %s\n", markdownCell(r.CertificationClaim))
	}
	fmt.Fprintf(&b, "- **Contract version:** %s\n", markdownCell(r.ContractVersion))
	fmt.Fprintf(&b, "- **Schema version:** %s\n", markdownCell(r.SchemaVersion))
	result := "FAIL"
	if r.Passed {
		result = "PASS"
	}
	fmt.Fprintf(&b, "- **Result:** %s\n", result)
	fmt.Fprintf(&b, "- **Generated at:** %s\n\n", r.GeneratedAt.UTC().Format("2006-01-02T15:04:05Z07:00"))
	b.WriteString(reportDisclaimer(r))
	b.WriteString("\n\n")
	if len(r.Metrics) > 0 {
		b.WriteString("## Metrics\n\n")
		b.WriteString("| Metric | Value | Unit | Description |\n")
		b.WriteString("|---|---|---|---|\n")
		for _, metric := range r.Metrics {
			fmt.Fprintf(&b, "| %s | %g | %s | %s |\n",
				markdownCell(metric.Name),
				metric.Value,
				markdownCell(metric.Unit),
				markdownCell(metric.Description),
			)
		}
		b.WriteString("\n")
	}
	b.WriteString("| Requirement | Profile | Check | Result | Detail |\n")
	b.WriteString("|---|---|---|---|---|\n")
	for _, check := range r.Results {
		status := "FAIL"
		if check.Passed {
			status = "PASS"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n",
			markdownCell(check.Requirement),
			markdownCell(check.Profile),
			markdownCell(check.Check),
			status,
			markdownCell(check.Detail),
		)
	}
	return b.String()
}

func reportTitle(r Report) string {
	if r.ReportType == harnessports.ReportTypeValidation {
		return "# Linkport Validation Report"
	}
	return "# Linkport Conformance Report"
}

// VerificationDisclaimer returns the scope disclaimer for conformance
// verification reports. It is stored in machine-readable reports and rendered
// in Markdown so JSON consumers do not over-interpret verification as DICE
// program simulation validation or operational certification.
func VerificationDisclaimer() string {
	return "Linkport conformance reports record contract verification only. They are not DICE program simulation validation or operational certification (`LP-CON-004`)."
}

// ValidationDisclaimer returns the scope disclaimer for a validation report on
// the given assurance track. It is stored in machine-readable reports and
// rendered in Markdown so JSON consumers do not over-interpret validation
// tracks as DICE program validation or operational certification.
func ValidationDisclaimer(assuranceTrack string) string {
	switch assuranceTrack {
	case harnessports.AssuranceTrackProductionAssurance:
		return "Linkport production-assurance validation records local, deterministic scenario observations only. It is not operational certification, domain safety/legal review, or mission validation (`LP-CON-004`)."
	case harnessports.AssuranceTrackDICEProgramSimulation:
		return "Linkport DICE-track validation records local, deterministic reference-harness scenario observations only. It is not DICE program simulation validation, mission validation, or operational certification (`LP-CON-004`)."
	default:
		return "Linkport validation records local, deterministic scenario observations only. It is not DICE program simulation validation, mission validation, or operational certification (`LP-CON-004`)."
	}
}

func reportDisclaimer(r Report) string {
	if strings.TrimSpace(r.Disclaimer) != "" {
		if strings.HasPrefix(strings.TrimSpace(r.Disclaimer), ">") {
			return strings.TrimSpace(r.Disclaimer)
		}
		return "> " + strings.TrimSpace(r.Disclaimer)
	}
	if r.ReportType == harnessports.ReportTypeValidation {
		return "> " + ValidationDisclaimer(r.AssuranceTrack)
	}
	return "> " + VerificationDisclaimer()
}

func markdownCell(value string) string {
	value = strings.ReplaceAll(value, "\r", " ")
	value = strings.ReplaceAll(value, "\n", " ")
	value = strings.ReplaceAll(value, "|", `\|`)
	return value
}
