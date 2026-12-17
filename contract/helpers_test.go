package contract

import (
	json "encoding/json/v2"
	"os"
	"testing"
)

func loadJSONFile(t *testing.T, path string, target any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("unmarshaling %s: %v", path, err)
	}
}

func validManifest() CapabilityManifest {
	return CapabilityManifest{
		AdaptorID:        "adaptor-001",
		AgentID:          "agent-001",
		AgentClass:       "mock-agent",
		Version:          "1.0.0",
		Modalities:       []string{"text"},
		AccessProfile:    AccessProfileClosedShallow,
		Capabilities:     []CapabilityManifestCapability{{Name: "context_memory", HookKind: "memory_context", Available: true}},
		Tools:            []CapabilityManifestTool{{Name: "search", Kind: new("tool")}},
		SimulationIO:     CapabilityManifestSimulationIO{Sensors: []string{"camera"}, Actuators: []string{"gripper"}, Tools: []string{"move"}},
		MemoryContextOps: []string{"read", "write"},
		ControlHooks:     []string{"intervention"},
		SupportedModes:   []string{ModeSimulation, ModeRehearsal},
		Limitations:      []string{"no deep internals"},
		SchemaVersion:    "1.0.0",
		ContractVersion:  "0.1.0",
		ManifestVersion:  "1.0.0",
	}
}

func validProbe(available bool) CapabilityProbeResult {
	probe := CapabilityProbeResult{
		Capability:      "context_memory",
		Available:       available,
		CheckedAt:       "2026-12-17T12:00:00Z",
		Environment:     "mock-runner",
		SchemaVersion:   "1.0.0",
		ContractVersion: "0.1.0",
	}
	if !available {
		probe.Reason = new("memory backend disabled")
	}
	return probe
}
