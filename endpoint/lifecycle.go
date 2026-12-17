package endpoint

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/LatentLink/linkport/contract"
)

// Register validates and registers one adaptor manifest, performs contract
// version negotiation, and enters the registered lifecycle state
// (LP-REQ-001, LP-REQ-021).
func (e *Endpoint) Register(ctx context.Context, manifest contract.CapabilityManifest) (contract.LifecycleHealth, error) {
	if err := contract.ValidateManifest(manifest); err != nil {
		return contract.LifecycleHealth{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"INVALID_MANIFEST",
			err.Error(),
			"",
			false,
			err,
		)
	}
	if err := contract.CheckVersionCompatibility(e.requiredContractVersion, manifest.ContractVersion); err != nil {
		return contract.LifecycleHealth{}, e.newError(
			contract.ErrorCategoryNotSupported,
			"UNSUPPORTED_CONTRACT_VERSION",
			err.Error(),
			"",
			false,
			err,
		)
	}

	e.mu.Lock()
	if e.manifest != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, e.newError(
			contract.ErrorCategoryNotSupported,
			"ALREADY_REGISTERED",
			"endpoint is already registered",
			"",
			false,
			nil,
		)
	}

	now := e.now()
	nowString := now.Format(time.RFC3339)
	mode := manifest.SupportedModes[0]
	for _, candidate := range manifest.SupportedModes {
		if candidate == contract.ModeSimulation {
			mode = candidate
			break
		}
	}
	manifestCopy := cloneManifest(manifest)
	session := contract.SessionState{
		SessionID:       fmt.Sprintf("session-%s", manifest.AgentID),
		EndpointID:      manifest.AdaptorID,
		AgentID:         manifest.AgentID,
		Mode:            mode,
		RoleStateRef:    "role://" + manifest.AdaptorID,
		ContextRef:      "ctx://" + manifest.AdaptorID,
		MemoryRef:       "mem://" + manifest.AdaptorID,
		StartedAt:       nowString,
		UpdatedAt:       nowString,
		Visibility:      contract.VisibilityEvaluator,
		Provenance:      contract.SessionStateProvenance{Source: manifest.AdaptorID, Version: new(manifest.Version)},
		SchemaVersion:   manifest.SchemaVersion,
		ContractVersion: manifest.ContractVersion,
		ManifestVersion: new(manifest.ManifestVersion),
	}
	if err := contract.ValidateSessionState(session); err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"INVALID_SESSION_STATE",
			err.Error(),
			"",
			false,
			err,
		)
	}

	health := contract.LifecycleHealth{
		State:           contract.LifecycleRegistered,
		Since:           nowString,
		Health:          contract.LifecycleHealthHealth{Status: contract.HealthOK},
		SchemaVersion:   manifest.SchemaVersion,
		ContractVersion: manifest.ContractVersion,
		ManifestVersion: new(manifest.ManifestVersion),
	}
	if err := contract.ValidateLifecycleHealth(health); err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"INVALID_LIFECYCLE_STATE",
			err.Error(),
			"",
			false,
			err,
		)
	}

	e.manifest = &manifestCopy
	e.session = &session
	e.health = health
	event := e.appendEventLocked("lifecycle_registered", "info", map[string]any{
		"adaptor_id": manifest.AdaptorID,
		"agent_id":   manifest.AgentID,
	})
	e.mu.Unlock()

	if err := e.dispatchEvent(ctx, event); err != nil {
		e.mu.Lock()
		if e.manifest != nil && e.manifest.AdaptorID == manifest.AdaptorID && e.session != nil && e.session.SessionID == session.SessionID {
			e.clearRegistrationStateLocked()
		}
		e.mu.Unlock()
		return contract.LifecycleHealth{}, err
	}
	return cloneHealth(health), nil
}

// Deregister removes the registered adaptor from this endpoint instance.
func (e *Endpoint) Deregister(ctx context.Context) error {
	e.mu.Lock()
	if err := e.requireRegisteredLocked(); err != nil {
		e.mu.Unlock()
		return err
	}
	event := e.appendEventLocked("lifecycle_deregistered", "info", map[string]any{
		"adaptor_id": e.manifest.AdaptorID,
	})
	e.clearRegistrationStateLocked()
	e.mu.Unlock()
	return e.dispatchEvent(ctx, event)
}

// Start moves a registered adaptor into the running lifecycle state.
func (e *Endpoint) Start(ctx context.Context) (contract.LifecycleHealth, error) {
	e.mu.Lock()
	if err := e.requireRegisteredLocked(); err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, err
	}
	if e.health.State == contract.LifecycleRunning {
		health := cloneHealth(e.health)
		e.mu.Unlock()
		return health, nil
	}
	if e.health.State == contract.LifecycleStopping {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, e.newError(
			contract.ErrorCategoryNotSupported,
			"INVALID_LIFECYCLE_STATE",
			"cannot start while stopping",
			"",
			false,
			nil,
		)
	}

	health := contract.LifecycleHealth{
		State:           contract.LifecycleRunning,
		Since:           e.now().Format(time.RFC3339),
		Health:          contract.LifecycleHealthHealth{Status: contract.HealthOK},
		SchemaVersion:   e.manifest.SchemaVersion,
		ContractVersion: e.manifest.ContractVersion,
		ManifestVersion: new(e.manifest.ManifestVersion),
	}
	if err := contract.ValidateLifecycleHealth(health); err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"INVALID_LIFECYCLE_STATE",
			err.Error(),
			"",
			false,
			err,
		)
	}
	e.resetOperationalTrackingLocked()
	e.health = health
	event := e.appendEventLocked("lifecycle_started", "info", map[string]any{
		"state": contract.LifecycleRunning,
	})
	e.mu.Unlock()

	if err := e.dispatchEvent(ctx, event); err != nil {
		return contract.LifecycleHealth{}, err
	}
	return cloneHealth(health), nil
}

// Stop moves a registered adaptor into the stopped lifecycle state.
func (e *Endpoint) Stop(ctx context.Context) (contract.LifecycleHealth, error) {
	e.mu.Lock()
	if err := e.requireRegisteredLocked(); err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, err
	}
	if e.health.State == contract.LifecycleStopped {
		health := cloneHealth(e.health)
		e.mu.Unlock()
		return health, nil
	}

	health := contract.LifecycleHealth{
		State:           contract.LifecycleStopped,
		Since:           e.now().Format(time.RFC3339),
		Health:          contract.LifecycleHealthHealth{Status: contract.HealthUnknown},
		SchemaVersion:   e.manifest.SchemaVersion,
		ContractVersion: e.manifest.ContractVersion,
		ManifestVersion: new(e.manifest.ManifestVersion),
	}
	if err := contract.ValidateLifecycleHealth(health); err != nil {
		e.mu.Unlock()
		return contract.LifecycleHealth{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"INVALID_LIFECYCLE_STATE",
			err.Error(),
			"",
			false,
			err,
		)
	}
	e.resetOperationalTrackingLocked()
	e.health = health
	event := e.appendEventLocked("lifecycle_stopped", "info", map[string]any{
		"state": contract.LifecycleStopped,
	})
	e.mu.Unlock()

	if err := e.dispatchEvent(ctx, event); err != nil {
		return contract.LifecycleHealth{}, err
	}
	return cloneHealth(health), nil
}

// Health returns the current lifecycle and health state.
func (e *Endpoint) Health(_ context.Context) (contract.LifecycleHealth, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.requireRegisteredLocked(); err != nil {
		return contract.LifecycleHealth{}, err
	}
	return cloneHealth(e.health), nil
}

// ProbeCapability routes a runtime capability probe to the configured southbound
// capability prober and normalizes version fields from the manifest
// (LP-REQ-003).
func (e *Endpoint) ProbeCapability(ctx context.Context, capability string) (contract.CapabilityProbeResult, error) {
	if strings.TrimSpace(capability) == "" {
		return contract.CapabilityProbeResult{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			"capability must not be empty",
			"capability_probe",
			false,
			nil,
		)
	}

	e.mu.Lock()
	if err := e.requireRegisteredLocked(); err != nil {
		e.mu.Unlock()
		return contract.CapabilityProbeResult{}, err
	}
	manifest := *e.manifest
	declared := false
	for _, candidate := range manifest.Capabilities {
		if candidate.Name == capability {
			declared = true
			break
		}
	}
	prober := e.options.CapabilityProber
	e.mu.Unlock()

	if !declared {
		return contract.CapabilityProbeResult{}, e.newError(
			contract.ErrorCategoryCapabilityUnavailable,
			"UNDECLARED_CAPABILITY",
			fmt.Sprintf("capability %q is not declared in the manifest", capability),
			capability,
			false,
			nil,
		)
	}
	if prober == nil {
		return contract.CapabilityProbeResult{}, e.newError(
			contract.ErrorCategoryNotSupported,
			"CAPABILITY_PROBE_UNAVAILABLE",
			"capability prober is not configured",
			capability,
			false,
			nil,
		)
	}

	result, err := prober.ProbeCapability(ctx, capability)
	if err != nil {
		return contract.CapabilityProbeResult{}, e.mapBackendError(capability, "CAPABILITY_PROBE_ERROR", err)
	}
	if result.Capability == "" {
		result.Capability = capability
	}
	if result.CheckedAt == "" {
		result.CheckedAt = e.now().Format(time.RFC3339)
	}
	if result.SchemaVersion == "" {
		result.SchemaVersion = manifest.SchemaVersion
	}
	if result.ContractVersion == "" {
		result.ContractVersion = manifest.ContractVersion
	}
	if result.ManifestVersion == nil {
		result.ManifestVersion = new(manifest.ManifestVersion)
	}
	if err := contract.ValidateCapabilityProbeResult(result); err != nil {
		return contract.CapabilityProbeResult{}, e.newError(
			contract.ErrorCategoryBackendError,
			"INVALID_PROBE_RESULT",
			err.Error(),
			capability,
			false,
			err,
		)
	}
	return result, nil
}
