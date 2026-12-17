package inproc

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/LatentLink/linkport/ports"
)

// Ports bundles the public northbound driving ports for an in-process caller.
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

// All is satisfied by an endpoint implementation exposing all public driving
// ports on one value.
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

// Adapter is an in-process northbound facade that delegates every public
// driving port through embedded interfaces. Callers construct it only through
// New or NewFromAll, which require all ports to be configured.
type Adapter struct {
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

var _ All = (*Adapter)(nil)

// New validates and wraps an explicit set of northbound driving ports.
func New(bundle Ports) (*Adapter, error) {
	var errs []error
	require := func(name string, port any) {
		if isNilPort(port) {
			errs = append(errs, fmt.Errorf("inproc: missing required port %s", name))
		}
	}
	require("lifecycle", bundle.Lifecycle)
	require("capability", bundle.Capability)
	require("interaction", bundle.Interaction)
	require("memory", bundle.Memory)
	require("simulation", bundle.Simulation)
	require("coordination", bundle.Coordination)
	require("control", bundle.Control)
	require("failure", bundle.Failure)
	require("telemetry", bundle.Telemetry)
	require("services", bundle.Services)
	require("query", bundle.Query)
	require("observe", bundle.Observe)
	require("stream", bundle.Stream)
	require("command", bundle.Command)
	require("authority", bundle.Authority)
	require("mode", bundle.Mode)
	require("resource/link/time", bundle.ResourceLinkTime)
	require("trust", bundle.Trust)
	require("audit", bundle.Audit)
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return &Adapter{
		LifecyclePort:          bundle.Lifecycle,
		CapabilityPort:         bundle.Capability,
		AgentInteractionPort:   bundle.Interaction,
		MemoryContextPort:      bundle.Memory,
		SimulationPort:         bundle.Simulation,
		CoordinationPort:       bundle.Coordination,
		LocalControlPort:       bundle.Control,
		FailureContainmentPort: bundle.Failure,
		TelemetryPort:          bundle.Telemetry,
		ServiceRegistryPort:    bundle.Services,
		ServiceQueryPort:       bundle.Query,
		ServiceObservePort:     bundle.Observe,
		ServiceStreamPort:      bundle.Stream,
		ServiceCommandPort:     bundle.Command,
		AuthorityGatePort:      bundle.Authority,
		ModePort:               bundle.Mode,
		ResourceLinkTimePort:   bundle.ResourceLinkTime,
		TrustIdentityPort:      bundle.Trust,
		AuditPort:              bundle.Audit,
	}, nil
}

// NewFromAll wraps a single value implementing all public driving ports.
func NewFromAll(all All) (*Adapter, error) {
	if isNilPort(all) {
		return nil, errors.New("inproc: all driving ports must not be nil")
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

func isNilPort(port any) bool {
	if port == nil {
		return true
	}
	typed := reflect.ValueOf(port)
	switch typed.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return typed.IsNil()
	default:
		return false
	}
}
