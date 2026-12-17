// Command linkport-conformance runs Linkport conformance profiles against the
// reference mock endpoint and renders JSON or Markdown reports.
package main

import (
	"context"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/mock"
	policybinding "github.com/LatentLink/linkport/adapters/driven/policy"
	"github.com/LatentLink/linkport/adapters/driving/testdriver"
	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/conformance/profiles/core"
	"github.com/LatentLink/linkport/conformance/profiles/domain"
	"github.com/LatentLink/linkport/conformance/profiles/production"
	"github.com/LatentLink/linkport/conformance/report"
	"github.com/LatentLink/linkport/conformance/runner"
	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/endpoint"
	"github.com/LatentLink/linkport/ports"
)

// referenceClock matches the fixed conformance-fixture timebase so core and
// production reference profiles execute deterministically across runs.
var referenceTime = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

const commandName = "linkport-conformance"

type config struct {
	profile      string
	format       string
	out          string
	listProfiles bool
}

type profileSpec struct {
	name        string
	description string
	newProfile  func() (harnessports.Profile, error)
}

type runProfileFunc func(ctx context.Context, profile harnessports.Profile) (harnessports.Report, error)

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	cfg, err := parseConfig(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		fmt.Fprintf(stderr, "%s: %v\n", commandName, err)
		return 2
	}
	return execute(ctx, cfg, stdout, stderr, runReferenceProfile)
}

func parseConfig(args []string, stderr io.Writer) (config, error) {
	fs := flag.NewFlagSet(commandName, flag.ContinueOnError)
	fs.SetOutput(stderr)
	var cfg config
	fs.StringVar(&cfg.profile, "profile", "core", "profile name or all")
	fs.StringVar(&cfg.format, "format", "markdown", "output format: markdown or json")
	fs.StringVar(&cfg.out, "out", "", "optional output file path (stdout when empty)")
	fs.BoolVar(&cfg.listProfiles, "list-profiles", false, "list available profile names and exit")
	if err := fs.Parse(args); err != nil {
		return config{}, err
	}
	if fs.NArg() != 0 {
		return config{}, fmt.Errorf("unexpected positional arguments: %s", strings.Join(fs.Args(), " "))
	}
	return cfg, nil
}

func execute(ctx context.Context, cfg config, stdout, stderr io.Writer, runProfile runProfileFunc) int {
	if cfg.listProfiles {
		return listProfiles(stdout)
	}
	if cfg.format != "markdown" && cfg.format != "json" {
		fmt.Fprintf(stderr, "%s: unsupported format %q (want markdown or json)\n", commandName, cfg.format)
		return 2
	}
	specs, err := selectProfiles(cfg.profile)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", commandName, err)
		return 2
	}

	reports := make([]harnessports.Report, 0, len(specs))
	failed := false
	for _, spec := range specs {
		profile, err := spec.newProfile()
		if err != nil {
			fmt.Fprintf(stderr, "%s: profile %s: %v\n", commandName, spec.name, err)
			failed = true
			continue
		}
		rep, err := runProfile(ctx, profile)
		if err != nil {
			fmt.Fprintf(stderr, "%s: profile %s: %v\n", commandName, spec.name, err)
			failed = true
			continue
		}
		reports = append(reports, rep)
		if !rep.Passed {
			failed = true
		}
	}

	if len(reports) == 0 {
		return 1
	}
	output, err := renderReports(cfg.format, reports)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", commandName, err)
		return 2
	}
	if cfg.out == "" {
		if _, err := io.WriteString(stdout, output); err != nil {
			fmt.Fprintf(stderr, "%s: writing report: %v\n", commandName, err)
			return 1
		}
	} else if err := os.WriteFile(cfg.out, []byte(output), 0o600); err != nil {
		fmt.Fprintf(stderr, "%s: writing %s: %v\n", commandName, cfg.out, err)
		return 1
	}
	if failed {
		return 1
	}
	return 0
}

func listProfiles(w io.Writer) int {
	for _, spec := range profileSpecs() {
		fmt.Fprintf(w, "%-32s %s\n", spec.name, spec.description)
	}
	fmt.Fprintf(w, "%-32s %s\n", "all", "run every profile with a fresh reference subject")
	return 0
}

func selectProfiles(name string) ([]profileSpec, error) {
	specs := profileSpecs()
	if name == "all" {
		return slices.Clone(specs), nil
	}
	idx := slices.IndexFunc(specs, func(spec profileSpec) bool {
		return spec.name == name
	})
	if idx < 0 {
		return nil, fmt.Errorf("unknown profile %q (use --list-profiles)", name)
	}
	return []profileSpec{specs[idx]}, nil
}

func profileSpecs() []profileSpec {
	return []profileSpec{
		{
			name:        "core",
			description: "core conformance profile (mock/simulated reference subject)",
			newProfile:  func() (harnessports.Profile, error) { return core.New(), nil },
		},
		{
			name:        "core-open-deep",
			description: "core access-profile path for open/deep",
			newProfile: func() (harnessports.Profile, error) {
				return core.NewAccessProfile(contract.AccessProfileOpenDeep)
			},
		},
		{
			name:        "core-closed-shallow",
			description: "core access-profile path for closed/shallow",
			newProfile: func() (harnessports.Profile, error) {
				return core.NewAccessProfile(contract.AccessProfileClosedShallow)
			},
		},
		{
			name:        production.ProfileSafetyEffectful,
			description: "production safety/effectful profile",
			newProfile:  func() (harnessports.Profile, error) { return production.NewSafetyEffectful(), nil },
		},
		{
			name:        production.ProfileDegradedOffline,
			description: "production degraded/offline profile",
			newProfile:  func() (harnessports.Profile, error) { return production.NewDegradedOffline(), nil },
		},
		{
			name:        production.ProfileResourceTiming,
			description: "production resource/timing profile",
			newProfile:  func() (harnessports.Profile, error) { return production.NewResourceTiming(), nil },
		},
		{
			name:        production.ProfileLiveSimulation,
			description: "production live/simulation separation profile",
			newProfile:  func() (harnessports.Profile, error) { return production.NewLiveSimulation(), nil },
		},
		{
			name:        production.ProfileTrustAudit,
			description: "production trust/audit profile",
			newProfile:  func() (harnessports.Profile, error) { return production.NewTrustAudit(), nil },
		},
		{
			name:        production.ProfileCrossDomain,
			description: "production cross-domain profile",
			newProfile:  func() (harnessports.Profile, error) { return production.NewCrossDomain(), nil },
		},
		{
			name:        "domain-generic",
			description: "domain profile pack: generic",
			newProfile:  func() (harnessports.Profile, error) { return domain.NewGeneric(), nil },
		},
		{
			name:        "domain-air",
			description: "domain profile pack: air",
			newProfile:  func() (harnessports.Profile, error) { return domain.NewAir(), nil },
		},
		{
			name:        "domain-land",
			description: "domain profile pack: land",
			newProfile:  func() (harnessports.Profile, error) { return domain.NewLand(), nil },
		},
		{
			name:        "domain-sea",
			description: "domain profile pack: sea",
			newProfile:  func() (harnessports.Profile, error) { return domain.NewSea(), nil },
		},
		{
			name:        "domain-space",
			description: "domain profile pack: space",
			newProfile:  func() (harnessports.Profile, error) { return domain.NewSpace(), nil },
		},
		{
			name:        "domain-logistics",
			description: "domain profile pack: logistics",
			newProfile:  func() (harnessports.Profile, error) { return domain.NewLogistics(), nil },
		},
		{
			name:        "domain-effects",
			description: "domain profile pack: effects",
			newProfile:  func() (harnessports.Profile, error) { return domain.NewEffects(), nil },
		},
	}
}

func runReferenceProfile(ctx context.Context, profile harnessports.Profile) (harnessports.Report, error) {
	clock := fixedClock{}
	backend := mock.New(mock.Config{Now: clock.Now})
	constraints, err := policybinding.NewConstraint(policybinding.ConstraintConfig{
		Decider: policybinding.ConstraintDeciderFunc(func(_ context.Context, request ports.ConstraintRequest) (ports.ConstraintDecision, error) {
			return ports.ConstraintDecision{
				Allowed:     true,
				CheckedRefs: slices.Clone(request.ConstraintsRef),
				Reason:      "reference conformance constraint evaluator",
				Provenance:  contract.Provenance{Source: "linkport-conformance-cli", Version: "1.0.0"},
			}, nil
		}),
		Now: clock.Now,
	})
	if err != nil {
		return harnessports.Report{}, fmt.Errorf("creating reference constraint evaluator: %w", err)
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
		return harnessports.Report{}, fmt.Errorf("creating reference endpoint: %w", err)
	}
	r, err := runner.New(runner.Config{
		Subject: testdriver.NewFromAll(ep),
		Profile: profile,
		Clock:   clock,
	})
	if err != nil {
		return harnessports.Report{}, fmt.Errorf("creating runner: %w", err)
	}
	rep, err := r.Run(ctx)
	if err != nil {
		return rep, fmt.Errorf("running profile %s: %w", profile.Name(), err)
	}
	return rep, nil
}

func renderReports(format string, reports []harnessports.Report) (string, error) {
	switch format {
	case "markdown":
		var builder strings.Builder
		for i, rep := range reports {
			if i > 0 {
				builder.WriteString("\n---\n\n")
			}
			builder.WriteString(strings.TrimRight(report.Markdown(rep), "\n"))
			builder.WriteString("\n")
		}
		return builder.String(), nil
	case "json":
		if len(reports) == 1 {
			data, err := report.JSON(reports[0])
			if err != nil {
				return "", err
			}
			return string(data), nil
		}
		data, err := json.Marshal(reports, jsontext.WithIndent("  "))
		if err != nil {
			return "", fmt.Errorf("marshaling reports: %w", err)
		}
		return string(append(data, '\n')), nil
	default:
		return "", fmt.Errorf("unsupported format %q (want markdown or json)", format)
	}
}

type fixedClock struct{}

func (fixedClock) Now() time.Time {
	return referenceTime
}
