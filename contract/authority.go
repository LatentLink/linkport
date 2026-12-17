package contract

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Sentinel errors returned by authorization validity checks so callers can map
// expired and not-yet-valid decisions without matching error strings.
var (
	ErrAuthorizationNotYetValid = errors.New("authorization is not yet valid")
	ErrAuthorizationExpired     = errors.New("authorization expired")
)

var authorizationDecisions = map[string]struct{}{
	AuthorizationDecisionGranted: {},
	AuthorizationDecisionDenied:  {},
	AuthorizationDecisionExpired: {},
	AuthorizationDecisionUnknown: {},
}

var authorizationSources = map[string]struct{}{
	AuthorizationSourceLiveAuthority:      {},
	AuthorizationSourcePreAuthorizedLease: {},
}

// ValidateAuthorizationRequest validates an authorization request.
func ValidateAuthorizationRequest(r AuthorizationRequest) error {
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
		{"authorization_id", r.AuthorizationID},
		{"subject", r.Subject},
		{"service_id", r.ServiceID},
		{"action_class", r.ActionClass},
		{"scope", r.Scope},
		{"correlation_id", r.CorrelationID},
	} {
		appendErr(validateRequired(field.name, field.value))
	}
	appendErr(validateEnum("mode", r.Mode, executionModes))
	appendErr(validateStringList("constraints_ref", r.ConstraintsRef, false))
	appendErr(validateOptional("policy_ref", r.PolicyRef))
	appendErr(validateVersionFields(r.SchemaVersion, r.ContractVersion, nil))
	return errors.Join(errs...)
}

// ValidateAuthorizationDecision validates an authorization decision.
func ValidateAuthorizationDecision(d AuthorizationDecision) error {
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
		{"authorization_id", d.AuthorizationID},
		{"subject", d.Subject},
		{"service_id", d.ServiceID},
		{"action_class", d.ActionClass},
		{"scope", d.Scope},
		{"correlation_id", d.CorrelationID},
		{"valid_until", d.Validity.ValidUntil},
	} {
		appendErr(validateRequired(field.name, field.value))
	}
	appendErr(validateEnum("mode", d.Mode, executionModes))
	appendErr(validateEnum("decision", d.Decision, authorizationDecisions))
	appendErr(validateEnum("source", d.Source, authorizationSources))
	appendErr(validateStringList("constraints_ref", d.ConstraintsRef, false))
	appendErr(validateOptional("policy_ref", d.PolicyRef))
	appendErr(validateOptional("reason", d.Reason))
	appendErr(validateVersionFields(d.SchemaVersion, d.ContractVersion, nil))
	appendErr(validateTimestamp("validity.valid_until", d.Validity.ValidUntil))
	if d.Validity.ValidFrom != nil {
		appendErr(validateTimestamp("validity.valid_from", *d.Validity.ValidFrom))
	}
	if d.Validity.ValidFrom != nil && strings.TrimSpace(*d.Validity.ValidFrom) != "" && strings.TrimSpace(d.Validity.ValidUntil) != "" {
		from, fromErr := time.Parse(time.RFC3339, *d.Validity.ValidFrom)
		until, untilErr := time.Parse(time.RFC3339, d.Validity.ValidUntil)
		if fromErr == nil && untilErr == nil && until.Before(from) {
			appendErr(errors.New("validity.valid_until must not be before validity.valid_from"))
		}
	}
	if d.Source == AuthorizationSourcePreAuthorizedLease && d.Decision != AuthorizationDecisionGranted {
		appendErr(errors.New("pre_authorized_lease decisions must be granted"))
	}
	return errors.Join(errs...)
}

// CheckAuthorizationDecisionAt verifies that a decision is structurally valid,
// granted, and within its validity window at the supplied time.
func CheckAuthorizationDecisionAt(d AuthorizationDecision, at time.Time) error {
	if err := ValidateAuthorizationDecision(d); err != nil {
		return err
	}
	if d.Decision == AuthorizationDecisionExpired {
		return fmt.Errorf("%w: authority decision is expired", ErrAuthorizationExpired)
	}
	if d.Decision != AuthorizationDecisionGranted {
		return fmt.Errorf("authorization decision is %q, want granted", d.Decision)
	}
	if d.Validity.ValidFrom != nil && strings.TrimSpace(*d.Validity.ValidFrom) != "" {
		from, err := time.Parse(time.RFC3339, *d.Validity.ValidFrom)
		if err != nil {
			return fmt.Errorf("validity.valid_from: %w", err)
		}
		if at.Before(from) {
			return fmt.Errorf("%w before %s", ErrAuthorizationNotYetValid, *d.Validity.ValidFrom)
		}
	}
	until, err := time.Parse(time.RFC3339, d.Validity.ValidUntil)
	if err != nil {
		return fmt.Errorf("validity.valid_until: %w", err)
	}
	if !at.Before(until) {
		return fmt.Errorf("%w at %s", ErrAuthorizationExpired, d.Validity.ValidUntil)
	}
	return nil
}

// ValidateModeTransition validates a mode transition request.
func ValidateModeTransition(t ModeTransition) error {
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
		{"from_mode", t.FromMode},
		{"to_mode", t.ToMode},
		{"reason", t.Reason},
		{"timestamp", t.Timestamp},
	} {
		appendErr(validateRequired(field.name, field.value))
	}
	appendErr(validateEnum("from_mode", t.FromMode, executionModes))
	appendErr(validateEnum("to_mode", t.ToMode, executionModes))
	if t.FromMode != "" && t.FromMode == t.ToMode {
		appendErr(errors.New("mode transition must change mode"))
	}
	appendErr(validateTimestamp("timestamp", t.Timestamp))
	appendErr(validateOptional("authorization_ref", t.AuthorizationRef))
	appendErr(validateOptional("audit_ref", t.AuditRef))
	appendErr(validateOptional("correlation_id", t.CorrelationID))
	appendErr(validateVersionFields(t.SchemaVersion, t.ContractVersion, nil))
	if t.ToMode == ModeLive && (t.AuthorizationRef == nil || strings.TrimSpace(*t.AuthorizationRef) == "") {
		appendErr(errors.New("transition to live requires authorization_ref"))
	}
	return errors.Join(errs...)
}
