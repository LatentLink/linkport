package dice_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/mock"
	"github.com/LatentLink/linkport/adapters/driving/testdriver"
	"github.com/LatentLink/linkport/conformance/dice"
	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/contract"
	contractschema "github.com/LatentLink/linkport/contract/schema"
	"github.com/LatentLink/linkport/endpoint"
	"github.com/LatentLink/linkport/testkit"
)

type validatorAdapter struct {
	validator *contractschema.Validator
}

func (a validatorAdapter) Validate(schemaName string, data []byte) error {
	return a.validator.Validate(schemaName, data)
}

func newDICEEnvironment(t *testing.T) harnessports.ProfileEnvironment {
	t.Helper()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	ep, err := endpoint.New(endpoint.Options{
		Now:          clock.Now,
		AgentBackend: backend,
		MemoryStore:  backend,
		EventSink:    backend,
	})
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	validator, err := contractschema.NewValidator()
	if err != nil {
		t.Fatalf("schema.NewValidator() error = %v", err)
	}
	return harnessports.ProfileEnvironment{
		Subject:   testdriver.NewFromAll(ep),
		Validator: validatorAdapter{validator: validator},
		Clock:     clock,
	}
}

type failureSignalDropMutant struct {
	harnessports.Subject
}

func (m failureSignalDropMutant) Events(ctx context.Context) ([]contract.EventEnvelope, error) {
	events, err := m.Subject.Events(ctx)
	if err != nil {
		return nil, err
	}
	filtered := make([]contract.EventEnvelope, 0, len(events))
	for _, event := range events {
		if event.EventType == contract.SignalTypeFailure || event.Payload["signal_type"] == contract.SignalTypeFailure {
			continue
		}
		filtered = append(filtered, event)
	}
	return filtered, nil
}

func TestRunDICEPositiveAndNegative(t *testing.T) {
	ctx := context.Background()
	env := newDICEEnvironment(t)
	result := dice.Run(ctx, env, dice.Options{
		Profile:          "test-dice",
		ScenarioPrefix:   "test",
		InteractionTurns: 4,
		IncludeMetrics:   true,
	})
	for _, check := range result.Checks {
		if !check.Passed {
			t.Fatalf("DICE check %s failed: %+v", check.Check, check)
		}
		if check.Requirement != "LP-REQ-035" || check.Profile != "test-dice" {
			t.Fatalf("unexpected check metadata: %+v", check)
		}
	}
	if len(result.Checks) == 0 {
		t.Fatal("DICE run returned no checks")
	}
	assertMetric(t, result.Metrics, "session_identity_stable_turns", 4)
	assertMetric(t, result.Metrics, "interaction_turns", 4)
	assertMetric(t, result.Metrics, "local_memory_roundtrips", 1)
	assertMetric(t, result.Metrics, "control_messages", 1)
	assertMetric(t, result.Metrics, "control_telemetry_events", 1)
	assertMetric(t, result.Metrics, "sparse_peer_messages", 1)
	assertMetric(t, result.Metrics, "failure_signals_emitted", 5)
	assertMetric(t, result.Metrics, "containment_events", 1)
	assertMetricAtLeast(t, result.Metrics, "session_correlated_events", 4)

	negativeEnv := newDICEEnvironment(t)
	negativeEnv.Subject = failureSignalDropMutant{Subject: negativeEnv.Subject}
	negative := dice.Run(ctx, negativeEnv, dice.Options{
		Profile:          "test-dice",
		ScenarioPrefix:   "test",
		InteractionTurns: 4,
	})
	found := false
	for _, check := range negative.Checks {
		if check.Check != "dice_failure_signals_and_containment" {
			continue
		}
		found = true
		if check.Passed || !strings.Contains(check.Detail, "failure signal missing from telemetry") {
			t.Fatalf("mutant check = %+v, want failure detail", check)
		}
	}
	if !found {
		t.Fatalf("failed DICE check missing: %+v", negative.Checks)
	}
}

func assertMetric(t *testing.T, metrics []harnessports.Metric, name string, want float64) {
	t.Helper()
	for _, metric := range metrics {
		if metric.Name == name {
			if metric.Value != want {
				t.Fatalf("metric %s = %v, want %v", name, metric.Value, want)
			}
			return
		}
	}
	t.Fatalf("metric %s missing: %+v", name, metrics)
}

func assertMetricAtLeast(t *testing.T, metrics []harnessports.Metric, name string, want float64) {
	t.Helper()
	for _, metric := range metrics {
		if metric.Name == name {
			if metric.Value < want {
				t.Fatalf("metric %s = %v, want at least %v", name, metric.Value, want)
			}
			return
		}
	}
	t.Fatalf("metric %s missing: %+v", name, metrics)
}
