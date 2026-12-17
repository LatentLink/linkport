package link

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// Config configures a generic resource/link/time provider. Nil callbacks use
// deterministic safe defaults (no budgets, connected link, endpoint timebase).
type Config struct {
	Budgets  func(ctx context.Context) ([]contract.ResourceBudget, error)
	Link     func(ctx context.Context) (contract.LinkState, error)
	Timebase func(ctx context.Context) (contract.Timebase, error)
	Now      func() time.Time
}

// Provider adapts resource/link/time callbacks to ports.ResourceLinkTimeProvider.
type Provider struct {
	budgets  func(ctx context.Context) ([]contract.ResourceBudget, error)
	link     func(ctx context.Context) (contract.LinkState, error)
	timebase func(ctx context.Context) (contract.Timebase, error)
	now      func() time.Time
	errorSeq atomic.Uint64
}

var _ ports.ResourceLinkTimeProvider = (*Provider)(nil)

// New constructs a resource/link/time provider.
func New(config Config) *Provider {
	now := config.Now
	if now == nil {
		now = time.Now
	}
	return &Provider{
		budgets:  config.Budgets,
		link:     config.Link,
		timebase: config.Timebase,
		now:      func() time.Time { return now().UTC() },
	}
}

// ResourceBudgets returns provider budgets with contract versions/timestamps
// normalized and validated.
func (p *Provider) ResourceBudgets(ctx context.Context) ([]contract.ResourceBudget, error) {
	var budgets []contract.ResourceBudget
	if p.budgets != nil {
		var err error
		budgets, err = p.budgets(ctx)
		if err != nil {
			return nil, p.mapBackendError("resource", "RESOURCE_BUDGET_ERROR", err)
		}
	}
	result := make([]contract.ResourceBudget, len(budgets))
	for i, budget := range budgets {
		budget = cloneBudget(budget)
		if budget.SchemaVersion == "" {
			budget.SchemaVersion = contract.DefaultSchemaVersion
		}
		if budget.ContractVersion == "" {
			budget.ContractVersion = contract.DefaultContractVersion
		}
		if budget.UpdatedAt == "" {
			budget.UpdatedAt = p.now().Format(time.RFC3339)
		}
		if err := contract.ValidateResourceBudget(budget); err != nil {
			return nil, p.newError(contract.ErrorCategoryBackendError, "INVALID_RESOURCE_BUDGET", err.Error(), "resource", false, err)
		}
		result[i] = budget
	}
	return result, nil
}

// LinkState returns the provider link state with contract metadata normalized
// and validated, or a connected default when no callback is configured.
func (p *Provider) LinkState(ctx context.Context) (contract.LinkState, error) {
	var state contract.LinkState
	if p.link != nil {
		var err error
		state, err = p.link(ctx)
		if err != nil {
			return contract.LinkState{}, p.mapBackendError("link", "LINK_STATE_ERROR", err)
		}
	} else {
		state = contract.LinkState{
			LinkState:    contract.LinkStateConnected,
			StoreForward: false,
			UpdatedAt:    new(p.now().Format(time.RFC3339)),
		}
	}
	state = cloneLinkState(state)
	if state.SchemaVersion == "" {
		state.SchemaVersion = contract.DefaultSchemaVersion
	}
	if state.ContractVersion == "" {
		state.ContractVersion = contract.DefaultContractVersion
	}
	if state.UpdatedAt == nil {
		state.UpdatedAt = new(p.now().Format(time.RFC3339))
	}
	if err := contract.ValidateLinkState(state); err != nil {
		return contract.LinkState{}, p.newError(contract.ErrorCategoryBackendError, "INVALID_LINK_STATE", err.Error(), "link", false, err)
	}
	return state, nil
}

// Timebase returns the provider timebase with contract metadata normalized and
// validated, or a deterministic endpoint-utc default.
func (p *Provider) Timebase(ctx context.Context) (contract.Timebase, error) {
	var timebase contract.Timebase
	if p.timebase != nil {
		var err error
		timebase, err = p.timebase(ctx)
		if err != nil {
			return contract.Timebase{}, p.mapBackendError("timebase", "TIMEBASE_ERROR", err)
		}
	} else {
		timebase = contract.Timebase{
			TimebaseID: contract.DefaultTimebaseID,
			Monotonic:  false,
			Timestamp:  p.now().Format(time.RFC3339),
		}
	}
	timebase = cloneTimebase(timebase)
	if timebase.SchemaVersion == "" {
		timebase.SchemaVersion = contract.DefaultSchemaVersion
	}
	if timebase.ContractVersion == "" {
		timebase.ContractVersion = contract.DefaultContractVersion
	}
	if timebase.Timestamp == "" {
		timebase.Timestamp = p.now().Format(time.RFC3339)
	}
	if err := contract.ValidateTimebase(timebase); err != nil {
		return contract.Timebase{}, p.newError(contract.ErrorCategoryBackendError, "INVALID_TIMEBASE", err.Error(), "timebase", false, err)
	}
	return timebase, nil
}

func cloneBudget(budget contract.ResourceBudget) contract.ResourceBudget {
	budget.Unit = clonePtr(budget.Unit)
	budget.Priority = clonePtr(budget.Priority)
	return budget
}

func cloneLinkState(state contract.LinkState) contract.LinkState {
	state.ContactWindowRef = clonePtr(state.ContactWindowRef)
	state.OfflineCapable = clonePtr(state.OfflineCapable)
	state.UpdatedAt = clonePtr(state.UpdatedAt)
	return state
}

func cloneTimebase(timebase contract.Timebase) contract.Timebase {
	timebase.Freshness = clonePtr(timebase.Freshness)
	timebase.ValidityWindow = clonePtr(timebase.ValidityWindow)
	return timebase
}

func clonePtr[T any](value *T) *T {
	if value == nil {
		return nil
	}
	return new(*value)
}

func (p *Provider) mapBackendError(capability, code string, err error) *contract.StructuredError {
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
	return p.newError(category, code, err.Error(), capability, retryable, err)
}

func (p *Provider) newError(category, code, message, capability string, retryable bool, cause error) *contract.StructuredError {
	details := map[string]any{}
	if cause != nil {
		details["cause"] = cause.Error()
	}
	envelope := contract.ErrorEnvelope{
		ErrorID:         fmt.Sprintf("link-err-%d", p.errorSeq.Add(1)),
		Code:            code,
		Category:        category,
		Message:         message,
		Retryable:       retryable,
		Details:         details,
		Timestamp:       p.now().Format(time.RFC3339),
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
	if capability != "" {
		envelope.Capability = new(capability)
	}
	return contract.NewStructuredError(envelope, cause)
}
