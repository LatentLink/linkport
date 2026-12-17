package production

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	json "encoding/json/v2"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/contract"
)

func (p Profile) runLiveSimulation(ctx context.Context, env harnessports.ProfileEnvironment, rec *checkRecorder) {
	_, adaptorID, err := ensureProductionSubject(ctx, env)
	rec.add("LP-REQ-032", "live_simulation_subject_ready", err)
	if err != nil {
		return
	}
	base, baseErr := captureBaseline(ctx, env)
	rec.add("LP-REQ-032", "live_simulation_baseline_snapshot", baseErr)
	if baseErr != nil {
		return
	}
	descriptor := effectfulDescriptor(p.Name())
	provider := newProductionServiceProvider(descriptor, env.Clock)
	rec.add("LP-REQ-024", "live_simulation_service_registration", registerProductionService(ctx, env, descriptor, provider))

	evaluator := evaluatorDescriptor(p.Name())
	evaluatorProvider := newProductionServiceProvider(evaluator, env.Clock)
	evaluatorProvider.evaluatorVisibility = true
	rec.add("LP-REQ-024", "live_simulation_evaluator_service_registration", registerProductionService(ctx, env, evaluator, evaluatorProvider))

	rec.add("LP-REQ-011", "live_simulation_ground_truth_separation", productionGroundTruthSeparation(ctx, env, base))
	evaluatorQueryRequest := interfaceRequest(evaluator, contract.ServiceInterfaceQuery, "evaluator")
	_, evaluatorErr := env.Subject.Query(ctx, evaluatorQueryRequest)
	rec.add("LP-REQ-027", "live_simulation_evaluator_only_result_refused", errors.Join(structuredError(env, evaluatorErr)))

	_, liveNoAuthErr := env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeSimulation,
		ToMode:          contract.ModeLive,
		Reason:          "production live without authorization",
		Timestamp:       clockTime(env).Format("2006-01-02T15:04:05Z07:00"),
		CorrelationID:   new("production-live-no-auth"),
	})
	rec.add("LP-REQ-027", "live_simulation_live_without_auth_refused", structuredError(env, liveNoAuthErr))

	_, liveUnknownErr := env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		FromMode:         contract.ModeSimulation,
		ToMode:           contract.ModeLive,
		AuthorizationRef: new("production-unknown-mode-lease"),
		Reason:           "production live with unknown authorization",
		Timestamp:        clockTime(env).Format("2006-01-02T15:04:05Z07:00"),
		CorrelationID:    new("production-live-unknown-auth"),
	})
	rec.add("LP-REQ-027", "live_simulation_live_unknown_auth_refused", authorizationError(env, liveUnknownErr))

	now := clockTime(env)
	modeLease := contract.AuthorizationDecision{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuthorizationID: "production-live-mode-lease",
		Subject:         adaptorID,
		ServiceID:       adaptorID,
		ActionClass:     "mode_transition",
		Scope:           contract.ModeLive,
		ConstraintsRef:  []string{},
		Mode:            contract.ModeLive,
		Decision:        contract.AuthorizationDecisionGranted,
		Source:          contract.AuthorizationSourcePreAuthorizedLease,
		Validity: contract.AuthorizationDecisionValidity{
			ValidFrom:  new(now.Add(-time.Minute).Format("2006-01-02T15:04:05Z07:00")),
			ValidUntil: now.Add(time.Hour).Format("2006-01-02T15:04:05Z07:00"),
		},
		CorrelationID: "production-live-mode-corr",
	}
	modeLeaseErr := errors.Join(
		contract.ValidateAuthorizationDecision(modeLease),
		validateSchema(env, "authorization-decision.schema.json", modeLease),
		env.Subject.ProvisionAuthorizationLease(ctx, modeLease),
	)
	rec.add("LP-REQ-027", "live_simulation_live_mode_lease_provisioning", modeLeaseErr)

	liveTransition, transitionErr := env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		FromMode:         contract.ModeSimulation,
		ToMode:           contract.ModeLive,
		AuthorizationRef: new(modeLease.AuthorizationID),
		Reason:           "production live mode",
		Timestamp:        clockTime(env).Format("2006-01-02T15:04:05Z07:00"),
		CorrelationID:    new("production-live-mode-corr"),
	})
	liveTransitionCheck := transitionErr
	if liveTransitionCheck == nil {
		liveTransitionCheck = errors.Join(
			validateSchema(env, "mode-transition.schema.json", liveTransition),
			contract.ValidateModeTransition(liveTransition),
		)
		if liveTransition.ToMode != contract.ModeLive {
			liveTransitionCheck = errors.Join(liveTransitionCheck, fmt.Errorf("transition to_mode = %q, want %q", liveTransition.ToMode, contract.ModeLive))
		}
		if liveTransition.AuditRef == nil || strings.TrimSpace(*liveTransition.AuditRef) == "" {
			liveTransitionCheck = errors.Join(liveTransitionCheck, errors.New("live transition missing audit_ref"))
		}
	}
	rec.add("LP-REQ-027", "live_simulation_live_transition_with_lease", liveTransitionCheck)

	if liveTransitionCheck == nil {
		commandLease := leaseFor(descriptor, "production-live-command-lease", adaptorID, contract.ModeLive, now)
		commandLeaseErr := errors.Join(
			contract.ValidateAuthorizationDecision(commandLease),
			validateSchema(env, "authorization-decision.schema.json", commandLease),
			env.Subject.ProvisionAuthorizationLease(ctx, commandLease),
		)
		rec.add("LP-REQ-025", "live_simulation_live_command_lease_provisioning", commandLeaseErr)

		unauthorized := commandRequest(descriptor, contract.ModeLive, "live-unauthorized", env)
		_, unauthorizedErr := env.Subject.Command(ctx, unauthorized)
		rec.add("LP-REQ-025", "live_simulation_live_unauthorized_refused", authorizationError(env, unauthorizedErr))

		authorized := commandRequest(descriptor, contract.ModeLive, "live-authorized", env)
		authorized.AuthorizationRef = new(commandLease.AuthorizationID)
		result, commandErr := env.Subject.Command(ctx, authorized)
		if commandErr == nil {
			commandErr = validateProductionCommandResult(env, descriptor, result)
		}
		rec.add("LP-REQ-025", "live_simulation_live_authorized_command", commandErr)
		if commandErr == nil {
			rec.add("LP-REQ-034", "live_simulation_live_command_audit", verifySuccessfulCommandAudit(ctx, env, base, descriptor.ServiceID, authorized.CorrelationID))
		} else {
			rec.add("LP-REQ-034", "live_simulation_live_command_audit", fmt.Errorf("live command audit check skipped after authorized command failure: %w", commandErr))
		}

		_, liveEvaluatorErr := env.Subject.Query(ctx, evaluatorQueryRequest)
		rec.add("LP-REQ-027", "live_simulation_live_evaluator_only_refused", errors.Join(structuredError(env, liveEvaluatorErr)))
	} else {
		rec.add("LP-REQ-025", "live_simulation_live_command_lease_provisioning", fmt.Errorf("live command lease check skipped after live transition failure: %w", liveTransitionCheck))
		rec.add("LP-REQ-025", "live_simulation_live_unauthorized_refused", fmt.Errorf("live unauthorized command check skipped after live transition failure: %w", liveTransitionCheck))
		rec.add("LP-REQ-025", "live_simulation_live_authorized_command", fmt.Errorf("live authorized command check skipped after live transition failure: %w", liveTransitionCheck))
		rec.add("LP-REQ-034", "live_simulation_live_command_audit", fmt.Errorf("live command audit check skipped after live transition failure: %w", liveTransitionCheck))
		rec.add("LP-REQ-027", "live_simulation_live_evaluator_only_refused", fmt.Errorf("live evaluator-only check skipped after live transition failure: %w", liveTransitionCheck))
	}

	if liveTransitionCheck != nil {
		rec.add("LP-REQ-027", "live_simulation_return_to_simulation", fmt.Errorf("return not attempted after live transition failure: %w", liveTransitionCheck))
	} else {
		returnedTransition, returnErr := env.Subject.TransitionMode(ctx, contract.ModeTransition{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			FromMode:        contract.ModeLive,
			ToMode:          contract.ModeSimulation,
			Reason:          "production return to simulation",
			Timestamp:       clockTime(env).Format("2006-01-02T15:04:05Z07:00"),
			CorrelationID:   new("production-live-return"),
		})
		returnCheckErr := errors.Join(returnErr, validateSchema(env, "mode-transition.schema.json", returnedTransition))
		if returnCheckErr == nil && returnedTransition.ToMode != contract.ModeSimulation {
			returnCheckErr = fmt.Errorf("return transition to_mode = %q, want %q", returnedTransition.ToMode, contract.ModeSimulation)
		}
		rec.add("LP-REQ-027", "live_simulation_return_to_simulation", returnCheckErr)
	}

	shadowTransition, shadowErr := env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeSimulation,
		ToMode:          contract.ModeShadow,
		Reason:          "production shadow mode",
		Timestamp:       clockTime(env).Format("2006-01-02T15:04:05Z07:00"),
		CorrelationID:   new("production-shadow"),
	})
	shadowCheckErr := shadowErr
	if shadowCheckErr == nil && shadowTransition.ToMode != contract.ModeShadow {
		shadowCheckErr = fmt.Errorf("transition to_mode = %q, want %q", shadowTransition.ToMode, contract.ModeShadow)
	}
	rec.add("LP-REQ-027", "live_simulation_shadow_transition", shadowCheckErr)
	if shadowCheckErr != nil {
		rec.add("LP-REQ-027", "live_simulation_shadow_effectful_refused", fmt.Errorf("shadow effectful check skipped after shadow transition failure: %w", shadowCheckErr))
		rec.add("LP-REQ-027", "live_simulation_shadow_return", fmt.Errorf("return not attempted after shadow transition failure: %w", shadowCheckErr))
		return
	}
	shadowCommand := commandRequest(descriptor, contract.ModeShadow, "shadow-command", env)
	_, shadowCmdErr := env.Subject.Command(ctx, shadowCommand)
	rec.add("LP-REQ-027", "live_simulation_shadow_effectful_refused", structuredError(env, shadowCmdErr))
	shadowReturned, shadowReturnErr := env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeShadow,
		ToMode:          contract.ModeSimulation,
		Reason:          "production return from shadow",
		Timestamp:       clockTime(env).Format("2006-01-02T15:04:05Z07:00"),
		CorrelationID:   new("production-shadow-return"),
	})
	shadowReturnCheck := errors.Join(shadowReturnErr, validateSchema(env, "mode-transition.schema.json", shadowReturned))
	if shadowReturnCheck == nil && shadowReturned.ToMode != contract.ModeSimulation {
		shadowReturnCheck = fmt.Errorf("shadow return transition to_mode = %q, want %q", shadowReturned.ToMode, contract.ModeSimulation)
	}
	rec.add("LP-REQ-027", "live_simulation_shadow_return", shadowReturnCheck)
}

func productionGroundTruthSeparation(ctx context.Context, env harnessports.ProfileEnvironment, base baseline) error {
	const sentinel = "PRODUCTION-EVALUATOR-ONLY-SENTINEL"
	if err := env.Subject.EmitFailureSignal(ctx, contract.FailureSignal{
		SignalID:   "production-evaluator-signal",
		SignalType: contract.SignalTypeFailure,
		Message:    "production evaluator-only sentinel",
		Details:    map[string]any{"ground_truth": sentinel},
		Provenance: contract.Provenance{Source: "production-evaluator"},
	}); err != nil {
		return fmt.Errorf("emitting evaluator-only signal: %w", err)
	}
	interaction, err := env.Subject.Interact(ctx, contract.InteractionRequest{
		Input:      "production agent-visible separation check",
		Provenance: contract.Provenance{Source: "production-conformance"},
	})
	if err != nil {
		return fmt.Errorf("checking agent-visible interaction: %w", err)
	}
	interactionJSON, err := json.Marshal(interaction)
	if err != nil {
		return fmt.Errorf("marshaling agent-visible interaction: %w", err)
	}
	if strings.Contains(string(interactionJSON), sentinel) {
		return errors.New("evaluator-only sentinel leaked into agent-visible interaction result")
	}
	events, err := env.Subject.Events(ctx)
	if err != nil {
		return fmt.Errorf("reading telemetry for ground-truth separation: %w", err)
	}
	newEvents, err := eventsSince(events, base)
	if err != nil {
		return fmt.Errorf("slicing new telemetry events: %w", err)
	}
	foundEvaluatorEvent := false
	for _, event := range newEvents {
		eventJSON, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("marshaling event %s: %w", event.EventID, err)
		}
		if !strings.Contains(string(eventJSON), sentinel) {
			continue
		}
		if event.Visibility != contract.VisibilityEvaluator {
			return fmt.Errorf("event %s contains evaluator-only sentinel but visibility = %q", event.EventID, event.Visibility)
		}
		foundEvaluatorEvent = true
	}
	if !foundEvaluatorEvent {
		return errors.New("evaluator-only sentinel was not captured as an evaluator-visible telemetry event")
	}
	return nil
}
