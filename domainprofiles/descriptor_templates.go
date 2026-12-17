package domainprofiles

import "github.com/LatentLink/linkport/contract"

// DescriptorTemplate holds the identity fields used by the shared reference
// descriptor templates for domain profile packs.
type DescriptorTemplate struct {
	ProfileID          string
	ServiceID          string
	EndpointID         string
	ServiceClass       string
	ConformanceProfile string
}

// ReadOnlyDescriptorTemplate returns a contract-valid read-only reference
// descriptor baseline. Packs override constraints/resources/link/trust/events
// as needed; all values are illustrative reference-pack metadata.
func ReadOnlyDescriptorTemplate(t DescriptorTemplate) contract.ServiceDescriptor {
	conformanceProfile := t.ConformanceProfile
	if conformanceProfile == "" {
		conformanceProfile = "domain-" + t.ProfileID
	}
	serviceClass := t.ServiceClass
	if serviceClass == "" {
		serviceClass = contract.ServiceClassObservationPerception
	}
	return contract.ServiceDescriptor{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		ServiceID:          t.ServiceID,
		EndpointID:         t.EndpointID,
		ServiceClass:       serviceClass,
		DomainProfile:      t.ProfileID,
		ServiceVersion:     "1.0.0",
		AccessProfile:      contract.AccessProfileMockSimulated,
		ConformanceProfile: conformanceProfile,
		Interfaces: []string{
			contract.ServiceInterfaceQuery,
			contract.ServiceInterfaceObserve,
			contract.ServiceInterfaceSubscribe,
			contract.ServiceInterfaceStream,
			contract.ServiceInterfaceEvent,
		},
		SupportedModes: []string{
			contract.ModeSimulation,
			contract.ModeRehearsal,
			contract.ModeShadow,
			contract.ModeLive,
		},
		SchemaRefs: contract.ServiceDescriptorSchemaRefs{
			Output:      new("schema://" + t.ProfileID + "/observation"),
			Observation: new("schema://" + t.ProfileID + "/observation"),
		},
		Semantics: contract.ServiceDescriptorSemantics{
			PostconditionsRef: new("schema://" + t.ProfileID + "/observation-postcondition"),
		},
		ConstraintsRef: []string{},
		Authority: contract.ServiceDescriptorAuthority{
			AuthorizationRequired: false,
			AuthorizationScope:    new(t.ProfileID + "-read"),
			HumanOverride:         new(false),
			LeaseAllowed:          new(false),
		},
		Effect: contract.ServiceDescriptorEffect{
			EffectClass: "read_only",
			RiskClass:   "low",
			Reversible:  true,
			Idempotency: "not_applicable",
			SideEffects: []string{},
		},
		Timing: contract.ServiceDescriptorTiming{
			Deadline:       new("10s"),
			LatencyBudget:  new("2s"),
			Freshness:      new("5s"),
			Timebase:       new("monotonic"),
			ValidityWindow: new("60s"),
		},
		Resources: contract.ServiceDescriptorResources{
			BudgetRef: new("schema://budget/" + t.ProfileID + "-read"),
			Cost:      map[string]any{"compute": 1},
		},
		Link: contract.ServiceDescriptorLink{
			RequiredConnectivity: contract.LinkStateConnected,
			OfflineCapable:       false,
			StoreForward:         new(false),
		},
		Failure: contract.ServiceDescriptorFailure{
			FailureModes: []string{"timeout"},
			DegradedMode: new("hold"),
			Fallback:     new("hold_and_report"),
			Abort:        new(true),
		},
		Telemetry: contract.ServiceDescriptorTelemetry{
			Events:     []string{"query", "observe", "stream", "fallback"},
			Visibility: []string{contract.VisibilityAgent, contract.VisibilityEvaluator},
			Provenance: new(true),
			Replay:     new(true),
		},
		Trust: contract.ServiceDescriptorTrust{
			IdentityRequired:   false,
			RevocationHandling: new("quarantine"),
		},
		Limitations:   []string{"Reference pack read-only fixture; metadata values are illustrative"},
		Deprecated:    false,
		Compatibility: contract.ServiceDescriptorCompatibility{MinContractVersion: "0.1.0", MaxContractVersion: new("0.9.0")},
	}
}

// EffectfulDescriptorTemplate returns an authorization-gated effectful
// reference descriptor baseline. Packs must set ConstraintsRef (and may override
// effect, resources, link, trust, events, and limitations) before validation.
func EffectfulDescriptorTemplate(t DescriptorTemplate) contract.ServiceDescriptor {
	conformanceProfile := t.ConformanceProfile
	if conformanceProfile == "" {
		conformanceProfile = "domain-" + t.ProfileID
	}
	serviceClass := t.ServiceClass
	if serviceClass == "" {
		serviceClass = contract.ServiceClassActionEffector
	}
	return contract.ServiceDescriptor{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		ServiceID:          t.ServiceID,
		EndpointID:         t.EndpointID,
		ServiceClass:       serviceClass,
		DomainProfile:      t.ProfileID,
		ServiceVersion:     "1.0.0",
		AccessProfile:      contract.AccessProfileMockSimulated,
		ConformanceProfile: conformanceProfile,
		Interfaces: []string{
			contract.ServiceInterfaceCommand,
			contract.ServiceInterfaceLongRunning,
			contract.ServiceInterfaceCancel,
		},
		SupportedModes: []string{
			contract.ModeSimulation,
			contract.ModeRehearsal,
			contract.ModeShadow,
			contract.ModeLive,
		},
		SchemaRefs: contract.ServiceDescriptorSchemaRefs{
			Input:       new("schema://" + t.ProfileID + "/action-input"),
			Output:      new("schema://" + t.ProfileID + "/action-output"),
			Observation: new("schema://" + t.ProfileID + "/action-observation"),
		},
		Semantics: contract.ServiceDescriptorSemantics{
			PreconditionsRef:      new("schema://" + t.ProfileID + "/action-precondition"),
			PostconditionsRef:     new("schema://" + t.ProfileID + "/action-postcondition"),
			CompletionEvidenceRef: new("schema://" + t.ProfileID + "/action-evidence"),
		},
		ConstraintsRef: []string{},
		Authority: contract.ServiceDescriptorAuthority{
			AuthorizationRequired: true,
			AuthorizationScope:    new(t.ProfileID + "-action"),
			PolicyRef:             new("policy://" + t.ProfileID + "/reference/1"),
			HumanOverride:         new(true),
			LeaseAllowed:          new(true),
		},
		Effect: contract.ServiceDescriptorEffect{
			EffectClass: t.ProfileID + "_action",
			RiskClass:   "safety_critical",
			Reversible:  true,
			Idempotency: "idempotent_key",
			SideEffects: []string{t.ProfileID + "_action"},
		},
		Timing: contract.ServiceDescriptorTiming{
			Deadline:       new("30s"),
			LatencyBudget:  new("5s"),
			Freshness:      new("5s"),
			Timebase:       new("monotonic"),
			ValidityWindow: new("60s"),
		},
		Resources: contract.ServiceDescriptorResources{
			BudgetRef: new("schema://budget/" + t.ProfileID + "-action"),
			Cost:      map[string]any{"compute": 1, "storage": 1},
		},
		Link: contract.ServiceDescriptorLink{
			RequiredConnectivity: contract.LinkStateIntermittent,
			OfflineCapable:       true,
			StoreForward:         new(true),
			DelayTolerance:       new("60s"),
		},
		Failure: contract.ServiceDescriptorFailure{
			FailureModes: []string{"timeout", "unavailable"},
			DegradedMode: new("hold"),
			Fallback:     new("hold_and_report"),
			Abort:        new(true),
		},
		Telemetry: contract.ServiceDescriptorTelemetry{
			Events:     []string{"command", "authorization", "mode_transition", "cancel", "fallback"},
			Visibility: []string{contract.VisibilityAgent, contract.VisibilityEvaluator},
			Provenance: new(true),
			Replay:     new(true),
		},
		Trust: contract.ServiceDescriptorTrust{
			IdentityRequired:   false,
			RevocationHandling: new("quarantine"),
		},
		Limitations:   []string{"Reference pack effectful fixture; policy/authority decisions remain external"},
		Deprecated:    false,
		Compatibility: contract.ServiceDescriptorCompatibility{MinContractVersion: "0.1.0", MaxContractVersion: new("0.9.0")},
	}
}
