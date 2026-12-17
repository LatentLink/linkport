package ports

import (
	"context"

	"github.com/LatentLink/linkport/contract"
)

// AuthorityPort is the southbound provider port to an external
// policy/authority service. Linkport passes authorization requests and accepts
// decisions from it without implementing policy, ROE, or engagement logic
// (LP-REQ-025, LP-REQ-026).
//
// Returning a nil error with a denied/expired decision, or returning a
// structured contract error with category authorization_denied,
// authorization_expired, or authorization_required, are explicit authority
// decisions and never fall back to a pre-authorized lease. Structured
// authorization_unknown/non-authorization errors and unstructured errors are
// treated as authority-unreachable and may fall back to a matching valid
// lease; without one, the endpoint fails closed. Malformed structured errors
// (empty category) are treated as terminal errors (no lease fallback).
type AuthorityPort interface {
	Authorize(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error)
}

// AuthorityGatePort exposes authorization, lease, override, and abort hooks to
// northbound callers (LP-REQ-025, LP-REQ-026).
type AuthorityGatePort interface {
	RequestAuthorization(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error)
	ProvisionAuthorizationLease(ctx context.Context, decision contract.AuthorizationDecision) error
	Abort(ctx context.Context, reason string) (contract.LifecycleHealth, error)
	Override(ctx context.Context, reason string) (contract.LifecycleHealth, error)
}

// ModePort exposes explicit mode transitions between simulation, rehearsal,
// shadow, and live (LP-REQ-027).
type ModePort interface {
	TransitionMode(ctx context.Context, request contract.ModeTransition) (contract.ModeTransition, error)
}
