// Package runner orchestrates conformance profiles against a subject and
// produces contract/profile-tagged reports. It is part of the independent
// conformance hexagon and never imports endpoint internals or adapters.
package runner

import (
	"context"
	"fmt"
	"time"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/conformance/profiles/core"
	reportpkg "github.com/LatentLink/linkport/conformance/report"
	"github.com/LatentLink/linkport/contract"
	contractschema "github.com/LatentLink/linkport/contract/schema"
)

// Config configures a conformance Runner.
type Config struct {
	Subject         harnessports.Subject
	Validator       harnessports.SchemaValidator
	Clock           harnessports.Clock
	Profile         harnessports.Profile
	ReportSink      harnessports.ReportSink
	ContractVersion string
	SchemaVersion   string
}

// Runner executes conformance profiles and emits reports.
type Runner struct {
	subject         harnessports.Subject
	validator       harnessports.SchemaValidator
	clock           harnessports.Clock
	profile         harnessports.Profile
	reportSink      harnessports.ReportSink
	contractVersion string
	schemaVersion   string
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }

type schemaValidatorAdapter struct {
	validator *contractschema.Validator
}

func (a schemaValidatorAdapter) Validate(schemaName string, data []byte) error {
	return a.validator.Validate(schemaName, data)
}

// New constructs a Runner. Subject is required; validator, clock, and profile
// default to the contract schema validator, system clock, and core profile.
func New(config Config) (*Runner, error) {
	if config.Subject == nil {
		return nil, fmt.Errorf("runner: subject is required")
	}
	validator := config.Validator
	if validator == nil {
		validatorImpl, err := contractschema.NewValidator()
		if err != nil {
			return nil, fmt.Errorf("runner: creating schema validator: %w", err)
		}
		validator = schemaValidatorAdapter{validator: validatorImpl}
	}
	clock := config.Clock
	if clock == nil {
		clock = systemClock{}
	}
	profile := config.Profile
	if profile == nil {
		profile = core.New()
	}
	contractVersion := config.ContractVersion
	if contractVersion == "" {
		contractVersion = contract.DefaultContractVersion
	}
	schemaVersion := config.SchemaVersion
	if schemaVersion == "" {
		schemaVersion = contract.DefaultSchemaVersion
	}
	return &Runner{
		subject:         config.Subject,
		validator:       validator,
		clock:           clock,
		profile:         profile,
		reportSink:      config.ReportSink,
		contractVersion: contractVersion,
		schemaVersion:   schemaVersion,
	}, nil
}

// Run executes the configured profile and produces a conformance report.
func (r *Runner) Run(ctx context.Context) (harnessports.Report, error) {
	profileName := r.profile.Name()
	profileVersion := ""
	if versioned, ok := r.profile.(harnessports.VersionedProfile); ok {
		profileVersion = versioned.Version()
	}
	classification := harnessports.ProfileClassification{
		ReportType:     harnessports.ReportTypeVerification,
		AssuranceTrack: harnessports.AssuranceTrackDICEProgramSimulation,
	}
	if classified, ok := r.profile.(harnessports.ClassifiedProfile); ok {
		classification = classified.Classification()
	}
	classification = normalizeClassification(classification)
	results := r.profile.Run(ctx, harnessports.ProfileEnvironment{
		Subject:   r.subject,
		Validator: r.validator,
		Clock:     r.clock,
	})
	passed := len(results) > 0
	for _, result := range results {
		if !result.Passed {
			passed = false
			break
		}
	}
	disclaimer := ""
	if classification.ReportType == harnessports.ReportTypeVerification {
		disclaimer = reportpkg.VerificationDisclaimer()
	}
	report := harnessports.Report{
		ContractVersion:    r.contractVersion,
		SchemaVersion:      r.schemaVersion,
		Profile:            profileName,
		ProfileVersion:     profileVersion,
		ReportType:         classification.ReportType,
		AssuranceTrack:     classification.AssuranceTrack,
		CertificationClaim: harnessports.CertificationClaimNone,
		Disclaimer:         disclaimer,
		GeneratedAt:        r.clock.Now(),
		Passed:             passed,
		Results:            results,
	}
	if r.reportSink != nil {
		if err := r.reportSink.WriteReport(ctx, report); err != nil {
			return report, fmt.Errorf("runner: writing conformance report: %w", err)
		}
	}
	return report, nil
}

func normalizeClassification(classification harnessports.ProfileClassification) harnessports.ProfileClassification {
	switch classification.ReportType {
	case harnessports.ReportTypeVerification, harnessports.ReportTypeValidation:
	default:
		classification.ReportType = harnessports.ReportTypeVerification
	}
	switch classification.AssuranceTrack {
	case harnessports.AssuranceTrackDICEProgramSimulation, harnessports.AssuranceTrackProductionAssurance:
	default:
		classification.AssuranceTrack = harnessports.AssuranceTrackDICEProgramSimulation
	}
	return classification
}
