package effects

import (
	"errors"
	"fmt"
	"slices"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/domainprofiles"
)

// ProfileID is the canonical effects/authorization-gated-workflow domain
// profile identifier.
const ProfileID = "effects"

// DefaultPack returns the effects reference domain profile pack. It models
// authorization-gated effectful workflows with opaque policy/ROE references;
// Linkport does not implement targeting, engagement, policy, or ROE decisions.
func DefaultPack() domainprofiles.Pack {
	return domainprofiles.Pack{
		ProfileID:           ProfileID,
		Version:             "1.0.0",
		CoreContractVersion: contract.DefaultContractVersion,
		ServiceDescriptors: []contract.ServiceDescriptor{
			trackDescriptor(),
			actionDescriptor(),
		},
		Constraints: []domainprofiles.Constraint{
			{ID: "effects.authorization", Ref: "schema://constraint/effects-authorization", Description: "Opaque external authorization/decision reference."},
			{ID: "effects.roe_reference", Ref: "schema://constraint/effects-roe-reference", Description: "Opaque external ROE/policy reference; Linkport does not evaluate it."},
			{ID: "effects.human_authorization_gate", Ref: "schema://constraint/effects-human-authorization-gate", Description: "Opaque human authorization/override gate reference."},
			{ID: "effects.risk_reversibility", Ref: "schema://constraint/effects-risk-reversibility", Description: "Opaque risk/reversibility/effects-envelope reference."},
			{ID: "effects.audit_evidence", Ref: "schema://constraint/effects-audit-evidence", Description: "Opaque audit/replay evidence reference."},
			{ID: "effects.visibility_separation", Ref: "schema://constraint/effects-visibility-separation", Description: "Opaque classification/ground-truth visibility reference."},
		},
		MockServices: []domainprofiles.MockService{
			{
				ServiceID:      "effects.track.observe",
				ScenarioID:     "effects-track-observation",
				QueryPayload:   map[string]any{"track_state": "observed", "domain": ProfileID},
				ObservePayload: map[string]any{"visibility": contract.VisibilityAgent, "domain": ProfileID},
				StreamFrames: []map[string]any{
					{"frame": 1, "domain": ProfileID},
					{"frame": 2, "domain": ProfileID},
				},
			},
			{
				ServiceID:               "effects.action.request",
				ScenarioID:              "effects-authorization-gated-request",
				Arguments:               map[string]any{"request": "simulated_effect", "mode": contract.ModeSimulation},
				CommandEvidence:         map[string]any{"effect_request_recorded": true, "domain": ProfileID},
				OperationTerminalResult: map[string]any{"effect_request_cancelled": true, "domain": ProfileID},
			},
		},
		ConformanceCriteria: []domainprofiles.Criterion{
			{
				ID:          "effects.domain_profile_matches",
				Requirement: "LP-REQ-031",
				Description: "Every effects pack descriptor must declare domain_profile=effects.",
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
				ID:          "effects.observation_visibility_audit_metadata",
				Requirement: "LP-REQ-027",
				Description: "Effects track observation is read-only with audit/visibility constraints and provenance/replay metadata.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					descriptor, ok := descriptorByID(descriptors, "effects.track.observe")
					if !ok {
						return errors.New("effects track descriptor missing")
					}
					if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceCommand) ||
						contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceLongRunning) {
						return fmt.Errorf("track observation service %q must remain read-only", descriptor.ServiceID)
					}
					for _, ref := range []string{"schema://constraint/effects-audit-evidence", "schema://constraint/effects-visibility-separation"} {
						if !slices.Contains(descriptor.ConstraintsRef, ref) {
							return fmt.Errorf("track observation service %q missing constraint ref %q", descriptor.ServiceID, ref)
						}
					}
					if descriptor.Telemetry.Provenance == nil || !*descriptor.Telemetry.Provenance ||
						descriptor.Telemetry.Replay == nil || !*descriptor.Telemetry.Replay || len(descriptor.Telemetry.Visibility) == 0 {
						return fmt.Errorf("track observation service %q must declare telemetry provenance/replay/visibility", descriptor.ServiceID)
					}
					return nil
				},
			},
			{
				ID:          "effects.effectful_authorization_gate",
				Requirement: "LP-REQ-025",
				Description: "Effects action is authorization-gated with opaque ROE/policy/human-gate/risk/audit references, lease disallowed, and no targeting/decision logic.",
				Validate: func(descriptors []contract.ServiceDescriptor) error {
					descriptor, ok := descriptorByID(descriptors, "effects.action.request")
					if !ok {
						return errors.New("effects action descriptor missing")
					}
					if !descriptor.Authority.AuthorizationRequired || descriptor.Authority.AuthorizationScope == nil || *descriptor.Authority.AuthorizationScope == "" {
						return fmt.Errorf("effects action %q must declare authorization requirement and scope", descriptor.ServiceID)
					}
					if descriptor.Authority.PolicyRef == nil || *descriptor.Authority.PolicyRef == "" {
						return fmt.Errorf("effects action %q must reference opaque external ROE/policy policy_ref", descriptor.ServiceID)
					}
					if descriptor.Authority.HumanOverride == nil || !*descriptor.Authority.HumanOverride {
						return fmt.Errorf("effects action %q must declare human override/authorization capability", descriptor.ServiceID)
					}
					if descriptor.Authority.LeaseAllowed == nil || *descriptor.Authority.LeaseAllowed {
						return fmt.Errorf("effects action %q must disallow pre-authorized leases for human authorization gate", descriptor.ServiceID)
					}
					for _, ref := range []string{
						"schema://constraint/effects-authorization",
						"schema://constraint/effects-roe-reference",
						"schema://constraint/effects-human-authorization-gate",
						"schema://constraint/effects-risk-reversibility",
						"schema://constraint/effects-audit-evidence",
					} {
						if !slices.Contains(descriptor.ConstraintsRef, ref) {
							return fmt.Errorf("effects action %q missing constraint ref %q", descriptor.ServiceID, ref)
						}
					}
					if descriptor.Effect.EffectClass != "authorized_effect" || descriptor.Effect.RiskClass != "safety_critical" || descriptor.Effect.Reversible {
						return fmt.Errorf("effects action %q must declare authorized, safety-critical, irreversible effect metadata", descriptor.ServiceID)
					}
					if descriptor.Telemetry.Provenance == nil || !*descriptor.Telemetry.Provenance ||
						descriptor.Telemetry.Replay == nil || !*descriptor.Telemetry.Replay {
						return fmt.Errorf("effects action %q must declare telemetry provenance and replay", descriptor.ServiceID)
					}
					for _, eventType := range []string{"command", "authorization", "audit"} {
						if !slices.Contains(descriptor.Telemetry.Events, eventType) {
							return fmt.Errorf("effects action %q telemetry events missing %q", descriptor.ServiceID, eventType)
						}
					}
					if len(descriptor.Limitations) == 0 {
						return fmt.Errorf("effects action %q must declare limitations", descriptor.ServiceID)
					}
					return nil
				},
			},
		},
		BindingAssumptions: []string{
			"Sensor feed, mission system, external policy/authorization service, and effector interface bindings are separate protocol-neutral packages.",
			"Targeting/engagement decisions, ROE interpretation, policy evaluation, and mission authority remain external to Linkport; only opaque references and authorization-gate metadata are carried.",
			"The pack implements no targeting logic, engagement decisions, or wire format.",
		},
		Traceability: []string{"LP-REQ-031", "LP-REQ-024", "LP-REQ-025", "LP-REQ-026", "LP-REQ-027", "LP-REQ-034"},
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

func trackDescriptor() contract.ServiceDescriptor {
	d := domainprofiles.ReadOnlyDescriptorTemplate(domainprofiles.DescriptorTemplate{
		ProfileID:  ProfileID,
		ServiceID:  "effects.track.observe",
		EndpointID: "effects-endpoint",
	})
	d.ConstraintsRef = []string{
		"schema://constraint/effects-audit-evidence",
		"schema://constraint/effects-visibility-separation",
	}
	d.Resources = contract.ServiceDescriptorResources{
		BudgetRef: new("schema://budget/effects-observation"),
		Cost:      map[string]any{"compute": 1, "bandwidth": 1},
	}
	d.Link = contract.ServiceDescriptorLink{
		RequiredConnectivity: contract.LinkStateIntermittent,
		OfflineCapable:       true,
		StoreForward:         new(true),
		DelayTolerance:       new("60s"),
	}
	d.Telemetry.Events = []string{"query", "observe", "stream", "audit", "fallback"}
	d.Limitations = []string{"Reference effects observation fixture; no targeting or engagement decision logic"}
	return d
}

func actionDescriptor() contract.ServiceDescriptor {
	d := domainprofiles.EffectfulDescriptorTemplate(domainprofiles.DescriptorTemplate{
		ProfileID:  ProfileID,
		ServiceID:  "effects.action.request",
		EndpointID: "effects-endpoint",
	})
	d.ConstraintsRef = []string{
		"schema://constraint/effects-authorization",
		"schema://constraint/effects-roe-reference",
		"schema://constraint/effects-human-authorization-gate",
		"schema://constraint/effects-risk-reversibility",
		"schema://constraint/effects-audit-evidence",
	}
	d.Authority = contract.ServiceDescriptorAuthority{
		AuthorizationRequired: true,
		AuthorizationScope:    new("effects-action-request"),
		PolicyRef:             new("policy://effects/roe-reference/1"),
		HumanOverride:         new(true),
		LeaseAllowed:          new(false),
	}
	d.Effect = contract.ServiceDescriptorEffect{
		EffectClass: "authorized_effect",
		RiskClass:   "safety_critical",
		Reversible:  false,
		Idempotency: "idempotent_key",
		SideEffects: []string{"authorized_effect"},
	}
	d.Resources = contract.ServiceDescriptorResources{
		BudgetRef: new("schema://budget/effects-action"),
		Cost:      map[string]any{"compute": 1},
	}
	d.Link = contract.ServiceDescriptorLink{
		RequiredConnectivity: contract.LinkStateIntermittent,
		OfflineCapable:       true,
		StoreForward:         new(true),
		DelayTolerance:       new("60s"),
	}
	d.Failure.FailureModes = []string{"timeout", "unavailable", "authorization_unavailable"}
	d.Telemetry.Events = []string{"command", "authorization", "mode_transition", "cancel", "fallback", "abort", "audit"}
	d.Trust = contract.ServiceDescriptorTrust{
		IdentityRequired:   true,
		AttestationRef:     new("attestation://effects/platform/1"),
		RevocationHandling: new("quarantine"),
	}
	d.Limitations = []string{"Authorization-gated effectful workflow fixture; no targeting, engagement, policy, or ROE decision logic in pack"}
	return d
}
