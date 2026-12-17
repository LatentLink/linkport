package contract

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

var resourceKinds = map[string]struct{}{
	ResourceKindCompute:   {},
	ResourceKindEnergy:    {},
	ResourceKindFuel:      {},
	ResourceKindThermal:   {},
	ResourceKindStorage:   {},
	ResourceKindBandwidth: {},
	ResourceKindOther:     {},
}

var linkStates = map[string]struct{}{
	LinkStateConnected:    {},
	LinkStateIntermittent: {},
	LinkStateDegraded:     {},
	LinkStatePartitioned:  {},
	LinkStateOffline:      {},
}

var credentialStatuses = map[string]struct{}{
	CredentialStatusValid:   {},
	CredentialStatusExpired: {},
	CredentialStatusRevoked: {},
	CredentialStatusUnknown: {},
}

// IsDegradedLinkState reports whether a link state implies degraded or offline
// operation requiring degraded health reporting (LP-REQ-028).
func IsDegradedLinkState(state string) bool {
	switch state {
	case LinkStateDegraded, LinkStatePartitioned, LinkStateOffline:
		return true
	default:
		return false
	}
}

// ValidateResourceBudget validates resource budget/usage semantics beyond JSON
// Schema (LP-REQ-028).
func ValidateResourceBudget(r ResourceBudget) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	appendErr(validateRequired("resource_id", r.ResourceID))
	appendErr(validateEnum("kind", r.Kind, resourceKinds))
	appendErr(validateOptional("unit", r.Unit))
	appendErr(validateOptional("priority", r.Priority))
	appendErr(validateTimestamp("updated_at", r.UpdatedAt))
	if math.IsNaN(r.Budget) || math.IsInf(r.Budget, 0) || r.Budget < 0 {
		appendErr(fmt.Errorf("budget %v must be a finite non-negative number", r.Budget))
	}
	if math.IsNaN(r.Usage) || math.IsInf(r.Usage, 0) || r.Usage < 0 {
		appendErr(fmt.Errorf("usage %v must be a finite non-negative number", r.Usage))
	}
	appendErr(validateVersionFields(r.SchemaVersion, r.ContractVersion, nil))
	return errors.Join(errs...)
}

// ValidateLinkState validates link/connectivity state semantics (LP-REQ-028).
func ValidateLinkState(l LinkState) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	appendErr(validateEnum("link_state", l.LinkState, linkStates))
	appendErr(validateOptional("contact_window_ref", l.ContactWindowRef))
	if l.UpdatedAt != nil {
		appendErr(validateTimestamp("updated_at", *l.UpdatedAt))
	}
	appendErr(validateVersionFields(l.SchemaVersion, l.ContractVersion, nil))
	return errors.Join(errs...)
}

// ValidateTimebase validates explicit timebase, freshness, and validity-window
// metadata (LP-REQ-028).
func ValidateTimebase(t Timebase) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	appendErr(validateRequired("timebase_id", t.TimebaseID))
	appendErr(validateTimestamp("timestamp", t.Timestamp))
	if t.Freshness != nil {
		appendErr(validateDuration("freshness", *t.Freshness))
	}
	if t.ValidityWindow != nil {
		appendErr(validateDuration("validity_window", *t.ValidityWindow))
	}
	appendErr(validateVersionFields(t.SchemaVersion, t.ContractVersion, nil))
	return errors.Join(errs...)
}

// ValidateTrustEvidence validates trust/identity evidence and credential
// status semantics (LP-REQ-029).
func ValidateTrustEvidence(e TrustEvidence) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	appendErr(validateRequired("evidence_id", e.EvidenceID))
	appendErr(validateRequired("identity_ref", e.IdentityRef))
	appendErr(validateOptional("attestation_ref", e.AttestationRef))
	appendErr(validateEnum("credential_status", e.CredentialStatus, credentialStatuses))
	appendErr(validateOptional("revocation_ref", e.RevocationRef))
	if e.CredentialStatus == CredentialStatusRevoked && (e.RevocationRef == nil || strings.TrimSpace(*e.RevocationRef) == "") {
		appendErr(errors.New("revoked credential_status requires revocation_ref"))
	}
	appendErr(validateProvenance(e.Provenance.Source, e.Provenance.Version, e.Provenance.ContextRef, e.Provenance.Confidence))
	appendErr(validateVersionFields(e.SchemaVersion, e.ContractVersion, nil))
	return errors.Join(errs...)
}

// ValidateAuditEvent validates structured audit/replay evidence semantics
// (LP-REQ-034).
func ValidateAuditEvent(a AuditEvent) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{"audit_id", a.AuditID},
		{"event_type", a.EventType},
		{"actor", a.Actor},
		{"endpoint_id", a.EndpointID},
		{"correlation_id", a.CorrelationID},
		{"timebase", a.Timebase},
		{"outcome", a.Outcome},
	} {
		appendErr(validateRequired(field.name, field.value))
	}
	appendErr(validateOptional("service_id", a.ServiceID))
	appendErr(validateOptional("operation_id", a.OperationID))
	appendErr(validateEnum("mode", a.Mode, executionModes))
	appendErr(validateEnum("visibility", a.Visibility, visibilities))
	appendErr(validateProvenance(a.Provenance.Source, a.Provenance.Version, a.Provenance.ContextRef, a.Provenance.Confidence))
	appendErr(validateTimestamp("timestamp", a.Timestamp))
	if a.Evidence == nil {
		appendErr(errors.New("evidence must be an object"))
	}
	appendErr(validateVersionFields(a.SchemaVersion, a.ContractVersion, nil))
	return errors.Join(errs...)
}
