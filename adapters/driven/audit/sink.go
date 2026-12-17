package audit

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// DefaultMaxEvents is the default bound on retained in-memory audit events.
const DefaultMaxEvents = 1024

// Config configures a generic audit/event sink.
type Config struct {
	Forward ports.EventSink
	Now     func() time.Time
	// MaxEvents bounds retained in-memory events; values <= 0 use
	// DefaultMaxEvents.
	MaxEvents int
}

// Sink validates events, optionally forwards them, and retains cloned copies
// in memory for audit/evidence inspection.
type Sink struct {
	forward   ports.EventSink
	now       func() time.Time
	maxEvents int
	errorSeq  atomic.Uint64

	mu     sync.Mutex
	events []contract.EventEnvelope
}

var _ ports.EventSink = (*Sink)(nil)

// New constructs an audit sink.
func New(config Config) *Sink {
	now := config.Now
	if now == nil {
		now = time.Now
	}
	forward := config.Forward
	if isNilSink(forward) {
		forward = nil
	}
	maxEvents := config.MaxEvents
	if maxEvents <= 0 {
		maxEvents = DefaultMaxEvents
	}
	return &Sink{
		forward:   forward,
		now:       func() time.Time { return now().UTC() },
		maxEvents: maxEvents,
	}
}

// Emit validates one event, retains a cloned copy for audit/evidence
// inspection, and forwards a cloned copy when configured. Retention happens
// before forwarding so a downstream failure does not lose local evidence.
func (s *Sink) Emit(ctx context.Context, event contract.EventEnvelope) error {
	if err := contract.ValidateEventEnvelope(event); err != nil {
		return s.newError(contract.ErrorCategoryMalformedInput, "INVALID_EVENT", err.Error(), false, err)
	}
	cloned := cloneEvent(event)
	s.mu.Lock()
	s.events = append(s.events, cloned)
	if s.maxEvents > 0 && len(s.events) > s.maxEvents {
		s.events = slices.Clone(s.events[len(s.events)-s.maxEvents:])
	}
	s.mu.Unlock()
	if s.forward != nil {
		if err := s.forward.Emit(ctx, cloneEvent(cloned)); err != nil {
			return s.mapBackendError(err)
		}
	}
	return nil
}

// Events returns a copy of retained events.
func (s *Sink) Events() []contract.EventEnvelope {
	s.mu.Lock()
	defer s.mu.Unlock()
	events := make([]contract.EventEnvelope, len(s.events))
	for i := range s.events {
		events[i] = cloneEvent(s.events[i])
	}
	return events
}

func cloneEvent(event contract.EventEnvelope) contract.EventEnvelope {
	event.SessionID = clonePtr(event.SessionID)
	event.ServiceID = clonePtr(event.ServiceID)
	event.CorrelationID = clonePtr(event.CorrelationID)
	event.OperationID = clonePtr(event.OperationID)
	event.Timebase = clonePtr(event.Timebase)
	event.Payload = cloneAnyMap(event.Payload)
	event.Provenance.Version = clonePtr(event.Provenance.Version)
	event.Provenance.ContextRef = clonePtr(event.Provenance.ContextRef)
	event.Provenance.Confidence = clonePtr(event.Provenance.Confidence)
	return event
}

func cloneAnyMap(value map[string]any) map[string]any {
	if value == nil {
		return nil
	}
	cloned := make(map[string]any, len(value))
	for key, nested := range value {
		cloned[key] = cloneAnyValue(nested)
	}
	return cloned
}

func cloneAnyValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return cloneAnyMap(typed)
	case []any:
		cloned := make([]any, len(typed))
		for i, nested := range typed {
			cloned[i] = cloneAnyValue(nested)
		}
		return cloned
	case []string:
		return slices.Clone(typed)
	default:
		return typed
	}
}

func clonePtr[T any](value *T) *T {
	if value == nil {
		return nil
	}
	return new(*value)
}

func isNilSink(sink ports.EventSink) bool {
	if sink == nil {
		return true
	}
	value := reflect.ValueOf(sink)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func (s *Sink) mapBackendError(err error) *contract.StructuredError {
	if structured, ok := errors.AsType[*contract.StructuredError](err); ok && structured != nil {
		return structured
	}
	category := contract.ErrorCategoryBackendError
	retryable := false
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		category = contract.ErrorCategoryTimeout
		retryable = true
	case errors.Is(err, context.Canceled):
		category = contract.ErrorCategoryTimeout
	}
	return s.newError(category, "AUDIT_SINK_FORWARD_ERROR", err.Error(), retryable, err)
}

func (s *Sink) newError(category, code, message string, retryable bool, cause error) *contract.StructuredError {
	details := map[string]any{}
	if cause != nil {
		details["cause"] = cause.Error()
	}
	envelope := contract.ErrorEnvelope{
		ErrorID:         fmt.Sprintf("audit-err-%d", s.errorSeq.Add(1)),
		Code:            code,
		Category:        category,
		Message:         message,
		Retryable:       retryable,
		Details:         details,
		Timestamp:       s.now().Format(time.RFC3339),
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
	return contract.NewStructuredError(envelope, cause)
}
