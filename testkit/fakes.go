package testkit

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strconv"
	"sync"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

const checkTime = "2026-12-17T12:00:00Z"

// AgentBackend is a test-only agent backend fake.
type AgentBackend struct {
	mu       sync.Mutex
	err      error
	requests []contract.InteractionRequest
}

// NewAgentBackend constructs a test-only AgentBackend fake.
func NewAgentBackend() *AgentBackend {
	return &AgentBackend{}
}

// SetError configures an error returned by Interact.
func (f *AgentBackend) SetError(err error) {
	f.mu.Lock()
	f.err = err
	f.mu.Unlock()
}

// Requests returns a copy of recorded interaction requests.
func (f *AgentBackend) Requests() []contract.InteractionRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.requests)
}

// Interact returns a deterministic echo or the configured error.
func (f *AgentBackend) Interact(_ context.Context, request contract.InteractionRequest) (contract.InteractionResult, error) {
	f.mu.Lock()
	f.requests = append(f.requests, request)
	err := f.err
	f.mu.Unlock()
	if err != nil {
		return contract.InteractionResult{}, err
	}
	return contract.InteractionResult{
		Output:     "testkit:" + request.Input,
		Provenance: contract.Provenance{Source: "testkit-agent", Version: "1.0.0"},
	}, nil
}

// CapabilityProber is a test-only capability-probe fake.
type CapabilityProber struct {
	mu      sync.Mutex
	err     error
	results map[string]contract.CapabilityProbeResult
}

// NewCapabilityProber constructs a test-only CapabilityProber fake.
func NewCapabilityProber() *CapabilityProber {
	return &CapabilityProber{results: make(map[string]contract.CapabilityProbeResult)}
}

// SetError configures an error returned by ProbeCapability.
func (f *CapabilityProber) SetError(err error) {
	f.mu.Lock()
	f.err = err
	f.mu.Unlock()
}

// SetResult sets a probe result override for one capability.
func (f *CapabilityProber) SetResult(capability string, result contract.CapabilityProbeResult) {
	f.mu.Lock()
	if f.results == nil {
		f.results = make(map[string]contract.CapabilityProbeResult)
	}
	f.results[capability] = result
	f.mu.Unlock()
}

// ProbeCapability returns the configured result, a default available result,
// or the configured error.
func (f *CapabilityProber) ProbeCapability(_ context.Context, capability string) (contract.CapabilityProbeResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return contract.CapabilityProbeResult{}, f.err
	}
	result, ok := f.results[capability]
	if !ok {
		result = contract.CapabilityProbeResult{
			Capability:      capability,
			Available:       true,
			Environment:     "testkit",
			Evidence:        new("testkit-probe"),
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
		}
	}
	if result.Capability == "" {
		result.Capability = capability
	}
	if result.CheckedAt == "" {
		result.CheckedAt = checkTime
	}
	if result.Environment == "" {
		result.Environment = "testkit"
	}
	if result.SchemaVersion == "" {
		result.SchemaVersion = contract.DefaultSchemaVersion
	}
	if result.ContractVersion == "" {
		result.ContractVersion = contract.DefaultContractVersion
	}
	return result, nil
}

// MemoryStore is a test-only in-memory MemoryStore fake.
type MemoryStore struct {
	mu      sync.Mutex
	err     error
	entries map[string]contract.MemoryEntry
	version uint64
}

// NewMemoryStore constructs a test-only MemoryStore fake.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{entries: make(map[string]contract.MemoryEntry)}
}

// SetError configures an error returned by memory operations.
func (f *MemoryStore) SetError(err error) {
	f.mu.Lock()
	f.err = err
	f.mu.Unlock()
}

// Read returns a stored entry or a not-found error.
func (f *MemoryStore) Read(_ context.Context, key string) (contract.MemoryEntry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return contract.MemoryEntry{}, f.err
	}
	entry, ok := f.entries[key]
	if !ok {
		return contract.MemoryEntry{}, errors.New("testkit: memory key not found")
	}
	return entry, nil
}

// Write stores an entry with an incremented version.
func (f *MemoryStore) Write(_ context.Context, entry contract.MemoryEntry) (contract.MemoryEntry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return contract.MemoryEntry{}, f.err
	}
	f.version++
	entry.Version = strconv.FormatUint(f.version, 10)
	f.entries[entry.Key] = entry
	return entry, nil
}

// Invalidate deletes an entry.
func (f *MemoryStore) Invalidate(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	delete(f.entries, key)
	return nil
}

// SimulationProvider is a test-only SimulationProvider fake.
type SimulationProvider struct {
	mu    sync.Mutex
	err   error
	calls []contract.SimulationIO
}

// NewSimulationProvider constructs a test-only SimulationProvider fake.
func NewSimulationProvider() *SimulationProvider {
	return &SimulationProvider{}
}

// SetError configures an error returned by Execute.
func (f *SimulationProvider) SetError(err error) {
	f.mu.Lock()
	f.err = err
	f.mu.Unlock()
}

// Calls returns a copy of recorded simulation calls.
func (f *SimulationProvider) Calls() []contract.SimulationIO {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls)
}

// Execute returns a deterministic observation or the configured error.
func (f *SimulationProvider) Execute(_ context.Context, action contract.SimulationIO) (contract.SimulationIO, error) {
	f.mu.Lock()
	f.calls = append(f.calls, action)
	err := f.err
	f.mu.Unlock()
	if err != nil {
		return contract.SimulationIO{}, err
	}
	result := action
	result.Observation = map[string]any{
		"testkit":   true,
		"arguments": maps.Clone(action.Arguments),
	}
	result.Provenance = contract.SimulationIOProvenance{Source: "testkit-simulation", Version: new("1.0.0")}
	return result, nil
}

// ServiceProvider is a test-only ServiceProvider fake with deterministic
// interface responses and recorded command calls.
type ServiceProvider struct {
	mu       sync.Mutex
	err      error
	commands []contract.CommandRequest
}

// NewServiceProvider constructs a test-only ServiceProvider fake.
func NewServiceProvider() *ServiceProvider {
	return &ServiceProvider{}
}

// SetError configures an error returned by provider operations.
func (f *ServiceProvider) SetError(err error) {
	f.mu.Lock()
	f.err = err
	f.mu.Unlock()
}

// CommandRequests returns a copy of recorded command requests.
func (f *ServiceProvider) CommandRequests() []contract.CommandRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.commands)
}

func (f *ServiceProvider) interfaceResult(request contract.ServiceInterfaceRequest, payload map[string]any) (contract.ServiceInterfaceResult, error) {
	f.mu.Lock()
	err := f.err
	f.mu.Unlock()
	if err != nil {
		return contract.ServiceInterfaceResult{}, err
	}
	return contract.ServiceInterfaceResult{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       request.RequestID,
		ServiceID:       request.ServiceID,
		Interface:       request.Interface,
		CorrelationID:   request.CorrelationID,
		Status:          contract.OperationStatusSucceeded,
		Payload:         maps.Clone(payload),
		Visibility:      contract.VisibilityAgent,
		Provenance:      contract.ServiceInterfaceResultProvenance{Source: "testkit-service", Version: new("1.0.0")},
		Timestamp:       checkTime,
	}, nil
}

// Query returns a deterministic query result or the configured error.
func (f *ServiceProvider) Query(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	return f.interfaceResult(request, map[string]any{"testkit": true})
}

// Observe returns a deterministic observe result or the configured error.
func (f *ServiceProvider) Observe(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	return f.interfaceResult(request, map[string]any{"observed": true})
}

// Stream returns deterministic ordered frames or the configured error.
func (f *ServiceProvider) Stream(_ context.Context, request contract.ServiceInterfaceRequest) ([]contract.ServiceInterfaceResult, error) {
	first, err := f.interfaceResult(request, map[string]any{"frame": 1})
	if err != nil {
		return nil, err
	}
	first.Sequence = new(int64(1))
	second, err := f.interfaceResult(request, map[string]any{"frame": 2})
	if err != nil {
		return nil, err
	}
	second.Sequence = new(int64(2))
	return []contract.ServiceInterfaceResult{first, second}, nil
}

// Command records the request and returns a deterministic succeeded result.
func (f *ServiceProvider) Command(_ context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	f.mu.Lock()
	f.commands = append(f.commands, request)
	err := f.err
	f.mu.Unlock()
	if err != nil {
		return contract.CommandResult{}, err
	}
	return contract.CommandResult{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		CommandID:          request.CommandID,
		OperationID:        new("testkit-op-001"),
		CorrelationID:      request.CorrelationID,
		Status:             contract.OperationStatusSucceeded,
		CompletionEvidence: map[string]any{"testkit": true},
		Provenance:         contract.CommandResultProvenance{Source: "testkit-service", Version: new("1.0.0")},
		Timestamp:          checkTime,
	}, nil
}

// Operation returns a deterministic running operation or the configured error.
func (f *ServiceProvider) Operation(_ context.Context, serviceID, operationID string) (contract.LongRunningOperation, error) {
	f.mu.Lock()
	err := f.err
	f.mu.Unlock()
	if err != nil {
		return contract.LongRunningOperation{}, err
	}
	return contract.LongRunningOperation{
		SchemaVersion:       contract.DefaultSchemaVersion,
		ContractVersion:     contract.DefaultContractVersion,
		OperationID:         operationID,
		ServiceID:           serviceID,
		Status:              contract.OperationStatusRunning,
		Progress:            new(0.5),
		CancellationAllowed: true,
		Deadline:            checkTime,
	}, nil
}

// Cancel returns a deterministic cancelled operation or the configured error.
func (f *ServiceProvider) Cancel(_ context.Context, request contract.CancelRequest) (contract.LongRunningOperation, error) {
	f.mu.Lock()
	err := f.err
	f.mu.Unlock()
	if err != nil {
		return contract.LongRunningOperation{}, err
	}
	return contract.LongRunningOperation{
		SchemaVersion:       contract.DefaultSchemaVersion,
		ContractVersion:     contract.DefaultContractVersion,
		OperationID:         request.OperationID,
		ServiceID:           request.ServiceID,
		Status:              contract.OperationStatusCancelled,
		CancellationAllowed: false,
		Deadline:            checkTime,
		TerminalResult:      map[string]any{"cancelled": true},
	}, nil
}

var _ ports.ServiceProvider = (*ServiceProvider)(nil)

// EventSink is a test-only EventSink fake.
type EventSink struct {
	mu     sync.Mutex
	err    error
	events []contract.EventEnvelope
}

// NewEventSink constructs a test-only EventSink fake.
func NewEventSink() *EventSink {
	return &EventSink{}
}

// SetError configures an error returned by Emit.
func (f *EventSink) SetError(err error) {
	f.mu.Lock()
	f.err = err
	f.mu.Unlock()
}

// Events returns a copy of collected events.
func (f *EventSink) Events() []contract.EventEnvelope {
	f.mu.Lock()
	defer f.mu.Unlock()
	events := make([]contract.EventEnvelope, len(f.events))
	for i := range f.events {
		events[i] = cloneEvent(f.events[i])
	}
	return events
}

// Emit records an event or returns the configured error.
func (f *EventSink) Emit(_ context.Context, event contract.EventEnvelope) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.events = append(f.events, cloneEvent(event))
	return nil
}

func cloneEvent(event contract.EventEnvelope) contract.EventEnvelope {
	if event.SessionID != nil {
		event.SessionID = new(*event.SessionID)
	}
	event.Payload = maps.Clone(event.Payload)
	if event.Provenance.Version != nil {
		event.Provenance.Version = new(*event.Provenance.Version)
	}
	if event.Provenance.ContextRef != nil {
		event.Provenance.ContextRef = new(*event.Provenance.ContextRef)
	}
	if event.Provenance.Confidence != nil {
		event.Provenance.Confidence = new(*event.Provenance.Confidence)
	}
	return event
}

// Compile-time port conformance checks for test-only fakes.
var (
	_ ports.AgentBackend       = (*AgentBackend)(nil)
	_ ports.CapabilityProber   = (*CapabilityProber)(nil)
	_ ports.MemoryStore        = (*MemoryStore)(nil)
	_ ports.SimulationProvider = (*SimulationProvider)(nil)
	_ ports.EventSink          = (*EventSink)(nil)
)
