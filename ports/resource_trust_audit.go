package ports

import (
	"context"

	"github.com/LatentLink/linkport/contract"
)

// ResourceLinkTimePort exposes resource budgets, link/connectivity state, and
// explicit timebase metadata on the northbound contract (LP-REQ-028).
type ResourceLinkTimePort interface {
	ResourceBudgets(ctx context.Context) ([]contract.ResourceBudget, error)
	LinkState(ctx context.Context) (contract.LinkState, error)
	Timebase(ctx context.Context) (contract.Timebase, error)
}

// ResourceLinkTimeProvider is the southbound provider port for resource,
// link, and timebase reports.
type ResourceLinkTimeProvider interface {
	ResourceBudgets(ctx context.Context) ([]contract.ResourceBudget, error)
	LinkState(ctx context.Context) (contract.LinkState, error)
	Timebase(ctx context.Context) (contract.Timebase, error)
}

// TrustIdentityPort exposes trust/identity evidence references, credential
// status, and revocation/quarantine signals (LP-REQ-029).
type TrustIdentityPort interface {
	TrustEvidence(ctx context.Context) (contract.TrustEvidence, error)
}

// TrustProvider is the southbound provider port for trust/identity evidence.
type TrustProvider interface {
	TrustEvidence(ctx context.Context) (contract.TrustEvidence, error)
}

// AuditPort exposes structured audit/replay events emitted by the endpoint
// (LP-REQ-034).
type AuditPort interface {
	AuditEvents(ctx context.Context) ([]contract.AuditEvent, error)
}
