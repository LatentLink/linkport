package generic

import (
	"errors"
	"fmt"
	"slices"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/domainprofiles"
)

// ProfileID is the canonical generic domain profile identifier.
const ProfileID = "generic"

// DefaultPack returns the generic domain profile pack with reference service
// descriptors, constraints, mock scenarios, and conformance criteria.
func DefaultPack() domainprofiles.Pack {
	return domainprofiles.Pack{
		ProfileID:           ProfileID,
		Version:             "1.0.0",
		CoreContractVersion: contract.DefaultContractVersion,
		ServiceDescriptors: []contract.ServiceDescriptor{
			observationDescriptor(),
			actionDescriptor(),
		},
		Constraints: []domainprofiles.Constraint{
			{
				ID:          "generic.safety_envelope",
				Ref:         "schema://constraint/generic-safety-envelope",
				Description: "Opaque safety-envelope reference; bounds and decisions remain external.",
			},
			{
				ID:          "generic.authorization",
				Ref:         "schema://constraint/generic-authorization",
				Description: "Authorization/lease reference for effectful generic services.",
			},
			{
				ID:          "generic.visibility",
				Ref:         "schema://constraint/generic-visibility",
				Description: "Classification/visibility reference preserving agent/evaluator separation.",
			},
		},
		MockServices: []domainprofiles.MockService{
			{
				ServiceID:      "platform.generic.observe",
				ScenarioID:     "generic-observe-state",
				QueryPayload:   map[string]any{"state": "nominal", "domain": ProfileID},
				ObservePayload: map[string]any{"observed": true, "domain": ProfileID},
				StreamFrames: []map[string]any{
					{"frame": 1, "domain": ProfileID},
					{"frame": 2, "domain": ProfileID},
				},
			},
			{
				ServiceID:               "platform.generic.action",
				ScenarioID:              "generic-action-request",
				Arguments:               map[string]any{"action": "move", "target": "waypoint-1"},
				CommandEvidence:         map[string]any{"generic": "completed"},
				OperationTerminalResult: map[string]any{"generic": "cancelled"},
			},
		},
		ConformanceCriteria: []domainprofiles.Criterion{
			{
				ID:          "generic.domain_profile_matches",
				Requirement: "LP-REQ-031",
				Description: "Every generic pack descriptor must declare domain_profile=generic.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					var errs []error
					for _, descriptor := range descriptors {
						if descriptor.DomainProfile != ProfileID {
							errs = append(errs, fmt.Errorf("service %q domain_profile = %q, want %q", descriptor.ServiceID, descriptor.DomainProfile, ProfileID))
						}
					}
					return errors.Join(errs...)
				},
			},
			{
				ID:          "generic.effectful_requires_authorization",
				Requirement: "LP-REQ-025",
				Description: "Generic effectful services must declare authorization, constraints, and effect/timing metadata.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					var errs []error
					for _, descriptor := range descriptors {
						effectful := contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceCommand) ||
							contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceLongRunning)
						if !effectful {
							continue
						}
						if !descriptor.Authority.AuthorizationRequired || descriptor.Authority.AuthorizationScope == nil || *descriptor.Authority.AuthorizationScope == "" {
							errs = append(errs, fmt.Errorf("effectful service %q must declare authorization_required and authorization_scope", descriptor.ServiceID))
						}
						if len(descriptor.ConstraintsRef) == 0 {
							errs = append(errs, fmt.Errorf("effectful service %q must declare constraints_ref", descriptor.ServiceID))
						}
						if descriptor.Effect.EffectClass == "" || descriptor.Effect.RiskClass == "" || descriptor.Effect.Idempotency == "" {
							errs = append(errs, fmt.Errorf("effectful service %q must declare effect metadata", descriptor.ServiceID))
						}
						if descriptor.Timing.Deadline == nil || descriptor.Timing.Timebase == nil {
							errs = append(errs, fmt.Errorf("effectful service %q must declare timing deadline and timebase", descriptor.ServiceID))
						}
					}
					return errors.Join(errs...)
				},
			},
			{
				ID:          "generic.readonly_observation_boundary",
				Requirement: "LP-REQ-024",
				Description: "Generic observation service is read-only and references the visibility constraint.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					for _, descriptor := range descriptors {
						if descriptor.ServiceID != "platform.generic.observe" {
							continue
						}
						if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceCommand) ||
							contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceLongRunning) {
							return fmt.Errorf("observation service %q must remain read-only", descriptor.ServiceID)
						}
						if !slices.Contains(descriptor.ConstraintsRef, "schema://constraint/generic-visibility") {
							return fmt.Errorf("observation service %q must reference generic visibility constraint", descriptor.ServiceID)
						}
						return nil
					}
					return errors.New("generic observation service descriptor missing")
				},
			},
		},
		BindingAssumptions: []string{
			"Provider bindings are protocol-neutral; no wire format or transport is prescribed.",
			"Mock services exercise the same northbound contract without live models or network access.",
			"Core contract remains domain-neutral; this pack adds descriptors, constraints, and criteria only.",
		},
		Traceability: []string{"LP-REQ-031", "LP-REQ-023", "LP-REQ-024", "LP-REQ-025", "LP-REQ-030"},
	}
}

func observationDescriptor() contract.ServiceDescriptor {
	return contract.ServiceDescriptor{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		ServiceID:          "platform.generic.observe",
		EndpointID:         "generic-endpoint",
		ServiceClass:       contract.ServiceClassObservationPerception,
		DomainProfile:      ProfileID,
		ServiceVersion:     "1.0.0",
		AccessProfile:      contract.AccessProfileMockSimulated,
		ConformanceProfile: "domain-" + ProfileID,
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
			Output:      new("schema://generic/observation"),
			Observation: new("schema://generic/observation"),
		},
		Semantics: contract.ServiceDescriptorSemantics{
			PostconditionsRef: new("schema://generic/observation-postcondition"),
		},
		ConstraintsRef: []string{"schema://constraint/generic-visibility"},
		Authority: contract.ServiceDescriptorAuthority{
			AuthorizationRequired: false,
			AuthorizationScope:    new("generic-read"),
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
			BudgetRef: new("schema://budget/generic-read"),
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
		Limitations:   []string{"Generic read-only observation fixture"},
		Deprecated:    false,
		Compatibility: contract.ServiceDescriptorCompatibility{MinContractVersion: "0.1.0", MaxContractVersion: new("0.9.0")},
	}
}

func actionDescriptor() contract.ServiceDescriptor {
	return contract.ServiceDescriptor{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		ServiceID:          "platform.generic.action",
		EndpointID:         "generic-endpoint",
		ServiceClass:       contract.ServiceClassActionEffector,
		DomainProfile:      ProfileID,
		ServiceVersion:     "1.0.0",
		AccessProfile:      contract.AccessProfileMockSimulated,
		ConformanceProfile: "domain-" + ProfileID,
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
			Input:       new("schema://generic/action-input"),
			Output:      new("schema://generic/action-output"),
			Observation: new("schema://generic/action-observation"),
		},
		Semantics: contract.ServiceDescriptorSemantics{
			PreconditionsRef:      new("schema://generic/action-precondition"),
			PostconditionsRef:     new("schema://generic/action-postcondition"),
			CompletionEvidenceRef: new("schema://generic/action-evidence"),
		},
		ConstraintsRef: []string{
			"schema://constraint/generic-safety-envelope",
			"schema://constraint/generic-authorization",
		},
		Authority: contract.ServiceDescriptorAuthority{
			AuthorizationRequired: true,
			AuthorizationScope:    new("generic-operation"),
			PolicyRef:             new("policy://generic/1"),
			HumanOverride:         new(true),
			LeaseAllowed:          new(true),
		},
		Effect: contract.ServiceDescriptorEffect{
			EffectClass: "generic_action",
			RiskClass:   "safety_critical",
			Reversible:  true,
			Idempotency: "idempotent_key",
			SideEffects: []string{"generic_action"},
		},
		Timing: contract.ServiceDescriptorTiming{
			Deadline:       new("30s"),
			LatencyBudget:  new("5s"),
			Freshness:      new("5s"),
			Timebase:       new("monotonic"),
			ValidityWindow: new("60s"),
		},
		Resources: contract.ServiceDescriptorResources{
			BudgetRef: new("schema://budget/generic-action"),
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
		Limitations:   []string{"Generic effectful fixture; policy/authority decisions remain external"},
		Deprecated:    false,
		Compatibility: contract.ServiceDescriptorCompatibility{MinContractVersion: "0.1.0", MaxContractVersion: new("0.9.0")},
	}
}
