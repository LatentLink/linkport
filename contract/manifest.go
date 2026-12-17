package contract

import (
	"errors"
	"fmt"
	"strings"

	"github.com/LatentLink/linkport/contract/schema"
)

var accessProfiles = map[string]struct{}{
	AccessProfileOpenDeep:      {},
	AccessProfileClosedShallow: {},
	AccessProfileMockSimulated: {},
}

var hookKinds = map[string]struct{}{
	"interaction":    {},
	"memory_context": {},
	"tool":           {},
	"simulation_io":  {},
	"control":        {},
	"telemetry":      {},
	"coordination":   {},
	"other":          {},
}

var toolKinds = map[string]struct{}{
	"tool":     {},
	"sensor":   {},
	"actuator": {},
	"other":    {},
}

var memoryContextOperations = map[string]struct{}{
	"read":       {},
	"write":      {},
	"update":     {},
	"invalidate": {},
	"version":    {},
	"snapshot":   {},
	"rollback":   {},
}

var executionModes = map[string]struct{}{
	ModeSimulation: {},
	ModeRehearsal:  {},
	ModeShadow:     {},
	ModeLive:       {},
}

var deepInternalAccessFeatures = map[string]struct{}{
	"activations":         {},
	"gradients":           {},
	"hidden_states":       {},
	"kv_cache":            {},
	"kv_context":          {},
	"kv_state":            {},
	"logits":              {},
	"model_internals":     {},
	"model_weights":       {},
	"steering_hooks":      {},
	"token_probabilities": {},
	"weights":             {},
}

// ValidateManifest performs semantic validation that JSON Schema cannot
// express, including uniqueness of declared capability/tool names and version
// field parsing.
func ValidateManifest(m schema.CapabilityManifest) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	for _, field := range []struct {
		name  string
		value string
	}{
		{"adaptor_id", m.AdaptorID},
		{"agent_id", m.AgentID},
		{"agent_class", m.AgentClass},
		{"version", m.Version},
	} {
		appendErr(validateRequired(field.name, field.value))
	}
	appendErr(validateEnum("access_profile", m.AccessProfile, accessProfiles))
	appendErr(validateStringList("modalities", m.Modalities, true))

	capabilityNames := make(map[string]struct{}, len(m.Capabilities))
	for i, capability := range m.Capabilities {
		prefix := fmt.Sprintf("capabilities[%d]", i)
		appendErr(validateRequired(prefix+".name", capability.Name))
		appendErr(validateEnum(prefix+".hook_kind", capability.HookKind, hookKinds))
		if name := strings.TrimSpace(capability.Name); name != "" {
			if _, ok := capabilityNames[name]; ok {
				appendErr(fmt.Errorf("capabilities contains duplicate name %q", name))
			} else {
				capabilityNames[name] = struct{}{}
			}
		}
	}

	toolNames := make(map[string]struct{}, len(m.Tools))
	for i, tool := range m.Tools {
		prefix := fmt.Sprintf("tools[%d]", i)
		appendErr(validateRequired(prefix+".name", tool.Name))
		if tool.Kind != nil {
			appendErr(validateEnum(prefix+".kind", *tool.Kind, toolKinds))
		}
		appendErr(validateOptional(prefix+".description", tool.Description))
		if name := strings.TrimSpace(tool.Name); name != "" {
			if _, ok := toolNames[name]; ok {
				appendErr(fmt.Errorf("tools contains duplicate name %q", name))
			} else {
				toolNames[name] = struct{}{}
			}
		}
	}

	appendErr(validateStringList("simulation_io.sensors", m.SimulationIO.Sensors, false))
	appendErr(validateStringList("simulation_io.actuators", m.SimulationIO.Actuators, false))
	appendErr(validateStringList("simulation_io.tools", m.SimulationIO.Tools, false))
	appendErr(validateEnumStrings("memory_context_ops", m.MemoryContextOps, memoryContextOperations, false))
	appendErr(validateStringList("control_hooks", m.ControlHooks, false))
	appendErr(validateEnumStrings("supported_modes", m.SupportedModes, executionModes, true))
	appendErr(validateStringList("limitations", m.Limitations, false))
	appendErr(validateVersionFields(m.SchemaVersion, m.ContractVersion, &m.ManifestVersion))

	return errors.Join(errs...)
}

func validateEnumStrings(field string, values []string, allowed map[string]struct{}, requireNonEmpty bool) error {
	var errs []error
	if err := validateStringList(field, values, requireNonEmpty); err != nil {
		errs = append(errs, err)
	}
	for _, value := range values {
		if err := validateEnum(field, value, allowed); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// ValidateProfileDeclaration validates access-profile semantics, including the
// rule that closed/shallow profiles never require deep model internals
// (LP-REQ-002, LP-REQ-014).
func ValidateProfileDeclaration(p schema.ProfileDeclaration) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	appendErr(validateRequired("profile_id", p.ProfileID))
	appendErr(validateEnum("kind", p.Kind, accessProfiles))
	appendErr(validateStringList("required_access", p.RequiredAccess, false))
	appendErr(validateStringList("optional_features", p.OptionalFeatures, false))
	appendErr(validateStringList("unsupported", p.Unsupported, false))
	appendErr(validateVersionFields(p.SchemaVersion, p.ContractVersion, p.ManifestVersion))

	required := make(map[string]struct{}, len(p.RequiredAccess))
	for _, feature := range p.RequiredAccess {
		required[feature] = struct{}{}
	}
	optional := make(map[string]struct{}, len(p.OptionalFeatures))
	for _, feature := range p.OptionalFeatures {
		optional[feature] = struct{}{}
		if _, ok := required[feature]; ok {
			appendErr(fmt.Errorf("feature %q cannot be both required_access and optional_features", feature))
		}
	}
	for _, feature := range p.Unsupported {
		if _, ok := required[feature]; ok {
			appendErr(fmt.Errorf("feature %q cannot be both required_access and unsupported", feature))
		}
		if _, ok := optional[feature]; ok {
			appendErr(fmt.Errorf("feature %q cannot be both optional_features and unsupported", feature))
		}
	}

	if p.Kind == AccessProfileClosedShallow {
		for _, feature := range p.RequiredAccess {
			if isDeepInternalAccess(feature) {
				appendErr(fmt.Errorf("closed_shallow profile must not require deep model access: %q", feature))
			}
		}
		for _, feature := range p.OptionalFeatures {
			if isDeepInternalAccess(feature) {
				appendErr(fmt.Errorf("closed_shallow profile must not declare deep model access: %q", feature))
			}
		}
	}

	return errors.Join(errs...)
}

func isDeepInternalAccess(feature string) bool {
	_, ok := deepInternalAccessFeatures[strings.ToLower(strings.TrimSpace(feature))]
	return ok
}

// ValidateCapabilityProbeResult validates probe-result semantics beyond JSON
// Schema, including timestamp parsing and requiring a reason when a capability
// is unavailable.
func ValidateCapabilityProbeResult(p schema.CapabilityProbeResult) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	appendErr(validateRequired("capability", p.Capability))
	appendErr(validateRequired("environment", p.Environment))
	appendErr(validateTimestamp("checked_at", p.CheckedAt))
	appendErr(validateOptional("reason", p.Reason))
	appendErr(validateOptional("evidence", p.Evidence))
	if !p.Available && (p.Reason == nil || strings.TrimSpace(*p.Reason) == "") {
		appendErr(fmt.Errorf("reason is required when available is false"))
	}
	appendErr(validateVersionFields(p.SchemaVersion, p.ContractVersion, p.ManifestVersion))
	return errors.Join(errs...)
}

// CompareCapabilityProbe compares a probe result with the manifest's declared
// capability claim (LP-REQ-003, INV-02).
func CompareCapabilityProbe(manifest schema.CapabilityManifest, probe schema.CapabilityProbeResult) error {
	if err := ValidateManifest(manifest); err != nil {
		return fmt.Errorf("invalid manifest: %w", err)
	}
	if err := ValidateCapabilityProbeResult(probe); err != nil {
		return fmt.Errorf("invalid probe result: %w", err)
	}
	return compareCapabilityProbe(manifest, probe)
}

// CompareCapabilityProbes compares a complete probe set against the manifest.
// Every declared capability must have exactly one probe, and undeclared probe
// results are mismatches.
func CompareCapabilityProbes(manifest schema.CapabilityManifest, probes []schema.CapabilityProbeResult) error {
	if err := ValidateManifest(manifest); err != nil {
		return fmt.Errorf("invalid manifest: %w", err)
	}

	var errs []error
	seen := make(map[string]struct{}, len(probes))
	for _, probe := range probes {
		if err := ValidateCapabilityProbeResult(probe); err != nil {
			errs = append(errs, fmt.Errorf("invalid probe result for %q: %w", probe.Capability, err))
			continue
		}
		if _, ok := seen[probe.Capability]; ok {
			errs = append(errs, fmt.Errorf("duplicate probe result for capability %q", probe.Capability))
			continue
		}
		seen[probe.Capability] = struct{}{}
		if err := compareCapabilityProbe(manifest, probe); err != nil {
			errs = append(errs, err)
		}
	}
	for _, capability := range manifest.Capabilities {
		if _, ok := seen[capability.Name]; !ok {
			errs = append(errs, fmt.Errorf("missing probe result for declared capability %q", capability.Name))
		}
	}
	return errors.Join(errs...)
}

func compareCapabilityProbe(manifest schema.CapabilityManifest, probe schema.CapabilityProbeResult) error {
	for _, capability := range manifest.Capabilities {
		if capability.Name != probe.Capability {
			continue
		}
		if capability.Available != probe.Available {
			return fmt.Errorf("capability %q availability mismatch: manifest claims %t, probe reports %t", probe.Capability, capability.Available, probe.Available)
		}
		return nil
	}
	return fmt.Errorf("probe result references undeclared capability %q", probe.Capability)
}
