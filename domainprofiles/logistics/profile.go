package logistics

import (
	"errors"
	"fmt"
	"slices"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/domainprofiles"
)

// ProfileID is the canonical logistics/fleet domain profile identifier.
const ProfileID = "logistics"

// DefaultPack returns the logistics/fleet reference domain profile pack.
func DefaultPack() domainprofiles.Pack {
	return domainprofiles.Pack{
		ProfileID:           ProfileID,
		Version:             "1.0.0",
		CoreContractVersion: contract.DefaultContractVersion,
		ServiceDescriptors: []contract.ServiceDescriptor{
			inventoryDescriptor(),
			dispatchDescriptor(),
		},
		Constraints: []domainprofiles.Constraint{
			{ID: "logistics.cargo_budget", Ref: "schema://constraint/logistics-cargo-budget", Description: "Opaque cargo/route resource-budget reference."},
			{ID: "logistics.route_dispatch", Ref: "schema://constraint/logistics-route-dispatch", Description: "Opaque route/dispatch constraint reference."},
			{ID: "logistics.degraded_comms", Ref: "schema://constraint/logistics-degraded-comms", Description: "Opaque degraded-comms/offline coordination reference."},
			{ID: "logistics.task_reallocation", Ref: "schema://constraint/logistics-task-reallocation", Description: "Opaque task-reallocation/fallback reference."},
			{ID: "logistics.authorization", Ref: "schema://constraint/logistics-authorization", Description: "Opaque dispatch authorization/lease reference."},
		},
		MockServices: []domainprofiles.MockService{
			{
				ServiceID:      "logistics.fleet.inventory",
				ScenarioID:     "logistics-inventory-snapshot",
				QueryPayload:   map[string]any{"inventory": "nominal", "domain": ProfileID},
				ObservePayload: map[string]any{"degraded_comms": false, "domain": ProfileID},
				StreamFrames: []map[string]any{
					{"frame": 1, "domain": ProfileID},
					{"frame": 2, "domain": ProfileID},
				},
			},
			{
				ServiceID:               "logistics.fleet.dispatch",
				ScenarioID:              "logistics-dispatch-request",
				Arguments:               map[string]any{"route": "route-001", "cargo": "cargo-001"},
				CommandEvidence:         map[string]any{"dispatch_completed": true, "domain": ProfileID},
				OperationTerminalResult: map[string]any{"dispatch_cancelled": true, "domain": ProfileID},
			},
		},
		ConformanceCriteria: []domainprofiles.Criterion{
			{
				ID:          "logistics.domain_profile_matches",
				Requirement: "LP-REQ-031",
				Description: "Every logistics pack descriptor must declare domain_profile=logistics.",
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
				ID:          "logistics.inventory_budget_and_degraded_metadata",
				Requirement: "LP-REQ-028",
				Description: "Logistics inventory is read-only with cargo/route/degraded-comms constraints and offline link metadata.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					descriptor, ok := descriptorByID(descriptors, "logistics.fleet.inventory")
					if !ok {
						return errors.New("logistics inventory descriptor missing")
					}
					if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceCommand) ||
						contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceLongRunning) {
						return fmt.Errorf("inventory service %q must remain read-only", descriptor.ServiceID)
					}
					for _, ref := range []string{
						"schema://constraint/logistics-cargo-budget",
						"schema://constraint/logistics-route-dispatch",
						"schema://constraint/logistics-degraded-comms",
					} {
						if !slices.Contains(descriptor.ConstraintsRef, ref) {
							return fmt.Errorf("inventory service %q missing constraint ref %q", descriptor.ServiceID, ref)
						}
					}
					if descriptor.Resources.BudgetRef == nil || !descriptor.Link.OfflineCapable || descriptor.Link.StoreForward == nil || !*descriptor.Link.StoreForward {
						return fmt.Errorf("inventory service %q must declare resource budget and offline-capable store-and-forward link metadata", descriptor.ServiceID)
					}
					return nil
				},
			},
			{
				ID:          "logistics.dispatch_reallocation_metadata",
				Requirement: "LP-REQ-025",
				Description: "Logistics dispatch action declares authorization, cargo/route/degraded/task-reallocation constraints, effect metadata, and fallback behavior.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					descriptor, ok := descriptorByID(descriptors, "logistics.fleet.dispatch")
					if !ok {
						return errors.New("logistics dispatch descriptor missing")
					}
					if !descriptor.Authority.AuthorizationRequired || descriptor.Authority.AuthorizationScope == nil || *descriptor.Authority.AuthorizationScope == "" {
						return fmt.Errorf("dispatch service %q must declare authorization requirement and scope", descriptor.ServiceID)
					}
					for _, ref := range []string{
						"schema://constraint/logistics-cargo-budget",
						"schema://constraint/logistics-route-dispatch",
						"schema://constraint/logistics-degraded-comms",
						"schema://constraint/logistics-task-reallocation",
						"schema://constraint/logistics-authorization",
					} {
						if !slices.Contains(descriptor.ConstraintsRef, ref) {
							return fmt.Errorf("dispatch service %q missing constraint ref %q", descriptor.ServiceID, ref)
						}
					}
					if descriptor.Effect.EffectClass != "dispatch" || descriptor.Resources.BudgetRef == nil {
						return fmt.Errorf("dispatch service %q must declare dispatch effect and resource budget metadata", descriptor.ServiceID)
					}
					if !descriptor.Link.OfflineCapable || descriptor.Link.StoreForward == nil || !*descriptor.Link.StoreForward {
						return fmt.Errorf("dispatch service %q must declare offline-capable store-and-forward link metadata", descriptor.ServiceID)
					}
					if descriptor.Telemetry.Provenance == nil || !*descriptor.Telemetry.Provenance ||
						descriptor.Telemetry.Replay == nil || !*descriptor.Telemetry.Replay {
						return fmt.Errorf("dispatch service %q must declare telemetry provenance and replay", descriptor.ServiceID)
					}
					return nil
				},
			},
		},
		BindingAssumptions: []string{
			"Fleet/dispatch service, vehicle sensors/controller, and database bindings are separate protocol-neutral packages.",
			"Cargo/resource budgets, route/dispatch constraints, and task reallocation decisions remain external to Linkport.",
			"The pack contains no routing/scheduling algorithm or wire-format implementation.",
		},
		Traceability: []string{"LP-REQ-031", "LP-REQ-024", "LP-REQ-025", "LP-REQ-028", "LP-REQ-030"},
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

func inventoryDescriptor() contract.ServiceDescriptor {
	d := domainprofiles.ReadOnlyDescriptorTemplate(domainprofiles.DescriptorTemplate{
		ProfileID:  ProfileID,
		ServiceID:  "logistics.fleet.inventory",
		EndpointID: "logistics-endpoint",
	})
	d.ConstraintsRef = []string{
		"schema://constraint/logistics-cargo-budget",
		"schema://constraint/logistics-route-dispatch",
		"schema://constraint/logistics-degraded-comms",
	}
	d.Resources = contract.ServiceDescriptorResources{
		BudgetRef: new("schema://budget/logistics-inventory"),
		Cost:      map[string]any{"compute": 1, "storage": 1},
	}
	d.Link = contract.ServiceDescriptorLink{
		RequiredConnectivity: contract.LinkStateIntermittent,
		OfflineCapable:       true,
		StoreForward:         new(true),
		DelayTolerance:       new("5m"),
	}
	d.Telemetry.Events = []string{"query", "observe", "stream", "link_state", "fallback"}
	d.Limitations = []string{"Reference logistics inventory fixture; illustrative metadata; routing/dispatch decisions external"}
	return d
}

func dispatchDescriptor() contract.ServiceDescriptor {
	d := domainprofiles.EffectfulDescriptorTemplate(domainprofiles.DescriptorTemplate{
		ProfileID:  ProfileID,
		ServiceID:  "logistics.fleet.dispatch",
		EndpointID: "logistics-endpoint",
	})
	d.ConstraintsRef = []string{
		"schema://constraint/logistics-cargo-budget",
		"schema://constraint/logistics-route-dispatch",
		"schema://constraint/logistics-degraded-comms",
		"schema://constraint/logistics-task-reallocation",
		"schema://constraint/logistics-authorization",
	}
	d.Authority.AuthorizationScope = new("logistics-dispatch")
	d.Authority.PolicyRef = new("policy://logistics/dispatch/1")
	d.Effect = contract.ServiceDescriptorEffect{
		EffectClass: "dispatch",
		RiskClass:   "safety_critical",
		Reversible:  true,
		Idempotency: "idempotent_key",
		SideEffects: []string{"dispatch"},
	}
	d.Resources = contract.ServiceDescriptorResources{
		BudgetRef: new("schema://budget/logistics-cargo"),
		Cost:      map[string]any{"compute": 1, "storage": 1, "energy": 1},
	}
	d.Link = contract.ServiceDescriptorLink{
		RequiredConnectivity: contract.LinkStateIntermittent,
		OfflineCapable:       true,
		StoreForward:         new(true),
		DelayTolerance:       new("5m"),
	}
	d.Failure.FailureModes = []string{"timeout", "unavailable", "degraded_comms"}
	d.Telemetry.Events = []string{"command", "authorization", "state_transition", "cancel", "fallback", "task_reallocation"}
	d.Limitations = []string{"Reference logistics dispatch fixture; illustrative metadata; no routing/scheduling or policy decision logic"}
	return d
}
