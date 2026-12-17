package testdriver

import (
	"context"
	"fmt"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// Ports bundles the public driving ports needed to conform a subject.
type Ports struct {
	Lifecycle        ports.LifecyclePort
	Capability       ports.CapabilityPort
	Interaction      ports.AgentInteractionPort
	Memory           ports.MemoryContextPort
	Simulation       ports.SimulationPort
	Coordination     ports.CoordinationPort
	Control          ports.LocalControlPort
	Failure          ports.FailureContainmentPort
	Telemetry        ports.TelemetryPort
	Services         ports.ServiceRegistryPort
	Query            ports.ServiceQueryPort
	Observe          ports.ServiceObservePort
	Stream           ports.ServiceStreamPort
	Command          ports.ServiceCommandPort
	Authority        ports.AuthorityGatePort
	Mode             ports.ModePort
	ResourceLinkTime ports.ResourceLinkTimePort
	Trust            ports.TrustIdentityPort
	Audit            ports.AuditPort
}

// All is satisfied by an implementation that exposes all public driving ports
// on one value (for example the reference endpoint).
type All interface {
	ports.LifecyclePort
	ports.CapabilityPort
	ports.AgentInteractionPort
	ports.MemoryContextPort
	ports.SimulationPort
	ports.CoordinationPort
	ports.LocalControlPort
	ports.FailureContainmentPort
	ports.TelemetryPort
	ports.ServiceRegistryPort
	ports.ServiceQueryPort
	ports.ServiceObservePort
	ports.ServiceStreamPort
	ports.ServiceCommandPort
	ports.AuthorityGatePort
	ports.ModePort
	ports.ResourceLinkTimePort
	ports.TrustIdentityPort
	ports.AuditPort
}

// Driver adapts public driving ports to harnessports.Subject.
type Driver struct {
	ports Ports
}

var _ harnessports.Subject = (*Driver)(nil)

// New constructs a Driver from individual public driving ports.
func New(ports Ports) *Driver {
	return &Driver{ports: ports}
}

// NewFromAll constructs a Driver from one value implementing all driving
// ports.
func NewFromAll(all All) *Driver {
	if all == nil {
		return New(Ports{})
	}
	return New(Ports{
		Lifecycle:        all,
		Capability:       all,
		Interaction:      all,
		Memory:           all,
		Simulation:       all,
		Coordination:     all,
		Control:          all,
		Failure:          all,
		Telemetry:        all,
		Services:         all,
		Query:            all,
		Observe:          all,
		Stream:           all,
		Command:          all,
		Authority:        all,
		Mode:             all,
		ResourceLinkTime: all,
		Trust:            all,
		Audit:            all,
	})
}

func (d *Driver) missing(port string) error {
	return fmt.Errorf("testdriver: %s port is not configured", port)
}

// Register delegates to the lifecycle port.
func (d *Driver) Register(ctx context.Context, manifest contract.CapabilityManifest) (contract.LifecycleHealth, error) {
	if d.ports.Lifecycle == nil {
		return contract.LifecycleHealth{}, d.missing("lifecycle")
	}
	return d.ports.Lifecycle.Register(ctx, manifest)
}

// Deregister delegates to the lifecycle port.
func (d *Driver) Deregister(ctx context.Context) error {
	if d.ports.Lifecycle == nil {
		return d.missing("lifecycle")
	}
	return d.ports.Lifecycle.Deregister(ctx)
}

// Start delegates to the lifecycle port.
func (d *Driver) Start(ctx context.Context) (contract.LifecycleHealth, error) {
	if d.ports.Lifecycle == nil {
		return contract.LifecycleHealth{}, d.missing("lifecycle")
	}
	return d.ports.Lifecycle.Start(ctx)
}

// Stop delegates to the lifecycle port.
func (d *Driver) Stop(ctx context.Context) (contract.LifecycleHealth, error) {
	if d.ports.Lifecycle == nil {
		return contract.LifecycleHealth{}, d.missing("lifecycle")
	}
	return d.ports.Lifecycle.Stop(ctx)
}

// Health delegates to the lifecycle port.
func (d *Driver) Health(ctx context.Context) (contract.LifecycleHealth, error) {
	if d.ports.Lifecycle == nil {
		return contract.LifecycleHealth{}, d.missing("lifecycle")
	}
	return d.ports.Lifecycle.Health(ctx)
}

// ProbeCapability delegates to the capability port.
func (d *Driver) ProbeCapability(ctx context.Context, capability string) (contract.CapabilityProbeResult, error) {
	if d.ports.Capability == nil {
		return contract.CapabilityProbeResult{}, d.missing("capability")
	}
	return d.ports.Capability.ProbeCapability(ctx, capability)
}

// Interact delegates to the agent-interaction port.
func (d *Driver) Interact(ctx context.Context, request contract.InteractionRequest) (contract.InteractionResult, error) {
	if d.ports.Interaction == nil {
		return contract.InteractionResult{}, d.missing("interaction")
	}
	return d.ports.Interaction.Interact(ctx, request)
}

// MediateInterAgentMessage delegates to the agent-interaction port.
func (d *Driver) MediateInterAgentMessage(ctx context.Context, message contract.InterAgentMessage) error {
	if d.ports.Interaction == nil {
		return d.missing("interaction")
	}
	return d.ports.Interaction.MediateInterAgentMessage(ctx, message)
}

// ReadMemory delegates to the memory port.
func (d *Driver) ReadMemory(ctx context.Context, key string) (contract.MemoryEntry, error) {
	if d.ports.Memory == nil {
		return contract.MemoryEntry{}, d.missing("memory")
	}
	return d.ports.Memory.ReadMemory(ctx, key)
}

// WriteMemory delegates to the memory port.
func (d *Driver) WriteMemory(ctx context.Context, entry contract.MemoryEntry) (contract.MemoryEntry, error) {
	if d.ports.Memory == nil {
		return contract.MemoryEntry{}, d.missing("memory")
	}
	return d.ports.Memory.WriteMemory(ctx, entry)
}

// InvalidateMemory delegates to the memory port.
func (d *Driver) InvalidateMemory(ctx context.Context, key string) error {
	if d.ports.Memory == nil {
		return d.missing("memory")
	}
	return d.ports.Memory.InvalidateMemory(ctx, key)
}

// SessionState delegates to the memory port.
func (d *Driver) SessionState(ctx context.Context) (contract.SessionState, error) {
	if d.ports.Memory == nil {
		return contract.SessionState{}, d.missing("memory")
	}
	return d.ports.Memory.SessionState(ctx)
}

// ExecuteSimulationAction delegates to the simulation port.
func (d *Driver) ExecuteSimulationAction(ctx context.Context, action contract.SimulationIO) (contract.SimulationIO, error) {
	if d.ports.Simulation == nil {
		return contract.SimulationIO{}, d.missing("simulation")
	}
	return d.ports.Simulation.ExecuteSimulationAction(ctx, action)
}

// SendCoordinationMessage delegates to the coordination port.
func (d *Driver) SendCoordinationMessage(ctx context.Context, message contract.CoordinationMessage) error {
	if d.ports.Coordination == nil {
		return d.missing("coordination")
	}
	return d.ports.Coordination.SendCoordinationMessage(ctx, message)
}

// ReceiveCoordinationMessages delegates to the coordination port.
func (d *Driver) ReceiveCoordinationMessages(ctx context.Context) ([]contract.CoordinationMessage, error) {
	if d.ports.Coordination == nil {
		return nil, d.missing("coordination")
	}
	return d.ports.Coordination.ReceiveCoordinationMessages(ctx)
}

// SendControlMessage delegates to the local-control port.
func (d *Driver) SendControlMessage(ctx context.Context, message contract.ControlMessage) error {
	if d.ports.Control == nil {
		return d.missing("control")
	}
	return d.ports.Control.SendControlMessage(ctx, message)
}

// ReceiveControlMessages delegates to the local-control port.
func (d *Driver) ReceiveControlMessages(ctx context.Context) ([]contract.ControlMessage, error) {
	if d.ports.Control == nil {
		return nil, d.missing("control")
	}
	return d.ports.Control.ReceiveControlMessages(ctx)
}

// EmitFailureSignal delegates to the failure/containment port.
func (d *Driver) EmitFailureSignal(ctx context.Context, signal contract.FailureSignal) error {
	if d.ports.Failure == nil {
		return d.missing("failure")
	}
	return d.ports.Failure.EmitFailureSignal(ctx, signal)
}

// Contain delegates to the failure/containment port.
func (d *Driver) Contain(ctx context.Context, request contract.ContainmentRequest) (contract.LifecycleHealth, error) {
	if d.ports.Failure == nil {
		return contract.LifecycleHealth{}, d.missing("failure")
	}
	return d.ports.Failure.Contain(ctx, request)
}

// Fallback delegates to the failure/containment port.
func (d *Driver) Fallback(ctx context.Context, request contract.FallbackRequest) (contract.LifecycleHealth, error) {
	if d.ports.Failure == nil {
		return contract.LifecycleHealth{}, d.missing("failure")
	}
	return d.ports.Failure.Fallback(ctx, request)
}

// Events delegates to the telemetry port.
func (d *Driver) Events(ctx context.Context) ([]contract.EventEnvelope, error) {
	if d.ports.Telemetry == nil {
		return nil, d.missing("telemetry")
	}
	return d.ports.Telemetry.Events(ctx)
}

// RegisterService delegates to the service registry port.
func (d *Driver) RegisterService(ctx context.Context, descriptor contract.ServiceDescriptor, provider harnessports.ServiceProvider) (contract.ServiceDescriptor, error) {
	if d.ports.Services == nil {
		return contract.ServiceDescriptor{}, d.missing("services")
	}
	serviceProvider, ok := provider.(ports.ServiceProvider)
	if !ok {
		return contract.ServiceDescriptor{}, fmt.Errorf("testdriver: service provider does not implement ports.ServiceProvider")
	}
	return d.ports.Services.RegisterService(ctx, descriptor, serviceProvider)
}

// DeregisterService delegates to the service registry port.
func (d *Driver) DeregisterService(ctx context.Context, serviceID string) error {
	if d.ports.Services == nil {
		return d.missing("services")
	}
	return d.ports.Services.DeregisterService(ctx, serviceID)
}

// Services delegates to the service registry port.
func (d *Driver) Services(ctx context.Context) ([]contract.ServiceDescriptor, error) {
	if d.ports.Services == nil {
		return nil, d.missing("services")
	}
	return d.ports.Services.Services(ctx)
}

// Service delegates to the service registry port.
func (d *Driver) Service(ctx context.Context, serviceID string) (contract.ServiceDescriptor, error) {
	if d.ports.Services == nil {
		return contract.ServiceDescriptor{}, d.missing("services")
	}
	return d.ports.Services.Service(ctx, serviceID)
}

// NegotiateServiceVersion delegates to the service registry port.
func (d *Driver) NegotiateServiceVersion(ctx context.Context, serviceID, requiredVersion string) (string, error) {
	if d.ports.Services == nil {
		return "", d.missing("services")
	}
	return d.ports.Services.NegotiateServiceVersion(ctx, serviceID, requiredVersion)
}

// Query delegates to the service query port.
func (d *Driver) Query(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	if d.ports.Query == nil {
		return contract.ServiceInterfaceResult{}, d.missing("query")
	}
	return d.ports.Query.Query(ctx, request)
}

// Observe delegates to the service observe port.
func (d *Driver) Observe(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	if d.ports.Observe == nil {
		return contract.ServiceInterfaceResult{}, d.missing("observe")
	}
	return d.ports.Observe.Observe(ctx, request)
}

// Stream delegates to the service stream port.
func (d *Driver) Stream(ctx context.Context, request contract.ServiceInterfaceRequest) ([]contract.ServiceInterfaceResult, error) {
	if d.ports.Stream == nil {
		return nil, d.missing("stream")
	}
	return d.ports.Stream.Stream(ctx, request)
}

// Command delegates to the service command port.
func (d *Driver) Command(ctx context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	if d.ports.Command == nil {
		return contract.CommandResult{}, d.missing("command")
	}
	return d.ports.Command.Command(ctx, request)
}

// Operation delegates to the service command port.
func (d *Driver) Operation(ctx context.Context, serviceID, operationID string) (contract.LongRunningOperation, error) {
	if d.ports.Command == nil {
		return contract.LongRunningOperation{}, d.missing("command")
	}
	return d.ports.Command.Operation(ctx, serviceID, operationID)
}

// Cancel delegates to the service command port.
func (d *Driver) Cancel(ctx context.Context, request contract.CancelRequest) (contract.LongRunningOperation, error) {
	if d.ports.Command == nil {
		return contract.LongRunningOperation{}, d.missing("command")
	}
	return d.ports.Command.Cancel(ctx, request)
}

// RequestAuthorization delegates to the authority gate port.
func (d *Driver) RequestAuthorization(ctx context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
	if d.ports.Authority == nil {
		return contract.AuthorizationDecision{}, d.missing("authority")
	}
	return d.ports.Authority.RequestAuthorization(ctx, request)
}

// ProvisionAuthorizationLease delegates to the authority gate port.
func (d *Driver) ProvisionAuthorizationLease(ctx context.Context, decision contract.AuthorizationDecision) error {
	if d.ports.Authority == nil {
		return d.missing("authority")
	}
	return d.ports.Authority.ProvisionAuthorizationLease(ctx, decision)
}

// TransitionMode delegates to the mode port.
func (d *Driver) TransitionMode(ctx context.Context, request contract.ModeTransition) (contract.ModeTransition, error) {
	if d.ports.Mode == nil {
		return contract.ModeTransition{}, d.missing("mode")
	}
	return d.ports.Mode.TransitionMode(ctx, request)
}

// Abort delegates to the authority gate port.
func (d *Driver) Abort(ctx context.Context, reason string) (contract.LifecycleHealth, error) {
	if d.ports.Authority == nil {
		return contract.LifecycleHealth{}, d.missing("authority")
	}
	return d.ports.Authority.Abort(ctx, reason)
}

// Override delegates to the authority gate port.
func (d *Driver) Override(ctx context.Context, reason string) (contract.LifecycleHealth, error) {
	if d.ports.Authority == nil {
		return contract.LifecycleHealth{}, d.missing("authority")
	}
	return d.ports.Authority.Override(ctx, reason)
}

// ResourceBudgets delegates to the resource/link/time port.
func (d *Driver) ResourceBudgets(ctx context.Context) ([]contract.ResourceBudget, error) {
	if d.ports.ResourceLinkTime == nil {
		return nil, d.missing("resource/link/time")
	}
	return d.ports.ResourceLinkTime.ResourceBudgets(ctx)
}

// LinkState delegates to the resource/link/time port.
func (d *Driver) LinkState(ctx context.Context) (contract.LinkState, error) {
	if d.ports.ResourceLinkTime == nil {
		return contract.LinkState{}, d.missing("resource/link/time")
	}
	return d.ports.ResourceLinkTime.LinkState(ctx)
}

// Timebase delegates to the resource/link/time port.
func (d *Driver) Timebase(ctx context.Context) (contract.Timebase, error) {
	if d.ports.ResourceLinkTime == nil {
		return contract.Timebase{}, d.missing("resource/link/time")
	}
	return d.ports.ResourceLinkTime.Timebase(ctx)
}

// TrustEvidence delegates to the trust/identity port.
func (d *Driver) TrustEvidence(ctx context.Context) (contract.TrustEvidence, error) {
	if d.ports.Trust == nil {
		return contract.TrustEvidence{}, d.missing("trust")
	}
	return d.ports.Trust.TrustEvidence(ctx)
}

// AuditEvents delegates to the audit port.
func (d *Driver) AuditEvents(ctx context.Context) ([]contract.AuditEvent, error) {
	if d.ports.Audit == nil {
		return nil, d.missing("audit")
	}
	return d.ports.Audit.AuditEvents(ctx)
}
