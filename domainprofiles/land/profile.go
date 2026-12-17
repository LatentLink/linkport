package land

import (
	"errors"
	"fmt"
	"slices"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/domainprofiles"
)

// ProfileID is the canonical land/ground-vehicle domain profile identifier.
const ProfileID = "land"

// DefaultPack returns the land/ground-robots reference domain profile pack.
func DefaultPack() domainprofiles.Pack {
	return domainprofiles.Pack{
		ProfileID:           ProfileID,
		Version:             "1.0.0",
		CoreContractVersion: contract.DefaultContractVersion,
		ServiceDescriptors: []contract.ServiceDescriptor{
			telemetryDescriptor(),
			mobilityDescriptor(),
		},
		Constraints: []domainprofiles.Constraint{
			{ID: "land.geofence", Ref: "schema://constraint/land-geofence", Description: "Opaque ground geofence/operating-envelope reference; bounds are evaluated externally."},
			{ID: "land.operating_envelope", Ref: "schema://constraint/land-operating-envelope", Description: "Opaque terrain/slope/operating-envelope reference."},
			{ID: "land.terrain_obstacle", Ref: "schema://constraint/land-terrain-obstacle", Description: "Opaque terrain/obstacle constraint reference."},
			{ID: "land.link_loss", Ref: "schema://constraint/land-link-loss", Description: "Opaque link-loss/degraded-comms behavior reference."},
			{ID: "land.safety_fallback", Ref: "schema://constraint/land-safety-fallback", Description: "Opaque safety fallback/abort behavior reference."},
			{ID: "land.authorization", Ref: "schema://constraint/land-authorization", Description: "Opaque mission authorization/lease reference."},
		},
		MockServices: []domainprofiles.MockService{
			{
				ServiceID:      "land.robot.telemetry",
				ScenarioID:     "land-telemetry-nominal",
				QueryPayload:   map[string]any{"telemetry": "nominal", "domain": ProfileID},
				ObservePayload: map[string]any{"link_state": contract.LinkStateIntermittent, "domain": ProfileID},
				StreamFrames: []map[string]any{
					{"frame": 1, "domain": ProfileID},
					{"frame": 2, "domain": ProfileID},
				},
			},
			{
				ServiceID:               "land.robot.mobility",
				ScenarioID:              "land-mobility-request",
				Arguments:               map[string]any{"route": "route-001", "speed_limit": "safe"},
				CommandEvidence:         map[string]any{"mobility_completed": true, "domain": ProfileID},
				OperationTerminalResult: map[string]any{"mobility_cancelled": true, "domain": ProfileID},
			},
		},
		ConformanceCriteria: []domainprofiles.Criterion{
			{
				ID:          "land.domain_profile_matches",
				Requirement: "LP-REQ-031",
				Description: "Every land pack descriptor must declare domain_profile=land.",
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
				ID:          "land.telemetry_degraded_metadata",
				Requirement: "LP-REQ-028",
				Description: "Land telemetry is read-only and declares geofence/terrain/link-loss constraints and offline links.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					descriptor, ok := descriptorByID(descriptors, "land.robot.telemetry")
					if !ok {
						return errors.New("land telemetry descriptor missing")
					}
					if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceCommand) ||
						contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceLongRunning) {
						return fmt.Errorf("telemetry service %q must remain read-only", descriptor.ServiceID)
					}
					for _, ref := range []string{"schema://constraint/land-geofence", "schema://constraint/land-terrain-obstacle", "schema://constraint/land-link-loss"} {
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
				ID:          "land.mobility_safety_metadata",
				Requirement: "LP-REQ-025",
				Description: "Land mobility action declares authorization, geofence/operating-envelope/terrain/link/safety constraints, effect metadata, and fallback.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					descriptor, ok := descriptorByID(descriptors, "land.robot.mobility")
					if !ok {
						return errors.New("land mobility descriptor missing")
					}
					if !descriptor.Authority.AuthorizationRequired || descriptor.Authority.AuthorizationScope == nil || *descriptor.Authority.AuthorizationScope == "" {
						return fmt.Errorf("mobility service %q must declare authorization requirement and scope", descriptor.ServiceID)
					}
					for _, ref := range []string{
						"schema://constraint/land-geofence",
						"schema://constraint/land-operating-envelope",
						"schema://constraint/land-terrain-obstacle",
						"schema://constraint/land-link-loss",
						"schema://constraint/land-safety-fallback",
						"schema://constraint/land-authorization",
					} {
						if !slices.Contains(descriptor.ConstraintsRef, ref) {
							return fmt.Errorf("mobility service %q missing constraint ref %q", descriptor.ServiceID, ref)
						}
					}
					if descriptor.Effect.EffectClass != "mobility" || descriptor.Effect.RiskClass != "safety_critical" {
						return fmt.Errorf("mobility service %q must declare mobility/safety-critical effect metadata", descriptor.ServiceID)
					}
					if descriptor.Timing.Deadline == nil || descriptor.Timing.Timebase == nil || descriptor.Resources.BudgetRef == nil {
						return fmt.Errorf("mobility service %q must declare timing and resource metadata", descriptor.ServiceID)
					}
					if !descriptor.Link.OfflineCapable || descriptor.Link.StoreForward == nil || !*descriptor.Link.StoreForward {
						return fmt.Errorf("mobility service %q must declare offline-capable store-and-forward link metadata", descriptor.ServiceID)
					}
					return nil
				},
			},
		},
		BindingAssumptions: []string{
			"Vehicle controller, sensor suite, mission service, and simulation bindings are separate protocol-neutral packages.",
			"Geofence, terrain/obstacle, and operating-envelope decisions remain external to Linkport; the pack carries opaque references only.",
			"The pack contains no autonomy, navigation, or wire-format implementation.",
		},
		Traceability: []string{"LP-REQ-031", "LP-REQ-024", "LP-REQ-025", "LP-REQ-028"},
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
	d := domainprofiles.ReadOnlyDescriptorTemplate(domainprofiles.DescriptorTemplate{
		ProfileID:  ProfileID,
		ServiceID:  "land.robot.telemetry",
		EndpointID: "land-endpoint",
	})
	d.ConstraintsRef = []string{
		"schema://constraint/land-geofence",
		"schema://constraint/land-operating-envelope",
		"schema://constraint/land-terrain-obstacle",
		"schema://constraint/land-link-loss",
	}
	d.Resources = contract.ServiceDescriptorResources{
		BudgetRef: new("schema://budget/land-telemetry"),
		Cost:      map[string]any{"compute": 1, "bandwidth": 1},
	}
	d.Link = contract.ServiceDescriptorLink{
		RequiredConnectivity: contract.LinkStateIntermittent,
		OfflineCapable:       true,
		StoreForward:         new(true),
		DelayTolerance:       new("60s"),
	}
	d.Telemetry.Events = []string{"query", "observe", "stream", "link_state", "fallback"}
	d.Limitations = []string{"Reference land telemetry fixture; illustrative metadata; no autonomy or navigation logic"}
	return d
}

func mobilityDescriptor() contract.ServiceDescriptor {
	d := domainprofiles.EffectfulDescriptorTemplate(domainprofiles.DescriptorTemplate{
		ProfileID:  ProfileID,
		ServiceID:  "land.robot.mobility",
		EndpointID: "land-endpoint",
	})
	d.ConstraintsRef = []string{
		"schema://constraint/land-geofence",
		"schema://constraint/land-operating-envelope",
		"schema://constraint/land-terrain-obstacle",
		"schema://constraint/land-link-loss",
		"schema://constraint/land-safety-fallback",
		"schema://constraint/land-authorization",
	}
	d.Authority.AuthorizationScope = new("land-mobility")
	d.Authority.PolicyRef = new("policy://land/mobility/1")
	d.Effect = contract.ServiceDescriptorEffect{
		EffectClass: "mobility",
		RiskClass:   "safety_critical",
		Reversible:  true,
		Idempotency: "idempotent_key",
		SideEffects: []string{"mobility"},
	}
	d.Resources = contract.ServiceDescriptorResources{
		BudgetRef: new("schema://budget/land-mobility"),
		Cost:      map[string]any{"compute": 1, "energy": 1},
	}
	d.Link = contract.ServiceDescriptorLink{
		RequiredConnectivity: contract.LinkStateIntermittent,
		OfflineCapable:       true,
		StoreForward:         new(true),
		DelayTolerance:       new("60s"),
	}
	d.Failure.FailureModes = []string{"timeout", "unavailable", "link_loss"}
	d.Telemetry.Events = []string{"command", "authorization", "state_transition", "cancel", "fallback", "abort"}
	d.Trust.AttestationRef = new("attestation://land/platform/1")
	d.Limitations = []string{"Reference land mobility fixture; illustrative metadata; safety fallback/authorization decisions external"}
	return d
}
