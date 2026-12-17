package policy_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/policy"
	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
	"github.com/LatentLink/linkport/testkit"
)

type nilDecider struct{}

func (d *nilDecider) Decide(context.Context, contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
	return contract.AuthorizationDecision{}, nil
}

func TestNewRequiresDecider(t *testing.T) {
	if _, err := policy.New(policy.Config{}); err == nil {
		t.Fatal("New() without decider returned nil error")
	}
	var typedNil *nilDecider
	if _, err := policy.New(policy.Config{Decider: typedNil}); err == nil {
		t.Fatal("New() with typed-nil decider returned nil error")
	}
}

func TestAuthorizeForwardsDecisionUnchanged(t *testing.T) {
	ctx := context.Background()
	request := testkit.NewAuthorizationRequest()
	decision := testkit.NewAuthorizationDecision(contract.AuthorizationDecisionGranted, contract.AuthorizationSourceLiveAuthority)
	var received contract.AuthorizationRequest
	adapter, err := policy.New(policy.Config{
		Decider: policy.DeciderFunc(func(_ context.Context, req contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			received = req
			return decision, nil
		}),
		Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatalf("policy.New() error = %v", err)
	}
	got, err := adapter.Authorize(ctx, request)
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	if got.Decision != decision.Decision || got.AuthorizationID != decision.AuthorizationID || got.ServiceID != decision.ServiceID {
		t.Fatalf("Authorize() decision = %+v", got)
	}
	if received.AuthorizationID != request.AuthorizationID || received.ServiceID != request.ServiceID {
		t.Fatalf("decider received = %+v", received)
	}
}

func TestAuthorizeMapsErrorsWithoutPolicyLogic(t *testing.T) {
	ctx := context.Background()
	request := testkit.NewAuthorizationRequest()
	explicit := contract.NewStructuredError(contract.ErrorEnvelope{
		ErrorID:         "denied-1",
		Code:            "AUTHORIZATION_DENIED",
		Category:        contract.ErrorCategoryAuthorizationDenied,
		Message:         "external policy denied request",
		Timestamp:       "2026-12-17T12:00:00Z",
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}, nil)

	tests := []struct {
		name string
		err  error
	}{
		{name: "explicit structured decision", err: explicit},
		{name: "context deadline", err: context.DeadlineExceeded},
		{name: "external unreachable", err: errors.New("policy service offline")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			adapter, err := policy.New(policy.Config{
				Decider: policy.DeciderFunc(func(context.Context, contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
					return contract.AuthorizationDecision{}, tc.err
				}),
				Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
			})
			if err != nil {
				t.Fatalf("policy.New() error = %v", err)
			}
			_, err = adapter.Authorize(ctx, request)
			structured, ok := errors.AsType[*contract.StructuredError](err)
			if !ok {
				t.Fatalf("Authorize() error = %T %v, want structured", err, err)
			}
			switch tc.name {
			case "explicit structured decision":
				if structured.Envelope.Category != contract.ErrorCategoryAuthorizationDenied || structured.Envelope.Message != explicit.Envelope.Message {
					t.Fatalf("explicit error changed: %+v", structured.Envelope)
				}
			case "context deadline":
				if structured.Envelope.Category != contract.ErrorCategoryTimeout || !structured.Envelope.Retryable {
					t.Fatalf("timeout error = %+v", structured.Envelope)
				}
			case "external unreachable":
				if structured.Envelope.Category != contract.ErrorCategoryAuthorizationUnknown || !structured.Envelope.Retryable {
					t.Fatalf("unreachable error = %+v", structured.Envelope)
				}
			}
		})
	}
}

func TestAuthorizeRejectsMalformedRequestAndDecision(t *testing.T) {
	ctx := context.Background()
	adapter, err := policy.New(policy.Config{
		Decider: policy.DeciderFunc(func(context.Context, contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			return contract.AuthorizationDecision{}, nil
		}),
		Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatalf("policy.New() error = %v", err)
	}
	if _, err := adapter.Authorize(ctx, contract.AuthorizationRequest{}); err == nil {
		t.Fatal("malformed request returned nil error")
	}
	_, err = adapter.Authorize(ctx, testkit.NewAuthorizationRequest())
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil || structured.Envelope.Category != contract.ErrorCategoryBackendError || structured.Envelope.Code != "INVALID_AUTHORIZATION_DECISION" {
		t.Fatalf("invalid decision error = %v", err)
	}
	typedNilErrAdapter, err := policy.New(policy.Config{
		Decider: policy.DeciderFunc(func(context.Context, contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			var typedNil *contract.StructuredError
			return contract.AuthorizationDecision{}, typedNil
		}),
		Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatalf("policy.New() error = %v", err)
	}
	_, err = typedNilErrAdapter.Authorize(ctx, testkit.NewAuthorizationRequest())
	structured, ok = errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil || structured.Envelope.Category != contract.ErrorCategoryAuthorizationUnknown {
		t.Fatalf("typed-nil error = %v", err)
	}
}

type nilConstraintDecider struct{}

func (*nilConstraintDecider) Evaluate(context.Context, ports.ConstraintRequest) (ports.ConstraintDecision, error) {
	return ports.ConstraintDecision{}, nil
}

func TestNewConstraintRequiresDecider(t *testing.T) {
	if _, err := policy.NewConstraint(policy.ConstraintConfig{}); err == nil {
		t.Fatal("NewConstraint() without decider returned nil error")
	}
	var typedNil *nilConstraintDecider
	if _, err := policy.NewConstraint(policy.ConstraintConfig{Decider: typedNil}); err == nil {
		t.Fatal("NewConstraint() with typed-nil decider returned nil error")
	}
}

func TestConstraintEvaluateForwardsAndValidates(t *testing.T) {
	ctx := context.Background()
	request := ports.ConstraintRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		Subject:         "adaptor-001",
		ServiceID:       "platform.action.move",
		CommandID:       "cmd-001",
		AuthorizationID: "auth-001",
		ActionClass:     "motion",
		Scope:           "mission-waypoint",
		Mode:            contract.ModeSimulation,
		CorrelationID:   "corr-001",
		PolicyRef:       new("policy://generic/1"),
		ConstraintsRef:  []string{"schema://constraint/geofence"},
		Arguments:       map[string]any{"direction": "north"},
		Provenance:      contract.Provenance{Source: "endpoint"},
	}
	want := ports.ConstraintDecision{
		Allowed:     true,
		CheckedRefs: []string{"schema://constraint/geofence"},
		Reason:      "within envelope",
		Provenance:  contract.Provenance{Source: "external-constraint"},
	}
	var received ports.ConstraintRequest
	adapter, err := policy.NewConstraint(policy.ConstraintConfig{
		Decider: policy.ConstraintDeciderFunc(func(_ context.Context, req ports.ConstraintRequest) (ports.ConstraintDecision, error) {
			received = req
			return want, nil
		}),
		Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatalf("NewConstraint() error = %v", err)
	}
	got, err := adapter.Evaluate(ctx, request)
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if !got.Allowed || got.Reason != want.Reason || !slices.Equal(got.CheckedRefs, want.CheckedRefs) {
		t.Fatalf("Evaluate() decision = %+v", got)
	}
	if received.ServiceID != request.ServiceID || received.CommandID != request.CommandID ||
		received.AuthorizationID != request.AuthorizationID || received.Mode != request.Mode {
		t.Fatalf("decider received = %+v", received)
	}

	malformed := request
	malformed.ServiceID = ""
	_, err = adapter.Evaluate(ctx, malformed)
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil || structured.Envelope.Code != "MALFORMED_INPUT" || structured.Envelope.Category != contract.ErrorCategoryMalformedInput {
		t.Fatalf("malformed request error = %v", err)
	}
}

func TestConstraintEvaluateMapsErrors(t *testing.T) {
	ctx := context.Background()
	request := ports.ConstraintRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		ServiceID:       "platform.action.move",
		Mode:            contract.ModeSimulation,
		ConstraintsRef:  []string{"schema://constraint/geofence"},
	}
	explicit := contract.NewStructuredError(contract.ErrorEnvelope{
		ErrorID:         "constraint-denied-1",
		Code:            "CONSTRAINT_DENIED",
		Category:        contract.ErrorCategoryAuthorizationDenied,
		Message:         "external constraint denied request",
		Timestamp:       "2026-12-17T12:00:00Z",
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}, nil)
	tests := []struct {
		name          string
		err           error
		wantCategory  string
		wantCode      string
		wantRetryable bool
		passThrough   bool
	}{
		{name: "explicit structured error", err: explicit, wantCategory: contract.ErrorCategoryAuthorizationDenied, wantCode: "CONSTRAINT_DENIED", passThrough: true},
		{name: "context deadline", err: context.DeadlineExceeded, wantCategory: contract.ErrorCategoryTimeout, wantCode: "CONSTRAINT_EVALUATION_TIMEOUT", wantRetryable: true},
		{name: "context canceled", err: context.Canceled, wantCategory: contract.ErrorCategoryTimeout, wantCode: "CONSTRAINT_EVALUATION_TIMEOUT"},
		{name: "external unreachable", err: errors.New("constraint service offline"), wantCategory: contract.ErrorCategoryDegraded, wantCode: "CONSTRAINT_EVALUATION_ERROR", wantRetryable: true},
		{name: "typed-nil structured error", err: typedNilStructuredError(), wantCategory: contract.ErrorCategoryDegraded, wantCode: "CONSTRAINT_EVALUATION_ERROR", wantRetryable: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			adapter, err := policy.NewConstraint(policy.ConstraintConfig{
				Decider: policy.ConstraintDeciderFunc(func(context.Context, ports.ConstraintRequest) (ports.ConstraintDecision, error) {
					return ports.ConstraintDecision{}, tc.err
				}),
				Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
			})
			if err != nil {
				t.Fatalf("NewConstraint() error = %v", err)
			}
			_, err = adapter.Evaluate(ctx, request)
			structured, ok := errors.AsType[*contract.StructuredError](err)
			if !ok || structured == nil {
				t.Fatalf("Evaluate() error = %T %v, want structured", err, err)
			}
			if structured.Envelope.Category != tc.wantCategory || structured.Envelope.Code != tc.wantCode {
				t.Fatalf("structured error = %+v", structured.Envelope)
			}
			if !tc.passThrough && structured.Envelope.Retryable != tc.wantRetryable {
				t.Fatalf("retryable = %t, want %t", structured.Envelope.Retryable, tc.wantRetryable)
			}
		})
	}
}

func typedNilStructuredError() error {
	var typedNil *contract.StructuredError
	return typedNil
}
