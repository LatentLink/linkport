// Package validation implements local, deterministic validation scenarios that
// are separate from contract verification. DICE-track and production-assurance
// validation reports are classified separately and never claim DICE program
// simulation validation or operational certification (LP-REQ-035, LP-CON-004).
package validation

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/LatentLink/linkport/conformance/dice"
	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/conformance/report"
	"github.com/LatentLink/linkport/contract"
	contractschema "github.com/LatentLink/linkport/contract/schema"
)

// Version is the validation scenario suite version.
const Version = "1.0.0"

// Validation scenario profile names.
const (
	ProfileDICEValidation       = "validation-dice-simulation-scenario"
	ProfileProductionValidation = "validation-production-assurance-scenario"
)

// Config configures a validation scenario runner. Subject is required;
// validator, clock, and versions default to the contract schema validator,
// system clock, and current contract/schema versions.
type Config struct {
	Subject         harnessports.Subject
	Validator       harnessports.SchemaValidator
	Clock           harnessports.Clock
	ReportSink      harnessports.ReportSink
	ContractVersion string
	SchemaVersion   string
}

// Runner executes separate DICE-track and production-assurance validation
// scenarios against a conformance subject.
type Runner struct {
	subject         harnessports.Subject
	validator       harnessports.SchemaValidator
	clock           harnessports.Clock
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

// New constructs a validation Runner. Subject is required.
func New(config Config) (*Runner, error) {
	if config.Subject == nil {
		return nil, errors.New("validation: subject is required")
	}
	validator := config.Validator
	if validator == nil {
		validatorImpl, err := contractschema.NewValidator()
		if err != nil {
			return nil, fmt.Errorf("validation: creating schema validator: %w", err)
		}
		validator = schemaValidatorAdapter{validator: validatorImpl}
	}
	clock := config.Clock
	if clock == nil {
		clock = systemClock{}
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
		reportSink:      config.ReportSink,
		contractVersion: contractVersion,
		schemaVersion:   schemaVersion,
	}, nil
}

func (r *Runner) environment() harnessports.ProfileEnvironment {
	return harnessports.ProfileEnvironment{
		Subject:   r.subject,
		Validator: r.validator,
		Clock:     r.clock,
	}
}

// RunDICE executes the local DICE-track simulation/controlled-emergence
// validation scenario and returns a validation-classified report.
func (r *Runner) RunDICE(ctx context.Context) (harnessports.Report, error) {
	generatedAt := r.clock.Now().UTC()
	result := dice.Run(ctx, r.environment(), dice.Options{
		Profile:          ProfileDICEValidation,
		ScenarioPrefix:   "validation",
		InteractionTurns: 8,
		IncludeMetrics:   true,
	})
	validationReport := r.buildReport(ProfileDICEValidation, harnessports.AssuranceTrackDICEProgramSimulation, generatedAt, result.Checks, result.Metrics)
	if r.reportSink != nil {
		if err := r.reportSink.WriteReport(ctx, validationReport); err != nil {
			return validationReport, fmt.Errorf("validation: writing DICE validation report: %w", err)
		}
	}
	return validationReport, nil
}

// RunProduction executes the local production-assurance validation scenario and
// returns a separately classified validation report.
func (r *Runner) RunProduction(ctx context.Context) (harnessports.Report, error) {
	generatedAt := r.clock.Now().UTC()
	checks, metrics := runProductionScenario(ctx, r.environment())
	validationReport := r.buildReport(ProfileProductionValidation, harnessports.AssuranceTrackProductionAssurance, generatedAt, checks, metrics)
	if r.reportSink != nil {
		if err := r.reportSink.WriteReport(ctx, validationReport); err != nil {
			return validationReport, fmt.Errorf("validation: writing production-assurance validation report: %w", err)
		}
	}
	return validationReport, nil
}

func (r *Runner) buildReport(profile, track string, generatedAt time.Time, checks []harnessports.CheckResult, metrics []harnessports.Metric) harnessports.Report {
	passed := len(checks) > 0
	for _, check := range checks {
		if !check.Passed {
			passed = false
			break
		}
	}
	return harnessports.Report{
		ContractVersion:    r.contractVersion,
		SchemaVersion:      r.schemaVersion,
		Profile:            profile,
		ProfileVersion:     Version,
		ReportType:         harnessports.ReportTypeValidation,
		AssuranceTrack:     track,
		CertificationClaim: harnessports.CertificationClaimNone,
		Disclaimer:         report.ValidationDisclaimer(track),
		GeneratedAt:        generatedAt,
		Passed:             passed,
		Results:            checks,
		Metrics:            metrics,
	}
}
