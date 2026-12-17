package ports

import (
	"context"

	"github.com/LatentLink/linkport/contract"
)

// AgentBackend is the southbound provider port for agent interaction.
type AgentBackend interface {
	Interact(ctx context.Context, request contract.InteractionRequest) (contract.InteractionResult, error)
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
