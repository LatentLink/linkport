package audit_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/audit"
	"github.com/LatentLink/linkport/contract"
)

type recordingSink struct {
	events []contract.EventEnvelope
	err    error
}

func (s *recordingSink) Emit(_ context.Context, event contract.EventEnvelope) error {
	if s.err != nil {
		return s.err
	}
	s.events = append(s.events, event)
	return nil
}

type nilSink struct{}

func (s *nilSink) Emit(context.Context, contract.EventEnvelope) error { return nil }

func eventFixture(eventID string) contract.EventEnvelope {
	return contract.EventEnvelope{
		EventID:         eventID,
		Timestamp:       "2026-12-17T12:00:00Z",
		EventType:       "audit_command",
		AgentID:         "agent-1",
		AdaptorID:       "adaptor-1",
		Mode:            contract.ModeSimulation,
		Severity:        "info",
		Visibility:      contract.VisibilityEvaluator,
		Payload:         map[string]any{"ok": true},
		Provenance:      contract.EventEnvelopeProvenance{Source: "test"},
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
}

func TestSinkRetentionBound(t *testing.T) {
	ctx := context.Background()
	sink := audit.New(audit.Config{
		Now:       func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
		MaxEvents: 2,
	})
	for _, eventID := range []string{"evt-1", "evt-2", "evt-3"} {
		if err := sink.Emit(ctx, eventFixture(eventID)); err != nil {
			t.Fatalf("Emit(%s) error = %v", eventID, err)
		}
	}
	events := sink.Events()
	if len(events) != 2 || events[0].EventID != "evt-2" || events[1].EventID != "evt-3" {
		t.Fatalf("retained events = %+v", events)
	}
}

func TestSinkValidatesForwardsAndClones(t *testing.T) {
	ctx := context.Background()
	forward := &recordingSink{}
	sink := audit.New(audit.Config{
		Forward: forward,
		Now:     func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
	})
	event := eventFixture("evt-1")
	event.Payload["nested"] = map[string]any{"flag": true}
	if err := sink.Emit(ctx, event); err != nil {
		t.Fatalf("Emit() error = %v", err)
	}
	if len(forward.events) != 1 || forward.events[0].EventID != "evt-1" {
		t.Fatalf("forwarded events = %+v", forward.events)
	}
	event.Payload["ok"] = false
	event.Payload["nested"].(map[string]any)["flag"] = false
	stored := sink.Events()
	if len(stored) != 1 || stored[0].Payload["ok"] != true || stored[0].Payload["nested"].(map[string]any)["flag"] != true {
		t.Fatalf("stored events mutated = %+v", stored)
	}
	stored[0].Payload["nested"].(map[string]any)["flag"] = false
	if sink.Events()[0].Payload["nested"].(map[string]any)["flag"] != true {
		t.Fatal("Events() returned shared nested payload map")
	}

	if err := sink.Emit(ctx, contract.EventEnvelope{EventID: ""}); err == nil {
		t.Fatal("invalid event returned nil error")
	}
	forward.err = context.DeadlineExceeded
	err := sink.Emit(ctx, eventFixture("evt-2"))
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil || structured.Envelope.Category != contract.ErrorCategoryTimeout || !structured.Envelope.Retryable {
		t.Fatalf("forward timeout error = %v", err)
	}
	if len(sink.Events()) != 2 {
		t.Fatalf("failed forward did not retain event: %+v", sink.Events())
	}

	explicit := contract.NewStructuredError(contract.ErrorEnvelope{
		ErrorID:         "sink-err",
		Code:            "AUDIT_SINK_UNAVAILABLE",
		Category:        contract.ErrorCategoryBackendError,
		Message:         "audit sink unavailable",
		Timestamp:       "2026-12-17T12:00:00Z",
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}, nil)
	forward.err = explicit
	_, ok = errors.AsType[*contract.StructuredError](sink.Emit(ctx, eventFixture("evt-3")))
	if !ok {
		t.Fatal("explicit structured forward error not preserved")
	}

	var typedNil *nilSink
	noForward := audit.New(audit.Config{Forward: typedNil, Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }})
	if err := noForward.Emit(ctx, eventFixture("evt-4")); err != nil {
		t.Fatalf("nil forward Emit() error = %v", err)
	}
	if len(noForward.Events()) != 1 {
		t.Fatalf("no-forward stored events = %d, want 1", len(noForward.Events()))
	}

	typedNilErrorSink := audit.New(audit.Config{
		Forward: typedNilErrorForward{},
		Now:     func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
	})
	err = typedNilErrorSink.Emit(ctx, eventFixture("evt-5"))
	structured, ok = errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil || structured.Envelope.Code != "AUDIT_SINK_FORWARD_ERROR" {
		t.Fatalf("typed-nil forward error = %v", err)
	}
	if len(typedNilErrorSink.Events()) != 1 {
		t.Fatalf("typed-nil forward stored events = %d, want 1", len(typedNilErrorSink.Events()))
	}
}

type typedNilErrorForward struct{}

func (typedNilErrorForward) Emit(context.Context, contract.EventEnvelope) error {
	var typedNil *contract.StructuredError
	return typedNil
}
