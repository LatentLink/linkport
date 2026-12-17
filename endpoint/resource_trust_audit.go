package endpoint

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

var (
	_ ports.ResourceLinkTimePort = (*Endpoint)(nil)
	_ ports.TrustIdentityPort    = (*Endpoint)(nil)
	_ ports.AuditPort            = (*Endpoint)(nil)
)

// ResourceBudgets returns validated resource budget/usage reports from the
// configured provider, or an empty list when none is configured (LP-REQ-028).
func (e *Endpoint) ResourceBudgets(ctx context.Context) ([]contract.ResourceBudget, error) {
	e.mu.Lock()
	if err := e.requireRegisteredLocked(); err != nil {
		e.mu.Unlock()
		return nil, err
	}
	manifest := *e.manifest
	provider := e.options.ResourceLinkTime
	now := e.now().Format(time.RFC3339)
	e.mu.Unlock()

	if isNilInterface(provider) {
		return []contract.ResourceBudget{}, nil
	}
	budgets, err := provider.ResourceBudgets(ctx)
	if err != nil {
		return nil, e.mapBackendError("resource", "RESOURCE_BUDGET_ERROR", err)
	}
	cloned := make([]contract.ResourceBudget, len(budgets))
	overBudget := make([]string, 0)
	for i := range budgets {
		budget := cloneResourceBudget(budgets[i])
		if budget.SchemaVersion == "" {
			budget.SchemaVersion = manifest.SchemaVersion
		}
		if budget.ContractVersion == "" {
			budget.ContractVersion = manifest.ContractVersion
		}
		if budget.UpdatedAt == "" {
			budget.UpdatedAt = now
		}
		if err := contract.ValidateResourceBudget(budget); err != nil {
			invalidPayload := map[string]any{"resource_id": budget.ResourceID, "error": err.Error()}
			reportErr := e.reportOperationalState(ctx, "resource", true, "invalid", contract.EventTypeResourceBudget, "error", invalidPayload)
			invalidErr := e.newError(contract.ErrorCategoryBackendError, "INVALID_RESOURCE_BUDGET", err.Error(), "resource", false, err)
			if reportErr != nil {
				return nil, errors.Join(invalidErr, reportErr)
			}
			return nil, invalidErr
		}
		if budget.Usage > budget.Budget {
			overBudget = append(overBudget, budget.ResourceID)
		}
		cloned[i] = budget
	}
	slices.Sort(overBudget)
	degraded := len(overBudget) > 0
	stateLabel := "within_budget"
	if degraded {
		stateLabel = "over_budget: " + strings.Join(overBudget, ", ")
	}
	if err := e.reportOperationalState(ctx, "resource", degraded, stateLabel, contract.EventTypeResourceBudget, "warning", map[string]any{
		"over_budget_resource_ids": overBudget,
		"budget_count":             len(cloned),
	}); err != nil {
		return nil, err
	}
	return cloned, nil
}

// LinkState returns the current link/connectivity state and reports degraded,
// partitioned, or offline operation through endpoint health and telemetry
// (LP-REQ-028).
func (e *Endpoint) LinkState(ctx context.Context) (contract.LinkState, error) {
	e.mu.Lock()
	if err := e.requireRegisteredLocked(); err != nil {
		e.mu.Unlock()
		return contract.LinkState{}, err
	}
	manifest := *e.manifest
	provider := e.options.ResourceLinkTime
	now := e.now().Format(time.RFC3339)
	e.mu.Unlock()

	var state contract.LinkState
	if isNilInterface(provider) {
		state = contract.LinkState{
			SchemaVersion:   manifest.SchemaVersion,
			ContractVersion: manifest.ContractVersion,
			LinkState:       contract.LinkStateConnected,
			StoreForward:    false,
			UpdatedAt:       new(now),
		}
	} else {
		value, err := provider.LinkState(ctx)
		if err != nil {
			return contract.LinkState{}, e.mapBackendError("link", "LINK_STATE_ERROR", err)
		}
		state = value
		if state.SchemaVersion == "" {
			state.SchemaVersion = manifest.SchemaVersion
		}
		if state.ContractVersion == "" {
			state.ContractVersion = manifest.ContractVersion
		}
		if state.UpdatedAt == nil {
			state.UpdatedAt = new(now)
		}
	}
	payload := map[string]any{
		"link_state":    state.LinkState,
		"store_forward": state.StoreForward,
	}
	if state.ContactWindowRef != nil {
		payload["contact_window_ref"] = *state.ContactWindowRef
	}
	if state.OfflineCapable != nil {
		payload["offline_capable"] = *state.OfflineCapable
	}
	if err := contract.ValidateLinkState(state); err != nil {
		invalidPayload := cloneAnyMap(payload)
		invalidPayload["error"] = err.Error()
		reportErr := e.reportOperationalState(ctx, "link", true, "invalid", contract.EventTypeLinkState, "error", invalidPayload)
		invalidErr := e.newError(contract.ErrorCategoryBackendError, "INVALID_LINK_STATE", err.Error(), "link", false, err)
		if reportErr != nil {
			return contract.LinkState{}, errors.Join(invalidErr, reportErr)
		}
		return contract.LinkState{}, invalidErr
	}
	degraded := contract.IsDegradedLinkState(state.LinkState)
	severity := "warning"
	if state.LinkState == contract.LinkStateOffline || state.LinkState == contract.LinkStatePartitioned {
		severity = "error"
	}
	if err := e.reportOperationalState(ctx, "link", degraded, state.LinkState, contract.EventTypeLinkState, severity, payload); err != nil {
		return contract.LinkState{}, err
	}
	return cloneLinkState(state), nil
}

// Timebase returns the endpoint's explicit timebase and timestamp report
// (LP-REQ-028).
func (e *Endpoint) Timebase(ctx context.Context) (contract.Timebase, error) {
	e.mu.Lock()
	if err := e.requireRegisteredLocked(); err != nil {
		e.mu.Unlock()
		return contract.Timebase{}, err
	}
	manifest := *e.manifest
	provider := e.options.ResourceLinkTime
	now := e.now().Format(time.RFC3339)
	e.mu.Unlock()

	if isNilInterface(provider) {
		return contract.Timebase{
			SchemaVersion:   manifest.SchemaVersion,
			ContractVersion: manifest.ContractVersion,
			TimebaseID:      contract.DefaultTimebaseID,
			Monotonic:       false,
			Timestamp:       now,
		}, nil
	}
	timebase, err := provider.Timebase(ctx)
	if err != nil {
		return contract.Timebase{}, e.mapBackendError("timebase", "TIMEBASE_ERROR", err)
	}
	if timebase.SchemaVersion == "" {
		timebase.SchemaVersion = manifest.SchemaVersion
	}
	if timebase.ContractVersion == "" {
		timebase.ContractVersion = manifest.ContractVersion
	}
	if err := contract.ValidateTimebase(timebase); err != nil {
		return contract.Timebase{}, e.newError(contract.ErrorCategoryBackendError, "INVALID_TIMEBASE", err.Error(), "timebase", false, err)
	}
	e.mu.Lock()
	if e.manifest != nil {
		e.timebaseID = timebase.TimebaseID
		e.timebaseResolved = true
	}
	e.mu.Unlock()
	return cloneTimebase(timebase), nil
}

// resolveProviderTimebaseID resolves and caches the provider's explicit
// timebase identifier before audit recording so early audit events do not
// claim a default timebase when a provider defines another one.
func (e *Endpoint) resolveProviderTimebaseID(ctx context.Context) {
	e.mu.Lock()
	provider := e.options.ResourceLinkTime
	need := !isNilInterface(provider) && e.manifest != nil && !e.timebaseResolved
	e.mu.Unlock()
	if !need {
		return
	}
	timebase, err := provider.Timebase(ctx)
	if err != nil || strings.TrimSpace(timebase.TimebaseID) == "" {
		return
	}
	e.mu.Lock()
	if e.manifest != nil {
		e.timebaseID = timebase.TimebaseID
		e.timebaseResolved = true
	}
	e.mu.Unlock()
}

// TrustEvidence returns trust/identity evidence and reports revoked, expired,
// or quarantined state through endpoint health and telemetry (LP-REQ-029).
func (e *Endpoint) TrustEvidence(ctx context.Context) (contract.TrustEvidence, error) {
	e.mu.Lock()
	if err := e.requireRegisteredLocked(); err != nil {
		e.mu.Unlock()
		return contract.TrustEvidence{}, err
	}
	manifest := *e.manifest
	provider := e.options.Trust
	e.mu.Unlock()

	var evidence contract.TrustEvidence
	if isNilInterface(provider) {
		evidence = contract.TrustEvidence{
			SchemaVersion:    manifest.SchemaVersion,
			ContractVersion:  manifest.ContractVersion,
			EvidenceID:       "trust://endpoint/" + manifest.AdaptorID,
			IdentityRef:      "identity://" + manifest.AdaptorID,
			CredentialStatus: contract.CredentialStatusUnknown,
			Quarantined:      false,
			Provenance: contract.TrustEvidenceProvenance{
				Source:  manifest.AdaptorID,
				Version: new(manifest.Version),
			},
		}
	} else {
		value, err := provider.TrustEvidence(ctx)
		if err != nil {
			return contract.TrustEvidence{}, e.mapBackendError("trust", "TRUST_EVIDENCE_ERROR", err)
		}
		evidence = value
		if evidence.SchemaVersion == "" {
			evidence.SchemaVersion = manifest.SchemaVersion
		}
		if evidence.ContractVersion == "" {
			evidence.ContractVersion = manifest.ContractVersion
		}
		if evidence.Provenance.Source == "" {
			evidence.Provenance.Source = manifest.AdaptorID
		}
		if evidence.Provenance.Version == nil && manifest.Version != "" {
			evidence.Provenance.Version = new(manifest.Version)
		}
	}
	stateLabel := evidence.CredentialStatus
	if evidence.Quarantined {
		stateLabel = "quarantined"
	}
	payload := map[string]any{
		"evidence_id":       evidence.EvidenceID,
		"identity_ref":      evidence.IdentityRef,
		"credential_status": evidence.CredentialStatus,
		"quarantined":       evidence.Quarantined,
	}
	if evidence.AttestationRef != nil {
		payload["attestation_ref"] = *evidence.AttestationRef
	}
	if evidence.RevocationRef != nil {
		payload["revocation_ref"] = *evidence.RevocationRef
	}
	if err := contract.ValidateTrustEvidence(evidence); err != nil {
		invalidPayload := cloneAnyMap(payload)
		invalidPayload["error"] = err.Error()
		reportErr := e.reportOperationalState(ctx, "trust", true, stateLabel, contract.EventTypeTrustEvidence, "error", invalidPayload)
		invalidErr := e.newError(contract.ErrorCategoryBackendError, "INVALID_TRUST_EVIDENCE", err.Error(), "trust", false, err)
		if reportErr != nil {
			return contract.TrustEvidence{}, errors.Join(invalidErr, reportErr)
		}
		return contract.TrustEvidence{}, invalidErr
	}
	degraded := evidence.Quarantined ||
		evidence.CredentialStatus == contract.CredentialStatusRevoked ||
		evidence.CredentialStatus == contract.CredentialStatusExpired
	severity := "warning"
	if evidence.Quarantined || evidence.CredentialStatus == contract.CredentialStatusRevoked {
		severity = "error"
	}
	if err := e.reportOperationalState(ctx, "trust", degraded, stateLabel, contract.EventTypeTrustEvidence, severity, payload); err != nil {
		return contract.TrustEvidence{}, err
	}
	return cloneTrustEvidence(evidence), nil
}

// AuditEvents returns a copy of the typed audit/replay events emitted so far
// (LP-REQ-034).
func (e *Endpoint) AuditEvents(_ context.Context) ([]contract.AuditEvent, error) {
	e.mu.Lock()
	events := make([]contract.AuditEvent, len(e.auditEvents))
	for i := range e.auditEvents {
		events[i] = cloneAuditEvent(e.auditEvents[i])
	}
	e.mu.Unlock()
	return events, nil
}

func (e *Endpoint) reportOperationalState(ctx context.Context, source string, degraded bool, stateLabel, eventType, severity string, payload map[string]any) error {
	var event *contract.EventEnvelope
	e.mu.Lock()
	if e.manifest != nil && e.session != nil {
		if e.degradedSources == nil {
			e.degradedSources = make(map[string]string)
		}
		previous, hadPrevious := e.degradedSources[source]
		changed := false
		if degraded {
			if !hadPrevious || previous != stateLabel {
				changed = true
			}
			e.degradedSources[source] = stateLabel
		} else if hadPrevious {
			delete(e.degradedSources, source)
			changed = true
		}
		if changed {
			if err := e.recomputeOperationalHealthLocked(); err != nil {
				e.mu.Unlock()
				return err
			}
			eventPayload := cloneAnyMap(payload)
			if eventPayload == nil {
				eventPayload = map[string]any{}
			}
			outcome := "degraded"
			eventSeverity := severity
			if !degraded {
				outcome = "recovered"
				eventSeverity = "info"
			}
			eventPayload["outcome"] = outcome
			appended := e.appendEventLocked(eventType, eventSeverity, eventPayload)
			event = &appended
		}
	}
	e.mu.Unlock()
	if event == nil {
		return nil
	}
	return e.dispatchEvent(ctx, *event)
}

func (e *Endpoint) recomputeOperationalHealthLocked() error {
	if e.health.State != contract.LifecycleRunning && e.health.State != contract.LifecycleDegraded {
		return nil
	}
	if e.operatorDegraded {
		return nil
	}
	if len(e.degradedSources) == 0 {
		health, err := e.operationalHealthLocked(contract.LifecycleRunning, "")
		if err != nil {
			return err
		}
		e.health = health
		return nil
	}
	keys := slices.Sorted(maps.Keys(e.degradedSources))
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+": "+e.degradedSources[key])
	}
	health, err := e.operationalHealthLocked(contract.LifecycleDegraded, strings.Join(parts, "; "))
	if err != nil {
		return err
	}
	e.health = health
	return nil
}

func (e *Endpoint) operationalHealthLocked(state, reason string) (contract.LifecycleHealth, error) {
	status := contract.HealthOK
	if state == contract.LifecycleDegraded {
		status = contract.HealthDegraded
	}
	health := contract.LifecycleHealth{
		State:           state,
		Since:           e.now().Format(time.RFC3339),
		Health:          contract.LifecycleHealthHealth{Status: status},
		SchemaVersion:   e.manifest.SchemaVersion,
		ContractVersion: e.manifest.ContractVersion,
		ManifestVersion: new(e.manifest.ManifestVersion),
	}
	if reason != "" {
		health.Reason = new(reason)
	}
	if err := contract.ValidateLifecycleHealth(health); err != nil {
		return contract.LifecycleHealth{}, e.newError(contract.ErrorCategoryBackendError, "INVALID_LIFECYCLE_STATE", err.Error(), "", false, err)
	}
	return health, nil
}

func cloneResourceBudget(b contract.ResourceBudget) contract.ResourceBudget {
	b.Unit = clonePtr(b.Unit)
	b.Priority = clonePtr(b.Priority)
	return b
}

func cloneLinkState(l contract.LinkState) contract.LinkState {
	l.ContactWindowRef = clonePtr(l.ContactWindowRef)
	l.OfflineCapable = clonePtr(l.OfflineCapable)
	l.UpdatedAt = clonePtr(l.UpdatedAt)
	return l
}

func cloneTimebase(t contract.Timebase) contract.Timebase {
	t.Freshness = clonePtr(t.Freshness)
	t.ValidityWindow = clonePtr(t.ValidityWindow)
	return t
}

func cloneTrustEvidence(e contract.TrustEvidence) contract.TrustEvidence {
	e.AttestationRef = clonePtr(e.AttestationRef)
	e.RevocationRef = clonePtr(e.RevocationRef)
	e.Provenance.Version = clonePtr(e.Provenance.Version)
	e.Provenance.ContextRef = clonePtr(e.Provenance.ContextRef)
	e.Provenance.Confidence = clonePtr(e.Provenance.Confidence)
	return e
}

func cloneAuditEvent(a contract.AuditEvent) contract.AuditEvent {
	a.ServiceID = clonePtr(a.ServiceID)
	a.OperationID = clonePtr(a.OperationID)
	a.Provenance.Version = clonePtr(a.Provenance.Version)
	a.Provenance.ContextRef = clonePtr(a.Provenance.ContextRef)
	a.Provenance.Confidence = clonePtr(a.Provenance.Confidence)
	a.Evidence = cloneAnyMap(a.Evidence)
	return a
}
