package endpoint

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/LatentLink/linkport/contract"
)

var failureSignalTypes = map[string]struct{}{
	contract.SignalTypeFailure:     {},
	contract.SignalTypeCompromise:  {},
	contract.SignalTypeRogue:       {},
	contract.SignalTypeUncertainty: {},
	contract.SignalTypeConflict:    {},
}

// EmitFailureSignal validates and emits one structured failure/compromise/
// rogue(label-only)/uncertainty/conflict telemetry event (LP-REQ-008, LP-REQ-010).
func (e *Endpoint) EmitFailureSignal(ctx context.Context, signal contract.FailureSignal) error {
	switch {
	case strings.TrimSpace(signal.SignalID) == "":
		return e.malformed("signal_id must not be empty", "failure_signal")
	case strings.TrimSpace(signal.Message) == "":
		return e.malformed("message must not be empty", "failure_signal")
	}
	if _, ok := failureSignalTypes[signal.SignalType]; !ok {
		return e.malformed(fmt.Sprintf("signal_type %q is not valid", signal.SignalType), "failure_signal")
	}

	e.mu.Lock()
	if err := e.requireRegisteredLocked(); err != nil {
		e.mu.Unlock()
		return err
	}
	manifest := *e.manifest
	enrichProvenance(&signal.Provenance, manifest)
	payload := map[string]any{
		"signal_id":   signal.SignalID,
		"signal_type": signal.SignalType,
		"message":     signal.Message,
	}
	if len(signal.Details) > 0 {
		payload["details"] = maps.Clone(signal.Details)
	}
	severity := "error"
	if signal.SignalType == contract.SignalTypeUncertainty || signal.SignalType == contract.SignalTypeConflict {
		severity = "warning"
	}
	event := e.appendEventLocked(signal.SignalType, severity, payload)
	e.mu.Unlock()
	return e.dispatchEvent(ctx, event)
}

// Contain accepts a containment/quarantine request, moves the adaptor to
// degraded state with the request reason, and reports resulting state
// (LP-REQ-009, LP-REQ-022).
func (e *Endpoint) Contain(ctx context.Context, request contract.ContainmentRequest) (contract.LifecycleHealth, error) {
	if strings.TrimSpace(request.Reason) == "" {
		return contract.LifecycleHealth{}, e.malformed("containment reason must not be empty", "containment")
	}
	e.resolveProviderTimebaseID(ctx)

	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, err
	}
	health := contract.LifecycleHealth{
		State:           contract.LifecycleDegraded,
		Reason:          new(request.Reason),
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
			"containment",
			false,
			err,
		)
	}
	e.health = health
	e.effectfulBlocked = true
	e.operatorDegraded = true
	provider := e.options.Containment
	e.mu.Unlock()

	propagation := "not_configured"
	var propagationErr error
	if provider != nil {
		if err := provider.ContainContainment(ctx, request); err != nil {
			propagation = "failed"
			propagationErr = e.mapBackendError("containment", "CONTAINMENT_PROPAGATION_ERROR", err)
		} else {
			propagation = "succeeded"
		}
	}

	e.mu.Lock()
	eventPayload := map[string]any{
		"request_id":        request.RequestID,
		"reason":            request.Reason,
		"scope":             request.Scope,
		"effectful_blocked": true,
		"propagation":       propagation,
	}
	event := e.appendEventLocked("containment", "warning", eventPayload)
	auditPayload := map[string]any{
		"request_id":        request.RequestID,
		"reason":            request.Reason,
		"scope":             request.Scope,
		"effectful_blocked": true,
		"outcome":           "degraded",
		"actor":             requestActor(request.Provenance, "operator"),
		"propagation":       propagation,
	}
	auditEvent, audit, err := e.appendAuditEventLocked(contract.AuditEventTypeContainment, "warning", auditPayload)
	if err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, err
	}
	e.appendAuditLocked(audit)
	e.mu.Unlock()

	var dispatchErr error
	if err := e.dispatchEvent(ctx, event); err != nil {
		dispatchErr = errors.Join(dispatchErr, err)
	}
	if err := e.dispatchEvent(ctx, auditEvent); err != nil {
		dispatchErr = errors.Join(dispatchErr, err)
	}
	if propagationErr != nil {
		dispatchErr = errors.Join(dispatchErr, propagationErr)
	}
	if dispatchErr != nil {
		return contract.LifecycleHealth{}, dispatchErr
	}
	return cloneHealth(health), nil
}

// ReleaseContainment clears reversible endpoint containment/operator-degraded
// latches without deregistering services/leases, optionally propagates release
// southbound, preserves link/trust degraded sources, and audits the distinct
// release event. Optional/backward-compatible northbound operation (IF-18).
func (e *Endpoint) ReleaseContainment(ctx context.Context, request contract.ContainmentRequest) (contract.LifecycleHealth, error) {
	if strings.TrimSpace(request.Reason) == "" {
		return contract.LifecycleHealth{}, e.malformed("containment release reason must not be empty", "containment_release")
	}
	e.resolveProviderTimebaseID(ctx)
	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, err
	}
	if e.safetyLatched {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, e.newError(contract.ErrorCategoryNotSupported, "SAFETY_LATCH_ACTIVE", "abort/override safety latch requires re-registration", "containment_release", false, nil)
	}
	provider := e.options.Containment
	scope := strings.TrimSpace(request.Scope)
	manifest := *e.manifest
	e.mu.Unlock()

	if provider != nil {
		if err := provider.ReleaseContainment(ctx, request); err != nil {
			ce := e.mapBackendError("containment_release", "CONTAINMENT_RELEASE_PROPAGATION_ERROR", err)
			_ = e.recordAuditEvent(ctx, contract.AuditEventTypeContainment, "warning", map[string]any{
				"request_id":  request.RequestID,
				"reason":      request.Reason,
				"scope":       scope,
				"outcome":     "release_failed",
				"actor":       requestActor(request.Provenance, "operator"),
				"propagation": "failed",
			})
			return contract.LifecycleHealth{}, ce
		}
	}

	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, err
	}
	wasBlocked := e.effectfulBlocked
	previousReason := e.health.Reason
	e.effectfulBlocked = false
	if wasBlocked {
		e.operatorDegraded = e.fallbackDegraded
	}
	state := contract.LifecycleRunning
	healthStatus := contract.HealthOK
	reasonPtr := (*string)(nil)
	if e.operatorDegraded {
		state = contract.LifecycleDegraded
		healthStatus = contract.HealthDegraded
		switch {
		case e.fallbackDegraded && strings.TrimSpace(e.fallbackReason) != "":
			reasonPtr = new(e.fallbackReason)
		case previousReason != nil && strings.TrimSpace(*previousReason) != "":
			reasonPtr = previousReason
		default:
			reasonPtr = new("operator degraded")
		}
	}
	if len(e.degradedSources) > 0 {
		keys := make([]string, 0, len(e.degradedSources))
		for key := range e.degradedSources {
			keys = append(keys, key)
		}
		// deterministic degraded reason summary
		for i := 1; i < len(keys); i++ {
			for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
				keys[j], keys[j-1] = keys[j-1], keys[j]
			}
		}
		parts := make([]string, 0, len(keys))
		for _, key := range keys {
			parts = append(parts, key+": "+e.degradedSources[key])
		}
		state = contract.LifecycleDegraded
		healthStatus = contract.HealthDegraded
		summary := "degraded: " + strings.Join(parts, "; ")
		reasonPtr = &summary
	}
	health := contract.LifecycleHealth{
		State:           state,
		Reason:          reasonPtr,
		Since:           e.now().Format(time.RFC3339),
		Health:          contract.LifecycleHealthHealth{Status: healthStatus},
		SchemaVersion:   manifest.SchemaVersion,
		ContractVersion: manifest.ContractVersion,
		ManifestVersion: new(manifest.ManifestVersion),
	}
	if err := contract.ValidateLifecycleHealth(health); err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, e.newError(contract.ErrorCategoryBackendError, "INVALID_LIFECYCLE_STATE", err.Error(), "containment_release", false, err)
	}
	e.health = health
	propagation := "not_configured"
	if provider != nil {
		propagation = "succeeded"
	}
	event := e.appendEventLocked("containment_released", "info", map[string]any{
		"request_id": request.RequestID, "reason": request.Reason, "scope": scope, "propagation": propagation,
	})
	auditEvent, audit, err := e.appendAuditEventLocked(contract.AuditEventTypeContainment, "info", map[string]any{
		"request_id": request.RequestID, "reason": request.Reason, "scope": scope,
		"effectful_blocked": false, "outcome": "released",
		"actor": requestActor(request.Provenance, "operator"), "propagation": propagation,
	})
	if err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, err
	}
	e.appendAuditLocked(audit)
	e.mu.Unlock()

	var dispatchErr error
	if err := e.dispatchEvent(ctx, event); err != nil {
		dispatchErr = errors.Join(dispatchErr, err)
	}
	if err := e.dispatchEvent(ctx, auditEvent); err != nil {
		dispatchErr = errors.Join(dispatchErr, err)
	}
	if dispatchErr != nil {
		return contract.LifecycleHealth{}, dispatchErr
	}
	return cloneHealth(health), nil
}

// Fallback accepts a fallback command, moves the adaptor to degraded state
// with the fallback reason, and reports resulting state (LP-REQ-009,
// LP-REQ-022).
func (e *Endpoint) Fallback(ctx context.Context, request contract.FallbackRequest) (contract.LifecycleHealth, error) {
	if strings.TrimSpace(request.Reason) == "" {
		return contract.LifecycleHealth{}, e.malformed("fallback reason must not be empty", "fallback")
	}
	e.resolveProviderTimebaseID(ctx)

	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, err
	}
	reason := "fallback: " + request.Reason
	if request.Fallback != "" {
		reason = fmt.Sprintf("fallback %s: %s", request.Fallback, request.Reason)
	}
	health := contract.LifecycleHealth{
		State:           contract.LifecycleDegraded,
		Reason:          new(reason),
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
			"fallback",
			false,
			err,
		)
	}
	e.health = health
	e.effectfulBlocked = true
	e.operatorDegraded = true
	e.fallbackDegraded = true
	e.fallbackReason = reason
	event := e.appendEventLocked("fallback", "warning", map[string]any{
		"request_id": request.RequestID,
		"reason":     request.Reason,
		"fallback":   request.Fallback,
	})
	auditEvent, audit, err := e.appendAuditEventLocked(contract.AuditEventTypeFallback, "warning", map[string]any{
		"request_id": request.RequestID,
		"reason":     request.Reason,
		"fallback":   request.Fallback,
		"outcome":    "degraded",
		"actor":      requestActor(request.Provenance, "operator"),
	})
	if err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, err
	}
	e.appendAuditLocked(audit)
	e.mu.Unlock()

	var dispatchErr error
	if err := e.dispatchEvent(ctx, event); err != nil {
		dispatchErr = errors.Join(dispatchErr, err)
	}
	if err := e.dispatchEvent(ctx, auditEvent); err != nil {
		dispatchErr = errors.Join(dispatchErr, err)
	}
	if dispatchErr != nil {
		return contract.LifecycleHealth{}, dispatchErr
	}
	return cloneHealth(health), nil
}

func requestActor(provenance contract.Provenance, fallback string) string {
	if strings.TrimSpace(provenance.Source) != "" {
		return provenance.Source
	}
	return fallback
}

// Events returns a copy of the structured telemetry events emitted so far
// (LP-REQ-010).
func (e *Endpoint) Events(_ context.Context) ([]contract.EventEnvelope, error) {
	e.mu.Lock()
	events := make([]contract.EventEnvelope, len(e.events))
	for i := range e.events {
		events[i] = cloneEvent(e.events[i])
	}
	e.mu.Unlock()
	return events, nil
}
