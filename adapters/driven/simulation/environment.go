package simulation

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// Handler implements an environment-defined simulation tool or actuator.
type Handler func(ctx context.Context, action contract.SimulationIO) (map[string]any, error)

// Sensor implements an environment-defined simulation sensor observation.
type Sensor func(ctx context.Context) (map[string]any, error)

// Config configures a simulation Environment.
type Config struct {
	Now     func() time.Time
	Source  string
	Version string
}

// Environment is an abstract in-memory simulation tool/sensor/actuator
// environment implementing ports.SimulationProvider.
type Environment struct {
	mu        sync.Mutex
	now       func() time.Time
	source    string
	version   string
	tools     map[string]Handler
	actuators map[string]Handler
	sensors   map[string]Sensor
	errorSeq  atomic.Uint64
}

var _ ports.SimulationProvider = (*Environment)(nil)

// New constructs a simulation Environment.
func New(config Config) *Environment {
	now := config.Now
	if now == nil {
		now = time.Now
	}
	source := config.Source
	if source == "" {
		source = "simulation-environment"
	}
	version := config.Version
	if version == "" {
		version = "1.0.0"
	}
	return &Environment{
		now:       func() time.Time { return now().UTC() },
		source:    source,
		version:   version,
		tools:     make(map[string]Handler),
		actuators: make(map[string]Handler),
		sensors:   make(map[string]Sensor),
	}
}

// RegisterTool registers an environment-defined tool handler.
func (e *Environment) RegisterTool(name string, handler Handler) error {
	if name == "" {
		return errors.New("simulation: tool name must not be empty")
	}
	if handler == nil {
		return fmt.Errorf("simulation: tool %q handler must not be nil", name)
	}
	e.mu.Lock()
	e.tools[name] = handler
	e.mu.Unlock()
	return nil
}

// RegisterActuator registers an environment-defined actuator handler.
func (e *Environment) RegisterActuator(name string, handler Handler) error {
	if name == "" {
		return errors.New("simulation: actuator name must not be empty")
	}
	if handler == nil {
		return fmt.Errorf("simulation: actuator %q handler must not be nil", name)
	}
	e.mu.Lock()
	e.actuators[name] = handler
	e.mu.Unlock()
	return nil
}

// RegisterSensor registers an environment-defined sensor observation source.
func (e *Environment) RegisterSensor(name string, sensor Sensor) error {
	if name == "" {
		return errors.New("simulation: sensor name must not be empty")
	}
	if sensor == nil {
		return fmt.Errorf("simulation: sensor %q must not be nil", name)
	}
	e.mu.Lock()
	e.sensors[name] = sensor
	e.mu.Unlock()
	return nil
}

// Execute validates and dispatches one simulation action to its registered
// tool/actuator, merges registered sensor observations, and returns a
// schema-valid SimulationIO result. Missing/failed actions return structured
// contract errors.
func (e *Environment) Execute(ctx context.Context, action contract.SimulationIO) (contract.SimulationIO, error) {
	if err := contract.ValidateSimulationIO(action); err != nil {
		return contract.SimulationIO{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"INVALID_SIMULATION_ACTION",
			err.Error(),
			"simulation_io",
			false,
			err,
		)
	}

	e.mu.Lock()
	var target string
	var handler Handler
	if action.Tool != nil {
		target = *action.Tool
		handler = e.tools[target]
		if handler == nil {
			e.mu.Unlock()
			return contract.SimulationIO{}, e.newError(
				contract.ErrorCategoryCapabilityUnavailable,
				"UNKNOWN_SIMULATION_TOOL",
				fmt.Sprintf("simulation tool %q is not registered", target),
				"simulation_io",
				false,
				nil,
			)
		}
	}
	if action.Actuator != nil {
		actuator := *action.Actuator
		actuatorHandler := e.actuators[actuator]
		if actuatorHandler == nil {
			e.mu.Unlock()
			return contract.SimulationIO{}, e.newError(
				contract.ErrorCategoryCapabilityUnavailable,
				"UNKNOWN_SIMULATION_ACTUATOR",
				fmt.Sprintf("simulation actuator %q is not registered", actuator),
				"simulation_io",
				false,
				nil,
			)
		}
		if handler == nil {
			target = actuator
			handler = actuatorHandler
		}
	}
	sensorNames := make([]string, 0, len(e.sensors))
	for name := range e.sensors {
		sensorNames = append(sensorNames, name)
	}
	slices.Sort(sensorNames)
	sensors := make(map[string]Sensor, len(e.sensors))
	for _, name := range sensorNames {
		sensors[name] = e.sensors[name]
	}
	e.mu.Unlock()

	observation, err := handler(ctx, action)
	if err != nil {
		return contract.SimulationIO{}, e.newError(
			contract.ErrorCategoryBackendError,
			"SIMULATION_ACTION_FAILED",
			fmt.Sprintf("simulation target %q failed: %v", target, err),
			"simulation_io",
			false,
			err,
		)
	}
	if observation == nil {
		observation = map[string]any{}
	} else {
		observation = maps.Clone(observation)
	}
	for _, name := range sensorNames {
		sensorObservation, sensorErr := sensors[name](ctx)
		if sensorErr != nil {
			return contract.SimulationIO{}, e.newError(
				contract.ErrorCategoryBackendError,
				"SIMULATION_SENSOR_FAILED",
				fmt.Sprintf("simulation sensor %q failed: %v", name, sensorErr),
				"simulation_io",
				false,
				sensorErr,
			)
		}
		if sensorObservation == nil {
			sensorObservation = map[string]any{}
		}
		observation[name] = maps.Clone(sensorObservation)
	}

	result := action
	result.Observation = observation
	result.Provenance = contract.SimulationIOProvenance{
		Source:     e.source,
		Version:    new(e.version),
		ContextRef: action.Provenance.ContextRef,
		Confidence: action.Provenance.Confidence,
	}
	if err := contract.ValidateSimulationIO(result); err != nil {
		return contract.SimulationIO{}, e.newError(
			contract.ErrorCategoryBackendError,
			"INVALID_SIMULATION_RESULT",
			err.Error(),
			"simulation_io",
			false,
			err,
		)
	}
	return result, nil
}

func (e *Environment) newError(category, code, message, capability string, retryable bool, cause error) *contract.StructuredError {
	details := map[string]any{}
	if cause != nil {
		details["cause"] = cause.Error()
	}
	envelope := contract.ErrorEnvelope{
		ErrorID:         fmt.Sprintf("sim-err-%d", e.errorSeq.Add(1)),
		Code:            code,
		Category:        category,
		Message:         message,
		Retryable:       retryable,
		Details:         details,
		Timestamp:       e.now().Format(time.RFC3339),
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
	if capability != "" {
		envelope.Capability = new(capability)
	}
	return contract.NewStructuredError(envelope, cause)
}
