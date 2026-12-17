package endpoint_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/mock"
	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/endpoint"
	"github.com/LatentLink/linkport/testkit"
)

func TestRetentionBoundsAndReplayAcrossRegistration(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	ep, err := endpoint.New(endpoint.Options{Now: clock.Now, RetentionLimit: 4})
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
	for i := range 5 {
		if err := ep.EmitFailureSignal(ctx, contract.FailureSignal{
			SignalID:   fmt.Sprintf("sig-%d", i),
			SignalType: contract.SignalTypeFailure,
			Message:    "retention signal",
			Provenance: contract.Provenance{Source: "test"},
		}); err != nil {
			t.Fatalf("EmitFailureSignal() error = %v", err)
		}
	}
	events, err := ep.Events(ctx)
	if err != nil {
		t.Fatalf("Events() error = %v", err)
	}
	if len(events) != 4 {
		t.Fatalf("Events() len = %d, want retention bound 4", len(events))
	}
	for _, event := range events {
		if event.EventType != contract.SignalTypeFailure {
			t.Fatalf("retained event = %s, want latest failure events", event.EventType)
		}
	}

	for i := range 3 {
		if _, err := ep.Override(ctx, fmt.Sprintf("override %d", i)); err != nil {
			t.Fatalf("Override() error = %v", err)
		}
	}
	audits, err := ep.AuditEvents(ctx)
	if err != nil {
		t.Fatalf("AuditEvents() error = %v", err)
	}
	if len(audits) != 3 {
		t.Fatalf("AuditEvents() len = %d, want 3", len(audits))
	}

	if err := ep.Deregister(ctx); err != nil {
		t.Fatalf("Deregister() error = %v", err)
	}
	if _, err := ep.Register(ctx, manifest); err != nil {
		t.Fatalf("re-Register() error = %v", err)
	}
	if _, err := ep.Start(ctx); err != nil {
		t.Fatalf("re-Start() error = %v", err)
	}
	replayed, err := ep.AuditEvents(ctx)
	if err != nil {
		t.Fatalf("AuditEvents() after re-register error = %v", err)
	}
	if len(replayed) != 3 || replayed[0].AuditID != "audit-1" || replayed[2].AuditID != "audit-3" {
		t.Fatalf("audit replay across registration = %+v", replayed)
	}
	if _, err := ep.Override(ctx, "override after re-register"); err != nil {
		t.Fatalf("Override() after re-register error = %v", err)
	}
	if _, err := ep.Override(ctx, "override second after re-register"); err != nil {
		t.Fatalf("Override() second after re-register error = %v", err)
	}
	trimmed, err := ep.AuditEvents(ctx)
	if err != nil {
		t.Fatalf("AuditEvents() trimmed error = %v", err)
	}
	if len(trimmed) != 4 || trimmed[0].AuditID != "audit-2" || trimmed[3].AuditID != "audit-5" {
		t.Fatalf("trimmed audit log = %+v", trimmed)
	}
}

func TestResourceBudgetExhaustionDegradesAndRecovers(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	ep := newOperatingEndpoint(t, backend, clock)
	backend.SetResourceBudgets([]contract.ResourceBudget{{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		ResourceID:      "resource://platform/energy",
		Kind:            contract.ResourceKindEnergy,
		Budget:          10,
		Usage:           12,
		UpdatedAt:       "2026-12-17T12:00:00Z",
	}})
	budgets, err := ep.ResourceBudgets(ctx)
	if err != nil || len(budgets) != 1 {
		t.Fatalf("ResourceBudgets() = %+v, err = %v", budgets, err)
	}
	health, err := ep.Health(ctx)
	if err != nil || health.State != contract.LifecycleDegraded || health.Reason == nil || !strings.Contains(*health.Reason, "resource: over_budget: resource://platform/energy") {
		t.Fatalf("Health() after over-budget = %+v, err = %v", health, err)
	}
	events, err := ep.Events(ctx)
	if err != nil {
		t.Fatalf("Events() error = %v", err)
	}
	found := false
	for _, event := range events {
		if event.EventType == contract.EventTypeResourceBudget && event.Payload["outcome"] == "degraded" {
			found = true
		}
	}
	if !found {
		t.Fatalf("resource_budget degraded event missing: %+v", events)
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
	if _, err := ep.ResourceBudgets(ctx); err != nil {
		t.Fatalf("ResourceBudgets(recovered) error = %v", err)
	}
	health, err = ep.Health(ctx)
	if err != nil || health.State != contract.LifecycleRunning {
		t.Fatalf("Health() after budget recovery = %+v, err = %v", health, err)
	}

	backend.SetResourceBudgets([]contract.ResourceBudget{{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		ResourceID:      "resource://platform/energy",
		Kind:            contract.ResourceKindEnergy,
		Budget:          10,
		Usage:           -1,
		UpdatedAt:       "2026-12-17T12:00:00Z",
	}})
	_, err = ep.ResourceBudgets(ctx)
	requireCode(t, err, "INVALID_RESOURCE_BUDGET")
	health, err = ep.Health(ctx)
	if err != nil || health.State != contract.LifecycleDegraded || health.Reason == nil || !strings.Contains(*health.Reason, "resource: invalid") {
		t.Fatalf("Health() after invalid budget = %+v, err = %v", health, err)
	}
}

func governedEndpoint(t *testing.T, backend *mock.Backend, clock *testkit.Clock) *endpoint.Endpoint {
	t.Helper()
	ep, err := endpoint.New(endpoint.Options{
		Now:              clock.Now,
		ResourceLinkTime: backend,
		Trust:            backend,
	})
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	manifest := testManifest()
	manifest.SupportedModes = []string{contract.ModeSimulation, contract.ModeRehearsal, contract.ModeShadow, contract.ModeLive}
	if _, err := ep.Register(context.Background(), manifest); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := ep.Start(context.Background()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	return ep
}

func leaseForService(descriptor contract.ServiceDescriptor, leaseID string) contract.AuthorizationDecision {
	scope := ""
	if descriptor.Authority.AuthorizationScope != nil {
		scope = *descriptor.Authority.AuthorizationScope
	}
	return contract.AuthorizationDecision{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuthorizationID: leaseID,
		Subject:         "adaptor-001",
		ServiceID:       descriptor.ServiceID,
		ActionClass:     descriptor.Effect.EffectClass,
		Scope:           scope,
		ConstraintsRef:  append([]string(nil), descriptor.ConstraintsRef...),
		Mode:            contract.ModeSimulation,
		Decision:        contract.AuthorizationDecisionGranted,
		Source:          contract.AuthorizationSourcePreAuthorizedLease,
		PolicyRef:       descriptor.Authority.PolicyRef,
		Validity: contract.AuthorizationDecisionValidity{
			ValidFrom:  new("2026-12-17T11:59:00Z"),
			ValidUntil: "2026-12-17T13:00:00Z",
		},
		CorrelationID: "corr-001",
	}
}

func commandForService(descriptor contract.ServiceDescriptor, leaseID, deadline string) contract.CommandRequest {
	return contract.CommandRequest{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		CommandID:        "cmd-governed",
		ServiceID:        descriptor.ServiceID,
		Mode:             contract.ModeSimulation,
		CorrelationID:    "corr-001",
		Deadline:         deadline,
		IdempotencyKey:   "idem-governed",
		Arguments:        map[string]any{"direction": "north"},
		AuthorizationRef: new(leaseID),
	}
}

func TestCommandDeadlineEnforcement(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	ep := governedEndpoint(t, backend, clock)
	descriptor := loadServiceDescriptor(t)
	provider := &mockServiceProvider{}
	if _, err := ep.RegisterService(ctx, descriptor, provider); err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}
	if err := ep.ProvisionAuthorizationLease(ctx, leaseForService(descriptor, "lease-deadline")); err != nil {
		t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
	}
	_, err := ep.Command(ctx, commandForService(descriptor, "lease-deadline", "2026-12-17T11:59:00Z"))
	requireCode(t, err, "COMMAND_DEADLINE_EXPIRED")
	if len(provider.calls) != 0 {
		t.Fatalf("expired deadline dispatched provider calls: %v", provider.calls)
	}
	bad := commandForService(descriptor, "lease-deadline", "not-a-timestamp")
	requireCode(t, func() error {
		_, err := ep.Command(ctx, bad)
		return err
	}(), "MALFORMED_INPUT")
}

func TestCommandLinkAndTrustEnforcement(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	ep := governedEndpoint(t, backend, clock)
	descriptor := loadServiceDescriptor(t)
	descriptor.Link.OfflineCapable = false
	descriptor.Link.RequiredConnectivity = contract.LinkStateConnected
	provider := &mockServiceProvider{}
	if _, err := ep.RegisterService(ctx, descriptor, provider); err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}
	if err := ep.ProvisionAuthorizationLease(ctx, leaseForService(descriptor, "lease-link")); err != nil {
		t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
	}
	backend.SetLinkState(contract.LinkState{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		LinkState:       contract.LinkStateOffline,
		StoreForward:    true,
	})
	if _, err := ep.LinkState(ctx); err != nil {
		t.Fatalf("LinkState(offline) error = %v", err)
	}
	_, err := ep.Command(ctx, commandForService(descriptor, "lease-link", "2026-12-17T12:05:00Z"))
	requireCode(t, err, "LINK_DEGRADED")
	if len(provider.calls) != 0 {
		t.Fatalf("offline link dispatched provider calls: %v", provider.calls)
	}

	descriptor.Link.OfflineCapable = true
	provider = &mockServiceProvider{}
	if _, err := ep.RegisterService(ctx, descriptor, provider); err != nil {
		t.Fatalf("RegisterService(offline-capable) error = %v", err)
	}
	if err := ep.ProvisionAuthorizationLease(ctx, leaseForService(descriptor, "lease-link-offline")); err != nil {
		t.Fatalf("ProvisionAuthorizationLease(offline-capable) error = %v", err)
	}
	if _, err := ep.Command(ctx, commandForService(descriptor, "lease-link-offline", "2026-12-17T12:05:00Z")); err != nil {
		t.Fatalf("offline-capable Command() error = %v", err)
	}

	backend.SetLinkState(contract.LinkState{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		LinkState:       contract.LinkStateConnected,
		StoreForward:    true,
	})
	if _, err := ep.LinkState(ctx); err != nil {
		t.Fatalf("LinkState(connected) error = %v", err)
	}
	revoked := contract.TrustEvidence{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		EvidenceID:       "trust://test/revoked",
		IdentityRef:      "identity://test",
		CredentialStatus: contract.CredentialStatusRevoked,
		RevocationRef:    new("revocation://test/1"),
		Provenance:       contract.TrustEvidenceProvenance{Source: "test-trust"},
	}
	backend.SetTrustEvidence(revoked)
	noAuth := commandForService(descriptor, "lease-link-offline", "2026-12-17T12:05:00Z")
	noAuth.AuthorizationRef = nil
	_, err = ep.Command(ctx, noAuth)
	requireCode(t, err, "AUTHORIZATION_REQUIRED")
	_, err = ep.Command(ctx, commandForService(descriptor, "lease-link-offline", "2026-12-17T12:05:00Z"))
	requireCode(t, err, "TRUST_UNVERIFIED")
	health, err := ep.Health(ctx)
	if err != nil || health.State != contract.LifecycleDegraded {
		t.Fatalf("Health() with revoked trust = %+v, err = %v", health, err)
	}
	backend.SetTrustEvidence(validTrustEvidence())
	if _, err := ep.Command(ctx, commandForService(descriptor, "lease-link-offline", "2026-12-17T12:05:00Z")); err != nil {
		t.Fatalf("Command() after trust recovery error = %v", err)
	}
}

func TestCommandLinkProviderFailureFailsClosed(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	ep := governedEndpoint(t, backend, clock)
	descriptor := loadServiceDescriptor(t)
	provider := &mockServiceProvider{}
	if _, err := ep.RegisterService(ctx, descriptor, provider); err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}
	if err := ep.ProvisionAuthorizationLease(ctx, leaseForService(descriptor, "lease-link-failure")); err != nil {
		t.Fatalf("ProvisionAuthorizationLease() error = %v", err)
	}
	backend.SetFaults(mock.Faults{Link: errors.New("link provider unavailable")})
	_, err := ep.Command(ctx, commandForService(descriptor, "lease-link-failure", "2026-12-17T12:05:00Z"))
	requireCode(t, err, "LINK_STATE_ERROR")
	if len(provider.calls) != 0 {
		t.Fatalf("link provider failure dispatched provider calls: %v", provider.calls)
	}
	backend.SetFaults(mock.Faults{})
	backend.SetLinkState(contract.LinkState{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		LinkState:       "bogus",
		StoreForward:    false,
	})
	_, err = ep.Command(ctx, commandForService(descriptor, "lease-link-failure", "2026-12-17T12:05:00Z"))
	requireCode(t, err, "INVALID_LINK_STATE")
	if len(provider.calls) != 0 {
		t.Fatalf("invalid link state dispatched provider calls: %v", provider.calls)
	}
}

func TestCommandRevalidatesReadinessAfterAuthorization(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	var ep *endpoint.Endpoint
	authority := authorityFunc(func(_ context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
		clock.Advance(10 * time.Minute)
		return decisionFromRequest(request, contract.AuthorizationDecisionGranted, contract.AuthorizationSourceLiveAuthority, "2026-12-17T13:00:00Z"), nil
	})
	ep, err := endpoint.New(endpoint.Options{
		Now:              clock.Now,
		ResourceLinkTime: backend,
		Trust:            backend,
		Authority:        authority,
	})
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
	command := commandForService(descriptor, "auth-recheck", "2026-12-17T12:05:00Z")
	_, err = ep.Command(ctx, command)
	requireCode(t, err, "COMMAND_DEADLINE_EXPIRED")
	if len(provider.calls) != 0 {
		t.Fatalf("readiness change dispatched provider calls: %v", provider.calls)
	}
}

func TestTypedNilAuthorityErrorFailsClosed(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	ep, err := endpoint.New(endpoint.Options{
		Now:              clock.Now,
		ResourceLinkTime: backend,
		Trust:            backend,
		Authority: authorityFunc(func(context.Context, contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
			var typedNil *contract.StructuredError
			return contract.AuthorizationDecision{}, typedNil
		}),
	})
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
	_, err = ep.Command(ctx, commandForService(descriptor, "auth-typed-nil", "2026-12-17T12:05:00Z"))
	requireCode(t, err, "AUTHORIZATION_UNAVAILABLE")
	if len(provider.calls) != 0 {
		t.Fatalf("typed-nil authority error dispatched provider calls: %v", provider.calls)
	}
}

func TestRegisterServiceCompatibilityAndDeprecation(t *testing.T) {
	ctx := context.Background()
	ep := newServiceEndpoint(t)
	registerAndStart(t, ep)
	descriptor := loadServiceDescriptor(t)
	provider := &mockServiceProvider{}

	incompatibleVersion := descriptor
	incompatibleVersion.ContractVersion = "0.0.9"
	_, err := ep.RegisterService(ctx, incompatibleVersion, provider)
	requireCode(t, err, "UNSUPPORTED_SERVICE_VERSION")

	incompatibleRange := descriptor
	incompatibleRange.Compatibility.MinContractVersion = "0.0.1"
	incompatibleRange.Compatibility.MaxContractVersion = new("0.0.9")
	_, err = ep.RegisterService(ctx, incompatibleRange, provider)
	requireCode(t, err, "UNSUPPORTED_SERVICE_VERSION")

	deprecated := descriptor
	deprecated.Deprecated = true
	deprecated.Deprecation = &contract.ServiceDescriptorDeprecation{
		Reason:               "superseded by v2",
		ReplacementServiceID: new("platform.action.v2"),
	}
	if _, err := ep.RegisterService(ctx, deprecated, provider); err != nil {
		t.Fatalf("RegisterService(deprecated) error = %v", err)
	}
	events, err := ep.Events(ctx)
	if err != nil {
		t.Fatalf("Events() error = %v", err)
	}
	foundDeprecated := false
	for _, event := range events {
		if event.EventType == contract.EventTypeServiceDeprecated && event.Payload["service_id"] == descriptor.ServiceID && event.Payload["reason"] == "superseded by v2" {
			foundDeprecated = true
		}
	}
	if !foundDeprecated {
		t.Fatalf("service_deprecated event missing: %+v", events)
	}

	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	versioned, err := endpoint.New(endpoint.Options{RequiredContractVersion: "0.2.0", Now: clock.Now})
	if err != nil {
		t.Fatalf("endpoint.New(0.2.0) error = %v", err)
	}
	manifest := testManifest()
	manifest.ContractVersion = "0.2.0"
	if _, err := versioned.Register(ctx, manifest); err != nil {
		t.Fatalf("Register(0.2.0) error = %v", err)
	}
	if _, err := versioned.Start(ctx); err != nil {
		t.Fatalf("Start(0.2.0) error = %v", err)
	}
	desc020 := descriptor
	desc020.ContractVersion = "0.2.0"
	desc020.Compatibility = contract.ServiceDescriptorCompatibility{MinContractVersion: "0.2.0", MaxContractVersion: new("0.2.5")}
	if _, err := versioned.RegisterService(ctx, desc020, provider); err != nil {
		t.Fatalf("RegisterService(0.2.0 compatibility) error = %v", err)
	}
}

func TestTypedNilBackendErrorsMapSafely(t *testing.T) {
	ctx := context.Background()
	deps := newTestDeps()
	ep := newTestEndpoint(t, deps)
	registerAndStart(t, ep)
	var typedNil *contract.StructuredError
	deps.backend.err = typedNil
	_, err := ep.Interact(ctx, testkit.NewInteractionRequest("hello"))
	requireCode(t, err, "AGENT_INTERACTION_ERROR")

	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	operating := newOperatingEndpoint(t, backend, clock)
	backend.SetFaults(mock.Faults{Trust: typedNil})
	_, err = operating.TrustEvidence(ctx)
	requireCode(t, err, "TRUST_EVIDENCE_ERROR")
}
