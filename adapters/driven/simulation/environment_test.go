package simulation_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/simulation"
	"github.com/LatentLink/linkport/contract"
)

func testAction(tool, actuator string) contract.SimulationIO {
	action := contract.SimulationIO{
		ActionID:        "act-001",
		Arguments:       map[string]any{"x": 1},
		Observation:     map[string]any{},
		Provenance:      contract.SimulationIOProvenance{Source: "test-client"},
		Visibility:      contract.VisibilityAgent,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
	if tool != "" {
		action.Tool = new(tool)
	}
	if actuator != "" {
		action.Actuator = new(actuator)
	}
	return action
}

func requireStructuredError(t *testing.T, err error, wantCode string) *contract.StructuredError {
	t.Helper()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var structured *contract.StructuredError
	if !errors.As(err, &structured) {
		t.Fatalf("error %T is not *contract.StructuredError: %v", err, err)
	}
	if structured.Envelope.Code != wantCode {
		t.Fatalf("error code = %q, want %q", structured.Envelope.Code, wantCode)
	}
	if validationErr := contract.ValidateErrorEnvelope(structured.Envelope); validationErr != nil {
		t.Fatalf("structured error envelope invalid: %v", validationErr)
	}
	return structured
}

func TestEnvironmentExecuteToolActuatorAndSensors(t *testing.T) {
	ctx := context.Background()
	now := func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }
	env := simulation.New(simulation.Config{Now: now})

	if err := env.RegisterTool("move", func(_ context.Context, action contract.SimulationIO) (map[string]any, error) {
		return map[string]any{"moved": true, "arguments": action.Arguments}, nil
	}); err != nil {
		t.Fatalf("RegisterTool() error = %v", err)
	}
	if err := env.RegisterActuator("gripper", func(_ context.Context, _ contract.SimulationIO) (map[string]any, error) {
		return map[string]any{"closed": true}, nil
	}); err != nil {
		t.Fatalf("RegisterActuator() error = %v", err)
	}
	if err := env.RegisterSensor("camera", func(_ context.Context) (map[string]any, error) {
		return map[string]any{"frame": 7}, nil
	}); err != nil {
		t.Fatalf("RegisterSensor() error = %v", err)
	}

	result, err := env.Execute(ctx, testAction("move", ""))
	if err != nil {
		t.Fatalf("Execute(tool) error = %v", err)
	}
	if result.Observation["moved"] != true {
		t.Fatalf("tool observation = %+v", result.Observation)
	}
	camera, ok := result.Observation["camera"].(map[string]any)
	if !ok || camera["frame"] != 7 {
		t.Fatalf("sensor observation = %+v", result.Observation)
	}
	if result.Provenance.Source != "simulation-environment" {
		t.Fatalf("result provenance = %+v", result.Provenance)
	}
	if err := contract.ValidateSimulationIO(result); err != nil {
		t.Fatalf("result invalid: %v", err)
	}

	actuatorResult, err := env.Execute(ctx, testAction("", "gripper"))
	if err != nil {
		t.Fatalf("Execute(actuator) error = %v", err)
	}
	if actuatorResult.Observation["closed"] != true {
		t.Fatalf("actuator observation = %+v", actuatorResult.Observation)
	}
}

func TestEnvironmentStructuredErrors(t *testing.T) {
	ctx := context.Background()
	now := func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }
	env := simulation.New(simulation.Config{Now: now})
	if err := env.RegisterTool("fail_tool", func(_ context.Context, _ contract.SimulationIO) (map[string]any, error) {
		return nil, errors.New("tool exploded")
	}); err != nil {
		t.Fatalf("RegisterTool() error = %v", err)
	}

	_, err := env.Execute(ctx, testAction("", ""))
	requireStructuredError(t, err, "INVALID_SIMULATION_ACTION")

	_, err = env.Execute(ctx, testAction("unknown_tool", ""))
	structured := requireStructuredError(t, err, "UNKNOWN_SIMULATION_TOOL")
	if structured.Envelope.Category != contract.ErrorCategoryCapabilityUnavailable {
		t.Fatalf("unknown tool category = %q", structured.Envelope.Category)
	}

	_, err = env.Execute(ctx, testAction("", "unknown_actuator"))
	requireStructuredError(t, err, "UNKNOWN_SIMULATION_ACTUATOR")

	_, err = env.Execute(ctx, testAction("fail_tool", ""))
	structured = requireStructuredError(t, err, "SIMULATION_ACTION_FAILED")
	if structured.Envelope.Category != contract.ErrorCategoryBackendError {
		t.Fatalf("failed action category = %q", structured.Envelope.Category)
	}
	if !strings.Contains(structured.Envelope.Message, "tool exploded") {
		t.Fatalf("failed action message = %q", structured.Envelope.Message)
	}

	if err := env.RegisterSensor("broken_sensor", func(_ context.Context) (map[string]any, error) {
		return nil, errors.New("sensor exploded")
	}); err != nil {
		t.Fatalf("RegisterSensor() error = %v", err)
	}
	if err := env.RegisterTool("ok_tool", func(_ context.Context, _ contract.SimulationIO) (map[string]any, error) {
		return map[string]any{"ok": true}, nil
	}); err != nil {
		t.Fatalf("RegisterTool() error = %v", err)
	}
	_, err = env.Execute(ctx, testAction("ok_tool", ""))
	requireStructuredError(t, err, "SIMULATION_SENSOR_FAILED")

	if err := env.RegisterTool("", nil); err == nil {
		t.Fatal("RegisterTool(empty, nil) returned nil error")
	}
	if err := env.RegisterActuator("actuator", nil); err == nil {
		t.Fatal("RegisterActuator(_, nil) returned nil error")
	}
	if err := env.RegisterSensor("", nil); err == nil {
		t.Fatal("RegisterSensor(empty, nil) returned nil error")
	}
}
