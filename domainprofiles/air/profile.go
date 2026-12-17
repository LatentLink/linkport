package air

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/domainprofiles"
)

// ProfileID is the canonical air/drones domain profile identifier.
const ProfileID = "air"

// DefaultPack returns the air/drones reference domain profile pack.
func DefaultPack() domainprofiles.Pack {
	return domainprofiles.Pack{
		ProfileID:           ProfileID,
		Version:             "1.0.0",
		CoreContractVersion: contract.DefaultContractVersion,
		ServiceDescriptors: []contract.ServiceDescriptor{
			telemetryDescriptor(),
			waypointDescriptor(),
		},
		Constraints: []domainprofiles.Constraint{
			{
				ID:          "air.geofence",
				Ref:         "schema://constraint/air-geofence",
				Description: "Opaque geofence/operating-envelope reference; bounds are evaluated externally.",
			},
			{
				ID:          "air.safety_envelope",
				Ref:         "schema://constraint/air-safety-envelope",
				Description: "Opaque flight safety-envelope reference.",
			},
			{
				ID:          "air.battery_thermal",
				Ref:         "schema://constraint/air-battery-thermal",
				Description: "Opaque battery/thermal resource-envelope reference.",
			},
			{
				ID:          "air.authorization",
				Ref:         "schema://constraint/air-authorization",
				Description: "Opaque mission authorization/lease reference.",
			},
			{
				ID:          "air.link_loss",
				Ref:         "schema://constraint/air-link-loss",
				Description: "Opaque link-loss/degraded-comms behavior reference.",
			},
			{
				ID:          "air.sensor_freshness",
				Ref:         "schema://constraint/air-sensor-freshness",
				Description: "Opaque telemetry freshness/staleness reference.",
			},
		},
		MockServices: []domainprofiles.MockService{
			{
				ServiceID:      "air.uav.telemetry",
				ScenarioID:     "air-telemetry-nominal",
				QueryPayload:   map[string]any{"telemetry": "nominal", "domain": ProfileID},
				ObservePayload: map[string]any{"link_state": contract.LinkStateIntermittent, "domain": ProfileID},
				StreamFrames: []map[string]any{
					{"frame": 1, "domain": ProfileID},
					{"frame": 2, "domain": ProfileID},
				},
			},
			{
				ServiceID:               "air.uav.waypoint",
				ScenarioID:              "air-waypoint-request",
				Arguments:               map[string]any{"waypoint": "wp-001", "mode": "simulated"},
				CommandEvidence:         map[string]any{"waypoint_reached": true, "domain": ProfileID},
				OperationTerminalResult: map[string]any{"waypoint_cancelled": true, "domain": ProfileID},
			},
		},
		ConformanceCriteria: []domainprofiles.Criterion{
			{
				ID:          "air.domain_profile_matches",
				Requirement: "LP-REQ-031",
				Description: "Every air pack descriptor must declare domain_profile=air.",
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
				ID:          "air.telemetry_readonly_and_degraded_metadata",
				Requirement: "LP-REQ-028",
				Description: "Air telemetry is read-only and declares link-loss/freshness constraints and offline-capable link metadata.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					descriptor, ok := descriptorByID(descriptors, "air.uav.telemetry")
					if !ok {
						return errors.New("air telemetry service descriptor missing")
					}
					if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceCommand) ||
						contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceLongRunning) {
						return fmt.Errorf("telemetry service %q must remain read-only", descriptor.ServiceID)
					}
					for _, ref := range []string{"schema://constraint/air-link-loss", "schema://constraint/air-sensor-freshness"} {
						if !slices.Contains(descriptor.ConstraintsRef, ref) {
							return fmt.Errorf("telemetry service %q missing constraint ref %q", descriptor.ServiceID, ref)
						}
					}
					if !descriptor.Link.OfflineCapable || descriptor.Link.StoreForward == nil || !*descriptor.Link.StoreForward {
						return fmt.Errorf("telemetry service %q must declare offline-capable store-and-forward link metadata", descriptor.ServiceID)
					}
					return nil
				},
			},
			{
				ID:          "air.waypoint_authorization_and_safety_envelope",
				Requirement: "LP-REQ-025",
				Description: "Air waypoint action declares authorization, geofence/safety-envelope/battery constraints, effect metadata, and audit/trust fields.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					descriptor, ok := descriptorByID(descriptors, "air.uav.waypoint")
					if !ok {
						return errors.New("air waypoint service descriptor missing")
					}
					if !descriptor.Authority.AuthorizationRequired || descriptor.Authority.AuthorizationScope == nil || *descriptor.Authority.AuthorizationScope == "" {
						return fmt.Errorf("waypoint service %q must declare authorization requirement and scope", descriptor.ServiceID)
					}
					if descriptor.Authority.HumanOverride == nil || !*descriptor.Authority.HumanOverride {
						return fmt.Errorf("waypoint service %q must declare human override capability", descriptor.ServiceID)
					}
					for _, ref := range []string{
						"schema://constraint/air-geofence",
						"schema://constraint/air-safety-envelope",
						"schema://constraint/air-battery-thermal",
						"schema://constraint/air-authorization",
					} {
						if !slices.Contains(descriptor.ConstraintsRef, ref) {
							return fmt.Errorf("waypoint service %q missing constraint ref %q", descriptor.ServiceID, ref)
						}
					}
					if descriptor.Effect.EffectClass != "motion" || descriptor.Effect.RiskClass != "safety_critical" || !descriptor.Effect.Reversible {
						return fmt.Errorf("waypoint service %q must declare motion/safety-critical reversible effect metadata", descriptor.ServiceID)
					}
					if descriptor.Timing.Deadline == nil || descriptor.Timing.Timebase == nil {
						return fmt.Errorf("waypoint service %q must declare timing deadline and timebase", descriptor.ServiceID)
					}
					if descriptor.Resources.BudgetRef == nil || strings.TrimSpace(*descriptor.Resources.BudgetRef) == "" {
						return fmt.Errorf("waypoint service %q must declare a resource budget reference", descriptor.ServiceID)
					}
					if !descriptor.Link.OfflineCapable || descriptor.Link.StoreForward == nil || !*descriptor.Link.StoreForward {
						return fmt.Errorf("waypoint service %q must declare offline-capable store-and-forward link metadata", descriptor.ServiceID)
					}
					if descriptor.Telemetry.Replay == nil || !*descriptor.Telemetry.Replay ||
						descriptor.Telemetry.Provenance == nil || !*descriptor.Telemetry.Provenance {
						return fmt.Errorf("waypoint service %q must declare telemetry provenance and replay", descriptor.ServiceID)
					}
					if !descriptor.Trust.IdentityRequired || descriptor.Trust.AttestationRef == nil {
						return fmt.Errorf("waypoint service %q must declare identity/attestation evidence requirements", descriptor.ServiceID)
					}
					return nil
				},
			},
		},
		BindingAssumptions: []string{
			"Autopilot/flight-controller, sensor suite, VLA/LLM agent, and simulation API bindings are separate protocol-neutral packages.",
			"Geofence, safety-envelope, and authorization decisions remain external to Linkport; the pack carries opaque references only.",
			"The pack contains no flight-control, navigation, or wire-format implementation.",
		},
		Traceability: []string{"LP-REQ-031", "LP-REQ-024", "LP-REQ-025", "LP-REQ-027", "LP-REQ-028", "LP-REQ-029"},
	}
}

func descriptorByID(descriptors []contract.ServiceDescriptor, serviceID string) (contract.ServiceDescriptor, bool) {
	for _, descriptor := range descriptors {
		if descriptor.ServiceID == serviceID {
			return descriptor, true
		}
	}
	return contract.ServiceDescriptor{}, false
}

func telemetryDescriptor() contract.ServiceDescriptor {
	return contract.ServiceDescriptor{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		ServiceID:          "air.uav.telemetry",
		EndpointID:         "air-endpoint",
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
			Output:      new("schema://air/telemetry"),
			Observation: new("schema://air/telemetry"),
		},
		Semantics: contract.ServiceDescriptorSemantics{
			PostconditionsRef: new("schema://air/telemetry-postcondition"),
		},
		ConstraintsRef: []string{
			"schema://constraint/air-link-loss",
			"schema://constraint/air-sensor-freshness",
		},
		Authority: contract.ServiceDescriptorAuthority{
			AuthorizationRequired: false,
			AuthorizationScope:    new("air-read"),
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
			BudgetRef: new("schema://budget/air-telemetry"),
			Cost:      map[string]any{"bandwidth": 1},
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
			Events:     []string{"query", "observe", "stream", "link_state", "fallback"},
			Visibility: []string{contract.VisibilityAgent, contract.VisibilityEvaluator},
			Provenance: new(true),
			Replay:     new(true),
		},
		Trust: contract.ServiceDescriptorTrust{
			IdentityRequired:   false,
			RevocationHandling: new("quarantine"),
		},
		Limitations:   []string{"Air telemetry fixture; no flight-control or navigation logic"},
		Deprecated:    false,
		Compatibility: contract.ServiceDescriptorCompatibility{MinContractVersion: "0.1.0", MaxContractVersion: new("0.9.0")},
	}
}

func waypointDescriptor() contract.ServiceDescriptor {
	return contract.ServiceDescriptor{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		ServiceID:          "air.uav.waypoint",
		EndpointID:         "air-endpoint",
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
			Input:       new("schema://air/waypoint-input"),
			Output:      new("schema://air/waypoint-output"),
			Observation: new("schema://air/waypoint-observation"),
		},
		Semantics: contract.ServiceDescriptorSemantics{
			PreconditionsRef:      new("schema://air/waypoint-precondition"),
			PostconditionsRef:     new("schema://air/waypoint-postcondition"),
			CompletionEvidenceRef: new("schema://air/waypoint-evidence"),
		},
		ConstraintsRef: []string{
			"schema://constraint/air-geofence",
			"schema://constraint/air-safety-envelope",
			"schema://constraint/air-battery-thermal",
			"schema://constraint/air-authorization",
		},
		Authority: contract.ServiceDescriptorAuthority{
			AuthorizationRequired: true,
			AuthorizationScope:    new("air-waypoint"),
			PolicyRef:             new("policy://air/waypoint/1"),
			HumanOverride:         new(true),
			LeaseAllowed:          new(true),
		},
		Effect: contract.ServiceDescriptorEffect{
			EffectClass: "motion",
			RiskClass:   "safety_critical",
			Reversible:  true,
			Idempotency: "idempotent_key",
			SideEffects: []string{"motion"},
		},
		Timing: contract.ServiceDescriptorTiming{
			Deadline:       new("30s"),
			LatencyBudget:  new("5s"),
			Freshness:      new("5s"),
			Timebase:       new("monotonic"),
			ValidityWindow: new("60s"),
		},
		Resources: contract.ServiceDescriptorResources{
			BudgetRef: new("schema://budget/air-battery-thermal"),
			Cost:      map[string]any{"energy": 1, "thermal": 1},
		},
		Link: contract.ServiceDescriptorLink{
			RequiredConnectivity: contract.LinkStateIntermittent,
			OfflineCapable:       true,
			StoreForward:         new(true),
			DelayTolerance:       new("60s"),
		},
		Failure: contract.ServiceDescriptorFailure{
			FailureModes: []string{"timeout", "unavailable", "link_loss"},
			DegradedMode: new("hold"),
			Fallback:     new("hold_and_report"),
			Abort:        new(true),
		},
		Telemetry: contract.ServiceDescriptorTelemetry{
			Events:     []string{"command", "authorization", "state_transition", "cancel", "fallback", "abort"},
			Visibility: []string{contract.VisibilityAgent, contract.VisibilityEvaluator},
			Provenance: new(true),
			Replay:     new(true),
		},
		Trust: contract.ServiceDescriptorTrust{
			IdentityRequired:   true,
			AttestationRef:     new("attestation://air/platform/1"),
			RevocationHandling: new("quarantine"),
		},
		Limitations:   []string{"No payload release without separate authority; no targeting logic in pack"},
		Deprecated:    false,
		Compatibility: contract.ServiceDescriptorCompatibility{MinContractVersion: "0.1.0", MaxContractVersion: new("0.9.0")},
	}
}
