package production

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/contract"
)

func (p Profile) runResourceTiming(ctx context.Context, env harnessports.ProfileEnvironment, rec *checkRecorder) {
	_, adaptorID, err := ensureProductionSubject(ctx, env)
	rec.add("LP-REQ-032", "resource_timing_subject_ready", err)
	if err != nil {
		return
	}
	base, baseErr := captureBaseline(ctx, env)
	rec.add("LP-REQ-032", "resource_timing_baseline_snapshot", baseErr)
	if baseErr != nil {
		return
	}
	descriptor := effectfulDescriptor(p.Name())
	provider := newProductionServiceProvider(descriptor, env.Clock)
	rec.add("LP-REQ-024", "resource_timing_service_registration", registerProductionService(ctx, env, descriptor, provider))

	budgets, budgetsErr := env.Subject.ResourceBudgets(ctx)
	budgetErr := budgetsErr
	overBudget := false
	if budgetErr == nil {
		for i, budget := range budgets {
			itemErr := errors.Join(
				contract.ValidateResourceBudget(budget),
				validateSchema(env, "resource-budget.schema.json", budget),
			)
			if itemErr != nil {
				budgetErr = fmt.Errorf("resource budget %d: %w", i, itemErr)
				break
			}
			if budget.Usage > budget.Budget {
				overBudget = true
			}
		}
	}
	rec.add("LP-REQ-028", "resource_timing_budgets_schema", budgetErr)

	exhaustionErr := budgetErr
	if exhaustionErr == nil && overBudget {
		health, healthErr := env.Subject.Health(ctx)
		if healthErr != nil {
			exhaustionErr = healthErr
		} else if health.State != contract.LifecycleDegraded {
			exhaustionErr = fmt.Errorf("over-budget resource state requires degraded health, got %q", health.State)
		}
	}
	rec.add("LP-REQ-028", "resource_timing_budget_exhaustion_reporting", exhaustionErr)

	budgetEventErr := error(nil)
	if budgetErr == nil && overBudget {
		events, eventsErr := env.Subject.Events(ctx)
		newEvents, newEventsErr := eventsSince(events, base)
		budgetEventErr = errors.Join(eventsErr, newEventsErr)
		if budgetEventErr == nil {
			found := false
			for _, event := range newEvents {
				if event.EventType == contract.EventTypeResourceBudget && event.Payload["outcome"] == "degraded" {
					found = true
					break
				}
			}
			if !found {
				budgetEventErr = errors.New("over-budget resource state missing resource_budget degraded event")
			}
		}
	}
	rec.add("LP-REQ-028", "resource_timing_resource_budget_event", budgetEventErr)

	timebase, timebaseErr := env.Subject.Timebase(ctx)
	timebaseCheckErr := timebaseErr
	if timebaseCheckErr == nil {
		timebaseCheckErr = errors.Join(
			contract.ValidateTimebase(timebase),
			validateSchema(env, "timebase.schema.json", timebase),
		)
		if timebaseCheckErr == nil {
			if _, err := time.Parse(time.RFC3339, timebase.Timestamp); err != nil {
				timebaseCheckErr = fmt.Errorf("timebase timestamp: %w", err)
			}
		}
	}
	rec.add("LP-REQ-028", "resource_timing_timebase_schema", timebaseCheckErr)

	now := clockTime(env)
	lease := leaseFor(descriptor, "production-resource-lease", adaptorID, contract.ModeSimulation, now)
	leaseErr := errors.Join(
		contract.ValidateAuthorizationDecision(lease),
		validateSchema(env, "authorization-decision.schema.json", lease),
		env.Subject.ProvisionAuthorizationLease(ctx, lease),
	)
	rec.add("LP-REQ-025", "resource_timing_lease_provisioning", leaseErr)

	command := commandRequest(descriptor, contract.ModeSimulation, "long-running", env)
	command.AuthorizationRef = new(lease.AuthorizationID)
	result, commandErr := env.Subject.Command(ctx, command)
	if commandErr == nil {
		commandErr = validateProductionCommandResult(env, descriptor, result)
	}
	rec.add("LP-REQ-024", "resource_timing_command_result", commandErr)

	if commandErr == nil && result.OperationID == nil {
		rec.add("LP-REQ-024", "resource_timing_operation", errors.New("long-running command result missing operation_id"))
		rec.add("LP-REQ-024", "resource_timing_cancel", errors.New("cancel check not runnable without operation_id"))
		rec.add("LP-REQ-034", "resource_timing_command_audit", errors.New("command audit check skipped because operation_id is missing"))
		return
	}
	if commandErr != nil {
		rec.add("LP-REQ-024", "resource_timing_operation", fmt.Errorf("operation check skipped after command failure: %w", commandErr))
		rec.add("LP-REQ-024", "resource_timing_cancel", fmt.Errorf("cancel check skipped after command failure: %w", commandErr))
		rec.add("LP-REQ-034", "resource_timing_command_audit", fmt.Errorf("command audit check skipped after command failure: %w", commandErr))
		return
	}

	operation, operationErr := env.Subject.Operation(ctx, descriptor.ServiceID, *result.OperationID)
	operationCheckErr := operationErr
	if operationCheckErr == nil {
		operationCheckErr = errors.Join(
			contract.ValidateLongRunningOperation(operation),
			validateSchema(env, "long-running-operation.schema.json", operation),
		)
		if operationCheckErr == nil {
			deadline, err := time.Parse(time.RFC3339, operation.Deadline)
			if err != nil {
				operationCheckErr = fmt.Errorf("operation deadline: %w", err)
			} else if deadline.Before(clockTime(env)) {
				operationCheckErr = fmt.Errorf("operation deadline %s is before current clock %s", operation.Deadline, clockTime(env).Format(time.RFC3339))
			}
		}
	}
	rec.add("LP-REQ-024", "resource_timing_operation", operationCheckErr)

	switch {
	case operationCheckErr != nil:
		rec.add("LP-REQ-024", "resource_timing_cancel", fmt.Errorf("cancel check skipped after operation failure: %w", operationCheckErr))
	case operation.Status != contract.OperationStatusAccepted && operation.Status != contract.OperationStatusRunning:
		rec.add("LP-REQ-024", "resource_timing_cancel", nil)
	default:
		cancelled, cancelErr := env.Subject.Cancel(ctx, contract.CancelRequest{
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
			CancelID:        "production-resource-cancel",
			OperationID:     *result.OperationID,
			ServiceID:       descriptor.ServiceID,
			CorrelationID:   "production-resource-cancel-corr",
			Reason:          "production resource/timing cancellation",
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
		rec.add("LP-REQ-024", "resource_timing_cancel", cancelCheckErr)
	}

	auditErr := verifySuccessfulCommandAudit(ctx, env, base, descriptor.ServiceID, command.CorrelationID)
	rec.add("LP-REQ-034", "resource_timing_command_audit", auditErr)
}
