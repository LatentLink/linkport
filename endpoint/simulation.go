package endpoint

import (
	"context"
	"slices"

	"github.com/LatentLink/linkport/contract"
)

// ExecuteSimulationAction validates and dispatches an environment-defined
// tool/sensor/actuator action through the southbound simulation provider
// (LP-REQ-012).
func (e *Endpoint) ExecuteSimulationAction(ctx context.Context, action contract.SimulationIO) (contract.SimulationIO, error) {
	if err := contract.ValidateSimulationIO(action); err != nil {
		return contract.SimulationIO{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			err.Error(),
			"simulation_io",
			false,
			err,
		)
	}

	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return contract.SimulationIO{}, err
	}
	manifest := *e.manifest
	provider := e.options.SimulationProvider
	e.mu.Unlock()

	if !simulationTargetDeclared(manifest, action) {
		return contract.SimulationIO{}, e.newError(
			contract.ErrorCategoryCapabilityUnavailable,
			"CAPABILITY_UNAVAILABLE",
			"simulation tool/actuator is not declared in the manifest",
			"simulation_io",
			false,
			nil,
		)
	}
	if provider == nil {
		return contract.SimulationIO{}, e.newError(
			contract.ErrorCategoryNotSupported,
			"SIMULATION_PROVIDER_UNAVAILABLE",
			"simulation provider is not configured",
			"simulation_io",
			false,
			nil,
		)
	}

	result, err := provider.Execute(ctx, action)
	if err != nil {
		ce := e.mapBackendError("simulation_io", "SIMULATION_EXECUTION_ERROR", err)
		return contract.SimulationIO{}, e.recordFailure(ctx, "simulation_io", ce, map[string]any{
			"action_id": action.ActionID,
		})
	}
	enrichSimulationProvenance(&result.Provenance, manifest)
	if result.ActionID == "" {
		result.ActionID = action.ActionID
	}
	if err := contract.ValidateSimulationIO(result); err != nil {
		ce := e.newError(
			contract.ErrorCategoryBackendError,
			"INVALID_SIMULATION_RESULT",
			err.Error(),
			"simulation_io",
			false,
			err,
		)
		return contract.SimulationIO{}, e.recordFailure(ctx, "simulation_io", ce, map[string]any{
			"action_id": action.ActionID,
		})
	}
	if err := e.recordEvent(ctx, "simulation_action", "info", map[string]any{
		"action_id": action.ActionID,
	}); err != nil {
		return contract.SimulationIO{}, err
	}
	return result, nil
}

func simulationTargetDeclared(manifest contract.CapabilityManifest, action contract.SimulationIO) bool {
	if action.Tool != nil && !slices.Contains(manifest.SimulationIO.Tools, *action.Tool) {
		return false
	}
	if action.Actuator != nil && !slices.Contains(manifest.SimulationIO.Actuators, *action.Actuator) {
		return false
	}
	return true
}

func enrichSimulationProvenance(provenance *contract.SimulationIOProvenance, manifest contract.CapabilityManifest) {
	if provenance.Source == "" {
		provenance.Source = manifest.AdaptorID
	}
	if provenance.Version == nil {
		provenance.Version = new(manifest.Version)
	}
}
