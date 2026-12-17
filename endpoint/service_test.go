package endpoint_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	json "encoding/json/v2"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/endpoint"
	"github.com/LatentLink/linkport/ports"
)

func loadServiceDescriptor(t *testing.T) contract.ServiceDescriptor {
	t.Helper()
	data, err := os.ReadFile("../schemas/fixtures/service-descriptor/valid/action-effector.json")
	if err != nil {
		t.Fatalf("reading service descriptor fixture: %v", err)
	}
	var descriptor contract.ServiceDescriptor
	if err := json.Unmarshal(data, &descriptor); err != nil {
		t.Fatalf("unmarshaling service descriptor fixture: %v", err)
	}
	return descriptor
}

type mockServiceProvider struct {
	calls               []string
	err                 error
	mismatchedRequest   bool
	outOfOrder          bool
	evaluatorVisibility bool
}

func (p *mockServiceProvider) Query(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	p.calls = append(p.calls, "query")
	if p.err != nil {
		return contract.ServiceInterfaceResult{}, p.err
	}
	result := serviceResult(request, map[string]any{"state": "ok"})
	if p.mismatchedRequest {
		result.RequestID = "wrong-request"
	}
	if p.evaluatorVisibility {
		result.Visibility = contract.VisibilityEvaluator
	}
	return result, nil
}

func (p *mockServiceProvider) Observe(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	p.calls = append(p.calls, "observe")
	if p.err != nil {
		return contract.ServiceInterfaceResult{}, p.err
	}
	return serviceResult(request, map[string]any{"observed": true}), nil
}

func (p *mockServiceProvider) Stream(_ context.Context, request contract.ServiceInterfaceRequest) ([]contract.ServiceInterfaceResult, error) {
	p.calls = append(p.calls, "stream")
	if p.err != nil {
		return nil, p.err
	}
	first := serviceResult(request, map[string]any{"frame": 1})
	first.Sequence = new(int64(1))
	second := serviceResult(request, map[string]any{"frame": 2})
	second.Sequence = new(int64(2))
	if p.outOfOrder {
		return []contract.ServiceInterfaceResult{second, first}, nil
	}
	return []contract.ServiceInterfaceResult{first, second}, nil
}

func (p *mockServiceProvider) Command(_ context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	p.calls = append(p.calls, "command")
	if p.err != nil {
		return contract.CommandResult{}, p.err
	}
	result := contract.CommandResult{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		CommandID:          request.CommandID,
		OperationID:        new("op-001"),
		CorrelationID:      request.CorrelationID,
		Status:             contract.OperationStatusSucceeded,
		CompletionEvidence: map[string]any{"waypoint": "reached"},
		Provenance:         contract.CommandResultProvenance{Source: "mock-service", Version: new("1.0.0")},
		Timestamp:          "2026-12-17T12:00:05Z",
	}
	if p.mismatchedRequest {
		result.CommandID = "wrong-command"
	}
	return result, nil
}

func (p *mockServiceProvider) Operation(_ context.Context, serviceID, operationID string) (contract.LongRunningOperation, error) {
	p.calls = append(p.calls, "operation")
	if p.err != nil {
		return contract.LongRunningOperation{}, p.err
	}
	return contract.LongRunningOperation{
		SchemaVersion:       contract.DefaultSchemaVersion,
		ContractVersion:     contract.DefaultContractVersion,
		OperationID:         operationID,
		ServiceID:           serviceID,
		Status:              contract.OperationStatusRunning,
		Progress:            new(0.5),
		CancellationAllowed: true,
		Deadline:            "2026-12-17T12:05:00Z",
	}, nil
}

func (p *mockServiceProvider) Cancel(_ context.Context, request contract.CancelRequest) (contract.LongRunningOperation, error) {
	p.calls = append(p.calls, "cancel")
	if p.err != nil {
		return contract.LongRunningOperation{}, p.err
	}
	return contract.LongRunningOperation{
		SchemaVersion:       contract.DefaultSchemaVersion,
		ContractVersion:     contract.DefaultContractVersion,
		OperationID:         request.OperationID,
		ServiceID:           request.ServiceID,
		Status:              contract.OperationStatusCancelled,
		CancellationAllowed: false,
		Deadline:            "2026-12-17T12:05:00Z",
		TerminalResult:      map[string]any{"cancelled": true},
	}, nil
}

func serviceResult(request contract.ServiceInterfaceRequest, payload map[string]any) contract.ServiceInterfaceResult {
	return contract.ServiceInterfaceResult{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       request.RequestID,
		ServiceID:       request.ServiceID,
		Interface:       request.Interface,
		CorrelationID:   request.CorrelationID,
		Status:          contract.OperationStatusSucceeded,
		Payload:         payload,
		Visibility:      contract.VisibilityAgent,
		Provenance:      contract.ServiceInterfaceResultProvenance{Source: "mock-service", Version: new("1.0.0")},
		Timestamp:       "2026-12-17T12:00:00Z",
	}
}

var _ ports.ServiceProvider = (*mockServiceProvider)(nil)

type staticTrustProvider struct {
	evidence contract.TrustEvidence
	err      error
}

func (p *staticTrustProvider) TrustEvidence(context.Context) (contract.TrustEvidence, error) {
	if p.err != nil {
		return contract.TrustEvidence{}, p.err
	}
	return p.evidence, nil
}

func validTrustEvidence() contract.TrustEvidence {
	return contract.TrustEvidence{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		EvidenceID:       "trust://test/valid",
		IdentityRef:      "identity://test",
		CredentialStatus: contract.CredentialStatusValid,
		Provenance:       contract.TrustEvidenceProvenance{Source: "test-trust"},
	}
}

func newServiceEndpoint(t *testing.T) *endpoint.Endpoint {
	t.Helper()
	options := newTestDeps().options()
	options.Trust = &staticTrustProvider{evidence: validTrustEvidence()}
	ep, err := endpoint.New(options)
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	return ep
}

func serviceRequest(serviceID, interfaceMode string) contract.ServiceInterfaceRequest {
	return contract.ServiceInterfaceRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       "req-001",
		ServiceID:       serviceID,
		Interface:       interfaceMode,
		CorrelationID:   "corr-001",
		Parameters:      map[string]any{"field": "status"},
	}
}

func TestServiceRegistryAndInterfaceModes(t *testing.T) {
	ctx := context.Background()
	ep := newServiceEndpoint(t)
	registerAndStart(t, ep)

	descriptor := loadServiceDescriptor(t)
	provider := &mockServiceProvider{}
	registered, err := ep.RegisterService(ctx, descriptor, provider)
	if err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}
	if registered.ServiceID != descriptor.ServiceID {
		t.Fatalf("registered descriptor = %+v", registered)
	}
	descriptors, err := ep.Services(ctx)
	if err != nil || len(descriptors) != 1 {
		t.Fatalf("Services() = %+v, err = %v", descriptors, err)
	}
	if _, err := ep.Service(ctx, descriptor.ServiceID); err != nil {
		t.Fatalf("Service() error = %v", err)
	}

	version, err := ep.NegotiateServiceVersion(ctx, descriptor.ServiceID, "1.0.0")
	if err != nil || version != "1.0.0" {
		t.Fatalf("NegotiateServiceVersion() = %q, err = %v", version, err)
	}
	requireCode(t, func() error {
		_, err := ep.NegotiateServiceVersion(ctx, descriptor.ServiceID, "1.1.0")
		return err
	}(), "UNSUPPORTED_SERVICE_VERSION")
	requireCode(t, func() error {
		_, err := ep.NegotiateServiceVersion(ctx, descriptor.ServiceID, "2.0.0")
		return err
	}(), "UNSUPPORTED_SERVICE_VERSION")

	query, err := ep.Query(ctx, serviceRequest(descriptor.ServiceID, contract.ServiceInterfaceQuery))
	if err != nil || query.Payload["state"] != "ok" {
		t.Fatalf("Query() = %+v, err = %v", query, err)
	}
	observe, err := ep.Observe(ctx, serviceRequest(descriptor.ServiceID, contract.ServiceInterfaceObserve))
	if err != nil || observe.Payload["observed"] != true {
		t.Fatalf("Observe() = %+v, err = %v", observe, err)
	}
	if _, err := ep.Observe(ctx, serviceRequest(descriptor.ServiceID, contract.ServiceInterfaceSubscribe)); err != nil {
		t.Fatalf("Observe(subscribe) error = %v", err)
	}
	stream, err := ep.Stream(ctx, serviceRequest(descriptor.ServiceID, contract.ServiceInterfaceStream))
	if err != nil || len(stream) != 2 {
		t.Fatalf("Stream() = %+v, err = %v", stream, err)
	}
	if _, err := ep.Stream(ctx, serviceRequest(descriptor.ServiceID, contract.ServiceInterfaceEvent)); err != nil {
		t.Fatalf("Stream(event) error = %v", err)
	}

	if err := ep.ProvisionAuthorizationLease(ctx, contract.AuthorizationDecision{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuthorizationID: "lease-cmd-001",
		Subject:         "adaptor-001",
		ServiceID:       descriptor.ServiceID,
		ActionClass:     descriptor.Effect.EffectClass,
		Scope:           *descriptor.Authority.AuthorizationScope,
		ConstraintsRef:  descriptor.ConstraintsRef,
		Mode:            contract.ModeSimulation,
		Decision:        contract.AuthorizationDecisionGranted,
		Source:          contract.AuthorizationSourcePreAuthorizedLease,
		PolicyRef:       descriptor.Authority.PolicyRef,
		Validity: contract.AuthorizationDecisionValidity{
			ValidFrom:  new("2026-12-17T12:00:00Z"),
			ValidUntil: "2026-12-17T13:00:00Z",
		},
		CorrelationID: "corr-001",
	}); err != nil {
		t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
	}
	command := contract.CommandRequest{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		CommandID:        "cmd-001",
		ServiceID:        descriptor.ServiceID,
		Mode:             contract.ModeSimulation,
		CorrelationID:    "corr-001",
		Deadline:         "2026-12-17T12:05:00Z",
		IdempotencyKey:   "idem-001",
		Arguments:        map[string]any{"direction": "north"},
		AuthorizationRef: new("lease-cmd-001"),
	}
	result, err := ep.Command(ctx, command)
	if err != nil || result.Status != contract.OperationStatusSucceeded {
		t.Fatalf("Command() = %+v, err = %v", result, err)
	}
	operation, err := ep.Operation(ctx, descriptor.ServiceID, "op-001")
	if err != nil || operation.Status != contract.OperationStatusRunning {
		t.Fatalf("Operation() = %+v, err = %v", operation, err)
	}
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
	cancelled, err := ep.Cancel(ctx, cancel)
	if err != nil || cancelled.Status != contract.OperationStatusCancelled {
		t.Fatalf("Cancel() = %+v, err = %v", cancelled, err)
	}
}

func TestEvaluatorOnlyServiceResultRefused(t *testing.T) {
	ctx := context.Background()
	ep := newServiceEndpoint(t)
	registerAndStart(t, ep)
	descriptor := loadServiceDescriptor(t)
	provider := &mockServiceProvider{evaluatorVisibility: true}
	if _, err := ep.RegisterService(ctx, descriptor, provider); err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}
	_, err := ep.Query(ctx, serviceRequest(descriptor.ServiceID, contract.ServiceInterfaceQuery))
	requireCode(t, err, "EVALUATOR_ONLY_RESULT")
}

func TestServiceDescriptorDeepCloneIsolation(t *testing.T) {
	ctx := context.Background()
	ep := newServiceEndpoint(t)
	registerAndStart(t, ep)
	descriptor := loadServiceDescriptor(t)
	originalScope := *descriptor.Authority.AuthorizationScope
	provider := &mockServiceProvider{}
	if _, err := ep.RegisterService(ctx, descriptor, provider); err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}
	*descriptor.Authority.AuthorizationScope = "mutated-input-scope"
	descriptor.Resources.Cost["energy"] = 99
	fetched, err := ep.Service(ctx, descriptor.ServiceID)
	if err != nil {
		t.Fatalf("Service() error = %v", err)
	}
	if *fetched.Authority.AuthorizationScope != originalScope {
		t.Fatalf("stored authorization scope = %q, want %q", *fetched.Authority.AuthorizationScope, originalScope)
	}
	if fmt.Sprint(fetched.Resources.Cost["energy"]) != "1" {
		t.Fatalf("stored resource cost = %v, want 1", fetched.Resources.Cost["energy"])
	}
	*fetched.Authority.AuthorizationScope = "mutated-output-scope"
	fetched.Resources.Cost["energy"] = 77
	again, err := ep.Service(ctx, descriptor.ServiceID)
	if err != nil {
		t.Fatalf("Service() second error = %v", err)
	}
	if *again.Authority.AuthorizationScope != originalScope {
		t.Fatalf("stored scope mutated through returned descriptor: %q", *again.Authority.AuthorizationScope)
	}
}

func TestServiceDynamicLifecycleAndExplicitErrors(t *testing.T) {
	ctx := context.Background()
	ep := newServiceEndpoint(t)
	registerAndStart(t, ep)
	descriptor := loadServiceDescriptor(t)
	provider := &mockServiceProvider{}

	invalid := descriptor
	invalid.ServiceID = ""
	_, err := ep.RegisterService(ctx, invalid, provider)
	requireCode(t, err, "INVALID_SERVICE_DESCRIPTOR")

	if _, err := ep.RegisterService(ctx, descriptor, nil); err == nil {
		t.Fatal("RegisterService(nil provider) returned nil error")
	}

	if _, err := ep.RegisterService(ctx, descriptor, provider); err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}

	// Dynamic substitution of service version and provider.
	replacement := descriptor
	replacement.ServiceVersion = "2.0.0"
	replacementProvider := &mockServiceProvider{}
	if _, err := ep.RegisterService(ctx, replacement, replacementProvider); err != nil {
		t.Fatalf("substitute RegisterService() error = %v", err)
	}
	version, err := ep.NegotiateServiceVersion(ctx, descriptor.ServiceID, "2.0.0")
	if err != nil || version != "2.0.0" {
		t.Fatalf("NegotiateServiceVersion() after substitution = %q, err = %v", version, err)
	}
	if _, err := ep.Query(ctx, serviceRequest(descriptor.ServiceID, contract.ServiceInterfaceQuery)); err != nil {
		t.Fatalf("Query() after substitution error = %v", err)
	}
	if len(replacementProvider.calls) == 0 {
		t.Fatal("substituted provider was not invoked")
	}

	// Unsupported interface/mode/capability errors.
	requireCode(t, func() error {
		_, err := ep.Query(ctx, serviceRequest("missing.service", contract.ServiceInterfaceQuery))
		return err
	}(), "SERVICE_NOT_FOUND")

	noQuery := replacement
	noQuery.Interfaces = []string{contract.ServiceInterfaceCommand, contract.ServiceInterfaceLongRunning, contract.ServiceInterfaceCancel}
	if _, err := ep.RegisterService(ctx, noQuery, replacementProvider); err != nil {
		t.Fatalf("noQuery RegisterService() error = %v", err)
	}
	requireCode(t, func() error {
		_, err := ep.Query(ctx, serviceRequest(descriptor.ServiceID, contract.ServiceInterfaceQuery))
		return err
	}(), "UNSUPPORTED_INTERFACE")

	limited := replacement
	limited.SupportedModes = []string{contract.ModeSimulation}
	if _, err := ep.RegisterService(ctx, limited, replacementProvider); err != nil {
		t.Fatalf("limited RegisterService() error = %v", err)
	}
	command := contract.CommandRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CommandID:       "cmd-001",
		ServiceID:       descriptor.ServiceID,
		Mode:            contract.ModeLive,
		CorrelationID:   "corr-001",
		Deadline:        "2026-12-17T12:05:00Z",
		IdempotencyKey:  "idem-001",
		Arguments:       map[string]any{},
	}
	requireCode(t, func() error {
		_, err := ep.Command(ctx, command)
		return err
	}(), "UNSUPPORTED_MODE")

	// Malformed request and provider result mismatches fail explicitly.
	badRequest := serviceRequest(descriptor.ServiceID, contract.ServiceInterfaceQuery)
	badRequest.CorrelationID = ""
	requireCode(t, func() error {
		_, err := ep.Query(ctx, badRequest)
		return err
	}(), "MALFORMED_INPUT")

	mismatched := &mockServiceProvider{mismatchedRequest: true}
	if _, err := ep.RegisterService(ctx, descriptor, mismatched); err != nil {
		t.Fatalf("RegisterService(mismatched) error = %v", err)
	}
	requireCode(t, func() error {
		_, err := ep.Query(ctx, serviceRequest(descriptor.ServiceID, contract.ServiceInterfaceQuery))
		return err
	}(), "MISMATCHED_SERVICE_RESULT")

	outOfOrder := &mockServiceProvider{outOfOrder: true}
	if _, err := ep.RegisterService(ctx, descriptor, outOfOrder); err != nil {
		t.Fatalf("RegisterService(outOfOrder) error = %v", err)
	}
	requireCode(t, func() error {
		_, err := ep.Stream(ctx, serviceRequest(descriptor.ServiceID, contract.ServiceInterfaceStream))
		return err
	}(), "OUT_OF_ORDER_STREAM_RESULT")

	failing := &mockServiceProvider{err: errors.New("provider failed")}
	if _, err := ep.RegisterService(ctx, descriptor, failing); err != nil {
		t.Fatalf("RegisterService(failing) error = %v", err)
	}
	requireCode(t, func() error {
		_, err := ep.Query(ctx, serviceRequest(descriptor.ServiceID, contract.ServiceInterfaceQuery))
		return err
	}(), "SERVICE_QUERY_ERROR")

	if err := ep.DeregisterService(ctx, descriptor.ServiceID); err != nil {
		t.Fatalf("DeregisterService() error = %v", err)
	}
	requireCode(t, ep.DeregisterService(ctx, descriptor.ServiceID), "SERVICE_NOT_FOUND")
}
