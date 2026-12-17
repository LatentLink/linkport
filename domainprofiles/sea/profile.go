package sea

import (
	"errors"
	"fmt"
	"slices"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/domainprofiles"
)

// ProfileID is the canonical sea/maritime domain profile identifier.
const ProfileID = "sea"

// DefaultPack returns the sea/maritime reference domain profile pack.
func DefaultPack() domainprofiles.Pack {
	return domainprofiles.Pack{
		ProfileID:           ProfileID,
		Version:             "1.0.0",
		CoreContractVersion: contract.DefaultContractVersion,
		ServiceDescriptors: []contract.ServiceDescriptor{
			sonarDescriptor(),
			maneuverDescriptor(),
		},
		Constraints: []domainprofiles.Constraint{
			{ID: "sea.comms_denied", Ref: "schema://constraint/sea-comms-denied", Description: "Opaque comms-denied/offline operating-mode reference."},
			{ID: "sea.link_offline", Ref: "schema://constraint/sea-link-offline", Description: "Opaque link-offline/limited-contact reference."},
			{ID: "sea.safety_envelope", Ref: "schema://constraint/sea-safety-envelope", Description: "Opaque maritime safety-envelope reference."},
			{ID: "sea.stale_context", Ref: "schema://constraint/sea-stale-context", Description: "Opaque stale-context/freshness handling reference."},
			{ID: "sea.long_horizon_authority", Ref: "schema://constraint/sea-long-horizon-authority", Description: "Opaque long-horizon authority/constraint reference."},
			{ID: "sea.authorization", Ref: "schema://constraint/sea-authorization", Description: "Opaque vessel maneuver authorization/lease reference."},
		},
		MockServices: []domainprofiles.MockService{
			{
				ServiceID:      "sea.vessel.sonar",
				ScenarioID:     "sea-sonar-nominal",
				QueryPayload:   map[string]any{"sonar": "nominal", "domain": ProfileID},
				ObservePayload: map[string]any{"context_stale": false, "domain": ProfileID},
				StreamFrames: []map[string]any{
					{"frame": 1, "domain": ProfileID},
					{"frame": 2, "domain": ProfileID},
				},
			},
			{
				ServiceID:               "sea.vessel.maneuver",
				ScenarioID:              "sea-maneuver-request",
				Arguments:               map[string]any{"heading": "north", "depth_band": "safe"},
				CommandEvidence:         map[string]any{"maneuver_completed": true, "domain": ProfileID},
				OperationTerminalResult: map[string]any{"maneuver_cancelled": true, "domain": ProfileID},
			},
		},
		ConformanceCriteria: []domainprofiles.Criterion{
			{
				ID:          "sea.domain_profile_matches",
				Requirement: "LP-REQ-031",
				Description: "Every sea pack descriptor must declare domain_profile=sea.",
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
				ID:          "sea.sonar_offline_and_stale_metadata",
				Requirement: "LP-REQ-028",
				Description: "Sea sonar observation is read-only and declares comms-denied/offline, stale-context, and safety constraints with store-forward link metadata.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					descriptor, ok := descriptorByID(descriptors, "sea.vessel.sonar")
					if !ok {
						return errors.New("sea sonar descriptor missing")
					}
					if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceCommand) ||
						contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceLongRunning) {
						return fmt.Errorf("sonar service %q must remain read-only", descriptor.ServiceID)
					}
					for _, ref := range []string{
						"schema://constraint/sea-comms-denied",
						"schema://constraint/sea-link-offline",
						"schema://constraint/sea-stale-context",
						"schema://constraint/sea-safety-envelope",
					} {
						if !slices.Contains(descriptor.ConstraintsRef, ref) {
							return fmt.Errorf("sonar service %q missing constraint ref %q", descriptor.ServiceID, ref)
						}
					}
					if !descriptor.Link.OfflineCapable || descriptor.Link.StoreForward == nil || !*descriptor.Link.StoreForward {
						return fmt.Errorf("sonar service %q must declare offline-capable store-and-forward link metadata", descriptor.ServiceID)
					}
					return nil
				},
			},
			{
				ID:          "sea.maneuver_long_horizon_authority",
				Requirement: "LP-REQ-025",
				Description: "Sea maneuver action declares authorization, safety/stale/long-horizon constraints, identity/attestation, and fallback metadata.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					descriptor, ok := descriptorByID(descriptors, "sea.vessel.maneuver")
					if !ok {
						return errors.New("sea maneuver descriptor missing")
					}
					if !descriptor.Authority.AuthorizationRequired || descriptor.Authority.AuthorizationScope == nil || *descriptor.Authority.AuthorizationScope == "" {
						return fmt.Errorf("maneuver service %q must declare authorization requirement and scope", descriptor.ServiceID)
					}
					for _, ref := range []string{
						"schema://constraint/sea-comms-denied",
						"schema://constraint/sea-link-offline",
						"schema://constraint/sea-safety-envelope",
						"schema://constraint/sea-stale-context",
						"schema://constraint/sea-long-horizon-authority",
						"schema://constraint/sea-authorization",
					} {
						if !slices.Contains(descriptor.ConstraintsRef, ref) {
							return fmt.Errorf("maneuver service %q missing constraint ref %q", descriptor.ServiceID, ref)
						}
					}
					if descriptor.Effect.EffectClass != "maneuver" || descriptor.Effect.RiskClass != "safety_critical" {
						return fmt.Errorf("maneuver service %q must declare maneuver/safety-critical effect metadata", descriptor.ServiceID)
					}
					if !descriptor.Trust.IdentityRequired || descriptor.Trust.AttestationRef == nil {
						return fmt.Errorf("maneuver service %q must declare identity/attestation evidence requirements", descriptor.ServiceID)
					}
					if !descriptor.Link.OfflineCapable || descriptor.Link.StoreForward == nil || !*descriptor.Link.StoreForward {
						return fmt.Errorf("maneuver service %q must declare offline-capable store-and-forward link metadata", descriptor.ServiceID)
					}
					return nil
				},
			},
		},
		BindingAssumptions: []string{
			"Sonar suite, navigation/control system, communications gateway, and simulation bindings are separate protocol-neutral packages.",
			"Comms-denied/offline operation, stale-context handling, and safety-envelope decisions remain external to Linkport.",
			"The pack contains no navigation, autopilot, or wire-format implementation.",
		},
		Traceability: []string{"LP-REQ-031", "LP-REQ-024", "LP-REQ-025", "LP-REQ-028", "LP-REQ-029"},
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

func sonarDescriptor() contract.ServiceDescriptor {
	d := domainprofiles.ReadOnlyDescriptorTemplate(domainprofiles.DescriptorTemplate{
		ProfileID:  ProfileID,
		ServiceID:  "sea.vessel.sonar",
		EndpointID: "sea-endpoint",
	})
	d.ConstraintsRef = []string{
		"schema://constraint/sea-comms-denied",
		"schema://constraint/sea-link-offline",
		"schema://constraint/sea-safety-envelope",
		"schema://constraint/sea-stale-context",
	}
	d.Timing.Freshness = new("30s")
	d.Timing.ValidityWindow = new("5m")
	d.Resources = contract.ServiceDescriptorResources{
		BudgetRef: new("schema://budget/sea-sonar"),
		Cost:      map[string]any{"compute": 1, "bandwidth": 1},
	}
	d.Link = contract.ServiceDescriptorLink{
		RequiredConnectivity: contract.LinkStatePartitioned,
		OfflineCapable:       true,
		StoreForward:         new(true),
		DelayTolerance:       new("1h"),
	}
	d.Telemetry.Events = []string{"query", "observe", "stream", "link_state", "fallback"}
	d.Limitations = []string{"Reference sea sonar fixture; illustrative metadata; comms/stale-context decisions external"}
	return d
}

func maneuverDescriptor() contract.ServiceDescriptor {
	d := domainprofiles.EffectfulDescriptorTemplate(domainprofiles.DescriptorTemplate{
		ProfileID:  ProfileID,
		ServiceID:  "sea.vessel.maneuver",
		EndpointID: "sea-endpoint",
	})
	d.ConstraintsRef = []string{
		"schema://constraint/sea-comms-denied",
		"schema://constraint/sea-link-offline",
		"schema://constraint/sea-safety-envelope",
		"schema://constraint/sea-stale-context",
		"schema://constraint/sea-long-horizon-authority",
		"schema://constraint/sea-authorization",
	}
	d.Authority.AuthorizationScope = new("sea-maneuver")
	d.Authority.PolicyRef = new("policy://sea/maneuver/1")
	d.Effect = contract.ServiceDescriptorEffect{
		EffectClass: "maneuver",
		RiskClass:   "safety_critical",
		Reversible:  true,
		Idempotency: "idempotent_key",
		SideEffects: []string{"maneuver"},
	}
	d.Timing.ValidityWindow = new("5m")
	d.Resources = contract.ServiceDescriptorResources{
		BudgetRef: new("schema://budget/sea-maneuver"),
		Cost:      map[string]any{"compute": 1, "energy": 1},
	}
	d.Link = contract.ServiceDescriptorLink{
		RequiredConnectivity: contract.LinkStatePartitioned,
		OfflineCapable:       true,
		StoreForward:         new(true),
		DelayTolerance:       new("1h"),
	}
	d.Failure.FailureModes = []string{"timeout", "unavailable", "link_loss"}
	d.Telemetry.Events = []string{"command", "authorization", "state_transition", "cancel", "fallback", "abort"}
	d.Trust = contract.ServiceDescriptorTrust{
		IdentityRequired:   true,
		AttestationRef:     new("attestation://sea/vessel/1"),
		RevocationHandling: new("quarantine"),
	}
	d.Limitations = []string{"Reference sea maneuver fixture; illustrative metadata; no navigation/control algorithm or policy decision logic"}
	return d
}
