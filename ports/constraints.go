package ports

import (
	"context"

	"github.com/LatentLink/linkport/contract"
)

// ConstraintRequest carries the descriptor/request constraint references and
// action context for an external constraint/safety-envelope evaluator. The
// endpoint supplies cloned references and recursively cloned common JSON-like
// map/slice arguments; evaluators must treat the request as read-only, must not
// rely on deep cloning of arbitrary named/struct values, and must not infer
// policy from Linkport internals (LP-REQ-026).
type ConstraintRequest struct {
	SchemaVersion   string
	ContractVersion string
	Subject         string
	ServiceID       string
	CommandID       string
	AuthorizationID string
	ActionClass     string
	Scope           string
	Mode            string
	CorrelationID   string
	PolicyRef       *string
	ConstraintsRef  []string
	Arguments       map[string]any
	Provenance      contract.Provenance
}

// ConstraintDecision reports the external evaluator's result for a constraint
// check. CheckedRefs must cover every requested constraint reference so the
// endpoint can verify that opaque references were actually inspected.
type ConstraintDecision struct {
	Allowed     bool
	CheckedRefs []string
	Reason      string
	Provenance  contract.Provenance
}

// ConstraintEvaluator is the southbound hook to an external constraint /
// safety-envelope decision service. Linkport does not implement policy, ROE, or
// safety-envelope decision logic itself (LP-REQ-026).
type ConstraintEvaluator interface {
	Evaluate(ctx context.Context, request ConstraintRequest) (ConstraintDecision, error)
}
