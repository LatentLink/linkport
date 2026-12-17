package link_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/link"
	"github.com/LatentLink/linkport/contract"
)

func fixedNow() time.Time {
	return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
}

func TestDefaultsAreValid(t *testing.T) {
	ctx := context.Background()
	provider := link.New(link.Config{Now: fixedNow})
	budgets, err := provider.ResourceBudgets(ctx)
	if err != nil || len(budgets) != 0 {
		t.Fatalf("ResourceBudgets() = %+v, err = %v", budgets, err)
	}
	state, err := provider.LinkState(ctx)
	if err != nil {
		t.Fatalf("LinkState() error = %v", err)
	}
	if err := contract.ValidateLinkState(state); err != nil || state.LinkState != contract.LinkStateConnected {
		t.Fatalf("LinkState() = %+v, invalid = %v", state, err)
	}
	timebase, err := provider.Timebase(ctx)
	if err != nil {
		t.Fatalf("Timebase() error = %v", err)
	}
	if err := contract.ValidateTimebase(timebase); err != nil || timebase.TimebaseID != contract.DefaultTimebaseID || timebase.Monotonic {
		t.Fatalf("Timebase() = %+v, invalid = %v", timebase, err)
	}
}

func TestCustomCallbacksNormalizeAndValidate(t *testing.T) {
	ctx := context.Background()
	provider := link.New(link.Config{
		Budgets: func(context.Context) ([]contract.ResourceBudget, error) {
			return []contract.ResourceBudget{{ResourceID: "resource://generic/compute", Kind: contract.ResourceKindCompute, Budget: 10, Usage: 2}}, nil
		},
		Link: func(context.Context) (contract.LinkState, error) {
			return contract.LinkState{LinkState: contract.LinkStateIntermittent, StoreForward: true}, nil
		},
		Timebase: func(context.Context) (contract.Timebase, error) {
			return contract.Timebase{TimebaseID: "mission-clock", Monotonic: true}, nil
		},
		Now: fixedNow,
	})
	budgets, err := provider.ResourceBudgets(ctx)
	if err != nil {
		t.Fatalf("ResourceBudgets() error = %v", err)
	}
	if len(budgets) != 1 || budgets[0].UpdatedAt != "2026-12-17T12:00:00Z" || budgets[0].ContractVersion != contract.DefaultContractVersion {
		t.Fatalf("ResourceBudgets() = %+v", budgets)
	}
	if err := contract.ValidateResourceBudget(budgets[0]); err != nil {
		t.Fatalf("budget invalid: %v", err)
	}
	state, err := provider.LinkState(ctx)
	if err != nil || state.LinkState != contract.LinkStateIntermittent || state.UpdatedAt == nil {
		t.Fatalf("LinkState() = %+v, err = %v", state, err)
	}
	timebase, err := provider.Timebase(ctx)
	if err != nil || timebase.TimebaseID != "mission-clock" || timebase.Timestamp != "2026-12-17T12:00:00Z" {
		t.Fatalf("Timebase() = %+v, err = %v", timebase, err)
	}
}

func TestCallbackErrorsAndInvalidResults(t *testing.T) {
	ctx := context.Background()
	provider := link.New(link.Config{
		Budgets: func(context.Context) ([]contract.ResourceBudget, error) {
			return []contract.ResourceBudget{{ResourceID: "bad", Kind: "unknown"}}, nil
		},
		Link: func(context.Context) (contract.LinkState, error) {
			return contract.LinkState{}, context.DeadlineExceeded
		},
		Timebase: func(context.Context) (contract.Timebase, error) {
			return contract.Timebase{}, errors.New("clock unavailable")
		},
		Now: fixedNow,
	})
	if _, err := provider.ResourceBudgets(ctx); err == nil {
		t.Fatal("invalid budget returned nil error")
	}
	_, err := provider.LinkState(ctx)
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured.Envelope.Category != contract.ErrorCategoryTimeout || !structured.Envelope.Retryable {
		t.Fatalf("LinkState() timeout error = %v", err)
	}
	_, err = provider.Timebase(ctx)
	structured, ok = errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil || structured.Envelope.Category != contract.ErrorCategoryBackendError {
		t.Fatalf("Timebase() error = %v", err)
	}

	typedNilProvider := link.New(link.Config{
		Link: func(context.Context) (contract.LinkState, error) {
			var typedNil *contract.StructuredError
			return contract.LinkState{}, typedNil
		},
		Now: fixedNow,
	})
	_, err = typedNilProvider.LinkState(ctx)
	structured, ok = errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil || structured.Envelope.Code != "LINK_STATE_ERROR" {
		t.Fatalf("typed-nil LinkState() error = %v", err)
	}
}
