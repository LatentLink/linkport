package space

import (
	"errors"
	"fmt"
	"slices"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/domainprofiles"
)

// ProfileID is the canonical space/satellite domain profile identifier.
const ProfileID = "space"

// DefaultPack returns the space/satellite reference domain profile pack.
func DefaultPack() domainprofiles.Pack {
	return domainprofiles.Pack{
		ProfileID:           ProfileID,
		Version:             "1.0.0",
		CoreContractVersion: contract.DefaultContractVersion,
		ServiceDescriptors: []contract.ServiceDescriptor{
			telemetryDescriptor(),
			payloadCommandDescriptor(),
		},
		Constraints: []domainprofiles.Constraint{
			{ID: "space.contact_window", Ref: "schema://constraint/space-contact-window", Description: "Opaque ground-contact-window reference."},
			{ID: "space.store_forward", Ref: "schema://constraint/space-store-forward", Description: "Opaque store-and-forward/eventual-sync reference."},
			{ID: "space.power_thermal", Ref: "schema://constraint/space-power-thermal", Description: "Opaque power/thermal resource-budget reference."},
			{ID: "space.command_authorization", Ref: "schema://constraint/space-command-authorization", Description: "Opaque command authorization/lease reference."},
			{ID: "space.audit", Ref: "schema://constraint/space-audit", Description: "Opaque audit/replay evidence reference."},
		},
		MockServices: []domainprofiles.MockService{
			{
				ServiceID:      "space.satellite.telemetry",
				ScenarioID:     "space-telemetry-nominal",
				QueryPayload:   map[string]any{"telemetry": "nominal", "domain": ProfileID},
				ObservePayload: map[string]any{"contact_window": "open", "domain": ProfileID},
				StreamFrames: []map[string]any{
					{"frame": 1, "domain": ProfileID},
					{"frame": 2, "domain": ProfileID},
				},
			},
			{
				ServiceID:               "space.satellite.payload",
				ScenarioID:              "space-payload-command",
				Arguments:               map[string]any{"mode": "simulated", "command_window": "next_contact"},
				CommandEvidence:         map[string]any{"payload_command_completed": true, "domain": ProfileID},
				OperationTerminalResult: map[string]any{"payload_command_cancelled": true, "domain": ProfileID},
			},
		},
		ConformanceCriteria: []domainprofiles.Criterion{
			{
				ID:          "space.domain_profile_matches",
				Requirement: "LP-REQ-031",
				Description: "Every space pack descriptor must declare domain_profile=space.",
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
				ID:          "space.telemetry_contact_and_resource_metadata",
				Requirement: "LP-REQ-028",
				Description: "Space telemetry is read-only with contact-window/store-forward/power-thermal constraints and offline link metadata.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					descriptor, ok := descriptorByID(descriptors, "space.satellite.telemetry")
					if !ok {
						return errors.New("space telemetry descriptor missing")
					}
					if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceCommand) ||
						contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceLongRunning) {
						return fmt.Errorf("telemetry service %q must remain read-only", descriptor.ServiceID)
					}
					for _, ref := range []string{
						"schema://constraint/space-contact-window",
						"schema://constraint/space-store-forward",
						"schema://constraint/space-power-thermal",
					} {
						if !slices.Contains(descriptor.ConstraintsRef, ref) {
							return fmt.Errorf("telemetry service %q missing constraint ref %q", descriptor.ServiceID, ref)
						}
					}
					if !descriptor.Link.OfflineCapable || descriptor.Link.StoreForward == nil || !*descriptor.Link.StoreForward || descriptor.Link.DelayTolerance == nil {
						return fmt.Errorf("telemetry service %q must declare offline-capable store-and-forward delay metadata", descriptor.ServiceID)
					}
					return nil
				},
			},
			{
				ID:          "space.payload_command_authorization_and_audit",
				Requirement: "LP-REQ-025",
				Description: "Space payload command declares authorization, contact/resource/audit constraints, identity/attestation, and telemetry replay.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					descriptor, ok := descriptorByID(descriptors, "space.satellite.payload")
					if !ok {
						return errors.New("space payload command descriptor missing")
					}
					if !descriptor.Authority.AuthorizationRequired || descriptor.Authority.AuthorizationScope == nil || *descriptor.Authority.AuthorizationScope == "" {
						return fmt.Errorf("payload command service %q must declare authorization requirement and scope", descriptor.ServiceID)
					}
					for _, ref := range []string{
						"schema://constraint/space-contact-window",
						"schema://constraint/space-store-forward",
						"schema://constraint/space-power-thermal",
						"schema://constraint/space-command-authorization",
						"schema://constraint/space-audit",
					} {
						if !slices.Contains(descriptor.ConstraintsRef, ref) {
							return fmt.Errorf("payload command service %q missing constraint ref %q", descriptor.ServiceID, ref)
						}
					}
					if descriptor.Effect.EffectClass != "payload_command" || descriptor.Effect.RiskClass != "safety_critical" {
						return fmt.Errorf("payload command service %q must declare payload_command/safety-critical effect metadata", descriptor.ServiceID)
					}
					if descriptor.Resources.BudgetRef == nil ||
						descriptor.Telemetry.Replay == nil || !*descriptor.Telemetry.Replay ||
						descriptor.Telemetry.Provenance == nil || !*descriptor.Telemetry.Provenance {
						return fmt.Errorf("payload command service %q must declare resource budget and telemetry provenance/replay", descriptor.ServiceID)
					}
					if !descriptor.Trust.IdentityRequired || descriptor.Trust.AttestationRef == nil {
						return fmt.Errorf("payload command service %q must declare identity/attestation evidence requirements", descriptor.ServiceID)
					}
					return nil
				},
			},
		},
		BindingAssumptions: []string{
			"Payload controller, bus/telemetry, ground-link gateway, and orbit/contact scheduler bindings are separate protocol-neutral packages.",
			"Contact-window scheduling and power/thermal decisions remain external to Linkport; the pack carries opaque references and metadata only.",
			"The pack contains no orbit, contact-scheduling, or wire-format implementation.",
		},
		Traceability: []string{"LP-REQ-031", "LP-REQ-024", "LP-REQ-025", "LP-REQ-028", "LP-REQ-029", "LP-REQ-034"},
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
		ServiceID:  "space.satellite.telemetry",
		EndpointID: "space-endpoint",
	})
	d.ConstraintsRef = []string{
		"schema://constraint/space-contact-window",
		"schema://constraint/space-store-forward",
		"schema://constraint/space-power-thermal",
	}
	d.Timing.Freshness = new("10m")
	d.Timing.ValidityWindow = new("1h")
	d.Resources = contract.ServiceDescriptorResources{
		BudgetRef: new("schema://budget/space-telemetry"),
		Cost:      map[string]any{"compute": 1, "bandwidth": 1},
	}
	d.Link = contract.ServiceDescriptorLink{
		RequiredConnectivity: contract.LinkStateIntermittent,
		OfflineCapable:       true,
		StoreForward:         new(true),
		DelayTolerance:       new("6h"),
	}
	d.Telemetry.Events = []string{"query", "observe", "stream", "link_state", "contact_window", "fallback"}
	d.Limitations = []string{"Reference space telemetry fixture; illustrative metadata; contact/power decisions external"}
	return d
}

func payloadCommandDescriptor() contract.ServiceDescriptor {
	d := domainprofiles.EffectfulDescriptorTemplate(domainprofiles.DescriptorTemplate{
		ProfileID:  ProfileID,
		ServiceID:  "space.satellite.payload",
		EndpointID: "space-endpoint",
	})
	d.ConstraintsRef = []string{
		"schema://constraint/space-contact-window",
		"schema://constraint/space-store-forward",
		"schema://constraint/space-power-thermal",
		"schema://constraint/space-command-authorization",
		"schema://constraint/space-audit",
	}
	d.Authority.AuthorizationScope = new("space-payload-command")
	d.Authority.PolicyRef = new("policy://space/payload/1")
	d.Effect = contract.ServiceDescriptorEffect{
		EffectClass: "payload_command",
		RiskClass:   "safety_critical",
		Reversible:  true,
		Idempotency: "idempotent_key",
		SideEffects: []string{"payload_command"},
	}
	d.Timing.Freshness = new("10m")
	d.Timing.ValidityWindow = new("1h")
	d.Resources = contract.ServiceDescriptorResources{
		BudgetRef: new("schema://budget/space-power-thermal"),
		Cost:      map[string]any{"energy": 1, "thermal": 1, "bandwidth": 1},
	}
	d.Link = contract.ServiceDescriptorLink{
		RequiredConnectivity: contract.LinkStateIntermittent,
		OfflineCapable:       true,
		StoreForward:         new(true),
		DelayTolerance:       new("6h"),
	}
	d.Failure.FailureModes = []string{"timeout", "unavailable", "contact_window_missed"}
	d.Telemetry.Events = []string{"command", "authorization", "state_transition", "cancel", "fallback", "abort", "audit"}
	d.Trust = contract.ServiceDescriptorTrust{
		IdentityRequired:   true,
		AttestationRef:     new("attestation://space/bus/1"),
		RevocationHandling: new("quarantine"),
	}
	d.Limitations = []string{"Reference space payload command fixture; illustrative metadata; no orbit/scheduler or policy decision logic"}
	return d
}
