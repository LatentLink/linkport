package contract

import (
	"math"
	"strings"
	"testing"
)

func validResourceBudget() ResourceBudget {
	return ResourceBudget{
		SchemaVersion:   DefaultSchemaVersion,
		ContractVersion: DefaultContractVersion,
		ResourceID:      "resource://platform/compute",
		Kind:            ResourceKindCompute,
		Budget:          100,
		Usage:           42.5,
		Unit:            new("percent"),
		Priority:        new("high"),
		UpdatedAt:       "2026-12-17T12:00:00Z",
	}
}

func validLinkState() LinkState {
	return LinkState{
		SchemaVersion:    DefaultSchemaVersion,
		ContractVersion:  DefaultContractVersion,
		LinkState:        LinkStateIntermittent,
		ContactWindowRef: new("link://contact/window-01"),
		StoreForward:     true,
		OfflineCapable:   new(true),
		UpdatedAt:        new("2026-12-17T12:00:00Z"),
	}
}

func validTimebase() Timebase {
	return Timebase{
		SchemaVersion:   DefaultSchemaVersion,
		ContractVersion: DefaultContractVersion,
		TimebaseID:      DefaultTimebaseID,
		Monotonic:       true,
		Timestamp:       "2026-12-17T12:00:00Z",
		Freshness:       new("5s"),
		ValidityWindow:  new("60s"),
	}
}

func validTrustEvidence() TrustEvidence {
	return TrustEvidence{
		SchemaVersion:    DefaultSchemaVersion,
		ContractVersion:  DefaultContractVersion,
		EvidenceID:       "trust://evidence/001",
		IdentityRef:      "identity://platform/17",
		AttestationRef:   new("attestation://platform/17"),
		CredentialStatus: CredentialStatusValid,
		Quarantined:      false,
		Provenance: TrustEvidenceProvenance{
			Source:     "trust-provider",
			Version:    new("1.0.0"),
			Confidence: new(0.95),
		},
	}
}

func validAuditEvent() AuditEvent {
	return AuditEvent{
		SchemaVersion:   DefaultSchemaVersion,
		ContractVersion: DefaultContractVersion,
		AuditID:         "audit-001",
		EventType:       "audit_authorization",
		Actor:           "agent-001",
		EndpointID:      "adaptor-001",
		ServiceID:       new("platform.action.move"),
		CorrelationID:   "correlation-001",
		OperationID:     new("operation-001"),
		Mode:            ModeSimulation,
		Visibility:      VisibilityEvaluator,
		Provenance: AuditEventProvenance{
			Source:     "adaptor-001",
			Version:    new("1.0.0"),
			Confidence: new(1.0),
		},
		Timebase:  DefaultTimebaseID,
		Timestamp: "2026-12-17T12:00:00Z",
		Outcome:   "granted",
		Evidence:  map[string]any{"authorization_id": "auth-001"},
	}
}

func TestResourceTimeLinkAndTrustAuditValidation(t *testing.T) {
	if err := ValidateResourceBudget(validResourceBudget()); err != nil {
		t.Fatalf("valid resource budget rejected: %v", err)
	}
	if err := ValidateLinkState(validLinkState()); err != nil {
		t.Fatalf("valid link state rejected: %v", err)
	}
	if err := ValidateTimebase(validTimebase()); err != nil {
		t.Fatalf("valid timebase rejected: %v", err)
	}
	if err := ValidateTrustEvidence(validTrustEvidence()); err != nil {
		t.Fatalf("valid trust evidence rejected: %v", err)
	}
	if err := ValidateAuditEvent(validAuditEvent()); err != nil {
		t.Fatalf("valid audit event rejected: %v", err)
	}

	badResource := validResourceBudget()
	badResource.Kind = "magic"
	badResource.Usage = -1
	if err := ValidateResourceBudget(badResource); err == nil || !strings.Contains(err.Error(), "kind") {
		t.Fatalf("invalid resource budget error = %v", err)
	}

	badLink := validLinkState()
	badLink.LinkState = "teleporting"
	badLink.UpdatedAt = new("not-a-time")
	if err := ValidateLinkState(badLink); err == nil || !strings.Contains(err.Error(), "link_state") {
		t.Fatalf("invalid link state error = %v", err)
	}
	emptyLinkTime := validLinkState()
	emptyLinkTime.UpdatedAt = new("")
	if err := ValidateLinkState(emptyLinkTime); err == nil || !strings.Contains(err.Error(), "updated_at") {
		t.Fatalf("empty link updated_at error = %v", err)
	}

	nanResource := validResourceBudget()
	nanResource.Budget = math.NaN()
	if err := ValidateResourceBudget(nanResource); err == nil || !strings.Contains(err.Error(), "finite") {
		t.Fatalf("NaN resource budget error = %v", err)
	}

	zeroTimebase := validTimebase()
	zeroTimebase.Freshness = new("0s")
	if err := ValidateTimebase(zeroTimebase); err != nil {
		t.Fatalf("zero freshness fixture rejected: %v", err)
	}
	signedTimebase := validTimebase()
	signedTimebase.Freshness = new("+5s")
	if err := ValidateTimebase(signedTimebase); err == nil || !strings.Contains(err.Error(), "grammar") {
		t.Fatalf("signed freshness should match schema duration grammar: %v", err)
	}
	badTimebase := validTimebase()
	badTimebase.TimebaseID = ""
	badTimebase.Freshness = new("soon")
	if err := ValidateTimebase(badTimebase); err == nil || !strings.Contains(err.Error(), "freshness") {
		t.Fatalf("invalid timebase error = %v", err)
	}

	badTrust := validTrustEvidence()
	badTrust.CredentialStatus = CredentialStatusRevoked
	if err := ValidateTrustEvidence(badTrust); err == nil || !strings.Contains(err.Error(), "revocation_ref") {
		t.Fatalf("revoked trust without revocation_ref error = %v", err)
	}
	badTrust.RevocationRef = new("revocation://list/17")
	badTrust.CredentialStatus = "stolen"
	if err := ValidateTrustEvidence(badTrust); err == nil || !strings.Contains(err.Error(), "credential_status") {
		t.Fatalf("invalid credential status error = %v", err)
	}

	badAudit := validAuditEvent()
	badAudit.CorrelationID = ""
	badAudit.Visibility = "public"
	badAudit.Evidence = nil
	err := ValidateAuditEvent(badAudit)
	if err == nil || !strings.Contains(err.Error(), "correlation_id") || !strings.Contains(err.Error(), "visibility") {
		t.Fatalf("invalid audit event error = %v", err)
	}
}

func TestDegradedLinkStateClassification(t *testing.T) {
	for _, state := range []string{LinkStateDegraded, LinkStatePartitioned, LinkStateOffline} {
		if !IsDegradedLinkState(state) {
			t.Fatalf("IsDegradedLinkState(%q) = false, want true", state)
		}
	}
	for _, state := range []string{LinkStateConnected, LinkStateIntermittent, "unknown"} {
		if IsDegradedLinkState(state) {
			t.Fatalf("IsDegradedLinkState(%q) = true, want false", state)
		}
	}
}

func TestDescriptorTimingAndResourceCostValidation(t *testing.T) {
	valid := validServiceDescriptor()
	valid.Timing.LatencyBudget = new("500ms")
	valid.Timing.ValidityWindow = new("2m")
	valid.Resources.Cost["bandwidth"] = float64(2)
	if err := ValidateServiceDescriptor(valid); err != nil {
		t.Fatalf("valid descriptor with timing/resource metadata rejected: %v", err)
	}

	badTiming := validServiceDescriptor()
	badTiming.Timing.Deadline = new("eventually")
	if err := ValidateServiceDescriptor(badTiming); err == nil || !strings.Contains(err.Error(), "timing.deadline") {
		t.Fatalf("invalid timing deadline error = %v", err)
	}

	badCost := validServiceDescriptor()
	badCost.Resources.Cost = map[string]any{"energy": "lots"}
	if err := ValidateServiceDescriptor(badCost); err == nil || !strings.Contains(err.Error(), "resources.cost") {
		t.Fatalf("invalid resource cost error = %v", err)
	}
}
