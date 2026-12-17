package endpoint_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/mock"
	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/endpoint"
	"github.com/LatentLink/linkport/ports"
	"github.com/LatentLink/linkport/testkit"
)

type constraintFunc func(context.Context, ports.ConstraintRequest) (ports.ConstraintDecision, error)

func (f constraintFunc) Evaluate(ctx context.Context, request ports.ConstraintRequest) (ports.ConstraintDecision, error) {
	return f(ctx, request)
}

func endpointWithAuthAndConstraints(t *testing.T, authority ports.AuthorityPort, constraints ports.ConstraintEvaluator) (*endpoint.Endpoint, *mockServiceProvider, contract.ServiceDescriptor) {
	t.Helper()
	deps := newTestDeps()
	options := deps.options()
	options.Trust = &staticTrustProvider{evidence: validTrustEvidence()}
	options.Authority = authority
	options.Constraints = constraints
	ep, err := endpoint.New(options)
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	manifest := testManifest()
	manifest.SupportedModes = []string{
		contract.ModeSimulation,
		contract.ModeRehearsal,
		contract.ModeShadow,
		contract.ModeLive,
	}
	if _, err := ep.Register(context.Background(), manifest); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := ep.Start(context.Background()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	descriptor := loadServiceDescriptor(t)
	provider := &mockServiceProvider{}
	if _, err := ep.RegisterService(context.Background(), descriptor, provider); err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}
	return ep, provider, descriptor
}

func TestConstraintEvaluatorAllowsAndAudits(t *testing.T) {
	ctx := context.Background()
	var received ports.ConstraintRequest
	ep, provider, descriptor := endpointWithAuthAndConstraints(t,
		authorityFunc(func(_ context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			return decisionFromRequest(request, contract.AuthorizationDecisionGranted, contract.AuthorizationSourceLiveAuthority, "2026-12-17T13:00:00Z"), nil
		}),
		constraintFunc(func(_ context.Context, request ports.ConstraintRequest) (ports.ConstraintDecision, error) {
			received = request
			return ports.ConstraintDecision{
				Allowed:     true,
				CheckedRefs: slices.Clone(request.ConstraintsRef),
				Reason:      "within safety envelope",
				Provenance:  contract.Provenance{Source: "test-constraint-evaluator"},
			}, nil
		}),
	)
	command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
	command.AuthorizationRef = new("auth-cmd-001")
	command.ConstraintsRef = new("schema://constraint/extra")
	result, err := ep.Command(ctx, command)
	if err != nil || result.Status != contract.OperationStatusSucceeded {
		t.Fatalf("Command() = %+v, err = %v", result, err)
	}
	if !slices.Contains(provider.calls, "command") {
		t.Fatal("allowed command did not reach provider")
	}

	if received.ServiceID != descriptor.ServiceID ||
		received.CommandID != command.CommandID ||
		received.AuthorizationID != "auth-cmd-001" ||
		received.ActionClass != descriptor.Effect.EffectClass ||
		received.Scope != *descriptor.Authority.AuthorizationScope ||
		received.Mode != command.Mode ||
		received.CorrelationID != command.CorrelationID ||
		received.Provenance.Source != "adaptor-001" ||
		received.Provenance.Version != "1.0.0" ||
		received.PolicyRef == nil || *received.PolicyRef != *descriptor.Authority.PolicyRef ||
		!slices.Contains(received.ConstraintsRef, descriptor.ConstraintsRef[0]) ||
		!slices.Contains(received.ConstraintsRef, "schema://constraint/extra") ||
		received.Arguments["direction"] != "north" {
		t.Fatalf("constraint request = %+v", received)
	}

	audits, err := ep.AuditEvents(ctx)
	if err != nil {
		t.Fatalf("AuditEvents() error = %v", err)
	}
	foundConstraintAudit := false
	foundCommandAudit := false
	for _, audit := range audits {
		switch audit.EventType {
		case contract.AuditEventTypeConstraint:
			if audit.ServiceID == nil || *audit.ServiceID != descriptor.ServiceID || audit.CorrelationID != command.CorrelationID {
				continue
			}
			if audit.Outcome != "allowed" ||
				audit.Evidence["evaluator_present"] != true ||
				!evidenceContainsString(audit.Evidence["evaluator_provenance"], "test-constraint-evaluator") ||
				!evidenceContainsString(audit.Evidence["constraints_ref"], descriptor.ConstraintsRef[0]) ||
				!evidenceContainsString(audit.Evidence["constraints_ref"], "schema://constraint/extra") ||
				!evidenceContainsString(audit.Evidence["checked_refs"], descriptor.ConstraintsRef[0]) ||
				!evidenceContainsString(audit.Evidence["checked_refs"], "schema://constraint/extra") {
				t.Fatalf("constraint audit = %+v", audit)
			}
			foundConstraintAudit = true
		case contract.AuditEventTypeCommand:
			if audit.CorrelationID == command.CorrelationID && audit.Outcome != "refused" {
				foundCommandAudit = true
			}
		}
	}
	if !foundConstraintAudit || !foundCommandAudit {
		t.Fatalf("audits missing constraint=%t command=%t: %+v", foundConstraintAudit, foundCommandAudit, audits)
	}
	events, err := ep.Events(ctx)
	if err != nil {
		t.Fatalf("Events() error = %v", err)
	}
	foundConstraintEvent := false
	for _, event := range events {
		if event.EventType == contract.AuditEventTypeConstraint && event.Payload["outcome"] == "allowed" {
			foundConstraintEvent = true
			break
		}
	}
	if !foundConstraintEvent {
		t.Fatalf("audit_constraint telemetry event missing: %+v", events)
	}
}

func TestConstraintEvaluatorFailuresFailClosed(t *testing.T) {
	ctx := context.Background()
	authority := authorityFunc(func(_ context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
		return decisionFromRequest(request, contract.AuthorizationDecisionGranted, contract.AuthorizationSourceLiveAuthority, "2026-12-17T13:00:00Z"), nil
	})
	var typedNilStructured *contract.StructuredError
	tests := []struct {
		name         string
		evaluate     constraintFunc
		wantCode     string
		wantCategory string
		wantOutcome  string
	}{
		{
			name: "denied",
			evaluate: func(context.Context, ports.ConstraintRequest) (ports.ConstraintDecision, error) {
				return ports.ConstraintDecision{Allowed: false, Reason: "geofence breach"}, nil
			},
			wantCode:     "CONSTRAINT_DENIED",
			wantCategory: contract.ErrorCategoryAuthorizationDenied,
			wantOutcome:  "denied",
		},
		{
			name: "incomplete checked refs",
			evaluate: func(context.Context, ports.ConstraintRequest) (ports.ConstraintDecision, error) {
				return ports.ConstraintDecision{Allowed: true}, nil
			},
			wantCode:     "CONSTRAINT_CHECK_INCOMPLETE",
			wantCategory: contract.ErrorCategoryAuthorizationDenied,
			wantOutcome:  "incomplete",
		},
		{
			name: "evaluator error",
			evaluate: func(context.Context, ports.ConstraintRequest) (ports.ConstraintDecision, error) {
				return ports.ConstraintDecision{}, errors.New("constraint service offline")
			},
			wantCode:     "CONSTRAINT_EVALUATION_ERROR",
			wantCategory: contract.ErrorCategoryDegraded,
			wantOutcome:  "error",
		},
		{
			name: "evaluator timeout",
			evaluate: func(context.Context, ports.ConstraintRequest) (ports.ConstraintDecision, error) {
				return ports.ConstraintDecision{}, context.DeadlineExceeded
			},
			wantCode:     "CONSTRAINT_EVALUATION_TIMEOUT",
			wantCategory: contract.ErrorCategoryTimeout,
			wantOutcome:  "error",
		},
		{
			name: "typed-nil structured evaluator error",
			evaluate: func(context.Context, ports.ConstraintRequest) (ports.ConstraintDecision, error) {
				return ports.ConstraintDecision{}, typedNilStructured
			},
			wantCode:     "CONSTRAINT_EVALUATION_ERROR",
			wantCategory: contract.ErrorCategoryDegraded,
			wantOutcome:  "error",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ep, provider, descriptor := endpointWithAuthAndConstraints(t, authority, tc.evaluate)
			command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
			command.AuthorizationRef = new("auth-cmd-001")
			_, err := ep.Command(ctx, command)
			ce := requireCode(t, err, tc.wantCode)
			if ce.Envelope.Category != tc.wantCategory {
				t.Fatalf("category = %q, want %q", ce.Envelope.Category, tc.wantCategory)
			}
			if slices.Contains(provider.calls, "command") {
				t.Fatal("constraint refusal reached provider")
			}
			audits, err := ep.AuditEvents(ctx)
			if err != nil {
				t.Fatalf("AuditEvents() error = %v", err)
			}
			foundConstraint := false
			foundRefusedCommand := false
			for _, audit := range audits {
				switch audit.EventType {
				case contract.AuditEventTypeConstraint:
					if audit.Outcome == tc.wantOutcome && audit.Evidence["code"] == tc.wantCode {
						if evidenceContainsString(audit.Evidence["checked_refs"], descriptor.ConstraintsRef[0]) {
							t.Fatalf("failure constraint audit fabricated checked_refs: %+v", audit)
						}
						foundConstraint = true
					}
				case contract.AuditEventTypeCommand:
					if audit.Outcome == "refused" {
						foundRefusedCommand = true
					}
				}
			}
			if !foundConstraint || !foundRefusedCommand {
				t.Fatalf("audits missing constraint=%t refused command=%t: %+v", foundConstraint, foundRefusedCommand, audits)
			}
		})
	}
}

func TestCommandRevalidatesAfterConstraintEvaluation(t *testing.T) {
	ctx := context.Background()
	var ep *endpoint.Endpoint
	evaluator := constraintFunc(func(ctx context.Context, _ ports.ConstraintRequest) (ports.ConstraintDecision, error) {
		if _, err := ep.Abort(ctx, "abort during constraint evaluation"); err != nil {
			return ports.ConstraintDecision{}, err
		}
		return ports.ConstraintDecision{
			Allowed:     true,
			CheckedRefs: []string{"schema://constraint/geofence-and-envelope"},
		}, nil
	})
	authority := authorityFunc(func(_ context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
		return decisionFromRequest(request, contract.AuthorizationDecisionGranted, contract.AuthorizationSourceLiveAuthority, "2026-12-17T13:00:00Z"), nil
	})
	ep, provider, descriptor := endpointWithAuthAndConstraints(t, authority, evaluator)
	command := commandRequestFor(descriptor.ServiceID, contract.ModeSimulation)
	command.AuthorizationRef = new("auth-cmd-001")
	_, err := ep.Command(ctx, command)
	requireCode(t, err, "EFFECTFUL_BLOCKED")
	if slices.Contains(provider.calls, "command") {
		t.Fatal("command dispatched after abort during constraint evaluation")
	}
}

func TestCommandResourceBudgetEnforcement(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	ep := governedEndpoint(t, backend, clock)
	descriptor := loadServiceDescriptor(t)
	provider := &mockServiceProvider{}
	if _, err := ep.RegisterService(ctx, descriptor, provider); err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}
	if err := ep.ProvisionAuthorizationLease(ctx, leaseForService(descriptor, "lease-resource-budget")); err != nil {
		t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
	}
	backend.SetResourceBudgets([]contract.ResourceBudget{{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		ResourceID:      "resource://platform/energy",
		Kind:            contract.ResourceKindEnergy,
		Budget:          10,
		Usage:           12,
		UpdatedAt:       "2026-12-17T12:00:00Z",
	}})
	_, err := ep.Command(ctx, commandForService(descriptor, "lease-resource-budget", "2026-12-17T12:05:00Z"))
	ce := requireCode(t, err, "RESOURCE_BUDGET_EXHAUSTED")
	if ce.Envelope.Category != contract.ErrorCategoryDegraded {
		t.Fatalf("category = %q", ce.Envelope.Category)
	}
	if len(provider.calls) != 0 {
		t.Fatalf("over-budget command dispatched provider calls: %v", provider.calls)
	}

	backend.SetResourceBudgets([]contract.ResourceBudget{{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		ResourceID:      "resource://platform/energy",
		Kind:            contract.ResourceKindEnergy,
		Budget:          10,
		Usage:           4,
		UpdatedAt:       "2026-12-17T12:00:00Z",
	}})
	if _, err := ep.Command(ctx, commandForService(descriptor, "lease-resource-budget", "2026-12-17T12:05:00Z")); err != nil {
		t.Fatalf("Command() after budget recovery error = %v", err)
	}
	if len(provider.calls) == 0 || provider.calls[0] != "command" {
		t.Fatalf("recovered command provider calls = %v", provider.calls)
	}
}

type typedNilConstraintEvaluator struct{}

func (*typedNilConstraintEvaluator) Evaluate(context.Context, ports.ConstraintRequest) (ports.ConstraintDecision, error) {
	return ports.ConstraintDecision{}, errors.New("typed-nil evaluator should not be called")
}

type typedNilAuthorityPort struct{}

func (*typedNilAuthorityPort) Authorize(context.Context, contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
	return contract.AuthorizationDecision{}, errors.New("typed-nil authority should not be called")
}

func TestNewRejectsTypedNilPorts(t *testing.T) {
	tests := []struct {
		name    string
		options endpoint.Options
	}{
		{name: "agent backend", options: endpoint.Options{AgentBackend: (*testkit.AgentBackend)(nil)}},
		{name: "capability prober", options: endpoint.Options{CapabilityProber: (*testkit.CapabilityProber)(nil)}},
		{name: "memory store", options: endpoint.Options{MemoryStore: (*testkit.MemoryStore)(nil)}},
		{name: "simulation provider", options: endpoint.Options{SimulationProvider: (*testkit.SimulationProvider)(nil)}},
		{name: "event sink", options: endpoint.Options{EventSink: (*testkit.EventSink)(nil)}},
		{name: "authority port", options: endpoint.Options{Authority: (*typedNilAuthorityPort)(nil)}},
		{name: "constraint evaluator", options: endpoint.Options{Constraints: (*typedNilConstraintEvaluator)(nil)}},
		{name: "resource/link/time provider", options: endpoint.Options{ResourceLinkTime: (*mock.Backend)(nil)}},
		{name: "trust provider", options: endpoint.Options{Trust: (*mock.Backend)(nil)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := endpoint.New(tc.options)
			if err == nil || !strings.Contains(err.Error(), "typed nil") {
				t.Fatalf("New() with typed-nil %s error = %v, want typed-nil rejection", tc.name, err)
			}
		})
	}
}

func evidenceContainsString(value any, want string) bool {
	switch typed := value.(type) {
	case string:
		return typed == want
	case []string:
		return slices.Contains(typed, want)
	case []any:
		for _, item := range typed {
			if evidenceContainsString(item, want) {
				return true
			}
		}
	case map[string]any:
		for _, item := range typed {
			if evidenceContainsString(item, want) {
				return true
			}
		}
	}
	return false
}
