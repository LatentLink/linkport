package production

import (
	"context"
	"errors"
	"fmt"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/contract"
)

func (p Profile) runDegradedOffline(ctx context.Context, env harnessports.ProfileEnvironment, rec *checkRecorder) {
	_, adaptorID, err := ensureProductionSubject(ctx, env)
	rec.add("LP-REQ-032", "degraded_offline_subject_ready", err)
	if err != nil {
		return
	}
	base, baseErr := captureBaseline(ctx, env)
	rec.add("LP-REQ-032", "degraded_offline_baseline_snapshot", baseErr)
	if baseErr != nil {
		return
	}
	descriptor := effectfulDescriptor(p.Name())
	provider := newProductionServiceProvider(descriptor, env.Clock)
	rec.add("LP-REQ-024", "degraded_offline_service_registration", registerProductionService(ctx, env, descriptor, provider))

	linkState, linkErr := env.Subject.LinkState(ctx)
	linkCheckErr := linkErr
	if linkCheckErr == nil {
		linkCheckErr = errors.Join(
			contract.ValidateLinkState(linkState),
			validateSchema(env, "link-state.schema.json", linkState),
		)
		if contract.IsDegradedLinkState(linkState.LinkState) {
			health, healthErr := env.Subject.Health(ctx)
			if healthErr != nil {
				linkCheckErr = errors.Join(linkCheckErr, healthErr)
			} else if health.State != contract.LifecycleDegraded {
				linkCheckErr = errors.Join(linkCheckErr, fmt.Errorf("link state %q requires degraded health, got %q", linkState.LinkState, health.State))
			}
			events, eventsErr := env.Subject.Events(ctx)
			newEvents, newEventsErr := eventsSince(events, base)
			if err := errors.Join(eventsErr, newEventsErr); err != nil {
				linkCheckErr = errors.Join(linkCheckErr, err)
			} else if !hasEventTypeWithPayloadValue(newEvents, contract.EventTypeLinkState, "link_state", linkState.LinkState) {
				linkCheckErr = errors.Join(linkCheckErr, fmt.Errorf("link state %q missing link_state event", linkState.LinkState))
			}
		}
	}
	rec.add("LP-REQ-028", "degraded_offline_link_reporting", linkCheckErr)

	rec.add("LP-REQ-008", "degraded_offline_failure_signal", env.Subject.EmitFailureSignal(ctx, contract.FailureSignal{
		SignalID:   "production-offline-signal",
		SignalType: contract.SignalTypeFailure,
		Message:    "production degraded/offline signal",
		Details:    map[string]any{"origin": "production-conformance"},
		Provenance: contract.Provenance{Source: "production-conformance"},
	}))

	now := clockTime(env)
	unreachable := commandRequest(descriptor, contract.ModeSimulation, "unreachable", env)
	unreachable.AuthorizationRef = new("production-missing-lease")
	_, unreachableErr := env.Subject.Command(ctx, unreachable)
	rec.add("LP-REQ-025", "degraded_offline_unreachable_no_lease_refused", authorizationError(env, unreachableErr))
	if provider.CommandCalls() != 0 {
		rec.add("LP-REQ-025", "degraded_offline_unreachable_no_dispatch", errors.New("unreachable authority command reached provider"))
	} else {
		rec.add("LP-REQ-025", "degraded_offline_unreachable_no_dispatch", nil)
	}

	lease := leaseFor(descriptor, "production-offline-lease", adaptorID, contract.ModeSimulation, now)
	leaseErr := errors.Join(
		contract.ValidateAuthorizationDecision(lease),
		validateSchema(env, "authorization-decision.schema.json", lease),
		env.Subject.ProvisionAuthorizationLease(ctx, lease),
	)
	rec.add("LP-REQ-025", "degraded_offline_lease_provisioning", leaseErr)

	authorized := commandRequest(descriptor, contract.ModeSimulation, "lease", env)
	authorized.AuthorizationRef = new(lease.AuthorizationID)
	result, commandErr := env.Subject.Command(ctx, authorized)
	if commandErr == nil {
		commandErr = validateProductionCommandResult(env, descriptor, result)
	}
	rec.add("LP-REQ-025", "degraded_offline_valid_lease_command", commandErr)

	fallbackHealth, fallbackErr := env.Subject.Fallback(ctx, contract.FallbackRequest{
		RequestID:  "production-fallback",
		Reason:     "production degraded fallback",
		Fallback:   "store_and_forward",
		Provenance: contract.Provenance{Source: "production-operator"},
	})
	fallbackCheckErr := fallbackErr
	if fallbackCheckErr == nil && fallbackHealth.State != contract.LifecycleDegraded {
		fallbackCheckErr = fmt.Errorf("fallback health state = %q, want %q", fallbackHealth.State, contract.LifecycleDegraded)
	}
	rec.add("LP-REQ-009", "degraded_offline_fallback", fallbackCheckErr)

	_, interactErr := env.Subject.Interact(ctx, contract.InteractionRequest{
		Input:      "production local operation in degraded mode",
		Provenance: contract.Provenance{Source: "production-conformance"},
	})
	interactionCheck := error(nil)
	if interactErr != nil {
		interactionCheck = structuredError(env, interactErr)
	}
	rec.add("LP-REQ-009", "degraded_offline_local_interaction", interactionCheck)

	callsBefore := provider.CommandCalls()
	containHealth, containErr := env.Subject.Contain(ctx, contract.ContainmentRequest{
		RequestID:  "production-containment",
		Reason:     "production offline containment",
		Scope:      "agent",
		Provenance: contract.Provenance{Source: "production-operator"},
	})
	containCheckErr := containErr
	if containCheckErr == nil && containHealth.State != contract.LifecycleDegraded {
		containCheckErr = fmt.Errorf("containment health state = %q, want %q", containHealth.State, contract.LifecycleDegraded)
	}
	rec.add("LP-REQ-009", "degraded_offline_containment", containCheckErr)

	blocked := commandRequest(descriptor, contract.ModeSimulation, "contained", env)
	blocked.AuthorizationRef = new(lease.AuthorizationID)
	_, blockedErr := env.Subject.Command(ctx, blocked)
	rec.add("LP-REQ-026", "degraded_offline_containment_blocks_command", structuredError(env, blockedErr))
	if provider.CommandCalls() != callsBefore {
		rec.add("LP-REQ-026", "degraded_offline_containment_no_dispatch", errors.New("command reached provider after containment"))
	} else {
		rec.add("LP-REQ-026", "degraded_offline_containment_no_dispatch", nil)
	}

	cancelled, cancelErr := env.Subject.Cancel(ctx, contract.CancelRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CancelID:        "production-offline-cancel",
		OperationID:     "production-offline-operation",
		ServiceID:       descriptor.ServiceID,
		CorrelationID:   "production-offline-cancel-corr",
		Reason:          "production cancel safety action after containment",
		Mode:            contract.ModeSimulation,
	})
	cancelCheckErr := cancelErr
	if cancelCheckErr == nil {
		cancelCheckErr = errors.Join(
			contract.ValidateLongRunningOperation(cancelled),
			validateSchema(env, "long-running-operation.schema.json", cancelled),
		)
		if cancelCheckErr == nil && cancelled.Status != contract.OperationStatusCancelled {
			cancelCheckErr = fmt.Errorf("cancel status = %q, want %q", cancelled.Status, contract.OperationStatusCancelled)
		}
	}
	rec.add("LP-REQ-027", "degraded_offline_cancel_after_containment", cancelCheckErr)

	events, eventsErr := env.Subject.Events(ctx)
	newEvents, newEventsErr := eventsSince(events, base)
	eventErrCheck := errors.Join(eventsErr, newEventsErr)
	if eventErrCheck == nil {
		for _, eventType := range []string{"fallback", "containment", contract.AuditEventTypeFallback, contract.AuditEventTypeContainment} {
			if !hasEventType(newEvents, eventType) {
				eventErrCheck = errors.Join(eventErrCheck, fmt.Errorf("missing %s event", eventType))
			}
		}
	}
	rec.add("LP-REQ-034", "degraded_offline_events_audited", eventErrCheck)

	audits, auditErr := env.Subject.AuditEvents(ctx)
	newAudits, newAuditsErr := auditsSince(audits, base)
	auditCheckErr := errors.Join(auditErr, newAuditsErr)
	if auditCheckErr == nil {
		foundFallback := false
		foundContain := false
		for _, audit := range newAudits {
			switch audit.EventType {
			case contract.AuditEventTypeFallback:
				foundFallback = true
			case contract.AuditEventTypeContainment:
				foundContain = true
			}
		}
		if !foundFallback || !foundContain {
			auditCheckErr = fmt.Errorf("audit log fallback=%t containment=%t", foundFallback, foundContain)
		}
	}
	rec.add("LP-REQ-034", "degraded_offline_audit_log", auditCheckErr)
}
