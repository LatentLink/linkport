package mock

import "github.com/LatentLink/linkport/contract"

// DefaultManifest returns a valid reference mock adaptor manifest for the
// requested access profile. An empty access profile defaults to
// mock_simulated; unknown values are returned unchanged so callers can
// exercise validation failures.
func DefaultManifest(accessProfile string) contract.CapabilityManifest {
	if accessProfile == "" {
		accessProfile = contract.AccessProfileMockSimulated
	}

	limitations := []string{"Reference mock backend; no live model or network access"}
	capabilities := []contract.CapabilityManifestCapability{
		{Name: "agent_interaction", HookKind: "interaction", Available: true},
		{Name: "context_memory", HookKind: "memory_context", Available: true},
		{Name: "simulation_io", HookKind: "simulation_io", Available: true},
		{Name: "telemetry", HookKind: "telemetry", Available: true},
		{Name: "coordination_plug", HookKind: "coordination", Available: true},
		{Name: "local_control_plug", HookKind: "control", Available: true},
	}
	switch accessProfile {
	case contract.AccessProfileOpenDeep:
		limitations = []string{"No model training or fine-tuning"}
		capabilities = append(capabilities, contract.CapabilityManifestCapability{
			Name:      "deep_hooks",
			HookKind:  "other",
			Available: true,
		})
	case contract.AccessProfileClosedShallow:
		limitations = []string{"No deep model internals"}
	}

	return contract.CapabilityManifest{
		AdaptorID:        "mock-adaptor-" + accessProfile,
		AgentID:          "mock-agent-" + accessProfile,
		AgentClass:       "reference-mock-agent",
		Version:          "1.0.0",
		Modalities:       []string{"text"},
		AccessProfile:    accessProfile,
		Capabilities:     capabilities,
		Tools:            []contract.CapabilityManifestTool{{Name: "mock_tool", Kind: new("tool")}},
		SimulationIO:     contract.CapabilityManifestSimulationIO{Sensors: []string{"mock_sensor"}, Actuators: []string{"mock_actuator"}, Tools: []string{"mock_tool"}},
		MemoryContextOps: []string{"read", "write", "invalidate"},
		ControlHooks:     []string{"intervention", "fallback"},
		SupportedModes: []string{
			contract.ModeSimulation,
			contract.ModeRehearsal,
			contract.ModeShadow,
			contract.ModeLive,
		},
		Limitations:     limitations,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		ManifestVersion: "1.0.0",
	}
}

// DefaultProfileDeclaration returns a valid reference profile declaration for
// the requested access profile.
func DefaultProfileDeclaration(accessProfile string) contract.ProfileDeclaration {
	if accessProfile == "" {
		accessProfile = contract.AccessProfileMockSimulated
	}
	declaration := contract.ProfileDeclaration{
		Kind:            accessProfile,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		ManifestVersion: new("1.0.0"),
	}
	switch accessProfile {
	case contract.AccessProfileOpenDeep:
		declaration.ProfileID = "mock-open-deep-v1"
		declaration.RequiredAccess = []string{"agent_api", "logits", "activations"}
		declaration.OptionalFeatures = []string{"kv_cache", "steering_hooks"}
		declaration.Unsupported = []string{"training"}
	case contract.AccessProfileClosedShallow:
		declaration.ProfileID = "mock-closed-shallow-v1"
		declaration.RequiredAccess = []string{"agent_api"}
		declaration.OptionalFeatures = []string{"framework_memory"}
		declaration.Unsupported = []string{"logits", "activations", "kv_cache", "steering_hooks"}
	default:
		declaration.ProfileID = "mock-simulated-v1"
		declaration.RequiredAccess = []string{"mock_agent_api"}
		declaration.OptionalFeatures = []string{"mock_deep_hooks"}
		declaration.Unsupported = []string{"live_model_access"}
	}
	return declaration
}
