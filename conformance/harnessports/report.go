package harnessports

import "time"

// Report classification values separate contract verification from validation
// and DICE-grade simulation work from the Linkport production extension.
const (
	ReportTypeVerification = "verification"
	ReportTypeValidation   = "validation"

	AssuranceTrackDICEProgramSimulation = "dice-program-simulation"
	AssuranceTrackProductionAssurance   = "production-assurance"

	CertificationClaimNone = "none"
)

// CheckResult records one conformance check outcome tied to a requirement and
// profile.
type CheckResult struct {
	Requirement string `json:"requirement"`
	Profile     string `json:"profile"`
	Check       string `json:"check"`
	Passed      bool   `json:"passed"`
	Detail      string `json:"detail,omitempty"`
}

// Metric records one observed validation-scenario measurement. Validation
// metrics are local deterministic observations, not program targets or
// operational thresholds.
type Metric struct {
	Name        string  `json:"name"`
	Value       float64 `json:"value"`
	Unit        string  `json:"unit,omitempty"`
	Description string  `json:"description,omitempty"`
}

// Report is the machine-readable conformance/validation result source.
// Markdown renderings are derived from it.
type Report struct {
	ContractVersion    string        `json:"contract_version"`
	SchemaVersion      string        `json:"schema_version"`
	Profile            string        `json:"profile"`
	ProfileVersion     string        `json:"profile_version,omitempty"`
	ReportType         string        `json:"report_type,omitempty"`
	AssuranceTrack     string        `json:"assurance_track,omitempty"`
	CertificationClaim string        `json:"certification_claim,omitempty"`
	Disclaimer         string        `json:"disclaimer,omitempty"`
	GeneratedAt        time.Time     `json:"generated_at"`
	Passed             bool          `json:"passed"`
	Results            []CheckResult `json:"results"`
	Metrics            []Metric      `json:"metrics,omitempty"`
}
