package action_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/action"
	"github.com/LatentLink/linkport/contract"
)

func commandRequest(commandID string) contract.CommandRequest {
	return contract.CommandRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CommandID:       commandID,
		ServiceID:       "platform.generic.action",
		Mode:            contract.ModeSimulation,
		CorrelationID:   "action-corr-1",
		Deadline:        "2026-12-17T12:05:00Z",
		IdempotencyKey:  "action-idem-1",
		Arguments:       map[string]any{"target": "waypoint-1"},
	}
}

type nilExecutor struct{}

func (e *nilExecutor) Execute(context.Context, contract.CommandRequest) (action.Outcome, error) {
	return action.Outcome{}, nil
}

func TestNewRequiresExecutor(t *testing.T) {
	if _, err := action.New(action.Config{}); err == nil {
		t.Fatal("New() without executor returned nil error")
	}
	var typedNil *nilExecutor
	if _, err := action.New(action.Config{Executor: typedNil}); err == nil {
		t.Fatal("New() with typed-nil executor returned nil error")
	}
}

func TestImmediateCommandAndUnsupportedReads(t *testing.T) {
	ctx := context.Background()
	evidence := map[string]any{"target": "waypoint-1", "nested": map[string]any{"flag": true}}
	provider, err := action.New(action.Config{
		Executor: action.ExecutorFunc(func(_ context.Context, _ contract.CommandRequest) (action.Outcome, error) {
			return action.Outcome{CompletionEvidence: evidence}, nil
		}),
		Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatalf("action.New() error = %v", err)
	}
	result, err := provider.Command(ctx, commandRequest("cmd-immediate"))
	if err != nil {
		t.Fatalf("Command() error = %v", err)
	}
	if err := contract.ValidateCommandResult(result); err != nil {
		t.Fatalf("Command() result invalid: %v", err)
	}
	if result.Status != contract.OperationStatusSucceeded || result.OperationID != nil || result.CompletionEvidence["target"] != "waypoint-1" {
		t.Fatalf("Command() result = %+v", result)
	}
	result.CompletionEvidence["nested"].(map[string]any)["flag"] = false
	if evidence["nested"].(map[string]any)["flag"] != true {
		t.Fatal("Command() mutated executor evidence map")
	}
	if result.Provenance.Source != "action-adapter" {
		t.Fatalf("Command() provenance = %+v", result.Provenance)
	}
	if _, err := provider.Query(ctx, contract.ServiceInterfaceRequest{ServiceID: "platform.generic.action"}); err == nil {
		t.Fatal("Query() returned nil error")
	}
	if _, err := provider.Observe(ctx, contract.ServiceInterfaceRequest{ServiceID: "platform.generic.action"}); err == nil {
		t.Fatal("Observe() returned nil error")
	}
	if _, err := provider.Stream(ctx, contract.ServiceInterfaceRequest{ServiceID: "platform.generic.action"}); err == nil {
		t.Fatal("Stream() returned nil error")
	}
}

func TestLongRunningOperationAndCancel(t *testing.T) {
	ctx := context.Background()
	var cancelled []contract.CancelRequest
	provider, err := action.New(action.Config{
		Executor: action.ExecutorFunc(func(context.Context, contract.CommandRequest) (action.Outcome, error) {
			return action.Outcome{OperationID: "op-1"}, nil
		}),
		Cancel: func(_ context.Context, request contract.CancelRequest) error {
			cancelled = append(cancelled, request)
			return nil
		},
		Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatalf("action.New() error = %v", err)
	}
	result, err := provider.Command(ctx, commandRequest("cmd-long"))
	if err != nil {
		t.Fatalf("Command() error = %v", err)
	}
	if result.Status != contract.OperationStatusAccepted || result.OperationID == nil || *result.OperationID != "op-1" {
		t.Fatalf("Command() result = %+v", result)
	}
	operation, err := provider.Operation(ctx, "platform.generic.action", "op-1")
	if err != nil {
		t.Fatalf("Operation() error = %v", err)
	}
	if err := contract.ValidateLongRunningOperation(operation); err != nil {
		t.Fatalf("Operation() result invalid: %v", err)
	}
	if operation.Status != contract.OperationStatusAccepted || operation.Deadline != "2026-12-17T12:05:00Z" {
		t.Fatalf("Operation() = %+v", operation)
	}
	cancelledOperation, err := provider.Cancel(ctx, contract.CancelRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CancelID:        "cancel-1",
		OperationID:     "op-1",
		ServiceID:       "platform.generic.action",
		CorrelationID:   "cancel-corr-1",
		Reason:          "test cancel",
		Mode:            contract.ModeSimulation,
	})
	if err != nil {
		t.Fatalf("Cancel() error = %v", err)
	}
	if err := contract.ValidateLongRunningOperation(cancelledOperation); err != nil {
		t.Fatalf("Cancel() result invalid: %v", err)
	}
	if cancelledOperation.Status != contract.OperationStatusCancelled || cancelledOperation.TerminalResult["cancelled"] != true {
		t.Fatalf("Cancel() result = %+v", cancelledOperation)
	}
	if len(cancelled) != 1 || cancelled[0].OperationID != "op-1" {
		t.Fatalf("cancel hook calls = %+v", cancelled)
	}
	secondCancel, err := provider.Cancel(ctx, contract.CancelRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CancelID:        "cancel-repeat",
		OperationID:     "op-1",
		ServiceID:       "platform.generic.action",
		CorrelationID:   "cancel-corr-repeat",
		Reason:          "repeat cancel",
		Mode:            contract.ModeSimulation,
	})
	if err != nil || secondCancel.Status != contract.OperationStatusCancelled || len(cancelled) != 1 {
		t.Fatalf("repeat Cancel() = %+v, err = %v, hook calls = %d", secondCancel, err, len(cancelled))
	}
	if _, err := provider.Operation(ctx, "platform.generic.action", "missing"); err == nil {
		t.Fatal("missing Operation() returned nil error")
	} else if structured, ok := errors.AsType[*contract.StructuredError](err); !ok || structured.Envelope.Category != "operation_not_found" {
		t.Fatalf("missing Operation() error = %v", err)
	}
	if _, err := provider.Cancel(ctx, contract.CancelRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CancelID:        "cancel-2",
		OperationID:     "missing",
		ServiceID:       "platform.generic.action",
		CorrelationID:   "cancel-corr-2",
		Reason:          "missing",
		Mode:            contract.ModeSimulation,
	}); err == nil {
		t.Fatal("missing Cancel() returned nil error")
	}
	if !slices.Equal([]string{"op-1"}, []string{cancelled[0].OperationID}) {
		t.Fatal("unexpected cancel hook request")
	}
}

func TestActionErrors(t *testing.T) {
	ctx := context.Background()
	provider, err := action.New(action.Config{
		Executor: action.ExecutorFunc(func(context.Context, contract.CommandRequest) (action.Outcome, error) {
			return action.Outcome{}, context.DeadlineExceeded
		}),
		Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatalf("action.New() error = %v", err)
	}
	_, err = provider.Command(ctx, commandRequest("cmd-timeout"))
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured.Envelope.Category != contract.ErrorCategoryTimeout || !structured.Envelope.Retryable {
		t.Fatalf("Command() timeout error = %v", err)
	}
	malformed := commandRequest("")
	if _, err := provider.Command(ctx, malformed); err == nil {
		t.Fatal("malformed Command() returned nil error")
	}
	typedNilProvider, err := action.New(action.Config{
		Executor: action.ExecutorFunc(func(context.Context, contract.CommandRequest) (action.Outcome, error) {
			var typedNil *contract.StructuredError
			return action.Outcome{}, typedNil
		}),
		Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatalf("action.New() error = %v", err)
	}
	_, err = typedNilProvider.Command(ctx, commandRequest("cmd-typed-nil"))
	structured, ok = errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil || structured.Envelope.Code != "ACTION_EXECUTE_ERROR" {
		t.Fatalf("typed-nil structured error = %v", err)
	}
}

func TestOperationRetentionBound(t *testing.T) {
	ctx := context.Background()
	provider, err := action.New(action.Config{
		Executor: action.ExecutorFunc(func(_ context.Context, request contract.CommandRequest) (action.Outcome, error) {
			return action.Outcome{OperationID: "op-" + request.CommandID}, nil
		}),
		Now:           func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
		MaxOperations: 2,
	})
	if err != nil {
		t.Fatalf("action.New() error = %v", err)
	}
	if _, err := provider.Command(ctx, commandRequest("one")); err != nil {
		t.Fatalf("Command(one) error = %v", err)
	}
	if _, err := provider.CompleteOperation("platform.generic.action", "op-one", contract.OperationStatusSucceeded, map[string]any{"done": true}); err != nil {
		t.Fatalf("CompleteOperation(op-one) error = %v", err)
	}
	first := commandRequest("two")
	first.CommandID = "two"
	second := commandRequest("three")
	second.CommandID = "three"
	if _, err := provider.Command(ctx, first); err != nil {
		t.Fatalf("Command(two) error = %v", err)
	}
	if _, err := provider.Command(ctx, second); err != nil {
		t.Fatalf("Command(three) error = %v", err)
	}
	if _, err := provider.Operation(ctx, "platform.generic.action", "op-one"); err == nil {
		t.Fatal("terminal operation was not evicted")
	}
	for _, operationID := range []string{"op-two", "op-three"} {
		if _, err := provider.Operation(ctx, "platform.generic.action", operationID); err != nil {
			t.Fatalf("Operation(%s) error = %v", operationID, err)
		}
	}

	fullProvider, err := action.New(action.Config{
		Executor: action.ExecutorFunc(func(_ context.Context, request contract.CommandRequest) (action.Outcome, error) {
			return action.Outcome{OperationID: "op-" + request.CommandID}, nil
		}),
		Now:           func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
		MaxOperations: 1,
	})
	if err != nil {
		t.Fatalf("action.New() error = %v", err)
	}
	if _, err := fullProvider.Command(ctx, commandRequest("active")); err != nil {
		t.Fatalf("Command(active) error = %v", err)
	}
	_, err = fullProvider.Command(ctx, commandRequest("overflow"))
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil || structured.Envelope.Code != "OPERATION_RETENTION_FULL" {
		t.Fatalf("in-flight retention overflow error = %v", err)
	}
}

func TestOperationCompletionAndDeadline(t *testing.T) {
	ctx := context.Background()
	current := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	provider, err := action.New(action.Config{
		Executor: action.ExecutorFunc(func(_ context.Context, request contract.CommandRequest) (action.Outcome, error) {
			return action.Outcome{OperationID: "op-" + request.CommandID}, nil
		}),
		Now: func() time.Time { return current },
	})
	if err != nil {
		t.Fatalf("action.New() error = %v", err)
	}
	completedResult, err := provider.Command(ctx, commandRequest("complete"))
	if err != nil {
		t.Fatalf("Command() error = %v", err)
	}
	completed, err := provider.CompleteOperation("platform.generic.action", *completedResult.OperationID, contract.OperationStatusSucceeded, map[string]any{"done": true})
	if err != nil {
		t.Fatalf("CompleteOperation() error = %v", err)
	}
	if completed.Status != contract.OperationStatusSucceeded || completed.TerminalResult["done"] != true {
		t.Fatalf("CompleteOperation() operation = %+v", completed)
	}

	deadlineResult, err := provider.Command(ctx, commandRequest("expire"))
	if err != nil {
		t.Fatalf("Command(expire) error = %v", err)
	}
	current = current.Add(10 * time.Minute)
	expired, err := provider.Operation(ctx, "platform.generic.action", *deadlineResult.OperationID)
	if err != nil {
		t.Fatalf("Operation(expired) error = %v", err)
	}
	if expired.Status != contract.OperationStatusFailed || expired.TerminalResult["reason"] != "deadline_exceeded" {
		t.Fatalf("expired operation = %+v", expired)
	}
}
