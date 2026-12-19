package endpoint_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/mock"
	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/endpoint"
	"github.com/LatentLink/linkport/testkit"
)

func newOperatingEndpoint(t *testing.T, backend *mock.Backend, clock *testkit.Clock) *endpoint.Endpoint {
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
	return ep
}

func TestOperatingEnvelopeDefaultsAndProviderReports(t *testing.T) {
	ctx := context.Background()
	t.Run("defaults without provider", func(t *testing.T) {
		ep := newTestEndpoint(t, newTestDeps())
		registerAndStart(t, ep)
		budgets, err := ep.ResourceBudgets(ctx)
		if err != nil || len(budgets) != 0 {
			t.Fatalf("ResourceBudgets() = %+v, err = %v", budgets, err)
		}
		link, err := ep.LinkState(ctx)
		if err != nil || link.LinkState != contract.LinkStateConnected {
			t.Fatalf("LinkState() = %+v, err = %v", link, err)
		}
		timebase, err := ep.Timebase(ctx)
		if err != nil || timebase.TimebaseID != contract.DefaultTimebaseID || timebase.Timestamp == "" {
			t.Fatalf("Timebase() = %+v, err = %v", timebase, err)
		}
		if timebase.Monotonic || timebase.Freshness != nil || timebase.ValidityWindow != nil {
			t.Fatalf("default timebase fabricates unverified constraints: %+v", timebase)
		}
		evidence, err := ep.TrustEvidence(ctx)
		if err != nil || evidence.CredentialStatus != contract.CredentialStatusUnknown {
			t.Fatalf("TrustEvidence() = %+v, err = %v", evidence, err)
		}
	})

	t.Run("provider reports and validation errors", func(t *testing.T) {
		clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
		backend := mock.New(mock.Config{Now: clock.Now})
		ep := newOperatingEndpoint(t, backend, clock)

		budgets, err := ep.ResourceBudgets(ctx)
		if err != nil || len(budgets) != 1 || budgets[0].Kind != contract.ResourceKindCompute {
			t.Fatalf("ResourceBudgets() = %+v, err = %v", budgets, err)
		}
		backend.SetResourceBudgets([]contract.ResourceBudget{{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			ResourceID:      "resource://bad",
			Kind:            contract.ResourceKindEnergy,
			Budget:          10,
			Usage:           -1,
			UpdatedAt:       "2026-12-17T12:00:00Z",
		}})
		_, err = ep.ResourceBudgets(ctx)
		requireCode(t, err, "INVALID_RESOURCE_BUDGET")

		backend.SetFaults(mock.Faults{Resource: errors.New("resource unavailable")})
		_, err = ep.ResourceBudgets(ctx)
		requireCode(t, err, "RESOURCE_BUDGET_ERROR")
		backend.SetFaults(mock.Faults{Link: errors.New("link provider unavailable")})
		_, err = ep.LinkState(ctx)
		requireCode(t, err, "LINK_STATE_ERROR")
		backend.SetFaults(mock.Faults{Trust: errors.New("trust provider unavailable")})
		_, err = ep.TrustEvidence(ctx)
		requireCode(t, err, "TRUST_EVIDENCE_ERROR")
	})

	t.Run("degraded and offline link reporting", func(t *testing.T) {
		clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
		backend := mock.New(mock.Config{Now: clock.Now})
		ep := newOperatingEndpoint(t, backend, clock)

		state := contract.LinkState{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			LinkState:       contract.LinkStateOffline,
			StoreForward:    true,
			OfflineCapable:  new(true),
		}
		backend.SetLinkState(state)
		got, err := ep.LinkState(ctx)
		if err != nil || got.LinkState != contract.LinkStateOffline {
			t.Fatalf("LinkState() = %+v, err = %v", got, err)
		}
		health, err := ep.Health(ctx)
		if err != nil || health.State != contract.LifecycleDegraded || health.Reason == nil || *health.Reason != "link: offline" {
			t.Fatalf("Health() after offline link = %+v, err = %v", health, err)
		}
		events, err := ep.Events(ctx)
		if err != nil {
			t.Fatalf("Events() error = %v", err)
		}
		foundOffline := false
		for _, event := range events {
			if event.EventType == "link_state" && event.Payload["link_state"] == contract.LinkStateOffline && event.Payload["outcome"] == "degraded" {
				foundOffline = true
			}
		}
		if !foundOffline {
			t.Fatalf("offline link state event missing: %+v", events)
		}

		state.LinkState = contract.LinkStateConnected
		backend.SetLinkState(state)
		if _, err := ep.LinkState(ctx); err != nil {
			t.Fatalf("LinkState(recovered) error = %v", err)
		}
		health, err = ep.Health(ctx)
		if err != nil || health.State != contract.LifecycleRunning {
			t.Fatalf("Health() after link recovery = %+v, err = %v", health, err)
		}
	})

	t.Run("trust revocation and quarantine reporting", func(t *testing.T) {
		clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
		backend := mock.New(mock.Config{Now: clock.Now})
		ep := newOperatingEndpoint(t, backend, clock)

		revoked := contract.TrustEvidence{
			SchemaVersion:    contract.DefaultSchemaVersion,
			ContractVersion:  contract.DefaultContractVersion,
			EvidenceID:       "trust://evidence/revoked",
			IdentityRef:      "identity://platform/17",
			CredentialStatus: contract.CredentialStatusRevoked,
			Quarantined:      true,
			Provenance: contract.TrustEvidenceProvenance{
				Source:  "trust-provider",
				Version: new("1.0.0"),
			},
		}
		backend.SetTrustEvidence(revoked)
		_, err := ep.TrustEvidence(ctx)
		requireCode(t, err, "INVALID_TRUST_EVIDENCE")
		health, err := ep.Health(ctx)
		if err != nil || health.State != contract.LifecycleDegraded || health.Reason == nil || *health.Reason != "trust: quarantined" {
			t.Fatalf("Health() after invalid revoked trust = %+v, err = %v", health, err)
		}
		revoked.RevocationRef = new("revocation://list/17")
		backend.SetTrustEvidence(revoked)
		evidence, err := ep.TrustEvidence(ctx)
		if err != nil || evidence.CredentialStatus != contract.CredentialStatusRevoked {
			t.Fatalf("TrustEvidence() = %+v, err = %v", evidence, err)
		}
		health, err = ep.Health(ctx)
		if err != nil || health.State != contract.LifecycleDegraded || health.Reason == nil || *health.Reason != "trust: quarantined" {
			t.Fatalf("Health() after revoked trust = %+v, err = %v", health, err)
		}
		events, err := ep.Events(ctx)
		if err != nil {
			t.Fatalf("Events() error = %v", err)
		}
		foundTrust := false
		for _, event := range events {
			if event.EventType == "trust_evidence" && event.Payload["credential_status"] == contract.CredentialStatusRevoked {
				foundTrust = true
			}
		}
		if !foundTrust {
			t.Fatalf("trust evidence event missing: %+v", events)
		}
	})

	t.Run("invalid link state fails closed", func(t *testing.T) {
		clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
		backend := mock.New(mock.Config{Now: clock.Now})
		ep := newOperatingEndpoint(t, backend, clock)
		backend.SetLinkState(contract.LinkState{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			LinkState:       "bogus",
			StoreForward:    false,
		})
		_, err := ep.LinkState(ctx)
		requireCode(t, err, "INVALID_LINK_STATE")
		health, err := ep.Health(ctx)
		if err != nil || health.State != contract.LifecycleDegraded || health.Reason == nil || *health.Reason != "link: invalid" {
			t.Fatalf("Health() after invalid link state = %+v, err = %v", health, err)
		}
	})
}

func TestOperationalDegradationAggregationAndOperatorMasking(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	ep := newOperatingEndpoint(t, backend, clock)

	offline := contract.LinkState{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		LinkState:       contract.LinkStateOffline,
		StoreForward:    true,
	}
	backend.SetLinkState(offline)
	if _, err := ep.LinkState(ctx); err != nil {
		t.Fatalf("LinkState(offline) error = %v", err)
	}
	health, err := ep.Health(ctx)
	if err != nil || health.Reason == nil || *health.Reason != "link: offline" {
		t.Fatalf("Health() = %+v, err = %v", health, err)
	}
	events, err := ep.Events(ctx)
	if err != nil {
		t.Fatalf("Events() error = %v", err)
	}
	linkEvents := 0
	for _, event := range events {
		if event.EventType == contract.EventTypeLinkState {
			linkEvents++
		}
	}
	if _, err := ep.LinkState(ctx); err != nil {
		t.Fatalf("LinkState(repeat) error = %v", err)
	}
	eventsAfterRepeat, err := ep.Events(ctx)
	if err != nil {
		t.Fatalf("Events() second error = %v", err)
	}
	linkEventsAfterRepeat := 0
	for _, event := range eventsAfterRepeat {
		if event.EventType == contract.EventTypeLinkState {
			linkEventsAfterRepeat++
		}
	}
	if linkEventsAfterRepeat != linkEvents {
		t.Fatalf("repeated degraded link poll emitted events: %d -> %d", linkEvents, linkEventsAfterRepeat)
	}

	revoked := contract.TrustEvidence{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		EvidenceID:       "trust://evidence/revoked",
		IdentityRef:      "identity://platform/17",
		CredentialStatus: contract.CredentialStatusRevoked,
		RevocationRef:    new("revocation://list/17"),
		Quarantined:      false,
		Provenance:       contract.TrustEvidenceProvenance{Source: "trust-provider"},
	}
	backend.SetTrustEvidence(revoked)
	if _, err := ep.TrustEvidence(ctx); err != nil {
		t.Fatalf("TrustEvidence(revoked) error = %v", err)
	}
	health, err = ep.Health(ctx)
	if err != nil || health.Reason == nil || *health.Reason != "link: offline; trust: revoked" {
		t.Fatalf("Health() aggregated = %+v, err = %v", health, err)
	}

	offline.LinkState = contract.LinkStateConnected
	backend.SetLinkState(offline)
	if _, err := ep.LinkState(ctx); err != nil {
		t.Fatalf("LinkState(connected) error = %v", err)
	}
	health, err = ep.Health(ctx)
	if err != nil || health.State != contract.LifecycleDegraded || health.Reason == nil || *health.Reason != "trust: revoked" {
		t.Fatalf("Health() after link recovery = %+v, err = %v", health, err)
	}

	backend.SetTrustEvidence(contract.TrustEvidence{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		EvidenceID:       "trust://evidence/valid",
		IdentityRef:      "identity://platform/17",
		CredentialStatus: contract.CredentialStatusValid,
		Provenance:       contract.TrustEvidenceProvenance{Source: "trust-provider"},
	})
	if _, err := ep.TrustEvidence(ctx); err != nil {
		t.Fatalf("TrustEvidence(valid) error = %v", err)
	}
	health, err = ep.Health(ctx)
	if err != nil || health.State != contract.LifecycleRunning {
		t.Fatalf("Health() recovered = %+v, err = %v", health, err)
	}

	if _, err := ep.Contain(ctx, contract.ContainmentRequest{
		RequestID:  "contain-mask",
		Reason:     "link: suspected compromise",
		Scope:      "agent",
		Provenance: contract.Provenance{Source: "operator-ui"},
	}); err != nil {
		t.Fatalf("Contain() error = %v", err)
	}
	backend.SetLinkState(offline)
	if _, err := ep.LinkState(ctx); err != nil {
		t.Fatalf("LinkState(offline during containment) error = %v", err)
	}
	offline.LinkState = contract.LinkStateConnected
	backend.SetLinkState(offline)
	if _, err := ep.LinkState(ctx); err != nil {
		t.Fatalf("LinkState(connected during containment) error = %v", err)
	}
	health, err = ep.Health(ctx)
	if err != nil || health.State != contract.LifecycleDegraded || health.Reason == nil || *health.Reason != "link: suspected compromise" {
		t.Fatalf("containment degradation was cleared by link recovery: %+v, err = %v", health, err)
	}
}

func TestAuditRecordedDespiteTelemetrySinkFailure(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	sink := &stubEventSink{}
	ep, err := endpoint.New(endpoint.Options{Now: clock.Now, EventSink: sink})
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
	sink.err = errors.New("sink down")
	if _, err := ep.Contain(ctx, contract.ContainmentRequest{
		RequestID:  "contain-sink",
		Reason:     "quarantine",
		Scope:      "agent",
		Provenance: contract.Provenance{Source: "operator-ui"},
	}); err != nil {
		t.Fatalf("Contain(sink down) = %v, want best-effort success", err)
	}
	if ep.EventSinkFailures() == 0 {
		t.Fatal("EventSinkFailures() = 0, want counted sink failure")
	}
	auditEvents, err := ep.AuditEvents(ctx)
	if err != nil {
		t.Fatalf("AuditEvents() error = %v", err)
	}
	foundContain := false
	for _, audit := range auditEvents {
		if audit.EventType == contract.AuditEventTypeContainment {
			foundContain = true
			if audit.Actor != "operator-ui" {
				t.Fatalf("containment audit actor = %q, want %q", audit.Actor, "operator-ui")
			}
		}
	}
	if !foundContain {
		t.Fatalf("containment audit event missing after sink failure: %+v", auditEvents)
	}
	sink.err = nil
	if _, err := ep.Fallback(ctx, contract.FallbackRequest{
		RequestID:  "fallback-sink",
		Reason:     "primary unavailable",
		Fallback:   "safe_mode",
		Provenance: contract.Provenance{Source: "operator-ui"},
	}); err != nil {
		t.Fatalf("Fallback() error = %v", err)
	}
	auditEvents, err = ep.AuditEvents(ctx)
	if err != nil {
		t.Fatalf("AuditEvents() second error = %v", err)
	}
	foundFallback := false
	for _, audit := range auditEvents {
		if audit.EventType == contract.AuditEventTypeFallback && audit.Actor == "operator-ui" {
			foundFallback = true
		}
	}
	if !foundFallback {
		t.Fatalf("fallback audit event missing: %+v", auditEvents)
	}
}

func TestOperationalPollsRespectLifecycleAndResetOnRestart(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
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
	if _, err := ep.Register(ctx, manifest); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	offline := contract.LinkState{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		LinkState:       contract.LinkStateOffline,
		StoreForward:    true,
	}
	backend.SetLinkState(offline)
	if _, err := ep.LinkState(ctx); err != nil {
		t.Fatalf("LinkState(before start) error = %v", err)
	}
	health, err := ep.Health(ctx)
	if err != nil || health.State != contract.LifecycleRegistered {
		t.Fatalf("poll before Start changed lifecycle: %+v, err = %v", health, err)
	}

	if _, err := ep.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if _, err := ep.LinkState(ctx); err != nil {
		t.Fatalf("LinkState(after start) error = %v", err)
	}
	health, err = ep.Health(ctx)
	if err != nil || health.State != contract.LifecycleDegraded {
		t.Fatalf("offline link after Start did not degrade: %+v, err = %v", health, err)
	}

	if _, err := ep.Stop(ctx); err != nil {
		t.Fatalf("Stop() error = %v", err)
	}
	offline.LinkState = contract.LinkStateConnected
	backend.SetLinkState(offline)
	if _, err := ep.LinkState(ctx); err != nil {
		t.Fatalf("LinkState(after stop) error = %v", err)
	}
	health, err = ep.Health(ctx)
	if err != nil || health.State != contract.LifecycleStopped {
		t.Fatalf("poll after Stop resurrected lifecycle: %+v, err = %v", health, err)
	}

	if _, err := ep.Start(ctx); err != nil {
		t.Fatalf("Start() after Stop error = %v", err)
	}
	if _, err := ep.Contain(ctx, contract.ContainmentRequest{
		RequestID:  "contain-restart",
		Reason:     "quarantine",
		Scope:      "agent",
		Provenance: contract.Provenance{Source: "operator-ui"},
	}); err != nil {
		t.Fatalf("Contain() error = %v", err)
	}
	if _, err := ep.Stop(ctx); err != nil {
		t.Fatalf("Stop() after Contain error = %v", err)
	}
	if _, err := ep.Start(ctx); err != nil {
		t.Fatalf("Start() after Contain/Stop error = %v", err)
	}
	offline.LinkState = contract.LinkStateOffline
	backend.SetLinkState(offline)
	if _, err := ep.LinkState(ctx); err != nil {
		t.Fatalf("LinkState(offline after restart) error = %v", err)
	}
	health, err = ep.Health(ctx)
	if err != nil || health.State != contract.LifecycleDegraded || health.Reason == nil || *health.Reason != "link: offline" {
		t.Fatalf("operational degradation reporting stuck after restart: %+v, err = %v", health, err)
	}
}

func TestAuditEventRecordingAndReplayLog(t *testing.T) {
	ctx := context.Background()
	clock := testkit.NewClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	backend := mock.New(mock.Config{Now: clock.Now})
	ep := newOperatingEndpoint(t, backend, clock)
	backend.SetTimebase(contract.Timebase{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		TimebaseID:      "gps-utc",
		Monotonic:       true,
		Timestamp:       "2026-12-17T12:00:00Z",
	})

	if _, err := ep.Override(ctx, "audit test"); err != nil {
		t.Fatalf("Override() error = %v", err)
	}
	if _, err := ep.Fallback(ctx, contract.FallbackRequest{
		RequestID:  "fallback-audit",
		Reason:     "primary unavailable",
		Fallback:   "safe_mode",
		Provenance: contract.Provenance{Source: "test-operator"},
	}); err != nil {
		t.Fatalf("Fallback() error = %v", err)
	}

	auditEvents, err := ep.AuditEvents(ctx)
	if err != nil {
		t.Fatalf("AuditEvents() error = %v", err)
	}
	if len(auditEvents) < 2 {
		t.Fatalf("AuditEvents() len = %d, want at least 2", len(auditEvents))
	}
	types := make([]string, 0, len(auditEvents))
	for _, audit := range auditEvents {
		if err := contract.ValidateAuditEvent(audit); err != nil {
			t.Fatalf("audit event %s invalid: %v", audit.EventType, err)
		}
		if audit.CorrelationID == "" || audit.Timebase != "gps-utc" || audit.Visibility != contract.VisibilityEvaluator {
			t.Fatalf("audit event missing correlation/timebase/visibility: %+v", audit)
		}
		if audit.EventType == contract.AuditEventTypeOverride && audit.Actor != "operator" {
			t.Fatalf("override audit actor = %q, want operator", audit.Actor)
		}
		if audit.EventType == contract.AuditEventTypeFallback && audit.Actor != "test-operator" {
			t.Fatalf("fallback audit actor = %q, want test-operator", audit.Actor)
		}
		if audit.Provenance.Source == "" || audit.Timestamp == "" || audit.Outcome == "" {
			t.Fatalf("audit event missing provenance/timestamp/outcome: %+v", audit)
		}
		types = append(types, audit.EventType)
	}
	for _, want := range []string{"audit_override", "audit_fallback"} {
		if !slices.Contains(types, want) {
			t.Fatalf("audit log missing %q: %v", want, types)
		}
	}

	telemetry, err := ep.Events(ctx)
	if err != nil {
		t.Fatalf("Events() error = %v", err)
	}
	for _, event := range telemetry {
		if event.EventType != "audit_override" && event.EventType != "audit_fallback" {
			continue
		}
		if event.CorrelationID == nil || *event.CorrelationID == "" {
			t.Fatalf("audit telemetry event %s missing correlation_id", event.EventType)
		}
		if event.Timebase == nil || *event.Timebase != "gps-utc" {
			t.Fatalf("audit telemetry event %s timebase = %v, want gps-utc", event.EventType, event.Timebase)
		}
		if event.Visibility != contract.VisibilityEvaluator {
			t.Fatalf("audit telemetry event %s visibility = %q", event.EventType, event.Visibility)
		}
		if event.Provenance.Source == "" {
			t.Fatalf("audit telemetry event %s missing provenance", event.EventType)
		}
	}

	// Returned audit events must be isolated from internal storage.
	if auditEvents[0].Evidence == nil {
		auditEvents[0].Evidence = map[string]any{}
	}
	auditEvents[0].Evidence["tampered"] = true
	again, err := ep.AuditEvents(ctx)
	if err != nil {
		t.Fatalf("AuditEvents() second error = %v", err)
	}
	if _, ok := again[0].Evidence["tampered"]; ok {
		t.Fatal("audit evidence mutation leaked into endpoint storage")
	}
}
