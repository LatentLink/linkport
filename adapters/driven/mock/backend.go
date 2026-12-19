package mock

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// DefaultEnvironment is the default probe environment reported by the mock
// backend.
const DefaultEnvironment = "mock"

// Faults configures deterministic failure scenarios for the mock backend.
type Faults struct {
	Interaction error
	Probe       error
	Memory      error
	Simulation  error
	EventSink   error
	Resource    error
	Link        error
	Trust       error
}

// Config configures a mock Backend.
type Config struct {
	Now          func() time.Time
	Environment  string
	Faults       Faults
	ProbeResults map[string]contract.CapabilityProbeResult
}

// Backend is the shipped reference mock driven backend implementing the
// southbound agent, probe, memory, simulation, and event-sink ports.
type Backend struct {
	mu            sync.Mutex
	now           func() time.Time
	environment   string
	faults        Faults
	probeResults  map[string]contract.CapabilityProbeResult
	requests      []contract.InteractionRequest
	memory        map[string]contract.MemoryEntry
	memoryVersion uint64
	simulation    []contract.SimulationIO
	events        []contract.EventEnvelope
	budgets       []contract.ResourceBudget
	linkState     *contract.LinkState
	timebase      *contract.Timebase
	trustEvidence *contract.TrustEvidence
}

var (
	_ ports.AgentBackend             = (*Backend)(nil)
	_ ports.InterAgentMessageSink    = (*Backend)(nil)
	_ ports.CapabilityProber         = (*Backend)(nil)
	_ ports.MemoryStore              = (*Backend)(nil)
	_ ports.SimulationProvider       = (*Backend)(nil)
	_ ports.EventSink                = (*Backend)(nil)
	_ ports.ResourceLinkTimeProvider = (*Backend)(nil)
	_ ports.TrustProvider            = (*Backend)(nil)
)

// New constructs a reference mock Backend.
func New(config Config) *Backend {
	now := config.Now
	if now == nil {
		now = time.Now
	}
	environment := config.Environment
	if environment == "" {
		environment = DefaultEnvironment
	}
	probes := maps.Clone(config.ProbeResults)
	if probes == nil {
		probes = make(map[string]contract.CapabilityProbeResult)
	}
	return &Backend{
		now:          func() time.Time { return now().UTC() },
		environment:  environment,
		faults:       config.Faults,
		probeResults: probes,
		memory:       make(map[string]contract.MemoryEntry),
	}
}

// SetFaults replaces the configured failure scenarios.
func (b *Backend) SetFaults(faults Faults) {
	b.mu.Lock()
	b.faults = faults
	b.mu.Unlock()
}

// SetProbeResult sets or overrides the probe result for one capability.
func (b *Backend) SetProbeResult(capability string, result contract.CapabilityProbeResult) {
	b.mu.Lock()
	if b.probeResults == nil {
		b.probeResults = make(map[string]contract.CapabilityProbeResult)
	}
	b.probeResults[capability] = result
	b.mu.Unlock()
}

// SetResourceBudgets overrides the resource budgets reported by the mock
// backend.
func (b *Backend) SetResourceBudgets(budgets []contract.ResourceBudget) {
	b.mu.Lock()
	b.budgets = make([]contract.ResourceBudget, len(budgets))
	for i := range budgets {
		b.budgets[i] = cloneResourceBudget(budgets[i])
	}
	b.mu.Unlock()
}

// SetLinkState overrides the link state reported by the mock backend.
func (b *Backend) SetLinkState(state contract.LinkState) {
	b.mu.Lock()
	cloned := cloneLinkState(state)
	b.linkState = &cloned
	b.mu.Unlock()
}

// SetTrustEvidence overrides the trust evidence reported by the mock backend.
func (b *Backend) SetTrustEvidence(evidence contract.TrustEvidence) {
	b.mu.Lock()
	cloned := cloneTrustEvidence(evidence)
	b.trustEvidence = &cloned
	b.mu.Unlock()
}

// SetTimebase overrides the timebase reported by the mock backend.
func (b *Backend) SetTimebase(timebase contract.Timebase) {
	b.mu.Lock()
	cloned := cloneTimebase(timebase)
	b.timebase = &cloned
	b.mu.Unlock()
}

// Requests returns a copy of recorded interaction requests.
func (b *Backend) Requests() []contract.InteractionRequest {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.requests)
}

// SimulationCalls returns a copy of recorded simulation provider calls.
func (b *Backend) SimulationCalls() []contract.SimulationIO {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.simulation)
}

// Events returns a copy of emitted telemetry events.
func (b *Backend) Events() []contract.EventEnvelope {
	b.mu.Lock()
	defer b.mu.Unlock()
	events := make([]contract.EventEnvelope, len(b.events))
	for i := range b.events {
		events[i] = cloneEvent(b.events[i])
	}
	return events
}

// Interact returns a deterministic echo response or the configured fault.
// DeliverInterAgentMessage acknowledges delivery to the reference mock backend.
func (b *Backend) DeliverInterAgentMessage(_ context.Context, message contract.InterAgentMessage) error {
	if strings.TrimSpace(message.MessageID) == "" || strings.TrimSpace(message.FromAgentID) == "" || strings.TrimSpace(message.ToAgentID) == "" || strings.TrimSpace(message.Content) == "" {
		return errors.New("mock: malformed inter-agent message")
	}
	return nil
}

func (b *Backend) Interact(_ context.Context, request contract.InteractionRequest) (contract.InteractionResult, error) {
	b.mu.Lock()
	b.requests = append(b.requests, request)
	fault := b.faults.Interaction
	b.mu.Unlock()
	if fault != nil {
		return contract.InteractionResult{}, fault
	}
	return contract.InteractionResult{
		Output:     "mock:" + request.Input,
		Provenance: contract.Provenance{Source: "mock-backend", Version: "1.0.0"},
	}, nil
}

// ProbeCapability reports configured or default availability.
func (b *Backend) ProbeCapability(_ context.Context, capability string) (contract.CapabilityProbeResult, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.faults.Probe != nil {
		return contract.CapabilityProbeResult{}, b.faults.Probe
	}
	result, ok := b.probeResults[capability]
	if !ok {
		result = contract.CapabilityProbeResult{
			Capability:      capability,
			Available:       true,
			Environment:     b.environment,
			Evidence:        new("mock-probe"),
			SchemaVersion:   contract.DefaultSchemaVersion,
			ContractVersion: contract.DefaultContractVersion,
		}
	}
	if result.Capability == "" {
		result.Capability = capability
	}
	if result.CheckedAt == "" {
		result.CheckedAt = b.now().Format(time.RFC3339)
	}
	if result.Environment == "" {
		result.Environment = b.environment
	}
	if result.SchemaVersion == "" {
		result.SchemaVersion = contract.DefaultSchemaVersion
	}
	if result.ContractVersion == "" {
		result.ContractVersion = contract.DefaultContractVersion
	}
	return result, nil
}

// Read returns a stored memory entry or a not-found error.
func (b *Backend) Read(_ context.Context, key string) (contract.MemoryEntry, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.faults.Memory != nil {
		return contract.MemoryEntry{}, b.faults.Memory
	}
	entry, ok := b.memory[key]
	if !ok {
		return contract.MemoryEntry{}, fmt.Errorf("mock: memory key %q not found", key)
	}
	return cloneMemoryEntry(entry), nil
}

// Write stores a memory entry and assigns a monotonically increasing version.
func (b *Backend) Write(_ context.Context, entry contract.MemoryEntry) (contract.MemoryEntry, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.faults.Memory != nil {
		return contract.MemoryEntry{}, b.faults.Memory
	}
	b.memoryVersion++
	stored := cloneMemoryEntry(entry)
	stored.Version = strconv.FormatUint(b.memoryVersion, 10)
	if stored.Provenance.Source == "" {
		stored.Provenance = contract.Provenance{Source: "mock-backend", Version: "1.0.0"}
	}
	b.memory[entry.Key] = stored
	return cloneMemoryEntry(stored), nil
}

// Invalidate removes a memory entry.
func (b *Backend) Invalidate(_ context.Context, key string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.faults.Memory != nil {
		return b.faults.Memory
	}
	delete(b.memory, key)
	return nil
}

// ResourceBudgets returns configured resource budgets or one deterministic
// compute budget report.
func (b *Backend) ResourceBudgets(_ context.Context) ([]contract.ResourceBudget, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.faults.Resource != nil {
		return nil, b.faults.Resource
	}
	if b.budgets != nil {
		budgets := make([]contract.ResourceBudget, len(b.budgets))
		for i := range b.budgets {
			budgets[i] = cloneResourceBudget(b.budgets[i])
		}
		return budgets, nil
	}
	return []contract.ResourceBudget{{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		ResourceID:      "resource://mock/compute",
		Kind:            contract.ResourceKindCompute,
		Budget:          100,
		Usage:           10,
		Unit:            new("percent"),
		Priority:        new("normal"),
		UpdatedAt:       b.now().Format(time.RFC3339),
	}}, nil
}

// LinkState returns configured link state or a deterministic connected state.
func (b *Backend) LinkState(_ context.Context) (contract.LinkState, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.faults.Link != nil {
		return contract.LinkState{}, b.faults.Link
	}
	if b.linkState != nil {
		return cloneLinkState(*b.linkState), nil
	}
	return contract.LinkState{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		LinkState:       contract.LinkStateConnected,
		StoreForward:    true,
		OfflineCapable:  new(true),
		UpdatedAt:       new(b.now().Format(time.RFC3339)),
	}, nil
}

// Timebase returns configured timebase or a deterministic explicit timebase report.
func (b *Backend) Timebase(_ context.Context) (contract.Timebase, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.timebase != nil {
		return cloneTimebase(*b.timebase), nil
	}
	return contract.Timebase{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		TimebaseID:      contract.DefaultTimebaseID,
		Monotonic:       true,
		Timestamp:       b.now().Format(time.RFC3339),
		Freshness:       new("5s"),
		ValidityWindow:  new("60s"),
	}, nil
}

// TrustEvidence returns configured trust evidence or a deterministic valid
// evidence report.
func (b *Backend) TrustEvidence(_ context.Context) (contract.TrustEvidence, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.faults.Trust != nil {
		return contract.TrustEvidence{}, b.faults.Trust
	}
	if b.trustEvidence != nil {
		return cloneTrustEvidence(*b.trustEvidence), nil
	}
	return contract.TrustEvidence{
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		EvidenceID:       "trust://mock/001",
		IdentityRef:      "identity://mock",
		AttestationRef:   new("attestation://mock"),
		CredentialStatus: contract.CredentialStatusValid,
		Quarantined:      false,
		Provenance: contract.TrustEvidenceProvenance{
			Source:     "mock-backend",
			Version:    new("1.0.0"),
			Confidence: new(1.0),
		},
	}, nil
}

// Execute returns a deterministic observation for a simulation action or the
// configured fault.
func (b *Backend) Execute(_ context.Context, action contract.SimulationIO) (contract.SimulationIO, error) {
	b.mu.Lock()
	b.simulation = append(b.simulation, action)
	fault := b.faults.Simulation
	b.mu.Unlock()
	if fault != nil {
		return contract.SimulationIO{}, fault
	}
	result := action
	result.Observation = map[string]any{
		"mock":      true,
		"arguments": maps.Clone(action.Arguments),
	}
	result.Provenance = contract.SimulationIOProvenance{Source: "mock-backend", Version: new("1.0.0")}
	return result, nil
}

// Emit records a telemetry event or returns the configured event-sink fault.
func (b *Backend) Emit(_ context.Context, event contract.EventEnvelope) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.faults.EventSink != nil {
		return b.faults.EventSink
	}
	b.events = append(b.events, cloneEvent(event))
	return nil
}

func cloneMemoryEntry(entry contract.MemoryEntry) contract.MemoryEntry {
	if entry.Provenance.Confidence != nil {
		entry.Provenance.Confidence = new(*entry.Provenance.Confidence)
	}
	return entry
}

func cloneEvent(event contract.EventEnvelope) contract.EventEnvelope {
	event.SessionID = clonePtr(event.SessionID)
	event.ServiceID = clonePtr(event.ServiceID)
	event.CorrelationID = clonePtr(event.CorrelationID)
	event.OperationID = clonePtr(event.OperationID)
	event.Timebase = clonePtr(event.Timebase)
	event.Payload = maps.Clone(event.Payload)
	event.Provenance.Version = clonePtr(event.Provenance.Version)
	event.Provenance.ContextRef = clonePtr(event.Provenance.ContextRef)
	event.Provenance.Confidence = clonePtr(event.Provenance.Confidence)
	return event
}

func clonePtr[T any](value *T) *T {
	if value == nil {
		return nil
	}
	return new(*value)
}

func cloneResourceBudget(b contract.ResourceBudget) contract.ResourceBudget {
	b.Unit = clonePtr(b.Unit)
	b.Priority = clonePtr(b.Priority)
	return b
}

func cloneLinkState(l contract.LinkState) contract.LinkState {
	l.ContactWindowRef = clonePtr(l.ContactWindowRef)
	l.OfflineCapable = clonePtr(l.OfflineCapable)
	l.UpdatedAt = clonePtr(l.UpdatedAt)
	return l
}

func cloneTimebase(t contract.Timebase) contract.Timebase {
	t.Freshness = clonePtr(t.Freshness)
	t.ValidityWindow = clonePtr(t.ValidityWindow)
	return t
}

func cloneTrustEvidence(e contract.TrustEvidence) contract.TrustEvidence {
	e.AttestationRef = clonePtr(e.AttestationRef)
	e.RevocationRef = clonePtr(e.RevocationRef)
	e.Provenance.Version = clonePtr(e.Provenance.Version)
	e.Provenance.ContextRef = clonePtr(e.Provenance.ContextRef)
	e.Provenance.Confidence = clonePtr(e.Provenance.Confidence)
	return e
}
