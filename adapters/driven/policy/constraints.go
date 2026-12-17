package policy

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// ConstraintDecider is the minimal external constraint/safety-envelope
// evaluation interface. The adapter forwards requests and decisions unchanged;
// policy/ROE/safety-envelope logic stays outside Linkport.
type ConstraintDecider interface {
	Evaluate(ctx context.Context, request ports.ConstraintRequest) (ports.ConstraintDecision, error)
}

// ConstraintDeciderFunc adapts a function to ConstraintDecider.
type ConstraintDeciderFunc func(ctx context.Context, request ports.ConstraintRequest) (ports.ConstraintDecision, error)

// Evaluate invokes f.
func (f ConstraintDeciderFunc) Evaluate(ctx context.Context, request ports.ConstraintRequest) (ports.ConstraintDecision, error) {
	return f(ctx, request)
}

// ConstraintConfig configures a constraint/safety-envelope adapter.
type ConstraintConfig struct {
	Decider ConstraintDecider
	Now     func() time.Time
}

// ConstraintAdapter implements ports.ConstraintEvaluator over an external
// ConstraintDecider.
type ConstraintAdapter struct {
	decider  ConstraintDecider
	now      func() time.Time
	errorSeq atomic.Uint64
}

var _ ports.ConstraintEvaluator = (*ConstraintAdapter)(nil)

// NewConstraint constructs a constraint adapter. A ConstraintDecider is
// required.
func NewConstraint(config ConstraintConfig) (*ConstraintAdapter, error) {
	if isNilValue(config.Decider) {
		return nil, errors.New("policy: constraint decider is required")
	}
	now := config.Now
	if now == nil {
		now = time.Now
	}
	return &ConstraintAdapter{
		decider: config.Decider,
		now:     func() time.Time { return now().UTC() },
	}, nil
}

// Evaluate forwards the request to the configured external constraint decider.
// Explicit structured errors pass through unchanged; unstructured failures map
// to degraded/timeout structured errors so the endpoint fails closed.
func (a *ConstraintAdapter) Evaluate(ctx context.Context, request ports.ConstraintRequest) (ports.ConstraintDecision, error) {
	if strings.TrimSpace(request.ServiceID) == "" {
		return ports.ConstraintDecision{}, a.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			"constraint request requires service_id",
			request.ServiceID,
			false,
			nil,
		)
	}
	decision, err := a.decider.Evaluate(ctx, request)
	if err != nil {
		if structured, ok := errors.AsType[*contract.StructuredError](err); ok && structured != nil {
			return ports.ConstraintDecision{}, structured
		}
		category := contract.ErrorCategoryDegraded
		retryable := true
		code := "CONSTRAINT_EVALUATION_ERROR"
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			category = contract.ErrorCategoryTimeout
			code = "CONSTRAINT_EVALUATION_TIMEOUT"
		case errors.Is(err, context.Canceled):
			category = contract.ErrorCategoryTimeout
			retryable = false
			code = "CONSTRAINT_EVALUATION_TIMEOUT"
		}
		return ports.ConstraintDecision{}, a.newError(category, code, err.Error(), request.ServiceID, retryable, err)
	}
	return decision, nil
}

func (a *ConstraintAdapter) newError(category, code, message, serviceID string, retryable bool, cause error) *contract.StructuredError {
	return newPolicyError(a.now(), a.errorSeq.Add(1), category, code, message, serviceID, retryable, cause)
}
