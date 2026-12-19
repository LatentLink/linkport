package endpoint_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/endpoint"
	"github.com/LatentLink/linkport/ports"
)

type recordingContainmentProvider struct {
	contains []contract.ContainmentRequest
	releases []contract.ContainmentRequest
	err      error
}

func (p *recordingContainmentProvider) ContainContainment(_ context.Context, request contract.ContainmentRequest) error {
	p.contains = append(p.contains, request)
	return p.err
}

func (p *recordingContainmentProvider) ReleaseContainment(_ context.Context, request contract.ContainmentRequest) error {
	p.releases = append(p.releases, request)
	return p.err
}

var _ ports.ContainmentProvider = (*recordingContainmentProvider)(nil)

var _ ports.FailureContainmentReleasePort = (*endpoint.Endpoint)(nil)

func TestEndpointContainmentPropagationAndRelease(t *testing.T) {
	deps := newTestDeps()
	provider := &recordingContainmentProvider{}
	opts := deps.options()
	opts.Containment = provider
	ep, err := endpoint.New(opts)
	if err != nil {
		t.Fatalf("endpoint.New() = %v", err)
	}
	registerAndStart(t, ep)

	request := contract.ContainmentRequest{
		RequestID: "contain-p1", Reason: "scope containment", Scope: "agent-scope",
		Provenance: contract.Provenance{Source: "controller"},
	}
	health, err := ep.Contain(context.Background(), request)
	if err != nil || health.State != contract.LifecycleDegraded {
		t.Fatalf("Contain() = %+v, %v", health, err)
	}
	if len(provider.contains) != 1 || provider.contains[0].Scope != "agent-scope" {
		t.Fatalf("provider contains = %+v", provider.contains)
	}
	// Southbound propagation failure surfaces and is audited; latch remains applied.
	provider.err = errors.New("backend containment propagation failed")
	if _, err := ep.Abort(context.Background(), "operator abort"); err == nil {
		t.Fatal("Abort with failing propagation returned nil error")
	}
	if len(provider.contains) != 2 {
		t.Fatalf("Abort did not propagate containment: %+v", provider.contains)
	}
	audits, err := ep.AuditEvents(context.Background())
	if err != nil {
		t.Fatalf("AuditEvents() = %v", err)
	}
	foundFailed := false
	for _, audit := range audits {
		if audit.EventType == contract.AuditEventTypeAbort && audit.Evidence["propagation"] == "failed" {
			foundFailed = true
		}
	}
	if !foundFailed {
		t.Fatalf("propagation failure audit missing: %+v", audits)
	}

	// Abort/Override installs a safety latch that ReleaseContainment must not
	// clear without explicit re-registration/authorization.
	provider.err = nil
	releaseReq := contract.ContainmentRequest{
		RequestID: "release-p1", Reason: "operator release", Scope: "agent-scope",
		Provenance: contract.Provenance{Source: "controller"},
	}
	if _, err := ep.ReleaseContainment(context.Background(), releaseReq); err == nil || !strings.Contains(err.Error(), "SAFETY_LATCH_ACTIVE") {
		t.Fatalf("ReleaseContainment(after abort) = %v, want SAFETY_LATCH_ACTIVE", err)
	}
	if len(provider.releases) != 0 {
		t.Fatalf("provider releases after abort latch = %+v", provider.releases)
	}
	// Containment-only release still propagates and clears effectful latch.
	releaseEp, err := endpoint.New(opts)
	if err != nil {
		t.Fatalf("endpoint.New(release) = %v", err)
	}
	registerAndStart(t, releaseEp)
	provider.err = nil
	if _, err := releaseEp.Contain(context.Background(), request); err != nil {
		t.Fatalf("Contain(release) = %v", err)
	}
	released, err := releaseEp.ReleaseContainment(context.Background(), releaseReq)
	if err != nil || released.State != contract.LifecycleRunning {
		t.Fatalf("ReleaseContainment(containment) = %+v, %v", released, err)
	}
	if len(provider.releases) != 1 || provider.releases[0].RequestID != "release-p1" {
		t.Fatalf("provider releases = %+v", provider.releases)
	}
	// Release failure keeps containment latched.
	ep2, err := endpoint.New(opts)
	if err != nil {
		t.Fatalf("endpoint.New(2) = %v", err)
	}
	registerAndStart(t, ep2)
	provider.err = nil
	if _, err := ep2.Contain(context.Background(), request); err != nil {
		t.Fatalf("Contain(2) = %v", err)
	}
	provider.err = errors.New("backend release failed")
	if _, err := ep2.ReleaseContainment(context.Background(), releaseReq); err == nil {
		t.Fatal("ReleaseContainment with failing provider returned nil error")
	}
	// Latch remains; a later successful containment propagation still works.
	provider.err = nil
	if _, err := ep2.Contain(context.Background(), contract.ContainmentRequest{RequestID: "contain-2", Reason: "again"}); err != nil {
		t.Fatalf("Contain(after failed release) = %v", err)
	}
}

func TestReleaseContainmentPreservesIndependentFallbackState(t *testing.T) {
	deps := newTestDeps()
	provider := &recordingContainmentProvider{}
	opts := deps.options()
	opts.Containment = provider
	ep, err := endpoint.New(opts)
	if err != nil {
		t.Fatalf("endpoint.New() = %v", err)
	}
	registerAndStart(t, ep)
	contain := contract.ContainmentRequest{
		RequestID: "contain-f1", Reason: "scope containment", Scope: "agent-scope",
		Provenance: contract.Provenance{Source: "controller"},
	}
	fallback := contract.FallbackRequest{
		RequestID: "fallback-f1", Reason: "model unsafe", Fallback: "safe-mode",
		Provenance: contract.Provenance{Source: "controller"},
	}
	release := contract.ContainmentRequest{
		RequestID: "release-f1", Reason: "operator release", Scope: "agent-scope",
		Provenance: contract.Provenance{Source: "controller"},
	}
	// Fallback applied after containment must remain degraded after release.
	if _, err := ep.Contain(context.Background(), contain); err != nil {
		t.Fatalf("Contain() = %v", err)
	}
	if _, err := ep.Fallback(context.Background(), fallback); err != nil {
		t.Fatalf("Fallback() = %v", err)
	}
	health, err := ep.ReleaseContainment(context.Background(), release)
	if err != nil {
		t.Fatalf("ReleaseContainment() = %v", err)
	}
	if health.State != contract.LifecycleDegraded || health.Health.Status != contract.HealthDegraded {
		t.Fatalf("ReleaseContainment() health = %+v, want fallback degraded", health)
	}
	if health.Reason == nil || !strings.Contains(*health.Reason, "fallback") {
		t.Fatalf("ReleaseContainment() reason = %v, want fallback reason", health.Reason)
	}
	// Fallback applied before containment also survives release.
	ep2, err := endpoint.New(opts)
	if err != nil {
		t.Fatalf("endpoint.New(2) = %v", err)
	}
	registerAndStart(t, ep2)
	if _, err := ep2.Fallback(context.Background(), fallback); err != nil {
		t.Fatalf("Fallback(2) = %v", err)
	}
	if _, err := ep2.Contain(context.Background(), contain); err != nil {
		t.Fatalf("Contain(2) = %v", err)
	}
	health, err = ep2.ReleaseContainment(context.Background(), release)
	if err != nil {
		t.Fatalf("ReleaseContainment(2) = %v", err)
	}
	if health.State != contract.LifecycleDegraded {
		t.Fatalf("ReleaseContainment(2) health = %+v, want fallback degraded", health)
	}
}
