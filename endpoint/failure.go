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
	contract.SignalTypeUncertainty: {},
	contract.SignalTypeConflict:    {},
}

// EmitFailureSignal validates and emits one structured failure/compromise/
// uncertainty/conflict telemetry event (LP-REQ-008, LP-REQ-010).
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
	event := e.appendEventLocked("containment", "warning", map[string]any{
		"request_id":        request.RequestID,
		"reason":            request.Reason,
		"scope":             request.Scope,
		"effectful_blocked": true,
	})
	auditEvent, audit, err := e.appendAuditEventLocked(contract.AuditEventTypeContainment, "warning", map[string]any{
		"request_id":        request.RequestID,
		"reason":            request.Reason,
		"scope":             request.Scope,
		"effectful_blocked": true,
		"outcome":           "degraded",
		"actor":             requestActor(request.Provenance, "operator"),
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
	e.operatorDegraded = true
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
