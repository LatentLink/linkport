package policy

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync/atomic"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// Decider is the minimal external policy/authority decision interface. The
// adapter forwards requests and returns decisions unchanged; policy logic stays
// outside Linkport.
type Decider interface {
	Decide(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error)
}

// DeciderFunc adapts a function to Decider.
type DeciderFunc func(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error)

// Decide invokes f.
func (f DeciderFunc) Decide(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
	return f(ctx, request)
}

// Config configures a policy/authority adapter.
type Config struct {
	Decider Decider
	Now     func() time.Time
}

// Adapter implements ports.AuthorityPort over an external Decider.
type Adapter struct {
	decider  Decider
	now      func() time.Time
	errorSeq atomic.Uint64
}

var _ ports.AuthorityPort = (*Adapter)(nil)

// New constructs a policy/authority adapter. A Decider is required.
func New(config Config) (*Adapter, error) {
	if isNilValue(config.Decider) {
		return nil, errors.New("policy: decider is required")
	}
	now := config.Now
	if now == nil {
		now = time.Now
	}
	return &Adapter{
		decider: config.Decider,
		now:     func() time.Time { return now().UTC() },
	}, nil
}

// Authorize forwards the request to the configured external decider. Explicit
// structured authorization decisions/errors pass through unchanged; unstructured
// failures map to authorization_unknown (deadline/cancel map to timeout) so the
// endpoint can apply its external fail-closed/lease behavior without Linkport
// deciding policy.
func (a *Adapter) Authorize(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
	if err := contract.ValidateAuthorizationRequest(request); err != nil {
		return contract.AuthorizationDecision{}, a.newError(contract.ErrorCategoryMalformedInput, "MALFORMED_INPUT", err.Error(), request.ServiceID, false, err)
	}
	decision, err := a.decider.Decide(ctx, request)
	if err != nil {
		if structured, ok := errors.AsType[*contract.StructuredError](err); ok && structured != nil {
			return contract.AuthorizationDecision{}, structured
		}
		category := contract.ErrorCategoryAuthorizationUnknown
		retryable := true
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			category = contract.ErrorCategoryTimeout
		case errors.Is(err, context.Canceled):
			category = contract.ErrorCategoryTimeout
			retryable = false
		}
		return contract.AuthorizationDecision{}, a.newError(category, "POLICY_DECIDER_UNAVAILABLE", err.Error(), request.ServiceID, retryable, err)
	}
	if err := contract.ValidateAuthorizationDecision(decision); err != nil {
		return contract.AuthorizationDecision{}, a.newError(contract.ErrorCategoryBackendError, "INVALID_AUTHORIZATION_DECISION", err.Error(), request.ServiceID, false, err)
	}
	return decision, nil
}

func isNilValue(value any) bool {
	if value == nil {
		return true
	}
	typed := reflect.ValueOf(value)
	switch typed.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return typed.IsNil()
	default:
		return false
	}
}

func newPolicyError(now time.Time, seq uint64, category, code, message, serviceID string, retryable bool, cause error) *contract.StructuredError {
	details := map[string]any{}
	if cause != nil {
		details["cause"] = cause.Error()
	}
	envelope := contract.ErrorEnvelope{
		ErrorID:         fmt.Sprintf("policy-err-%d", seq),
		Code:            code,
		Category:        category,
		Message:         message,
		Retryable:       retryable,
		Details:         details,
		Timestamp:       now.Format(time.RFC3339),
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
	if serviceID != "" {
		envelope.Capability = new(serviceID)
	}
	return contract.NewStructuredError(envelope, cause)
}

func (a *Adapter) newError(category, code, message, serviceID string, retryable bool, cause error) *contract.StructuredError {
	return newPolicyError(a.now(), a.errorSeq.Add(1), category, code, message, serviceID, retryable, cause)
}
