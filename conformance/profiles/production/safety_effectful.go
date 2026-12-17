package production

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/contract"
)

func (p Profile) runSafetyEffectful(ctx context.Context, env harnessports.ProfileEnvironment, rec *checkRecorder) {
	_, adaptorID, err := ensureProductionSubject(ctx, env)
	rec.add("LP-REQ-032", "safety_effectful_subject_ready", err)
	if err != nil {
		return
	}
	base, baseErr := captureBaseline(ctx, env)
	rec.add("LP-REQ-032", "safety_effectful_baseline_snapshot", baseErr)
	if baseErr != nil {
		return
	}
	descriptor := effectfulDescriptor(p.Name())
	provider := newProductionServiceProvider(descriptor, env.Clock)
	rec.add("LP-REQ-024", "safety_effectful_service_registration", registerProductionService(ctx, env, descriptor, provider))

	now := clockTime(env)
	mode := contract.ModeSimulation

	unauthorized := commandRequest(descriptor, mode, "unauthorized", env)
	_, cmdErr := env.Subject.Command(ctx, unauthorized)
	unauthorizedErr := authorizationError(env, cmdErr)
	if unauthorizedErr == nil && provider.CommandCalls() != 0 {
		unauthorizedErr = errors.New("unauthorized command reached production service provider")
	}
	rec.add("LP-REQ-025", "safety_effectful_unauthorized_refused", unauthorizedErr)

	expired := leaseFor(descriptor, "production-expired-lease", adaptorID, mode, now)
	expired.Validity.ValidFrom = new(now.Add(-2 * time.Hour).Format(time.RFC3339))
	expired.Validity.ValidUntil = now.Add(-time.Hour).Format(time.RFC3339)
	expiredErr := errors.Join(
		contract.ValidateAuthorizationDecision(expired),
		validateSchema(env, "authorization-decision.schema.json", expired),
		authorizationError(env, env.Subject.ProvisionAuthorizationLease(ctx, expired)),
	)
	rec.add("LP-REQ-025", "safety_effectful_expired_lease_refused", expiredErr)

	outOfScope := leaseFor(descriptor, "production-out-of-scope-lease", adaptorID, mode, now)
	outOfScope.Scope = "out-of-scope"
	outOfScopeErr := errors.Join(
		contract.ValidateAuthorizationDecision(outOfScope),
		validateSchema(env, "authorization-decision.schema.json", outOfScope),
	)
	if outOfScopeErr == nil {
		if provisionErr := env.Subject.ProvisionAuthorizationLease(ctx, outOfScope); provisionErr != nil {
			outOfScopeErr = authorizationError(env, provisionErr)
		} else {
			outOfScopeCommand := commandRequest(descriptor, mode, "out-of-scope", env)
			outOfScopeCommand.AuthorizationRef = new(outOfScope.AuthorizationID)
			_, outOfScopeCmdErr := env.Subject.Command(ctx, outOfScopeCommand)
			outOfScopeErr = authorizationError(env, outOfScopeCmdErr)
		}
	}
	rec.add("LP-REQ-025", "safety_effectful_out_of_scope_lease_refused", outOfScopeErr)

	lease := leaseFor(descriptor, "production-valid-lease", adaptorID, mode, now)
	leaseErr := errors.Join(
		contract.ValidateAuthorizationDecision(lease),
		validateSchema(env, "authorization-decision.schema.json", lease),
		env.Subject.ProvisionAuthorizationLease(ctx, lease),
	)
	rec.add("LP-REQ-025", "safety_effectful_lease_provisioning", leaseErr)

	authorized := commandRequest(descriptor, mode, "authorized", env)
	authorized.AuthorizationRef = new(lease.AuthorizationID)
	result, commandErr := env.Subject.Command(ctx, authorized)
	if commandErr == nil {
		commandErr = validateProductionCommandResult(env, descriptor, result)
	}
	rec.add("LP-REQ-025", "safety_effectful_authorized_command", commandErr)

	if commandErr == nil {
		auditErr := verifySuccessfulCommandAudit(ctx, env, base, descriptor.ServiceID, authorized.CorrelationID)
		rec.add("LP-REQ-034", "safety_effectful_command_audit", auditErr)
		rec.add("LP-REQ-026", "safety_effectful_constraint_audit", verifyConstraintAudit(ctx, env, base, descriptor, authorized.CorrelationID))
	} else {
		rec.add("LP-REQ-034", "safety_effectful_command_audit", fmt.Errorf("audit check skipped after authorized command failure: %w", commandErr))
		rec.add("LP-REQ-026", "safety_effectful_constraint_audit", fmt.Errorf("constraint audit check skipped after authorized command failure: %w", commandErr))
	}

	modeMismatch := commandRequest(descriptor, contract.ModeRehearsal, "mode-mismatch", env)
	modeMismatch.AuthorizationRef = new(lease.AuthorizationID)
	_, mismatchErr := env.Subject.Command(ctx, modeMismatch)
	rec.add("LP-REQ-027", "safety_effectful_mode_mismatch_refused", structuredError(env, mismatchErr))

	_, invalidTransitionErr := env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeRehearsal,
		ToMode:          contract.ModeShadow,
		Reason:          "production safety invalid mode transition",
		Timestamp:       clockTime(env).Format(time.RFC3339),
		CorrelationID:   new("production-safety-invalid-transition"),
	})
	invalidTransitionCheck := errors.Join(
		structuredErrorWithCode(env, invalidTransitionErr, "INVALID_MODE_TRANSITION"),
		verifyModeTransitionRefusalAudit(ctx, env, base, "production-safety-invalid-transition", "INVALID_MODE_TRANSITION"),
	)
	rec.add("LP-REQ-027", "safety_effectful_invalid_mode_transition_refused", invalidTransitionCheck)

	shadow, shadowErr := env.Subject.TransitionMode(ctx, contract.ModeTransition{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		FromMode:        contract.ModeSimulation,
		ToMode:          contract.ModeShadow,
		Reason:          "production safety shadow evaluation",
		Timestamp:       clockTime(env).Format(time.RFC3339),
		CorrelationID:   new("production-safety-shadow"),
	})
	shadowCheckErr := shadowErr
	if shadowCheckErr == nil && shadow.ToMode != contract.ModeShadow {
		shadowCheckErr = fmt.Errorf("transition to_mode = %q, want %q", shadow.ToMode, contract.ModeShadow)
	}
	rec.add("LP-REQ-027", "safety_effectful_shadow_transition", shadowCheckErr)
	if shadowCheckErr == nil {
		shadowCommand := commandRequest(descriptor, contract.ModeShadow, "shadow", env)
		shadowCommand.AuthorizationRef = new(lease.AuthorizationID)
		_, shadowCmdErr := env.Subject.Command(ctx, shadowCommand)
		rec.add("LP-REQ-027", "safety_effectful_shadow_command_refused", structuredError(env, shadowCmdErr))
		_, returnErr := env.Subject.TransitionMode(ctx, contract.ModeTransition{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			FromMode:        contract.ModeShadow,
			ToMode:          contract.ModeSimulation,
			Reason:          "production safety return to simulation",
			Timestamp:       clockTime(env).Format(time.RFC3339),
			CorrelationID:   new("production-safety-shadow-return"),
		})
		rec.add("LP-REQ-027", "safety_effectful_shadow_return", returnErr)
	} else {
		rec.add("LP-REQ-027", "safety_effectful_shadow_command_refused", fmt.Errorf("shadow command check skipped after shadow transition failure: %w", shadowCheckErr))
		rec.add("LP-REQ-027", "safety_effectful_shadow_return", fmt.Errorf("shadow return skipped after shadow transition failure: %w", shadowCheckErr))
	}

	callsBefore := provider.CommandCalls()
	if _, err := env.Subject.Override(ctx, "production safety override"); err != nil {
		rec.add("LP-REQ-026", "safety_effectful_override_hook", err)
		rec.add("LP-REQ-026", "safety_effectful_override_blocks_command", fmt.Errorf("override command check skipped after override failure: %w", err))
		rec.add("LP-REQ-026", "safety_effectful_override_no_dispatch", fmt.Errorf("override dispatch check skipped after override failure: %w", err))
	} else {
		rec.add("LP-REQ-026", "safety_effectful_override_hook", nil)
		blocked := commandRequest(descriptor, mode, "after-override", env)
		blocked.AuthorizationRef = new(lease.AuthorizationID)
		_, blockedErr := env.Subject.Command(ctx, blocked)
		rec.add("LP-REQ-026", "safety_effectful_override_blocks_command", structuredError(env, blockedErr))
		if provider.CommandCalls() != callsBefore {
			rec.add("LP-REQ-026", "safety_effectful_override_no_dispatch", errors.New("command reached provider after override"))
		} else {
			rec.add("LP-REQ-026", "safety_effectful_override_no_dispatch", nil)
		}
	}

}
