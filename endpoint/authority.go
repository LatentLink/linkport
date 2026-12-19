package endpoint

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

var (
	_ ports.AuthorityGatePort = (*Endpoint)(nil)
	_ ports.ModePort          = (*Endpoint)(nil)
)

// RequestAuthorization obtains an authorization decision from the external
// authority port, falling back to a matching pre-authorized lease when the
// authority is unavailable, and audits the decision.
func (e *Endpoint) RequestAuthorization(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
	if err := contract.ValidateAuthorizationRequest(request); err != nil {
		return contract.AuthorizationDecision{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			err.Error(),
			request.ServiceID,
			false,
			err,
		)
	}
	e.mu.Lock()
	err := e.requireRegisteredLocked()
	e.mu.Unlock()
	if err != nil {
		return contract.AuthorizationDecision{}, err
	}
	decision, err := e.resolveAuthorization(ctx, request)
	if err != nil {
		e.auditAuthorizationRefusal(ctx, request, err)
		return contract.AuthorizationDecision{}, err
	}
	if err := contract.CheckAuthorizationDecisionAt(decision, e.now()); err != nil {
		validityErr := e.authorizationValidityError(request.ServiceID, err)
		e.auditAuthorizationRefusal(ctx, request, validityErr)
		return contract.AuthorizationDecision{}, validityErr
	}
	if decision.Source == contract.AuthorizationSourcePreAuthorizedLease && !e.serviceAllowsLeases(decision.ServiceID) {
		ce := e.newError(
			contract.ErrorCategoryAuthorizationDenied,
			"AUTHORIZATION_LEASE_NOT_ALLOWED",
			"service descriptor does not allow pre-authorized lease authorization",
			decision.ServiceID,
			false,
			nil,
		)
		e.auditAuthorizationRefusal(ctx, request, ce)
		return contract.AuthorizationDecision{}, ce
	}
	decision = cloneAuthorizationDecision(decision)
	_ = e.recordAuditEvent(ctx, contract.AuditEventTypeAuthorization, "info", map[string]any{
		"authorization_id": decision.AuthorizationID,
		"service_id":       decision.ServiceID,
		"action_class":     decision.ActionClass,
		"scope":            decision.Scope,
		"mode":             decision.Mode,
		"decision":         decision.Decision,
		"source":           decision.Source,
		"correlation_id":   decision.CorrelationID,
		"outcome":          decision.Decision,
	})
	return decision, nil
}

func (e *Endpoint) auditAuthorizationRefusal(ctx context.Context, request contract.AuthorizationRequest, err error) {
	_ = e.recordAuditEvent(ctx, contract.AuditEventTypeAuthorization, "warning", map[string]any{
		"authorization_id": request.AuthorizationID,
		"service_id":       request.ServiceID,
		"action_class":     request.ActionClass,
		"scope":            request.Scope,
		"mode":             request.Mode,
		"correlation_id":   request.CorrelationID,
		"outcome":          "refused",
		"code":             structuredErrorCode(err),
		"error":            err.Error(),
	})
}

func (e *Endpoint) authorizationValidityError(serviceID string, err error) *contract.StructuredError {
	switch {
	case errors.Is(err, contract.ErrAuthorizationExpired):
		return e.newError(contract.ErrorCategoryAuthorizationExpired, "AUTHORIZATION_EXPIRED", err.Error(), serviceID, false, err)
	case errors.Is(err, contract.ErrAuthorizationNotYetValid):
		return e.newError(contract.ErrorCategoryAuthorizationDenied, "AUTHORIZATION_NOT_YET_VALID", err.Error(), serviceID, false, err)
	default:
		return e.newError(contract.ErrorCategoryAuthorizationDenied, "AUTHORIZATION_DENIED", err.Error(), serviceID, false, err)
	}
}

// ProvisionAuthorizationLease accepts a pre-authorized lease decision from an
// external authority for fail-closed/degraded operation (LP-REQ-025,
// LP-REQ-026).
func (e *Endpoint) ProvisionAuthorizationLease(_ context.Context, decision contract.AuthorizationDecision) error {
	if err := contract.ValidateAuthorizationDecision(decision); err != nil {
		return e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			err.Error(),
			decision.ServiceID,
			false,
			err,
		)
	}
	if decision.Source != contract.AuthorizationSourcePreAuthorizedLease {
		return e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			"provisioned authorization lease must have source pre_authorized_lease",
			decision.ServiceID,
			false,
			nil,
		)
	}
	if err := contract.CheckAuthorizationDecisionAt(decision, e.now()); err != nil {
		return e.authorizationValidityError(decision.ServiceID, err)
	}
	e.mu.Lock()
	if err := e.requireRegisteredLocked(); err != nil {
		e.mu.Unlock()
		return err
	}
	if entry, ok := e.services[decision.ServiceID]; ok &&
		entry.descriptor.Authority.LeaseAllowed != nil && !*entry.descriptor.Authority.LeaseAllowed {
		e.mu.Unlock()
		return e.newError(
			contract.ErrorCategoryAuthorizationDenied,
			"AUTHORIZATION_LEASE_NOT_ALLOWED",
			"service descriptor does not allow pre-authorized leases",
			decision.ServiceID,
			false,
			nil,
		)
	}
	e.authorityLeases[decision.AuthorizationID] = cloneAuthorizationDecision(decision)
	e.mu.Unlock()
	return nil
}

// Abort accepts an external abort/human-override hook, moves the endpoint into
// degraded state with an explanatory reason, and audits the hook. Policy
// authority remains external (LP-REQ-026).
func (e *Endpoint) Abort(ctx context.Context, reason string) (contract.LifecycleHealth, error) {
	return e.safetyHook(ctx, "abort", reason)
}

// Override accepts a human-override hook, moves the endpoint into degraded
// state with an explanatory reason, and audits the hook (LP-REQ-026).
func (e *Endpoint) Override(ctx context.Context, reason string) (contract.LifecycleHealth, error) {
	return e.safetyHook(ctx, "override", reason)
}

func (e *Endpoint) safetyHook(ctx context.Context, kind, reason string) (contract.LifecycleHealth, error) {
	if strings.TrimSpace(reason) == "" {
		return contract.LifecycleHealth{}, e.malformed(kind+" reason must not be empty", "safety_hook")
	}
	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, err
	}
	health := contract.LifecycleHealth{
		State:           contract.LifecycleDegraded,
		Reason:          new(kind + ": " + reason),
		Since:           e.now().Format(time.RFC3339),
		Health:          contract.LifecycleHealthHealth{Status: contract.HealthDegraded},
		SchemaVersion:   e.manifest.SchemaVersion,
		ContractVersion: e.manifest.ContractVersion,
		ManifestVersion: new(e.manifest.ManifestVersion),
	}
	if err := contract.ValidateLifecycleHealth(health); err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, e.newError(
			contract.ErrorCategoryBackendError,
			"INVALID_LIFECYCLE_STATE",
			err.Error(),
			"safety_hook",
			false,
			err,
		)
	}
	e.health = health
	e.effectfulBlocked = true
	e.safetyLatched = true
	e.operatorDegraded = true
	provider := e.options.Containment
	manifest := *e.manifest
	e.mu.Unlock()
	propagation := "not_configured"
	var propagationErr error
	if provider != nil {
		req := contract.ContainmentRequest{RequestID: "safety-" + kind, Reason: kind + ": " + reason, Provenance: contract.Provenance{Source: "operator"}}
		if err := provider.ContainContainment(ctx, req); err != nil {
			propagation = "failed"
			propagationErr = e.mapBackendError("safety_hook", "CONTAINMENT_PROPAGATION_ERROR", err)
		} else {
			propagation = "succeeded"
		}
	}
	_ = manifest
	eventType := contract.AuditEventTypeAbort
	if kind == "override" {
		eventType = contract.AuditEventTypeOverride
	}
	if err := e.recordAuditEvent(ctx, eventType, "warning", map[string]any{
		"hook":              kind,
		"reason":            reason,
		"outcome":           "degraded",
		"effectful_blocked": true,
		"actor":             "operator",
		"propagation":       propagation,
	}); err != nil {
		return contract.LifecycleHealth{}, err
	}
	if propagationErr != nil {
		return contract.LifecycleHealth{}, propagationErr
	}
	return cloneHealth(health), nil
}

// TransitionMode enforces explicit mode transitions between simulation,
// rehearsal, shadow, and live. Same-mode, mismatched-from, unsupported, and
// unauthorized live transitions are refused; every transition is audited
// (LP-REQ-027).
func (e *Endpoint) TransitionMode(ctx context.Context, request contract.ModeTransition) (contract.ModeTransition, error) {
	correlationID := ""
	if request.CorrelationID != nil {
		correlationID = strings.TrimSpace(*request.CorrelationID)
	}
	if err := contract.ValidateModeTransition(request); err != nil {
		ce := e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			err.Error(),
			"",
			false,
			err,
		)
		e.auditModeTransitionRefusal(ctx, request, correlationID, ce)
		return contract.ModeTransition{}, ce
	}
	e.resolveProviderTimebaseID(ctx)
	if correlationID == "" {
		correlationID = fmt.Sprintf("mode-corr-%d", e.authSeq.Add(1))
	}

	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		e.auditModeTransitionRefusal(ctx, request, correlationID, err)
		return contract.ModeTransition{}, err
	}
	currentMode := e.session.Mode
	if request.FromMode != currentMode {
		ce := e.newError(
			contract.ErrorCategoryNotSupported,
			"INVALID_MODE_TRANSITION",
			fmt.Sprintf("transition from_mode %q does not match current mode %q", request.FromMode, currentMode),
			"",
			false,
			nil,
		)
		e.mu.Unlock()
		e.auditModeTransitionRefusal(ctx, request, correlationID, ce)
		return contract.ModeTransition{}, ce
	}
	if !slices.Contains(e.manifest.SupportedModes, request.ToMode) {
		ce := e.newError(
			contract.ErrorCategoryCapabilityUnavailable,
			"UNSUPPORTED_MODE",
			fmt.Sprintf("mode %q is not supported by the manifest", request.ToMode),
			"",
			false,
			nil,
		)
		e.mu.Unlock()
		e.auditModeTransitionRefusal(ctx, request, correlationID, ce)
		return contract.ModeTransition{}, ce
	}
	if request.ToMode == contract.ModeLive && e.effectfulBlocked {
		ce := e.effectfulBlockedError(e.manifest.AdaptorID)
		e.mu.Unlock()
		e.auditModeTransitionRefusal(ctx, request, correlationID, ce)
		return contract.ModeTransition{}, ce
	}
	adaptorID := e.manifest.AdaptorID
	schemaVersion := e.manifest.SchemaVersion
	contractVersion := e.manifest.ContractVersion
	e.mu.Unlock()

	var decision contract.AuthorizationDecision
	var authorizationID string
	var authorizationSource string
	if request.ToMode == contract.ModeLive {
		authorizationRequest := contract.AuthorizationRequest{
			SchemaVersion:   schemaVersion,
			ContractVersion: contractVersion,
			AuthorizationID: *request.AuthorizationRef,
			Subject:         adaptorID,
			ServiceID:       adaptorID,
			ActionClass:     "mode_transition",
			Scope:           contract.ModeLive,
			ConstraintsRef:  []string{},
			Mode:            contract.ModeLive,
			CorrelationID:   correlationID,
		}
		resolved, err := e.requireAuthorization(ctx, authorizationRequest)
		if err != nil {
			e.auditModeTransitionRefusal(ctx, request, correlationID, err)
			return contract.ModeTransition{}, err
		}
		decision = resolved
		authorizationID = decision.AuthorizationID
		authorizationSource = decision.Source
	}

	e.mu.Lock()
	// Re-check lifecycle, latch, current mode, and live authorization validity
	// after the external authority call so a concurrent stop, abort/override/
	// containment, mode change, or lease expiry cannot be bypassed.
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		e.auditModeTransitionRefusal(ctx, request, correlationID, err)
		return contract.ModeTransition{}, err
	}
	if request.ToMode == contract.ModeLive && e.effectfulBlocked {
		ce := e.effectfulBlockedError(adaptorID)
		e.mu.Unlock()
		e.auditModeTransitionRefusal(ctx, request, correlationID, ce)
		return contract.ModeTransition{}, ce
	}
	if e.session.Mode != request.FromMode {
		ce := e.newError(
			contract.ErrorCategoryNotSupported,
			"INVALID_MODE_TRANSITION",
			fmt.Sprintf("current mode changed before transition to %q", request.ToMode),
			"",
			false,
			nil,
		)
		e.mu.Unlock()
		e.auditModeTransitionRefusal(ctx, request, correlationID, ce)
		return contract.ModeTransition{}, ce
	}
	if request.ToMode == contract.ModeLive {
		if err := contract.CheckAuthorizationDecisionAt(decision, e.now()); err != nil {
			ce := e.authorizationValidityError(adaptorID, err)
			e.mu.Unlock()
			e.auditModeTransitionRefusal(ctx, request, correlationID, ce)
			return contract.ModeTransition{}, ce
		}
	}
	e.session.Mode = request.ToMode
	payload := map[string]any{
		"from_mode":      request.FromMode,
		"to_mode":        request.ToMode,
		"reason":         request.Reason,
		"correlation_id": correlationID,
		"outcome":        "succeeded",
	}
	if authorizationID != "" {
		payload["authorization_id"] = authorizationID
		payload["authorization_source"] = authorizationSource
	}
	event, audit, err := e.appendAuditEventLocked(contract.AuditEventTypeModeTransition, "info", payload)
	if err != nil {
		e.mu.Unlock()
		return contract.ModeTransition{}, err
	}
	e.appendAuditLocked(audit)
	updated := request
	updated.AuditRef = new(audit.AuditID)
	updated.CorrelationID = new(correlationID)
	e.mu.Unlock()

	if err := e.dispatchEvent(ctx, event); err != nil {
		return contract.ModeTransition{}, err
	}
	return updated, nil
}

func (e *Endpoint) auditModeTransitionRefusal(ctx context.Context, request contract.ModeTransition, correlationID string, err error) {
	_ = e.recordAuditEvent(ctx, contract.AuditEventTypeModeTransition, "warning", map[string]any{
		"from_mode":      request.FromMode,
		"to_mode":        request.ToMode,
		"reason":         request.Reason,
		"correlation_id": correlationID,
		"outcome":        "refused",
		"code":           structuredErrorCode(err),
		"error":          err.Error(),
	})
}

func (e *Endpoint) requireAuthorization(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
	decision, err := e.resolveAuthorization(ctx, request)
	if err != nil {
		e.auditAuthorizationRefusal(ctx, request, err)
		return contract.AuthorizationDecision{}, err
	}
	if err := contract.CheckAuthorizationDecisionAt(decision, e.now()); err != nil {
		validityErr := e.authorizationValidityError(request.ServiceID, err)
		e.auditAuthorizationRefusal(ctx, request, validityErr)
		return contract.AuthorizationDecision{}, validityErr
	}
	_ = e.recordAuditEvent(ctx, contract.AuditEventTypeAuthorization, "info", map[string]any{
		"authorization_id": decision.AuthorizationID,
		"service_id":       decision.ServiceID,
		"action_class":     decision.ActionClass,
		"scope":            decision.Scope,
		"mode":             decision.Mode,
		"decision":         decision.Decision,
		"source":           decision.Source,
		"correlation_id":   decision.CorrelationID,
		"outcome":          decision.Decision,
	})
	return decision, nil
}

// authorityUnavailableError reports whether an AuthorityPort error represents
// an unreachable/failed authority rather than an explicit structured
// authorization denial. Explicit denials/expirations/requirements and malformed
// structured errors never fall back to a lease; authorization_unknown and
// non-authorization categories are treated as authority-unavailable.
func authorityUnavailableError(err error) bool {
	var structured *contract.StructuredError
	if errors.As(err, &structured) && structured != nil {
		switch structured.Envelope.Category {
		case contract.ErrorCategoryAuthorizationDenied,
			contract.ErrorCategoryAuthorizationExpired,
			contract.ErrorCategoryAuthorizationRequired,
			"":
			return false
		default:
			return true
		}
	}
	return true
}

// serviceAllowsLeases acquires e.mu; callers must not already hold the lock.
func (e *Endpoint) serviceAllowsLeases(serviceID string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	entry, ok := e.services[serviceID]
	if !ok {
		return true
	}
	return entry.descriptor.Authority.LeaseAllowed == nil || *entry.descriptor.Authority.LeaseAllowed
}

func (e *Endpoint) resolveAuthorization(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
	authority := e.options.Authority
	var authorityErr error
	if !isNilInterface(authority) {
		decision, err := authority.Authorize(ctx, request)
		if err != nil {
			if !authorityUnavailableError(err) {
				return contract.AuthorizationDecision{}, err
			}
			authorityErr = err
		} else {
			if err := contract.ValidateAuthorizationDecision(decision); err != nil {
				return contract.AuthorizationDecision{}, e.newError(
					contract.ErrorCategoryAuthorizationUnknown,
					"INVALID_AUTHORIZATION_DECISION",
					err.Error(),
					request.ServiceID,
					false,
					err,
				)
			}
			if decision.AuthorizationID != request.AuthorizationID || !decisionMatchesRequest(decision, request, false) {
				return contract.AuthorizationDecision{}, e.newError(
					contract.ErrorCategoryAuthorizationUnknown,
					"INVALID_AUTHORIZATION_DECISION",
					"authorization decision does not match request identifiers/scope",
					request.ServiceID,
					false,
					nil,
				)
			}
			return cloneAuthorizationDecision(decision), nil
		}
	}

	lease, foundLease, err := e.matchLease(request)
	if err != nil {
		return contract.AuthorizationDecision{}, err
	}
	if foundLease {
		return lease, nil
	}
	if authorityErr != nil {
		return contract.AuthorizationDecision{}, e.newError(
			contract.ErrorCategoryAuthorizationUnknown,
			"AUTHORIZATION_UNAVAILABLE",
			fmt.Sprintf("authority unavailable and no valid lease exists: %v", authorityErr),
			request.ServiceID,
			true,
			authorityErr,
		)
	}
	return contract.AuthorizationDecision{}, e.newError(
		contract.ErrorCategoryAuthorizationUnknown,
		"AUTHORIZATION_UNAVAILABLE",
		"no authority decision or valid pre-authorized lease is available",
		request.ServiceID,
		false,
		nil,
	)
}

func (e *Endpoint) matchLease(request contract.AuthorizationRequest) (contract.AuthorizationDecision, bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	lease, ok := e.authorityLeases[request.AuthorizationID]
	if !ok {
		return contract.AuthorizationDecision{}, false, nil
	}
	if !leaseMatchesRequest(lease, request) {
		return contract.AuthorizationDecision{}, false, e.newError(
			contract.ErrorCategoryAuthorizationUnknown,
			"AUTHORIZATION_INVALID",
			"matching lease does not cover the requested subject, scope, mode, or constraints",
			request.ServiceID,
			false,
			nil,
		)
	}
	if err := contract.CheckAuthorizationDecisionAt(lease, e.now()); err != nil {
		return contract.AuthorizationDecision{}, false, e.authorizationValidityError(request.ServiceID, err)
	}
	return cloneAuthorizationDecision(lease), true, nil
}

func leaseMatchesRequest(lease contract.AuthorizationDecision, request contract.AuthorizationRequest) bool {
	return decisionMatchesRequest(lease, request, true)
}

func decisionMatchesRequest(decision contract.AuthorizationDecision, request contract.AuthorizationRequest, requireConstraints bool) bool {
	if decision.Subject != request.Subject ||
		decision.ServiceID != request.ServiceID ||
		decision.ActionClass != request.ActionClass ||
		decision.Scope != request.Scope ||
		decision.Mode != request.Mode {
		return false
	}
	if requireConstraints {
		for _, constraint := range request.ConstraintsRef {
			if !slices.Contains(decision.ConstraintsRef, constraint) {
				return false
			}
		}
	}
	return true
}

func cloneAuthorizationDecision(d contract.AuthorizationDecision) contract.AuthorizationDecision {
	d.ConstraintsRef = slices.Clone(d.ConstraintsRef)
	d.PolicyRef = clonePtr(d.PolicyRef)
	d.Reason = clonePtr(d.Reason)
	d.Validity.ValidFrom = clonePtr(d.Validity.ValidFrom)
	return d
}
