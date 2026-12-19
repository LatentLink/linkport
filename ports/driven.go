package ports

import (
	"context"

	"github.com/LatentLink/linkport/contract"
)

// AgentBackend is the southbound provider port for agent interaction.
type AgentBackend interface {
	Interact(ctx context.Context, request contract.InteractionRequest) (contract.InteractionResult, error)
}

// InterAgentMessageSink is an optional southbound capability for delivering
// mediated inter-agent messages to the local agent backend. Endpoints refuse
// mediation explicitly when the configured backend does not implement it
// instead of silently recording a dropped message.
type InterAgentMessageSink interface {
	DeliverInterAgentMessage(ctx context.Context, message contract.InterAgentMessage) error
}

// CapabilityProber is the southbound provider port for runtime capability
// probes.
type CapabilityProber interface {
	ProbeCapability(ctx context.Context, capability string) (contract.CapabilityProbeResult, error)
}

// MemoryStore is the southbound provider port for per-agent memory/context.
type MemoryStore interface {
	Read(ctx context.Context, key string) (contract.MemoryEntry, error)
	Write(ctx context.Context, entry contract.MemoryEntry) (contract.MemoryEntry, error)
	Invalidate(ctx context.Context, key string) error
}

// SimulationProvider is the southbound provider port for environment-defined
// simulation/tool action and observation exchange.
type SimulationProvider interface {
	Execute(ctx context.Context, action contract.SimulationIO) (contract.SimulationIO, error)
}

// EventSink is the southbound provider port for structured telemetry events.
type EventSink interface {
	Emit(ctx context.Context, event contract.EventEnvelope) error
}

// ContainmentProvider is an optional southbound provider port invoked by an
// Endpoint when containment/release must propagate to the wrapped runtime
// backend. It is optional/backward-compatible: endpoints without a configured
// provider keep endpoint-local latch behavior. Scope semantics: an empty
// request.Scope targets the endpoint/agent scope for the configured binding;
// non-empty scope must be validated by the provider and must not cross agent
// boundaries. No policy/route/control algorithm belongs here.
type ContainmentProvider interface {
	ContainContainment(ctx context.Context, request contract.ContainmentRequest) error
	ReleaseContainment(ctx context.Context, request contract.ContainmentRequest) error
}
