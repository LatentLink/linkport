package endpoint

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// evaluateConstraints executes the configured external constraint/safety-
// envelope hook or records that constraints are delegated to the authorization
// gate. Every check emits audit_constraint evidence (LP-REQ-026, LP-REQ-034).
func (e *Endpoint) evaluateConstraints(ctx context.Context, adaptorID string, descriptor contract.ServiceDescriptor, request contract.CommandRequest, constraints []string) error {
	evaluator := e.options.Constraints
	evaluatorConfigured := evaluator != nil
	outcome := "delegated"
	reason := ""
	checkedRefs := []string{}
	var evaluatorProvenance contract.Provenance
	var evaluationErr error

	if evaluatorConfigured && isNilInterface(evaluator) {
		outcome = "error"
		evaluationErr = e.newError(
			contract.ErrorCategoryDegraded,
			"CONSTRAINT_EVALUATION_ERROR",
			"constraint evaluator is configured as a typed nil",
			descriptor.ServiceID,
			false,
			nil,
		)
	} else if evaluatorConfigured {
		scope := ""
		if descriptor.Authority.AuthorizationScope != nil {
			scope = *descriptor.Authority.AuthorizationScope
		}
		authorizationID := ""
		if request.AuthorizationRef != nil {
			authorizationID = strings.TrimSpace(*request.AuthorizationRef)
		}
		decision, err := evaluator.Evaluate(ctx, ports.ConstraintRequest{
			SchemaVersion:   descriptor.SchemaVersion,
			ContractVersion: descriptor.ContractVersion,
			Subject:         adaptorID,
			ServiceID:       descriptor.ServiceID,
			CommandID:       request.CommandID,
			AuthorizationID: authorizationID,
			ActionClass:     descriptor.Effect.EffectClass,
			Scope:           scope,
			Mode:            request.Mode,
			CorrelationID:   request.CorrelationID,
			PolicyRef:       clonePtr(descriptor.Authority.PolicyRef),
			ConstraintsRef:  slices.Clone(constraints),
			Arguments:       cloneAnyMap(request.Arguments),
			Provenance:      e.constraintRequestProvenance(adaptorID),
		})
		if err == nil {
			evaluatorProvenance = decision.Provenance
		}
		switch {
		case err != nil:
			outcome = "error"
			evaluationErr = e.mapConstraintError(descriptor.ServiceID, err)
		case !decision.Allowed:
			outcome = "denied"
			checkedRefs = cloneStrings(decision.CheckedRefs)
			reason = strings.TrimSpace(decision.Reason)
			if reason == "" {
				reason = "constraint evaluation denied request"
			}
			evaluationErr = e.newError(
				contract.ErrorCategoryAuthorizationDenied,
				"CONSTRAINT_DENIED",
				fmt.Sprintf("constraints rejected for service %q: %s", descriptor.ServiceID, reason),
				descriptor.ServiceID,
				false,
				nil,
			)
		default:
			checkedRefs = cloneStrings(decision.CheckedRefs)
			reason = strings.TrimSpace(decision.Reason)
			if !constraintsCovered(constraints, checkedRefs) {
				outcome = "incomplete"
				evaluationErr = e.newError(
					contract.ErrorCategoryAuthorizationDenied,
					"CONSTRAINT_CHECK_INCOMPLETE",
					fmt.Sprintf("constraint evaluator did not confirm every constraint reference for service %q", descriptor.ServiceID),
					descriptor.ServiceID,
					false,
					nil,
				)
			} else {
				outcome = "allowed"
			}
		}
	}

	severity := "info"
	if evaluationErr != nil {
		severity = "warning"
	}
	auditPayload := map[string]any{
		"service_id":        descriptor.ServiceID,
		"command_id":        request.CommandID,
		"action_class":      descriptor.Effect.EffectClass,
		"mode":              request.Mode,
		"correlation_id":    request.CorrelationID,
		"constraints_ref":   cloneStrings(constraints),
		"checked_refs":      cloneStrings(checkedRefs),
		"evaluator_present": evaluatorConfigured,
		"outcome":           outcome,
	}
	if request.AuthorizationRef != nil && strings.TrimSpace(*request.AuthorizationRef) != "" {
		auditPayload["authorization_id"] = strings.TrimSpace(*request.AuthorizationRef)
	}
	if evaluatorProvenance.Source != "" {
		provenancePayload := map[string]any{
			"source": evaluatorProvenance.Source,
		}
		if evaluatorProvenance.Version != "" {
			provenancePayload["version"] = evaluatorProvenance.Version
		}
		if evaluatorProvenance.ContextRef != "" {
			provenancePayload["context_ref"] = evaluatorProvenance.ContextRef
		}
		if evaluatorProvenance.Confidence != nil {
			provenancePayload["confidence"] = *evaluatorProvenance.Confidence
		}
		auditPayload["evaluator_provenance"] = provenancePayload
	}
	if reason != "" {
		auditPayload["reason"] = reason
	}
	if evaluationErr != nil {
		auditPayload["code"] = structuredErrorCode(evaluationErr)
		auditPayload["error"] = evaluationErr.Error()
	}
	auditErr := e.recordAuditEvent(ctx, contract.AuditEventTypeConstraint, severity, auditPayload)
	if evaluationErr != nil {
		if auditErr != nil {
			return errors.Join(evaluationErr, auditErr)
		}
		return evaluationErr
	}
	return auditErr
}

func (e *Endpoint) constraintRequestProvenance(adaptorID string) contract.Provenance {
	provenance := contract.Provenance{Source: adaptorID}
	e.mu.Lock()
	if e.manifest != nil {
		if e.manifest.AdaptorID != "" {
			provenance.Source = e.manifest.AdaptorID
		}
		if e.manifest.Version != "" {
			provenance.Version = e.manifest.Version
		}
	}
	e.mu.Unlock()
	return provenance
}

func (e *Endpoint) mapConstraintError(serviceID string, err error) *contract.StructuredError {
	if structured, ok := errors.AsType[*contract.StructuredError](err); ok && structured != nil {
		return structured
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return e.newError(contract.ErrorCategoryTimeout, "CONSTRAINT_EVALUATION_TIMEOUT", err.Error(), serviceID, true, err)
	}
	if errors.Is(err, context.Canceled) {
		return e.newError(contract.ErrorCategoryTimeout, "CONSTRAINT_EVALUATION_TIMEOUT", err.Error(), serviceID, false, err)
	}
	return e.newError(contract.ErrorCategoryDegraded, "CONSTRAINT_EVALUATION_ERROR", err.Error(), serviceID, true, err)
}

func constraintsCovered(constraints, checked []string) bool {
	for _, constraint := range constraints {
		if !slices.Contains(checked, constraint) {
			return false
		}
	}
	return true
}

func cloneStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return slices.Clone(values)
}
