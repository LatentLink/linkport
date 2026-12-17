package harnessports

import (
	"context"
	"time"

	"github.com/LatentLink/linkport/contract"
)

// Subject is the conformance harness's port for driving an implementation
// under test through the public contract operations. adapters/driving/testdriver
// adapts public ports/ to this interface.
type Subject interface {
	Register(ctx context.Context, manifest contract.CapabilityManifest) (contract.LifecycleHealth, error)
	Deregister(ctx context.Context) error
	Start(ctx context.Context) (contract.LifecycleHealth, error)
	Stop(ctx context.Context) (contract.LifecycleHealth, error)
	Health(ctx context.Context) (contract.LifecycleHealth, error)
	ProbeCapability(ctx context.Context, capability string) (contract.CapabilityProbeResult, error)
	Interact(ctx context.Context, request contract.InteractionRequest) (contract.InteractionResult, error)
	MediateInterAgentMessage(ctx context.Context, message contract.InterAgentMessage) error
	ReadMemory(ctx context.Context, key string) (contract.MemoryEntry, error)
	WriteMemory(ctx context.Context, entry contract.MemoryEntry) (contract.MemoryEntry, error)
	InvalidateMemory(ctx context.Context, key string) error
	SessionState(ctx context.Context) (contract.SessionState, error)
	ExecuteSimulationAction(ctx context.Context, action contract.SimulationIO) (contract.SimulationIO, error)
	SendCoordinationMessage(ctx context.Context, message contract.CoordinationMessage) error
	ReceiveCoordinationMessages(ctx context.Context) ([]contract.CoordinationMessage, error)
	SendControlMessage(ctx context.Context, message contract.ControlMessage) error
	ReceiveControlMessages(ctx context.Context) ([]contract.ControlMessage, error)
	EmitFailureSignal(ctx context.Context, signal contract.FailureSignal) error
	Contain(ctx context.Context, request contract.ContainmentRequest) (contract.LifecycleHealth, error)
	Fallback(ctx context.Context, request contract.FallbackRequest) (contract.LifecycleHealth, error)
	Events(ctx context.Context) ([]contract.EventEnvelope, error)

	RegisterService(ctx context.Context, descriptor contract.ServiceDescriptor, provider ServiceProvider) (contract.ServiceDescriptor, error)
	DeregisterService(ctx context.Context, serviceID string) error
	Services(ctx context.Context) ([]contract.ServiceDescriptor, error)
	Service(ctx context.Context, serviceID string) (contract.ServiceDescriptor, error)
	NegotiateServiceVersion(ctx context.Context, serviceID, requiredVersion string) (string, error)
	Query(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error)
	Observe(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error)
	Stream(ctx context.Context, request contract.ServiceInterfaceRequest) ([]contract.ServiceInterfaceResult, error)
	Command(ctx context.Context, request contract.CommandRequest) (contract.CommandResult, error)
	Operation(ctx context.Context, serviceID, operationID string) (contract.LongRunningOperation, error)
	Cancel(ctx context.Context, request contract.CancelRequest) (contract.LongRunningOperation, error)
	RequestAuthorization(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error)
	ProvisionAuthorizationLease(ctx context.Context, decision contract.AuthorizationDecision) error
	TransitionMode(ctx context.Context, request contract.ModeTransition) (contract.ModeTransition, error)
	Abort(ctx context.Context, reason string) (contract.LifecycleHealth, error)
	Override(ctx context.Context, reason string) (contract.LifecycleHealth, error)
	ResourceBudgets(ctx context.Context) ([]contract.ResourceBudget, error)
	LinkState(ctx context.Context) (contract.LinkState, error)
	Timebase(ctx context.Context) (contract.Timebase, error)
	TrustEvidence(ctx context.Context) (contract.TrustEvidence, error)
	AuditEvents(ctx context.Context) ([]contract.AuditEvent, error)
}

// Clock supplies timestamps for reproducible conformance reports and must use
// the same time base as the subject under test: conformance profiles construct
// time-windowed authorization leases from it and expect the subject to evaluate
// those windows against the same clock.
type Clock interface {
	Now() time.Time
}

// SchemaValidator validates JSON documents against the normative schemas.
type SchemaValidator interface {
	Validate(schemaName string, data []byte) error
}

// ReportSink receives completed conformance reports.
type ReportSink interface {
	WriteReport(ctx context.Context, report Report) error
}
