package endpoint_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/endpoint"
	"github.com/LatentLink/linkport/ports"
	"github.com/LatentLink/linkport/testkit"
)

type hookEventSink struct {
	onEmit func(contract.EventEnvelope)
}

func (s *hookEventSink) Emit(_ context.Context, event contract.EventEnvelope) error {
	if s.onEmit != nil {
		s.onEmit(event)
	}
	return nil
}

type authorityFunc func(context.Context, contract.AuthorizationRequest) (contract.AuthorizationDecision, error)

func (f authorityFunc) Authorize(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
	return f(ctx, request)
}

func decisionFromRequest(request contract.AuthorizationRequest, decision, source, validUntil string) contract.AuthorizationDecision {
	return contract.AuthorizationDecision{
		SchemaVersion:   request.SchemaVersion,
		ContractVersion: request.ContractVersion,
		AuthorizationID: request.AuthorizationID,
		Subject:         request.Subject,
		ServiceID:       request.ServiceID,
		ActionClass:     request.ActionClass,
		Scope:           request.Scope,
		ConstraintsRef:  slices.Clone(request.ConstraintsRef),
		Mode:            request.Mode,
		Decision:        decision,
		Source:          source,
		PolicyRef:       request.PolicyRef,
		Validity: contract.AuthorizationDecisionValidity{
			ValidFrom:  new("2026-12-17T12:00:00Z"),
			ValidUntil: validUntil,
		},
		Reason:        new("test authority decision"),
		CorrelationID: request.CorrelationID,
	}
}

func commandRequestFor(serviceID, mode string) contract.CommandRequest {
	return contract.CommandRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CommandID:       "cmd-001",
		ServiceID:       serviceID,
		Mode:            mode,
		CorrelationID:   "corr-001",
		Deadline:        "2026-12-17T12:05:00Z",
		IdempotencyKey:  "idem-001",
		Arguments:       map[string]any{"direction": "north"},
	}
}

func endpointWithAuthority(t *testing.T, authority ports.AuthorityPort) (*endpoint.Endpoint, *mockServiceProvider, contract.ServiceDescriptor) {
	t.Helper()
	return endpointWithAuthAndConstraints(t, authority, nil)
}

func testLeaseFor(descriptor contract.ServiceDescriptor, authorizationID string) contract.AuthorizationDecision {
	return contract.AuthorizationDecision{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuthorizationID: authorizationID,
		Subject:         "adaptor-001",
		ServiceID:       descriptor.ServiceID,
		ActionClass:     descriptor.Effect.EffectClass,
		Scope:           *descriptor.Authority.AuthorizationScope,
		ConstraintsRef:  slices.Clone(descriptor.ConstraintsRef),
		Mode:            contract.ModeSimulation,
		Decision:        contract.AuthorizationDecisionGranted,
		Source:          contract.AuthorizationSourcePreAuthorizedLease,
		Validity: contract.AuthorizationDecisionValidity{
			ValidFrom:  new("2026-12-17T12:00:00Z"),
			ValidUntil: "2026-12-17T13:00:00Z",
		},
		CorrelationID: "corr-001",
	}
}

func eventTypes(events []contract.EventEnvelope) []string {
	types := make([]string, 0, len(events))
	for _, event := range events {
		types = append(types, event.EventType)
	}
	return types
}

func TestEffectfulCommandRequiresAuthorization(t *testing.T) {
	ctx := context.Background()
	ep, provider, descriptor := endpointWithAuthority(t, nil)

	_, err := ep.Command(ctx, commandRequestFor(descriptor.ServiceID, contract.ModeSimulation))
	ce := requireCode(t, err, "AUTHORIZATION_REQUIRED")
	if ce.Envelope.Category != contract.ErrorCategoryAuthorizationRequired {
		t.Fatalf("category = %q", ce.Envelope.Category)
	}
	if slices.Contains(provider.calls, "command") {
		t.Fatal("unauthorized command reached provider")
	}
	events, err := ep.Events(ctx)
	if err != nil {
		t.Fatalf("Events() error = %v", err)
	}
	validateEvents(t, events)
	types := eventTypes(events)
	if !slices.Contains(types, "audit_command") {
		t.Fatalf("audit event audit_command missing from %v", types)
	}
}

func TestAuthorityDecisionsAndLeaseFallback(t *testing.T) {
	ctx := context.Background()
	t.Run("live authority grant", func(t *testing.T) {
		ep, provider, descriptor := endpointWithAuthority(t, authorityFunc(func(_ context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			if !slices.Contains(request.ConstraintsRef, "schema://constraint/geofence-and-envelope") ||
				!slices.Contains(request.ConstraintsRef, "schema://constraint/extra") {
				return contract.AuthorizationDecision{}, fmt.Errorf("authorization request constraints = %v, want descriptor + request constraints", request.ConstraintsRef)
			}
			return decisionFromRequest(request, contract.AuthorizationDecisionGranted, contract.AuthorizationSourceLiveAuthority, "2026-12-17T13:00:00Z"), nil
		}))
		command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
		command.AuthorizationRef = new("auth-cmd-001")
		command.ConstraintsRef = new("schema://constraint/extra")
		result, err := ep.Command(ctx, command)
		if err != nil || result.Status != contract.OperationStatusSucceeded {
			t.Fatalf("Command() = %+v, err = %v", result, err)
		}
		if !slices.Contains(provider.calls, "command") {
			t.Fatal("authorized command did not reach provider")
		}
		events, _ := ep.Events(ctx)
		validateEvents(t, events)
		found := false
		for _, event := range events {
			if event.EventType == "audit_command" && event.Payload["authorization_source"] == contract.AuthorizationSourceLiveAuthority {
				found = true
			}
		}
		if !found {
			t.Fatalf("audit command event with live authority source missing: %+v", events)
		}
	})

	t.Run("live authority denial", func(t *testing.T) {
		ep, provider, descriptor := endpointWithAuthority(t, authorityFunc(func(_ context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			return decisionFromRequest(request, contract.AuthorizationDecisionDenied, contract.AuthorizationSourceLiveAuthority, "2026-12-17T13:00:00Z"), nil
		}))
		command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
		command.AuthorizationRef = new("auth-cmd-001")
		_, err := ep.Command(ctx, command)
		ce := requireCode(t, err, "AUTHORIZATION_DENIED")
		if ce.Envelope.Category != contract.ErrorCategoryAuthorizationDenied {
			t.Fatalf("category = %q", ce.Envelope.Category)
		}
		if slices.Contains(provider.calls, "command") {
			t.Fatal("denied command reached provider")
		}
	})

	t.Run("explicit structured authority denial is not overridden by lease", func(t *testing.T) {
		denied := contract.NewStructuredError(contract.ErrorEnvelope{
			ErrorID:         "err-authority-denied",
			Code:            "AUTHORIZATION_DENIED",
			Category:        contract.ErrorCategoryAuthorizationDenied,
			Message:         "policy denied action",
			Retryable:       false,
			Details:         map[string]any{},
			Timestamp:       "2026-12-17T12:00:00Z",
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
		}, nil)
		ep, provider, descriptor := endpointWithAuthority(t, authorityFunc(func(_ context.Context, _ contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			return contract.AuthorizationDecision{}, denied
		}))
		lease := contract.AuthorizationDecision{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			AuthorizationID: "lease-denial-check",
			Subject:         "adaptor-001",
			ServiceID:       descriptor.ServiceID,
			ActionClass:     descriptor.Effect.EffectClass,
			Scope:           *descriptor.Authority.AuthorizationScope,
			ConstraintsRef:  slices.Clone(descriptor.ConstraintsRef),
			Mode:            contract.ModeSimulation,
			Decision:        contract.AuthorizationDecisionGranted,
			Source:          contract.AuthorizationSourcePreAuthorizedLease,
			Validity: contract.AuthorizationDecisionValidity{
				ValidFrom:  new("2026-12-17T12:00:00Z"),
				ValidUntil: "2026-12-17T13:00:00Z",
			},
			CorrelationID: "corr-001",
		}
		if err := ep.ProvisionAuthorizationLease(ctx, lease); err != nil {
			t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
		}
		command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
		command.AuthorizationRef = new("lease-denial-check")
		_, err := ep.Command(ctx, command)
		ce := requireCode(t, err, "AUTHORIZATION_DENIED")
		if ce.Envelope.Category != contract.ErrorCategoryAuthorizationDenied {
			t.Fatalf("category = %q", ce.Envelope.Category)
		}
		if slices.Contains(provider.calls, "command") {
			t.Fatal("lease overrode explicit authority denial")
		}
	})

	t.Run("expired authorization decision", func(t *testing.T) {
		ep, provider, descriptor := endpointWithAuthority(t, authorityFunc(func(_ context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			decision := decisionFromRequest(request, contract.AuthorizationDecisionGranted, contract.AuthorizationSourceLiveAuthority, "2026-12-17T11:00:00Z")
			decision.Validity.ValidFrom = new("2026-12-17T10:00:00Z")
			return decision, nil
		}))
		command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
		command.AuthorizationRef = new("auth-cmd-001")
		_, err := ep.Command(ctx, command)
		ce := requireCode(t, err, "AUTHORIZATION_EXPIRED")
		if ce.Envelope.Category != contract.ErrorCategoryAuthorizationExpired {
			t.Fatalf("category = %q", ce.Envelope.Category)
		}
		if slices.Contains(provider.calls, "command") {
			t.Fatal("expired command reached provider")
		}
	})

	t.Run("unreachable authority with valid lease", func(t *testing.T) {
		ep, provider, descriptor := endpointWithAuthority(t, authorityFunc(func(_ context.Context, _ contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			return contract.AuthorizationDecision{}, errors.New("authority unreachable")
		}))
		lease := contract.AuthorizationDecision{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			AuthorizationID: "lease-command-001",
			Subject:         "adaptor-001",
			ServiceID:       descriptor.ServiceID,
			ActionClass:     descriptor.Effect.EffectClass,
			Scope:           *descriptor.Authority.AuthorizationScope,
			ConstraintsRef:  slices.Clone(descriptor.ConstraintsRef),
			Mode:            contract.ModeSimulation,
			Decision:        contract.AuthorizationDecisionGranted,
			Source:          contract.AuthorizationSourcePreAuthorizedLease,
			PolicyRef:       descriptor.Authority.PolicyRef,
			Validity: contract.AuthorizationDecisionValidity{
				ValidFrom:  new("2026-12-17T12:00:00Z"),
				ValidUntil: "2026-12-17T13:00:00Z",
			},
			CorrelationID: "corr-001",
		}
		if err := ep.ProvisionAuthorizationLease(ctx, lease); err != nil {
			t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
		}
		command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
		command.AuthorizationRef = new("lease-command-001")
		result, err := ep.Command(ctx, command)
		if err != nil || result.Status != contract.OperationStatusSucceeded {
			t.Fatalf("Command() = %+v, err = %v", result, err)
		}
		if !slices.Contains(provider.calls, "command") {
			t.Fatal("lease-authorized command did not reach provider")
		}
		events, _ := ep.Events(ctx)
		found := false
		for _, event := range events {
			if event.EventType == "audit_command" && event.Payload["authorization_source"] == contract.AuthorizationSourcePreAuthorizedLease {
				found = true
			}
		}
		if !found {
			t.Fatalf("audit command event with lease source missing: %+v", events)
		}
	})

	t.Run("unreachable authority without lease fails closed", func(t *testing.T) {
		ep, provider, descriptor := endpointWithAuthority(t, authorityFunc(func(_ context.Context, _ contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			return contract.AuthorizationDecision{}, errors.New("authority unreachable")
		}))
		command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
		command.AuthorizationRef = new("auth-cmd-001")
		_, err := ep.Command(ctx, command)
		requireCode(t, err, "AUTHORIZATION_UNAVAILABLE")
		if slices.Contains(provider.calls, "command") {
			t.Fatal("command reached provider while authority unreachable and no lease")
		}
	})

	t.Run("out-of-scope lease rejected", func(t *testing.T) {
		ep, provider, descriptor := endpointWithAuthority(t, authorityFunc(func(_ context.Context, _ contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			return contract.AuthorizationDecision{}, errors.New("authority unreachable")
		}))
		lease := contract.AuthorizationDecision{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			AuthorizationID: "lease-wrong-scope",
			Subject:         "adaptor-001",
			ServiceID:       descriptor.ServiceID,
			ActionClass:     descriptor.Effect.EffectClass,
			Scope:           "different-scope",
			ConstraintsRef:  slices.Clone(descriptor.ConstraintsRef),
			Mode:            contract.ModeSimulation,
			Decision:        contract.AuthorizationDecisionGranted,
			Source:          contract.AuthorizationSourcePreAuthorizedLease,
			Validity: contract.AuthorizationDecisionValidity{
				ValidFrom:  new("2026-12-17T12:00:00Z"),
				ValidUntil: "2026-12-17T13:00:00Z",
			},
			CorrelationID: "corr-001",
		}
		if err := ep.ProvisionAuthorizationLease(ctx, lease); err != nil {
			t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
		}
		command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
		command.AuthorizationRef = new("lease-wrong-scope")
		_, err := ep.Command(ctx, command)
		requireCode(t, err, "AUTHORIZATION_INVALID")
		if slices.Contains(provider.calls, "command") {
			t.Fatal("out-of-scope lease allowed command")
		}
	})

	t.Run("expired lease rejected", func(t *testing.T) {
		ep, provider, descriptor := endpointWithAuthority(t, authorityFunc(func(_ context.Context, _ contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			return contract.AuthorizationDecision{}, errors.New("authority unreachable")
		}))
		lease := contract.AuthorizationDecision{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			AuthorizationID: "lease-expired",
			Subject:         "adaptor-001",
			ServiceID:       descriptor.ServiceID,
			ActionClass:     descriptor.Effect.EffectClass,
			Scope:           *descriptor.Authority.AuthorizationScope,
			ConstraintsRef:  slices.Clone(descriptor.ConstraintsRef),
			Mode:            contract.ModeSimulation,
			Decision:        contract.AuthorizationDecisionGranted,
			Source:          contract.AuthorizationSourcePreAuthorizedLease,
			Validity: contract.AuthorizationDecisionValidity{
				ValidFrom:  new("2026-12-17T12:00:00Z"),
				ValidUntil: "2026-12-17T12:00:20Z",
			},
			CorrelationID: "corr-001",
		}
		// Provision at a time before expiry so the lease can be stored, then let
		// the endpoint clock move beyond valid_until.
		if err := ep.ProvisionAuthorizationLease(ctx, lease); err != nil {
			t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
		}
		command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
		command.AuthorizationRef = new("lease-expired")
		for i := range 30 {
			if err := ep.EmitFailureSignal(ctx, contract.FailureSignal{
				SignalID:   "clock-advance-" + string(rune('a'+i%26)),
				SignalType: contract.SignalTypeUncertainty,
				Message:    "advance clock",
			}); err != nil {
				t.Fatalf("EmitFailureSignal() error = %v", err)
			}
		}
		_, err := ep.Command(ctx, command)
		requireCode(t, err, "AUTHORIZATION_EXPIRED")
		if slices.Contains(provider.calls, "command") {
			t.Fatal("expired lease allowed command")
		}
	})

	t.Run("explicit authorization ref cannot reuse another lease", func(t *testing.T) {
		ep, provider, descriptor := endpointWithAuthority(t, authorityFunc(func(_ context.Context, _ contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			return contract.AuthorizationDecision{}, errors.New("authority unreachable")
		}))
		lease := contract.AuthorizationDecision{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			AuthorizationID: "lease-valid",
			Subject:         "adaptor-001",
			ServiceID:       descriptor.ServiceID,
			ActionClass:     descriptor.Effect.EffectClass,
			Scope:           *descriptor.Authority.AuthorizationScope,
			ConstraintsRef:  slices.Clone(descriptor.ConstraintsRef),
			Mode:            contract.ModeSimulation,
			Decision:        contract.AuthorizationDecisionGranted,
			Source:          contract.AuthorizationSourcePreAuthorizedLease,
			Validity: contract.AuthorizationDecisionValidity{
				ValidFrom:  new("2026-12-17T12:00:00Z"),
				ValidUntil: "2026-12-17T13:00:00Z",
			},
			CorrelationID: "corr-001",
		}
		if err := ep.ProvisionAuthorizationLease(ctx, lease); err != nil {
			t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
		}
		command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
		command.AuthorizationRef = new("different-ref")
		_, err := ep.Command(ctx, command)
		requireCode(t, err, "AUTHORIZATION_UNAVAILABLE")
		if slices.Contains(provider.calls, "command") {
			t.Fatal("command reused a lease with a different authorization_ref")
		}
	})

	t.Run("lease subject mismatch rejected", func(t *testing.T) {
		ep, provider, descriptor := endpointWithAuthority(t, authorityFunc(func(_ context.Context, _ contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			return contract.AuthorizationDecision{}, errors.New("authority unreachable")
		}))
		lease := contract.AuthorizationDecision{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			AuthorizationID: "lease-wrong-subject",
			Subject:         "different-adaptor",
			ServiceID:       descriptor.ServiceID,
			ActionClass:     descriptor.Effect.EffectClass,
			Scope:           *descriptor.Authority.AuthorizationScope,
			ConstraintsRef:  slices.Clone(descriptor.ConstraintsRef),
			Mode:            contract.ModeSimulation,
			Decision:        contract.AuthorizationDecisionGranted,
			Source:          contract.AuthorizationSourcePreAuthorizedLease,
			Validity: contract.AuthorizationDecisionValidity{
				ValidFrom:  new("2026-12-17T12:00:00Z"),
				ValidUntil: "2026-12-17T13:00:00Z",
			},
			CorrelationID: "corr-001",
		}
		if err := ep.ProvisionAuthorizationLease(ctx, lease); err != nil {
			t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
		}
		command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
		command.AuthorizationRef = new("lease-wrong-subject")
		_, err := ep.Command(ctx, command)
		requireCode(t, err, "AUTHORIZATION_INVALID")
		if slices.Contains(provider.calls, "command") {
			t.Fatal("lease with mismatched subject allowed command")
		}
	})

	t.Run("service descriptor can disallow leases", func(t *testing.T) {
		ep, provider, descriptor := endpointWithAuthority(t, nil)
		disallowed := descriptor
		disallowed.Authority.LeaseAllowed = new(false)
		if _, err := ep.RegisterService(ctx, disallowed, provider); err != nil {
			t.Fatalf("RegisterService(disallowed lease) error = %v", err)
		}
		lease := contract.AuthorizationDecision{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			AuthorizationID: "lease-disallowed",
			Subject:         "adaptor-001",
			ServiceID:       descriptor.ServiceID,
			ActionClass:     descriptor.Effect.EffectClass,
			Scope:           *descriptor.Authority.AuthorizationScope,
			ConstraintsRef:  slices.Clone(descriptor.ConstraintsRef),
			Mode:            contract.ModeSimulation,
			Decision:        contract.AuthorizationDecisionGranted,
			Source:          contract.AuthorizationSourcePreAuthorizedLease,
			Validity: contract.AuthorizationDecisionValidity{
				ValidFrom:  new("2026-12-17T12:00:00Z"),
				ValidUntil: "2026-12-17T13:00:00Z",
			},
			CorrelationID: "corr-001",
		}
		requireCode(t, ep.ProvisionAuthorizationLease(ctx, lease), "AUTHORIZATION_LEASE_NOT_ALLOWED")
	})

	t.Run("invalid lease provisioning", func(t *testing.T) {
		ep, _, descriptor := endpointWithAuthority(t, nil)
		lease := contract.AuthorizationDecision{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			AuthorizationID: "bad-lease",
			Subject:         "adaptor-001",
			ServiceID:       descriptor.ServiceID,
			ActionClass:     descriptor.Effect.EffectClass,
			Scope:           *descriptor.Authority.AuthorizationScope,
			ConstraintsRef:  slices.Clone(descriptor.ConstraintsRef),
			Mode:            contract.ModeSimulation,
			Decision:        contract.AuthorizationDecisionGranted,
			Source:          contract.AuthorizationSourceLiveAuthority,
			Validity:        contract.AuthorizationDecisionValidity{ValidUntil: "2026-12-17T13:00:00Z"},
			CorrelationID:   "corr-001",
		}
		requireCode(t, ep.ProvisionAuthorizationLease(ctx, lease), "MALFORMED_INPUT")
	})
}

func TestModeTransitionsAndSafetyHooks(t *testing.T) {
	ctx := context.Background()
	ep, provider, descriptor := endpointWithAuthority(t, nil)

	// Invalid from_mode mismatch.
	_, err := ep.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeShadow,
		ToMode:          contract.ModeRehearsal,
		Reason:          "mismatch",
		Timestamp:       "2026-12-17T12:00:00Z",
	})
	requireCode(t, err, "INVALID_MODE_TRANSITION")

	// Same-mode transition rejected.
	_, err = ep.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeSimulation,
		ToMode:          contract.ModeSimulation,
		Reason:          "noop",
		Timestamp:       "2026-12-17T12:00:00Z",
	})
	requireCode(t, err, "MALFORMED_INPUT")

	// Live transition requires authorization_ref and must fail closed without a decision/lease.
	_, err = ep.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeSimulation,
		ToMode:          contract.ModeLive,
		Reason:          "go live",
		Timestamp:       "2026-12-17T12:00:00Z",
	})
	requireCode(t, err, "MALFORMED_INPUT")

	_, err = ep.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		FromMode:         contract.ModeSimulation,
		ToMode:           contract.ModeLive,
		AuthorizationRef: new("unknown-live-lease"),
		Reason:           "go live",
		Timestamp:        "2026-12-17T12:00:00Z",
	})
	requireCode(t, err, "AUTHORIZATION_UNAVAILABLE")

	modeLease := contract.AuthorizationDecision{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuthorizationID: "mode-lease-001",
		Subject:         "adaptor-001",
		ServiceID:       "adaptor-001",
		ActionClass:     "mode_transition",
		Scope:           contract.ModeLive,
		ConstraintsRef:  []string{},
		Mode:            contract.ModeLive,
		Decision:        contract.AuthorizationDecisionGranted,
		Source:          contract.AuthorizationSourcePreAuthorizedLease,
		Validity: contract.AuthorizationDecisionValidity{
			ValidFrom:  new("2026-12-17T12:00:00Z"),
			ValidUntil: "2026-12-17T13:00:00Z",
		},
		CorrelationID: "mode-corr-001",
	}
	if err := ep.ProvisionAuthorizationLease(ctx, modeLease); err != nil {
		t.Fatalf("ProvisionAuthorizationLease(mode) error = %v", err)
	}
	transition, err := ep.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		FromMode:         contract.ModeSimulation,
		ToMode:           contract.ModeLive,
		AuthorizationRef: new("mode-lease-001"),
		Reason:           "go live",
		Timestamp:        "2026-12-17T12:00:00Z",
		CorrelationID:    new("corr-live"),
	})
	if err != nil {
		t.Fatalf("TransitionMode(live) error = %v", err)
	}
	if transition.ToMode != contract.ModeLive || transition.AuditRef == nil {
		t.Fatalf("transition = %+v", transition)
	}
	session, err := ep.SessionState(ctx)
	if err != nil || session.Mode != contract.ModeLive {
		t.Fatalf("SessionState() mode = %q, err = %v", session.Mode, err)
	}

	// Transition through shadow and verify effectful commands are refused in shadow.
	if _, err := ep.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeLive,
		ToMode:          contract.ModeShadow,
		Reason:          "advisory evaluation",
		Timestamp:       "2026-12-17T12:00:00Z",
	}); err != nil {
		t.Fatalf("TransitionMode(shadow) error = %v", err)
	}
	_, err = ep.Command(ctx, commandRequestFor(descriptor.ServiceID, contract.ModeShadow))
	requireCode(t, err, "EFFECTFUL_NOT_ALLOWED_IN_MODE")
	if slices.Contains(provider.calls, "command") {
		t.Fatal("shadow-mode command reached provider")
	}
	if _, err := ep.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeShadow,
		ToMode:          contract.ModeSimulation,
		Reason:          "return to simulation",
		Timestamp:       "2026-12-17T12:00:00Z",
	}); err != nil {
		t.Fatalf("TransitionMode(simulation) error = %v", err)
	}

	degraded, err := ep.Abort(ctx, "operator abort")
	if err != nil || degraded.State != contract.LifecycleDegraded || degraded.Reason == nil || *degraded.Reason != "abort: operator abort" {
		t.Fatalf("Abort() = %+v, err = %v", degraded, err)
	}
	blocked := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
	blocked.AuthorizationRef = new("unknown-after-abort")
	_, err = ep.Command(ctx, blocked)
	requireCode(t, err, "EFFECTFUL_BLOCKED")
	if slices.Contains(provider.calls, "command") {
		t.Fatal("command dispatched after Abort()")
	}
	overridden, err := ep.Override(ctx, "human override")
	if err != nil || overridden.State != contract.LifecycleDegraded || overridden.Reason == nil || *overridden.Reason != "override: human override" {
		t.Fatalf("Override() = %+v, err = %v", overridden, err)
	}
	_, err = ep.Command(ctx, blocked)
	requireCode(t, err, "EFFECTFUL_BLOCKED")
	if slices.Contains(provider.calls, "command") {
		t.Fatal("command dispatched after Override()")
	}
	requireCode(t, func() error {
		_, err := ep.Abort(ctx, "")
		return err
	}(), "MALFORMED_INPUT")

	events, err := ep.Events(ctx)
	if err != nil {
		t.Fatalf("Events() error = %v", err)
	}
	validateEvents(t, events)
	types := eventTypes(events)
	for _, want := range []string{"audit_authorization", "audit_mode_transition", "audit_abort", "audit_override"} {
		if !slices.Contains(types, want) {
			t.Fatalf("audit event %q missing from %v", want, types)
		}
	}
}

func TestServiceChangeClearsBoundLeases(t *testing.T) {
	ctx := context.Background()
	ep, provider, descriptor := endpointWithAuthority(t, nil)
	if err := ep.ProvisionAuthorizationLease(ctx, testLeaseFor(descriptor, "lease-bound")); err != nil {
		t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
	}
	if _, err := ep.RegisterService(ctx, descriptor, provider); err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}
	command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
	command.AuthorizationRef = new("lease-bound")
	_, err := ep.Command(ctx, command)
	requireCode(t, err, "AUTHORIZATION_UNAVAILABLE")
	if slices.Contains(provider.calls, "command") {
		t.Fatal("lease survived service substitution/re-registration")
	}
	if err := ep.ProvisionAuthorizationLease(ctx, testLeaseFor(descriptor, "lease-bound")); err != nil {
		t.Fatalf("ProvisionAuthorizationLease() after substitution error = %v", err)
	}
	if err := ep.DeregisterService(ctx, descriptor.ServiceID); err != nil {
		t.Fatalf("DeregisterService() error = %v", err)
	}
	if _, err := ep.RegisterService(ctx, descriptor, provider); err != nil {
		t.Fatalf("RegisterService() after deregister error = %v", err)
	}
	_, err = ep.Command(ctx, command)
	requireCode(t, err, "AUTHORIZATION_UNAVAILABLE")
	if slices.Contains(provider.calls, "command") {
		t.Fatal("lease survived service deregistration")
	}
}

func TestLeaseAllowedCheckedAtCommandDispatch(t *testing.T) {
	ctx := context.Background()
	deps := newTestDeps()
	options := deps.options()
	options.Trust = &staticTrustProvider{evidence: validTrustEvidence()}
	ep, err := endpoint.New(options)
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	manifest := testManifest()
	manifest.SupportedModes = []string{contract.ModeSimulation, contract.ModeRehearsal, contract.ModeShadow, contract.ModeLive}
	if _, err := ep.Register(ctx, manifest); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := ep.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	descriptor := loadServiceDescriptor(t)
	descriptor.Authority.LeaseAllowed = new(false)
	if err := ep.ProvisionAuthorizationLease(ctx, testLeaseFor(descriptor, "lease-pre-registration")); err != nil {
		t.Fatalf("ProvisionAuthorizationLease(before service registration) error = %v", err)
	}
	provider := &mockServiceProvider{}
	if _, err := ep.RegisterService(ctx, descriptor, provider); err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}
	command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
	command.AuthorizationRef = new("lease-pre-registration")
	_, err = ep.Command(ctx, command)
	requireCode(t, err, "AUTHORIZATION_LEASE_NOT_ALLOWED")
	if slices.Contains(provider.calls, "command") {
		t.Fatal("lease authorized command despite lease_allowed=false")
	}
}

func TestContainBlocksEffectfulCommands(t *testing.T) {
	ctx := context.Background()
	ep, provider, descriptor := endpointWithAuthority(t, authorityFunc(func(_ context.Context, _ contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
		return contract.AuthorizationDecision{}, errors.New("authority unreachable")
	}))
	lease := contract.AuthorizationDecision{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuthorizationID: "lease-contain",
		Subject:         "adaptor-001",
		ServiceID:       descriptor.ServiceID,
		ActionClass:     descriptor.Effect.EffectClass,
		Scope:           *descriptor.Authority.AuthorizationScope,
		ConstraintsRef:  slices.Clone(descriptor.ConstraintsRef),
		Mode:            contract.ModeSimulation,
		Decision:        contract.AuthorizationDecisionGranted,
		Source:          contract.AuthorizationSourcePreAuthorizedLease,
		Validity: contract.AuthorizationDecisionValidity{
			ValidFrom:  new("2026-12-17T12:00:00Z"),
			ValidUntil: "2026-12-17T13:00:00Z",
		},
		CorrelationID: "corr-001",
	}
	if err := ep.ProvisionAuthorizationLease(ctx, lease); err != nil {
		t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
	}
	health, err := ep.Contain(ctx, contract.ContainmentRequest{
		RequestID:  "contain-001",
		Reason:     "quarantine",
		Scope:      "agent",
		Provenance: contract.Provenance{Source: "test-operator"},
	})
	if err != nil || health.State != contract.LifecycleDegraded {
		t.Fatalf("Contain() = %+v, err = %v", health, err)
	}
	command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
	command.AuthorizationRef = new("lease-contain")
	_, err = ep.Command(ctx, command)
	requireCode(t, err, "EFFECTFUL_BLOCKED")
	if slices.Contains(provider.calls, "command") {
		t.Fatal("command dispatched after Contain()")
	}
}

func TestCancelEnforcementAndAudit(t *testing.T) {
	ctx := context.Background()
	ep, provider, descriptor := endpointWithAuthority(t, nil)

	cancel := contract.CancelRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CancelID:        "cancel-001",
		OperationID:     "op-001",
		ServiceID:       descriptor.ServiceID,
		CorrelationID:   "corr-001",
		Reason:          "operator request",
		Mode:            contract.ModeSimulation,
	}
	mismatch := cancel
	mismatch.CancelID = "cancel-mismatch"
	mismatch.Mode = contract.ModeLive
	_, err := ep.Cancel(ctx, mismatch)
	requireCode(t, err, "MODE_MISMATCH")
	if slices.Contains(provider.calls, "cancel") {
		t.Fatal("cancel dispatched with mismatched mode")
	}

	if _, err := ep.Abort(ctx, "operator abort"); err != nil {
		t.Fatalf("Abort() error = %v", err)
	}
	cancelled, err := ep.Cancel(ctx, cancel)
	if err != nil || cancelled.Status != contract.OperationStatusCancelled {
		t.Fatalf("Cancel() after Abort = %+v, err = %v", cancelled, err)
	}
	if !slices.Contains(provider.calls, "cancel") {
		t.Fatal("Cancel() after Abort did not reach provider")
	}
	if _, err := ep.Override(ctx, "human override"); err != nil {
		t.Fatalf("Override() error = %v", err)
	}
	cancelled, err = ep.Cancel(ctx, cancel)
	if err != nil || cancelled.Status != contract.OperationStatusCancelled {
		t.Fatalf("Cancel() after Override = %+v, err = %v", cancelled, err)
	}
	if _, err := ep.Contain(ctx, contract.ContainmentRequest{
		RequestID:  "contain-cancel-001",
		Reason:     "quarantine",
		Scope:      "agent",
		Provenance: contract.Provenance{Source: "test-operator"},
	}); err != nil {
		t.Fatalf("Contain() error = %v", err)
	}
	cancelled, err = ep.Cancel(ctx, cancel)
	if err != nil || cancelled.Status != contract.OperationStatusCancelled {
		t.Fatalf("Cancel() after Contain = %+v, err = %v", cancelled, err)
	}

	events, err := ep.Events(ctx)
	if err != nil {
		t.Fatalf("Events() error = %v", err)
	}
	auditCancelCount := 0
	for _, event := range events {
		if event.EventType == "audit_cancel" {
			auditCancelCount++
		}
	}
	if auditCancelCount < 4 {
		t.Fatalf("audit_cancel events = %d, want at least 4", auditCancelCount)
	}
}

func TestDeregisterClearsAuthorizationAndServiceState(t *testing.T) {
	ctx := context.Background()
	ep, _, descriptor := endpointWithAuthority(t, authorityFunc(func(_ context.Context, _ contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
		return contract.AuthorizationDecision{}, errors.New("authority unreachable")
	}))
	lease := contract.AuthorizationDecision{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuthorizationID: "lease-registration",
		Subject:         "adaptor-001",
		ServiceID:       descriptor.ServiceID,
		ActionClass:     descriptor.Effect.EffectClass,
		Scope:           *descriptor.Authority.AuthorizationScope,
		ConstraintsRef:  slices.Clone(descriptor.ConstraintsRef),
		Mode:            contract.ModeSimulation,
		Decision:        contract.AuthorizationDecisionGranted,
		Source:          contract.AuthorizationSourcePreAuthorizedLease,
		Validity: contract.AuthorizationDecisionValidity{
			ValidFrom:  new("2026-12-17T12:00:00Z"),
			ValidUntil: "2026-12-17T13:00:00Z",
		},
		CorrelationID: "corr-001",
	}
	if err := ep.ProvisionAuthorizationLease(ctx, lease); err != nil {
		t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
	}
	if err := ep.Deregister(ctx); err != nil {
		t.Fatalf("Deregister() error = %v", err)
	}
	manifest := testManifest()
	manifest.SupportedModes = []string{contract.ModeSimulation, contract.ModeRehearsal, contract.ModeShadow, contract.ModeLive}
	if _, err := ep.Register(ctx, manifest); err != nil {
		t.Fatalf("Register() after deregister error = %v", err)
	}
	if _, err := ep.Start(ctx); err != nil {
		t.Fatalf("Start() after deregister error = %v", err)
	}
	services, err := ep.Services(ctx)
	if err != nil || len(services) != 0 {
		t.Fatalf("Services() after deregister = %+v, err = %v", services, err)
	}
	replacement := &mockServiceProvider{}
	if _, err := ep.RegisterService(ctx, descriptor, replacement); err != nil {
		t.Fatalf("RegisterService() after deregister error = %v", err)
	}
	command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
	command.AuthorizationRef = new("lease-registration")
	_, err = ep.Command(ctx, command)
	requireCode(t, err, "AUTHORIZATION_UNAVAILABLE")
	if slices.Contains(replacement.calls, "command") {
		t.Fatal("lease survived Deregister() and authorized a command")
	}
}

func TestCommandRevalidatesModeAfterAuthorization(t *testing.T) {
	ctx := context.Background()
	var ep *endpoint.Endpoint
	authority := authorityFunc(func(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
		if _, err := ep.TransitionMode(ctx, contract.ModeTransition{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			FromMode:        contract.ModeSimulation,
			ToMode:          contract.ModeShadow,
			Reason:          "mode change during authorization",
			Timestamp:       "2026-12-17T12:00:00Z",
		}); err != nil {
			return contract.AuthorizationDecision{}, err
		}
		return decisionFromRequest(request, contract.AuthorizationDecisionGranted, contract.AuthorizationSourceLiveAuthority, "2026-12-17T13:00:00Z"), nil
	})
	deps := newTestDeps()
	options := deps.options()
	options.Trust = &staticTrustProvider{evidence: validTrustEvidence()}
	options.Authority = authority
	var err error
	ep, err = endpoint.New(options)
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	manifest := testManifest()
	manifest.SupportedModes = []string{contract.ModeSimulation, contract.ModeRehearsal, contract.ModeShadow, contract.ModeLive}
	if _, err := ep.Register(ctx, manifest); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := ep.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	descriptor := loadServiceDescriptor(t)
	provider := &mockServiceProvider{}
	if _, err := ep.RegisterService(ctx, descriptor, provider); err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}
	command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
	command.AuthorizationRef = new("auth-cmd-001")
	_, err = ep.Command(ctx, command)
	requireCode(t, err, "MODE_MISMATCH")
	if slices.Contains(provider.calls, "command") {
		t.Fatal("command dispatched after concurrent mode transition to shadow")
	}
}

func TestCommandRevalidatesServiceAfterAuthorization(t *testing.T) {
	ctx := context.Background()
	descriptor := loadServiceDescriptor(t)
	replacement := &mockServiceProvider{}
	var ep *endpoint.Endpoint
	authority := authorityFunc(func(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
		if _, err := ep.RegisterService(ctx, descriptor, replacement); err != nil {
			return contract.AuthorizationDecision{}, err
		}
		return decisionFromRequest(request, contract.AuthorizationDecisionGranted, contract.AuthorizationSourceLiveAuthority, "2026-12-17T13:00:00Z"), nil
	})
	deps := newTestDeps()
	options := deps.options()
	options.Trust = &staticTrustProvider{evidence: validTrustEvidence()}
	options.Authority = authority
	var err error
	ep, err = endpoint.New(options)
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	manifest := testManifest()
	manifest.SupportedModes = []string{contract.ModeSimulation, contract.ModeRehearsal, contract.ModeShadow, contract.ModeLive}
	if _, err := ep.Register(ctx, manifest); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := ep.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	original := &mockServiceProvider{}
	if _, err := ep.RegisterService(ctx, descriptor, original); err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}
	command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
	command.AuthorizationRef = new("auth-cmd-001")
	_, err = ep.Command(ctx, command)
	requireCode(t, err, "SERVICE_CHANGED")
	if slices.Contains(original.calls, "command") || slices.Contains(replacement.calls, "command") {
		t.Fatal("command dispatched after concurrent service substitution")
	}
}

func TestConcurrentCommandModeAndEventsAreRaceFree(t *testing.T) {
	ctx := context.Background()
	ep, _, descriptor := endpointWithAuthority(t, authorityFunc(func(_ context.Context, _ contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
		return contract.AuthorizationDecision{}, errors.New("authority unreachable")
	}))
	lease := contract.AuthorizationDecision{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuthorizationID: "lease-concurrent",
		Subject:         "adaptor-001",
		ServiceID:       descriptor.ServiceID,
		ActionClass:     descriptor.Effect.EffectClass,
		Scope:           *descriptor.Authority.AuthorizationScope,
		ConstraintsRef:  slices.Clone(descriptor.ConstraintsRef),
		Mode:            contract.ModeSimulation,
		Decision:        contract.AuthorizationDecisionGranted,
		Source:          contract.AuthorizationSourcePreAuthorizedLease,
		Validity: contract.AuthorizationDecisionValidity{
			ValidFrom:  new("2026-12-17T12:00:00Z"),
			ValidUntil: "2026-12-17T13:00:00Z",
		},
		CorrelationID: "corr-001",
	}
	if err := ep.ProvisionAuthorizationLease(ctx, lease); err != nil {
		t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
	}
	var wg sync.WaitGroup
	wg.Add(4)
	go func() {
		defer wg.Done()
		for range 20 {
			command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
			command.AuthorizationRef = new("lease-concurrent")
			_, _ = ep.Command(ctx, command)
		}
	}()
	go func() {
		defer wg.Done()
		for range 20 {
			_, _ = ep.TransitionMode(ctx, contract.ModeTransition{
				SchemaVersion:   contract.DefaultSchemaVersion,
				ContractVersion: contract.DefaultContractVersion,
				FromMode:        contract.ModeSimulation,
				ToMode:          contract.ModeShadow,
				Reason:          "concurrent shadow",
				Timestamp:       "2026-12-17T12:00:00Z",
			})
			_, _ = ep.TransitionMode(ctx, contract.ModeTransition{
				SchemaVersion:   contract.DefaultSchemaVersion,
				ContractVersion: contract.DefaultContractVersion,
				FromMode:        contract.ModeShadow,
				ToMode:          contract.ModeSimulation,
				Reason:          "concurrent simulation",
				Timestamp:       "2026-12-17T12:00:00Z",
			})
		}
	}()
	go func() {
		defer wg.Done()
		for range 20 {
			_, _ = ep.Events(ctx)
		}
	}()
	go func() {
		defer wg.Done()
		for range 20 {
			_, _ = ep.Services(ctx)
		}
	}()
	wg.Wait()
}

func TestExpiredAuthorizationDecisionMapsToExpiredError(t *testing.T) {
	ctx := context.Background()
	ep, provider, descriptor := endpointWithAuthority(t, authorityFunc(func(_ context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
		return decisionFromRequest(request, contract.AuthorizationDecisionExpired, contract.AuthorizationSourceLiveAuthority, "2026-12-17T13:00:00Z"), nil
	}))
	command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
	command.AuthorizationRef = new("auth-cmd-expired-decision")
	_, err := ep.Command(ctx, command)
	ce := requireCode(t, err, "AUTHORIZATION_EXPIRED")
	if ce.Envelope.Category != contract.ErrorCategoryAuthorizationExpired {
		t.Fatalf("category = %q", ce.Envelope.Category)
	}
	if slices.Contains(provider.calls, "command") {
		t.Fatal("expired authority decision reached provider")
	}
}

func TestModeTransitionRefusalsAudited(t *testing.T) {
	ctx := context.Background()
	ep, _, _ := endpointWithAuthority(t, nil)

	_, err := ep.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeShadow,
		ToMode:          contract.ModeRehearsal,
		Reason:          "invalid from mode",
		Timestamp:       "2026-12-17T12:00:00Z",
		CorrelationID:   new("mode-invalid-from"),
	})
	requireCode(t, err, "INVALID_MODE_TRANSITION")

	_, err = ep.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeSimulation,
		ToMode:          contract.ModeSimulation,
		Reason:          "same mode",
		Timestamp:       "2026-12-17T12:00:00Z",
		CorrelationID:   new("mode-malformed-same"),
	})
	requireCode(t, err, "MALFORMED_INPUT")

	audits, err := ep.AuditEvents(ctx)
	if err != nil {
		t.Fatalf("AuditEvents() error = %v", err)
	}
	assertModeTransitionRefusalAudit(t, audits, "mode-invalid-from", "INVALID_MODE_TRANSITION")
	assertModeTransitionRefusalAudit(t, audits, "mode-malformed-same", "MALFORMED_INPUT")
	session, err := ep.SessionState(ctx)
	if err != nil || session.Mode != contract.ModeSimulation {
		t.Fatalf("SessionState() after refusals = %+v, err = %v", session, err)
	}
}

func TestTransitionModeRefusesLiveWhileEffectfulBlocked(t *testing.T) {
	ctx := context.Background()
	ep, _, _ := endpointWithAuthority(t, nil)
	if _, err := ep.Abort(ctx, "operator abort"); err != nil {
		t.Fatalf("Abort() error = %v", err)
	}
	_, err := ep.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		FromMode:         contract.ModeSimulation,
		ToMode:           contract.ModeLive,
		AuthorizationRef: new("mode-live-after-abort"),
		Reason:           "attempt live after abort",
		Timestamp:        "2026-12-17T12:00:00Z",
		CorrelationID:    new("mode-live-after-abort-corr"),
	})
	requireCode(t, err, "EFFECTFUL_BLOCKED")
	session, err := ep.SessionState(ctx)
	if err != nil || session.Mode != contract.ModeSimulation {
		t.Fatalf("SessionState() after blocked live transition = %+v, err = %v", session, err)
	}
	audits, err := ep.AuditEvents(ctx)
	if err != nil {
		t.Fatalf("AuditEvents() error = %v", err)
	}
	assertModeTransitionRefusalAudit(t, audits, "mode-live-after-abort-corr", "EFFECTFUL_BLOCKED")
}

func TestTransitionModeRevalidatesAfterLiveAuthorization(t *testing.T) {
	ctx := context.Background()
	var ep *endpoint.Endpoint
	authority := authorityFunc(func(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
		if _, err := ep.Abort(ctx, "abort during live authorization"); err != nil {
			return contract.AuthorizationDecision{}, err
		}
		return decisionFromRequest(request, contract.AuthorizationDecisionGranted, contract.AuthorizationSourceLiveAuthority, "2026-12-17T13:00:00Z"), nil
	})
	ep, _, _ = endpointWithAuthAndConstraints(t, authority, nil)
	_, err := ep.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		FromMode:         contract.ModeSimulation,
		ToMode:           contract.ModeLive,
		AuthorizationRef: new("mode-live-auth-race"),
		Reason:           "live transition raced by abort",
		Timestamp:        "2026-12-17T12:00:00Z",
		CorrelationID:    new("mode-live-auth-race-corr"),
	})
	requireCode(t, err, "EFFECTFUL_BLOCKED")
	session, err := ep.SessionState(ctx)
	if err != nil || session.Mode != contract.ModeSimulation {
		t.Fatalf("SessionState() after race = %+v, err = %v", session, err)
	}
	audits, err := ep.AuditEvents(ctx)
	if err != nil {
		t.Fatalf("AuditEvents() error = %v", err)
	}
	assertModeTransitionRefusalAudit(t, audits, "mode-live-auth-race-corr", "EFFECTFUL_BLOCKED")
}

func TestCancelIsSafetyActionWithoutAuthorization(t *testing.T) {
	ctx := context.Background()
	ep, provider, descriptor := endpointWithAuthority(t, authorityFunc(func(context.Context, contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
		return contract.AuthorizationDecision{}, errors.New("authority unreachable")
	}))
	cancelled, err := ep.Cancel(ctx, contract.CancelRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CancelID:        "cancel-safety-action",
		OperationID:     "op-safety-action",
		ServiceID:       descriptor.ServiceID,
		CorrelationID:   "cancel-safety-corr",
		Reason:          "operator stop without authority round trip",
		Mode:            contract.ModeSimulation,
	})
	if err != nil || cancelled.Status != contract.OperationStatusCancelled {
		t.Fatalf("Cancel() = %+v, err = %v", cancelled, err)
	}
	if !slices.Contains(provider.calls, "cancel") {
		t.Fatal("cancel safety action did not reach provider")
	}
	audits, err := ep.AuditEvents(ctx)
	if err != nil {
		t.Fatalf("AuditEvents() error = %v", err)
	}
	found := false
	for _, audit := range audits {
		if audit.EventType == contract.AuditEventTypeCancel && audit.CorrelationID == "cancel-safety-corr" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("audit_cancel missing for safety action: %+v", audits)
	}
}

func assertModeTransitionRefusalAudit(t *testing.T, audits []contract.AuditEvent, correlationID, code string) {
	t.Helper()
	for _, audit := range audits {
		if audit.EventType == contract.AuditEventTypeModeTransition &&
			audit.CorrelationID == correlationID &&
			audit.Outcome == "refused" &&
			audit.Evidence["code"] == code {
			return
		}
	}
	t.Fatalf("missing refused mode-transition audit for correlation %q code %q: %+v", correlationID, code, audits)
}

func TestTransitionModeRechecksLiveAuthorizationWindowAfterAuthority(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	authority := authorityFunc(func(_ context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
		return decisionFromRequest(request, contract.AuthorizationDecisionGranted, contract.AuthorizationSourceLiveAuthority, "2026-12-17T13:00:00Z"), nil
	})
	sink := &hookEventSink{onEmit: func(event contract.EventEnvelope) {
		if event.EventType == contract.AuditEventTypeAuthorization {
			// Advance past valid_until after the authorization audit dispatch so
			// the commit-time recheck, not requireAuthorization's own validity
			// check, must reject the stale live authorization.
			clock.Advance(2 * time.Hour)
		}
	}}
	ep, err := endpoint.New(endpoint.Options{
		Now:       clock.Now,
		Authority: authority,
		EventSink: sink,
	})
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	if _, err := ep.Register(ctx, testManifest()); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := ep.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	_, err = ep.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		FromMode:         contract.ModeSimulation,
		ToMode:           contract.ModeLive,
		AuthorizationRef: new("mode-live-window-auth"),
		Reason:           "live transition authorization expires before commit",
		Timestamp:        "2026-12-17T12:00:00Z",
		CorrelationID:    new("mode-live-window-corr"),
	})
	requireCode(t, err, "AUTHORIZATION_EXPIRED")
	session, err := ep.SessionState(ctx)
	if err != nil || session.Mode != contract.ModeSimulation {
		t.Fatalf("SessionState() after expired live authorization = %+v, err = %v", session, err)
	}
	audits, err := ep.AuditEvents(ctx)
	if err != nil {
		t.Fatalf("AuditEvents() error = %v", err)
	}
	assertModeTransitionRefusalAudit(t, audits, "mode-live-window-corr", "AUTHORIZATION_EXPIRED")
}
