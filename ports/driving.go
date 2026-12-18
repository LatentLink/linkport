package ports

import (
	"context"

	"github.com/LatentLink/linkport/contract"
)

// LifecyclePort is the northbound registration and lifecycle interface
// (LP-REQ-021, LP-REQ-022).
type LifecyclePort interface {
	Register(ctx context.Context, manifest contract.CapabilityManifest) (contract.LifecycleHealth, error)
	Deregister(ctx context.Context) error
	Start(ctx context.Context) (contract.LifecycleHealth, error)
	Stop(ctx context.Context) (contract.LifecycleHealth, error)
	Health(ctx context.Context) (contract.LifecycleHealth, error)
}

// CapabilityPort exposes runtime capability probes consistent with the
// registered manifest (LP-REQ-003).
type CapabilityPort interface {
	ProbeCapability(ctx context.Context, capability string) (contract.CapabilityProbeResult, error)
}

// AgentInteractionPort is the northbound agent-interaction interface
// (LP-REQ-004).
type AgentInteractionPort interface {
	Interact(ctx context.Context, request contract.InteractionRequest) (contract.InteractionResult, error)
	MediateInterAgentMessage(ctx context.Context, message contract.InterAgentMessage) error
}

// MemoryContextPort exposes per-agent memory/context and session/role state
// (LP-REQ-005, LP-REQ-013).
type MemoryContextPort interface {
	ReadMemory(ctx context.Context, key string) (contract.MemoryEntry, error)
	WriteMemory(ctx context.Context, entry contract.MemoryEntry) (contract.MemoryEntry, error)
	InvalidateMemory(ctx context.Context, key string) error
	SessionState(ctx context.Context) (contract.SessionState, error)
}

// SimulationPort exposes environment-defined tool/sensor/actuator action and
// observation exchange (LP-REQ-012).
type SimulationPort interface {
	ExecuteSimulationAction(ctx context.Context, action contract.SimulationIO) (contract.SimulationIO, error)
}

// CoordinationPort is the northbound coordination plug for one agent
// (LP-REQ-006). SendCoordinationMessage enqueues a message on the plug;
// ReceiveCoordinationMessages drains messages currently queued on the plug.
type CoordinationPort interface {
	SendCoordinationMessage(ctx context.Context, message contract.CoordinationMessage) error
	ReceiveCoordinationMessages(ctx context.Context) ([]contract.CoordinationMessage, error)
}

// LocalControlPort is the northbound local-control plug (LP-REQ-007).
// SendControlMessage enqueues a control message on the plug;
// ReceiveControlMessages drains messages currently queued on the plug.
type LocalControlPort interface {
	SendControlMessage(ctx context.Context, message contract.ControlMessage) error
	ReceiveControlMessages(ctx context.Context) ([]contract.ControlMessage, error)
}

// FailureContainmentPort exposes failure signals, containment/fallback
// commands, and resulting state reporting (LP-REQ-008, LP-REQ-009).
type FailureContainmentPort interface {
	EmitFailureSignal(ctx context.Context, signal contract.FailureSignal) error
	Contain(ctx context.Context, request contract.ContainmentRequest) (contract.LifecycleHealth, error)
	Fallback(ctx context.Context, request contract.FallbackRequest) (contract.LifecycleHealth, error)
}

// FailureContainmentReleasePort is an optional northbound extension that
// releases reversible containment/operator-degraded latches without
// deregistering the endpoint or destroying registered services/leases. Trust/
// link degraded sources remain preserved. Optional/backward-compatible.
type FailureContainmentReleasePort interface {
	ReleaseContainment(ctx context.Context, request contract.ContainmentRequest) (contract.LifecycleHealth, error)
}

// TelemetryPort exposes structured telemetry events emitted by the adaptor
// (LP-REQ-010, LP-REQ-011).
type TelemetryPort interface {
	Events(ctx context.Context) ([]contract.EventEnvelope, error)
}
