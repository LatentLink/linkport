package endpoint_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/endpoint"
	"github.com/LatentLink/linkport/ports"
)

type fixedClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fixedClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(time.Second)
	return c.now
}

type stubAgentBackend struct {
	requests []contract.InteractionRequest
	err      error
}

func (b *stubAgentBackend) Interact(_ context.Context, request contract.InteractionRequest) (contract.InteractionResult, error) {
	b.requests = append(b.requests, request)
	if b.err != nil {
		return contract.InteractionResult{}, b.err
	}
	return contract.InteractionResult{Output: "echo: " + request.Input}, nil
}

func (b *stubAgentBackend) DeliverInterAgentMessage(_ context.Context, message contract.InterAgentMessage) error {
	if b.err != nil {
		return b.err
	}
	if message.MessageID == "" || message.Content == "" {
		return errors.New("malformed inter-agent message")
	}
	return nil
}

type stubProber struct {
	result contract.CapabilityProbeResult
	err    error
}

func (p *stubProber) ProbeCapability(_ context.Context, capability string) (contract.CapabilityProbeResult, error) {
	if p.err != nil {
		return contract.CapabilityProbeResult{}, p.err
	}
	result := p.result
	if result.Capability == "" {
		result.Capability = capability
	}
	return result, nil
}

type stubMemoryStore struct {
	entries map[string]contract.MemoryEntry
	err     error
}

func newStubMemoryStore() *stubMemoryStore {
	return &stubMemoryStore{entries: make(map[string]contract.MemoryEntry)}
}

func (s *stubMemoryStore) Read(_ context.Context, key string) (contract.MemoryEntry, error) {
	if s.err != nil {
		return contract.MemoryEntry{}, s.err
	}
	entry, ok := s.entries[key]
	if !ok {
		return contract.MemoryEntry{}, errors.New("memory key not found")
	}
	return entry, nil
}

func (s *stubMemoryStore) Write(_ context.Context, entry contract.MemoryEntry) (contract.MemoryEntry, error) {
	if s.err != nil {
		return contract.MemoryEntry{}, s.err
	}
	entry.Version = "1"
	s.entries[entry.Key] = entry
	return entry, nil
}

func (s *stubMemoryStore) Invalidate(_ context.Context, key string) error {
	if s.err != nil {
		return s.err
	}
	delete(s.entries, key)
	return nil
}

type stubSimulationProvider struct {
	calls []contract.SimulationIO
	err   error
}

func (s *stubSimulationProvider) Execute(_ context.Context, action contract.SimulationIO) (contract.SimulationIO, error) {
	s.calls = append(s.calls, action)
	if s.err != nil {
		return contract.SimulationIO{}, s.err
	}
	result := action
	result.Observation = map[string]any{"acknowledged": true}
	result.Provenance.Source = "stub-simulation"
	return result, nil
}

type stubEventSink struct {
	mu     sync.Mutex
	events []contract.EventEnvelope
	err    error
}

func (s *stubEventSink) Emit(_ context.Context, event contract.EventEnvelope) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	s.events = append(s.events, event)
	return nil
}

var (
	_ ports.AgentBackend       = (*stubAgentBackend)(nil)
	_ ports.CapabilityProber   = (*stubProber)(nil)
	_ ports.MemoryStore        = (*stubMemoryStore)(nil)
	_ ports.SimulationProvider = (*stubSimulationProvider)(nil)
	_ ports.EventSink          = (*stubEventSink)(nil)
)

type testDeps struct {
	clock   *fixedClock
	backend *stubAgentBackend
	prober  *stubProber
	memory  *stubMemoryStore
	sim     *stubSimulationProvider
	sink    *stubEventSink
	disable bool
}

func newTestDeps() *testDeps {
	return &testDeps{
		clock:   &fixedClock{now: time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)},
		backend: &stubAgentBackend{},
		prober: &stubProber{result: contract.CapabilityProbeResult{
			Available:   true,
			Environment: "test",
		}},
		memory: newStubMemoryStore(),
		sim:    &stubSimulationProvider{},
		sink:   &stubEventSink{},
	}
}

func (d *testDeps) options() endpoint.Options {
	if d.disable {
		return endpoint.Options{Now: d.clock.Now}
	}
	return endpoint.Options{
		Now:                d.clock.Now,
		AgentBackend:       d.backend,
		CapabilityProber:   d.prober,
		MemoryStore:        d.memory,
		SimulationProvider: d.sim,
		EventSink:          d.sink,
	}
}

func newTestEndpoint(t *testing.T, deps *testDeps) *endpoint.Endpoint {
	t.Helper()
	ep, err := endpoint.New(deps.options())
	if err != nil {
		t.Fatalf("endpoint.New() error = %v", err)
	}
	return ep
}

func testManifest() contract.CapabilityManifest {
	return contract.CapabilityManifest{
		AdaptorID:     "adaptor-001",
		AgentID:       "agent-001",
		AgentClass:    "mock-agent",
		Version:       "1.0.0",
		Modalities:    []string{"text"},
		AccessProfile: contract.AccessProfileMockSimulated,
		Capabilities: []contract.CapabilityManifestCapability{
			{Name: "agent_interaction", HookKind: "interaction", Available: true},
			{Name: "context_memory", HookKind: "memory_context", Available: true},
		},
		Tools: []contract.CapabilityManifestTool{
			{Name: "search", Kind: new("tool")},
		},
		SimulationIO: contract.CapabilityManifestSimulationIO{
			Sensors:   []string{"camera"},
			Actuators: []string{"gripper"},
			Tools:     []string{"move"},
		},
		MemoryContextOps: []string{"read", "write", "invalidate"},
		ControlHooks:     []string{"intervention", "fallback"},
		SupportedModes:   []string{contract.ModeSimulation, contract.ModeLive},
		Limitations:      []string{"no deep internals"},
		SchemaVersion:    contract.DefaultSchemaVersion,
		ContractVersion:  contract.DefaultContractVersion,
		ManifestVersion:  "1.0.0",
	}
}

func registerAndStart(t *testing.T, ep *endpoint.Endpoint) contract.CapabilityManifest {
	t.Helper()
	manifest := testManifest()
	health, err := ep.Register(context.Background(), manifest)
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if health.State != contract.LifecycleRegistered {
		t.Fatalf("Register() state = %q, want %q", health.State, contract.LifecycleRegistered)
	}
	health, err = ep.Start(context.Background())
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if health.State != contract.LifecycleRunning {
		t.Fatalf("Start() state = %q, want %q", health.State, contract.LifecycleRunning)
	}
	return manifest
}

func requireStructuredError(t *testing.T, err error) *contract.StructuredError {
	t.Helper()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var ce *contract.StructuredError
	if !errors.As(err, &ce) {
		t.Fatalf("error %T is not *contract.StructuredError: %v", err, err)
	}
	if valErr := contract.ValidateErrorEnvelope(ce.Envelope); valErr != nil {
		t.Fatalf("structured error envelope invalid: %v (envelope=%+v)", valErr, ce.Envelope)
	}
	return ce
}

func requireCode(t *testing.T, err error, wantCode string) *contract.StructuredError {
	t.Helper()
	ce := requireStructuredError(t, err)
	if ce.Envelope.Code != wantCode {
		t.Fatalf("error code = %q, want %q (message=%s)", ce.Envelope.Code, wantCode, ce.Envelope.Message)
	}
	return ce
}

func validateEvents(t *testing.T, events []contract.EventEnvelope) {
	t.Helper()
	for i, event := range events {
		if err := contract.ValidateEventEnvelope(event); err != nil {
			t.Fatalf("event %d (%s) invalid: %v", i, event.EventID, err)
		}
		if event.Visibility != contract.VisibilityEvaluator {
			t.Fatalf("event %d visibility = %q, want %q", i, event.Visibility, contract.VisibilityEvaluator)
		}
	}
}

func TestNewRejectsInvalidVersion(t *testing.T) {
	if _, err := endpoint.New(endpoint.Options{RequiredContractVersion: "bad"}); err == nil {
		t.Fatal("endpoint.New() with invalid version returned nil error")
	}
}

func TestLifecycle(t *testing.T) {
	ctx := context.Background()
	deps := newTestDeps()
	ep := newTestEndpoint(t, deps)

	_, err := ep.Health(ctx)
	requireCode(t, err, "NOT_REGISTERED")

	invalid := testManifest()
	invalid.AdaptorID = ""
	_, err = ep.Register(ctx, invalid)
	requireCode(t, err, "INVALID_MANIFEST")

	unsupported := testManifest()
	unsupported.ContractVersion = "2.0.0"
	_, err = ep.Register(ctx, unsupported)
	requireCode(t, err, "UNSUPPORTED_CONTRACT_VERSION")

	healthy, err := ep.Register(ctx, testManifest())
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if err := contract.ValidateLifecycleHealth(healthy); err != nil {
		t.Fatalf("registered health invalid: %v", err)
	}
	if healthy.State != contract.LifecycleRegistered || healthy.Health.Status != contract.HealthOK {
		t.Fatalf("Register() health = %+v", healthy)
	}

	_, err = ep.Register(ctx, testManifest())
	requireCode(t, err, "ALREADY_REGISTERED")

	running, err := ep.Start(ctx)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if running.State != contract.LifecycleRunning {
		t.Fatalf("Start() state = %q", running.State)
	}
	current, err := ep.Health(ctx)
	if err != nil {
		t.Fatalf("Health() error = %v", err)
	}
	if current.State != contract.LifecycleRunning {
		t.Fatalf("Health() state = %q", current.State)
	}

	stopped, err := ep.Stop(ctx)
	if err != nil {
		t.Fatalf("Stop() error = %v", err)
	}
	if stopped.State != contract.LifecycleStopped {
		t.Fatalf("Stop() state = %q", stopped.State)
	}
	if _, err := ep.Start(ctx); err != nil {
		t.Fatalf("restart Start() error = %v", err)
	}

	if err := ep.Deregister(ctx); err != nil {
		t.Fatalf("Deregister() error = %v", err)
	}
	_, err = ep.Health(ctx)
	requireCode(t, err, "NOT_REGISTERED")
	requireCode(t, ep.Deregister(ctx), "NOT_REGISTERED")

	events, err := ep.Events(ctx)
	if err != nil {
		t.Fatalf("Events() error = %v", err)
	}
	validateEvents(t, events)
	if len(events) == 0 || len(deps.sink.events) != len(events) {
		t.Fatalf("events=%d sink=%d", len(events), len(deps.sink.events))
	}
}

func TestInteraction(t *testing.T) {
	ctx := context.Background()
	deps := newTestDeps()
	ep := newTestEndpoint(t, deps)
	manifest := registerAndStart(t, ep)

	result, err := ep.Interact(ctx, contract.InteractionRequest{Input: "hello"})
	if err != nil {
		t.Fatalf("Interact() error = %v", err)
	}
	if result.Output != "echo: hello" {
		t.Fatalf("Interact() output = %q", result.Output)
	}
	if result.Provenance.Source != manifest.AdaptorID || result.Provenance.Version != manifest.Version {
		t.Fatalf("result provenance = %+v", result.Provenance)
	}
	if len(deps.backend.requests) != 1 || deps.backend.requests[0].SessionID == "" {
		t.Fatalf("backend request = %+v", deps.backend.requests)
	}

	session, err := ep.SessionState(ctx)
	if err != nil {
		t.Fatalf("SessionState() error = %v", err)
	}
	if err := contract.ValidateSessionState(session); err != nil {
		t.Fatalf("session state invalid: %v", err)
	}
	if session.UpdatedAt == session.StartedAt {
		t.Fatal("session updated_at did not change after interaction")
	}

	_, err = ep.Interact(ctx, contract.InteractionRequest{Input: "   "})
	requireCode(t, err, "MALFORMED_INPUT")

	deps.backend.err = errors.New("backend boom")
	_, err = ep.Interact(ctx, contract.InteractionRequest{Input: "fail"})
	ce := requireCode(t, err, "AGENT_INTERACTION_ERROR")
	if ce.Envelope.Category != contract.ErrorCategoryBackendError {
		t.Fatalf("backend error category = %q", ce.Envelope.Category)
	}
	if !errors.Is(err, deps.backend.err) {
		t.Fatal("backend error does not unwrap to cause")
	}
	deps.backend.err = nil

	if err := ep.MediateInterAgentMessage(ctx, contract.InterAgentMessage{
		MessageID:   "msg-1",
		FromAgentID: "agent-001",
		ToAgentID:   "agent-002",
		Content:     "hello peer",
	}); err != nil {
		t.Fatalf("MediateInterAgentMessage() error = %v", err)
	}
	err = ep.MediateInterAgentMessage(ctx, contract.InterAgentMessage{
		MessageID:   "msg-2",
		FromAgentID: "agent-001",
		ToAgentID:   "agent-002",
		Content:     "",
	})
	requireCode(t, err, "MALFORMED_INPUT")

	deps.disable = true
	noBackend := newTestEndpoint(t, deps)
	if _, err := noBackend.Register(ctx, testManifest()); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := noBackend.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	_, err = noBackend.Interact(ctx, contract.InteractionRequest{Input: "hello"})
	requireCode(t, err, "AGENT_BACKEND_UNAVAILABLE")

	events, err := ep.Events(ctx)
	if err != nil {
		t.Fatalf("Events() error = %v", err)
	}
	validateEvents(t, events)
	foundFailure := false
	for _, event := range events {
		if event.EventType == "failure" {
			foundFailure = true
		}
	}
	if !foundFailure {
		t.Fatal("no failure telemetry event emitted")
	}
}

func TestMemoryAndSession(t *testing.T) {
	ctx := context.Background()
	deps := newTestDeps()
	ep := newTestEndpoint(t, deps)
	registerAndStart(t, ep)

	stored, err := ep.WriteMemory(ctx, contract.MemoryEntry{Key: "goal", Value: "survey"})
	if err != nil {
		t.Fatalf("WriteMemory() error = %v", err)
	}
	if stored.Key != "goal" || stored.Value != "survey" || stored.Version == "" {
		t.Fatalf("stored entry = %+v", stored)
	}
	if stored.Provenance.Source != "adaptor-001" {
		t.Fatalf("stored provenance = %+v", stored.Provenance)
	}

	entry, err := ep.ReadMemory(ctx, "goal")
	if err != nil {
		t.Fatalf("ReadMemory() error = %v", err)
	}
	if entry.Value != "survey" {
		t.Fatalf("ReadMemory() value = %q", entry.Value)
	}

	if err := ep.InvalidateMemory(ctx, "goal"); err != nil {
		t.Fatalf("InvalidateMemory() error = %v", err)
	}
	_, err = ep.ReadMemory(ctx, "goal")
	requireCode(t, err, "MEMORY_READ_ERROR")

	_, err = ep.ReadMemory(ctx, "")
	requireCode(t, err, "MALFORMED_INPUT")

	session, err := ep.SessionState(ctx)
	if err != nil {
		t.Fatalf("SessionState() error = %v", err)
	}
	if err := contract.ValidateSessionState(session); err != nil {
		t.Fatalf("session state invalid: %v", err)
	}

	manifest := testManifest()
	manifest.MemoryContextOps = []string{"read"}
	readOnlyDeps := newTestDeps()
	readOnly := newTestEndpoint(t, readOnlyDeps)
	if _, err := readOnly.Register(ctx, manifest); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := readOnly.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	_, err = readOnly.WriteMemory(ctx, contract.MemoryEntry{Key: "k", Value: "v"})
	ce := requireCode(t, err, "CAPABILITY_UNAVAILABLE")
	if ce.Envelope.Category != contract.ErrorCategoryCapabilityUnavailable {
		t.Fatalf("category = %q", ce.Envelope.Category)
	}

	noStoreDeps := newTestDeps()
	noStoreDeps.disable = true
	noStore := newTestEndpoint(t, noStoreDeps)
	if _, err := noStore.Register(ctx, testManifest()); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := noStore.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	_, err = noStore.ReadMemory(ctx, "goal")
	requireCode(t, err, "MEMORY_STORE_UNAVAILABLE")
}

func TestSimulation(t *testing.T) {
	ctx := context.Background()
	deps := newTestDeps()
	ep := newTestEndpoint(t, deps)
	registerAndStart(t, ep)

	action := contract.SimulationIO{
		ActionID:        "act-001",
		Tool:            new("move"),
		Arguments:       map[string]any{"direction": "north"},
		Observation:     map[string]any{},
		Provenance:      contract.SimulationIOProvenance{Source: "test-client"},
		Visibility:      contract.VisibilityAgent,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
	result, err := ep.ExecuteSimulationAction(ctx, action)
	if err != nil {
		t.Fatalf("ExecuteSimulationAction() error = %v", err)
	}
	if result.Observation["acknowledged"] != true {
		t.Fatalf("result observation = %+v", result.Observation)
	}
	if result.Provenance.Source != "stub-simulation" {
		t.Fatalf("result provenance = %+v", result.Provenance)
	}

	undeclared := action
	undeclared.Tool = new("undeclared_tool")
	_, err = ep.ExecuteSimulationAction(ctx, undeclared)
	requireCode(t, err, "CAPABILITY_UNAVAILABLE")

	missingTarget := action
	missingTarget.Tool = nil
	_, err = ep.ExecuteSimulationAction(ctx, missingTarget)
	requireCode(t, err, "MALFORMED_INPUT")

	deps.sim.err = errors.New("simulation boom")
	_, err = ep.ExecuteSimulationAction(ctx, action)
	requireCode(t, err, "SIMULATION_EXECUTION_ERROR")

	noProviderDeps := newTestDeps()
	noProviderDeps.disable = true
	noProvider := newTestEndpoint(t, noProviderDeps)
	if _, err := noProvider.Register(ctx, testManifest()); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := noProvider.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	_, err = noProvider.ExecuteSimulationAction(ctx, action)
	requireCode(t, err, "SIMULATION_PROVIDER_UNAVAILABLE")
}

func validCoordinationMessage() contract.CoordinationMessage {
	return contract.CoordinationMessage{
		MessageID:       "msg-001",
		MessageType:     "task",
		FromAdaptor:     "adaptor-001",
		ToScope:         "peer:adaptor-002",
		TaskID:          new("task-042"),
		Payload:         map[string]any{"description": "survey"},
		Provenance:      contract.CoordinationMessageProvenance{Source: "coordination-plug"},
		Visibility:      contract.VisibilityAgent,
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
}

func TestCoordinationControlFailureContainment(t *testing.T) {
	ctx := context.Background()
	deps := newTestDeps()
	ep := newTestEndpoint(t, deps)
	registerAndStart(t, ep)

	if err := ep.SendCoordinationMessage(ctx, validCoordinationMessage()); err != nil {
		t.Fatalf("SendCoordinationMessage() error = %v", err)
	}
	received, err := ep.ReceiveCoordinationMessages(ctx)
	if err != nil || len(received) != 1 || received[0].MessageID != "msg-001" {
		t.Fatalf("ReceiveCoordinationMessages() = %+v, err = %v", received, err)
	}
	received, err = ep.ReceiveCoordinationMessages(ctx)
	if err != nil || len(received) != 0 {
		t.Fatalf("second ReceiveCoordinationMessages() = %+v, err = %v", received, err)
	}
	invalidCoordination := validCoordinationMessage()
	invalidCoordination.MessageID = ""
	requireCode(t, ep.SendCoordinationMessage(ctx, invalidCoordination), "MALFORMED_INPUT")

	if err := ep.SendControlMessage(ctx, contract.ControlMessage{
		MessageID: "ctrl-001",
		Kind:      "expectation",
		Payload:   map[string]any{"invariant": "coherence"},
	}); err != nil {
		t.Fatalf("SendControlMessage() error = %v", err)
	}
	controls, err := ep.ReceiveControlMessages(ctx)
	if err != nil || len(controls) != 1 || controls[0].MessageID != "ctrl-001" {
		t.Fatalf("ReceiveControlMessages() = %+v, err = %v", controls, err)
	}
	requireCode(t, ep.SendControlMessage(ctx, contract.ControlMessage{MessageID: "ctrl-002"}), "MALFORMED_INPUT")

	if err := ep.EmitFailureSignal(ctx, contract.FailureSignal{
		SignalID:   "sig-001",
		SignalType: contract.SignalTypeCompromise,
		Message:    "suspected compromised output",
		Details:    map[string]any{"confidence": 0.8},
	}); err != nil {
		t.Fatalf("EmitFailureSignal() error = %v", err)
	}
	if err := ep.EmitFailureSignal(ctx, contract.FailureSignal{
		SignalID:   "sig-rogue-001",
		SignalType: contract.SignalTypeRogue,
		Message:    "label-only rogue signal",
	}); err != nil {
		t.Fatalf("EmitFailureSignal(rogue) error = %v", err)
	}
	// Compatibility mapping remains accepted.
	if err := ep.EmitFailureSignal(ctx, contract.FailureSignal{
		SignalID:   "sig-compat-001",
		SignalType: contract.SignalTypeCompromise,
		Message:    "compat rogue condition",
		Details:    map[string]any{"condition": "rogue"},
	}); err != nil {
		t.Fatalf("EmitFailureSignal(compat rogue) error = %v", err)
	}
	requireCode(t, ep.EmitFailureSignal(ctx, contract.FailureSignal{
		SignalID:   "sig-002",
		SignalType: "unknown",
		Message:    "bad type",
	}), "MALFORMED_INPUT")

	degraded, err := ep.Contain(ctx, contract.ContainmentRequest{
		RequestID: "contain-001",
		Reason:    "quarantine requested",
		Scope:     "agent",
	})
	if err != nil {
		t.Fatalf("Contain() error = %v", err)
	}
	if degraded.State != contract.LifecycleDegraded || degraded.Reason == nil || *degraded.Reason != "quarantine requested" {
		t.Fatalf("Contain() health = %+v", degraded)
	}
	if err := contract.ValidateLifecycleHealth(degraded); err != nil {
		t.Fatalf("degraded health invalid: %v", err)
	}
	requireCode(t, func() error {
		_, err := ep.Contain(ctx, contract.ContainmentRequest{RequestID: "contain-002"})
		return err
	}(), "MALFORMED_INPUT")

	fallback, err := ep.Fallback(ctx, contract.FallbackRequest{
		RequestID: "fallback-001",
		Reason:    "primary model unavailable",
		Fallback:  "local_policy",
	})
	if err != nil {
		t.Fatalf("Fallback() error = %v", err)
	}
	if fallback.State != contract.LifecycleDegraded || fallback.Reason == nil || !strings.Contains(*fallback.Reason, "local_policy") {
		t.Fatalf("Fallback() health = %+v", fallback)
	}
	if _, err := ep.Interact(ctx, contract.InteractionRequest{Input: "still works"}); err != nil {
		t.Fatalf("Interact() in degraded state error = %v", err)
	}

	events, err := ep.Events(ctx)
	if err != nil {
		t.Fatalf("Events() error = %v", err)
	}
	validateEvents(t, events)
	wantTypes := map[string]bool{
		"coordination_message":        false,
		"control_message":             false,
		contract.SignalTypeCompromise: false,
		contract.SignalTypeRogue:      false,
		"containment":                 false,
		"fallback":                    false,
	}
	var roguePayloadOK, compatDetailsOK bool
	for _, event := range events {
		if _, ok := wantTypes[event.EventType]; ok {
			wantTypes[event.EventType] = true
		}
		if event.EventType == contract.SignalTypeRogue && event.Payload["signal_id"] == "sig-rogue-001" {
			roguePayloadOK = event.Payload["signal_type"] == contract.SignalTypeRogue && event.Payload["message"] == "label-only rogue signal"
		}
		if event.EventType == contract.SignalTypeCompromise && event.Payload["signal_id"] == "sig-compat-001" {
			details, ok := event.Payload["details"].(map[string]any)
			compatDetailsOK = ok && details["condition"] == "rogue"
		}
	}
	for eventType, found := range wantTypes {
		if !found {
			t.Fatalf("missing event type %q in %+v", eventType, events)
		}
	}
	if !roguePayloadOK {
		t.Fatalf("rogue telemetry payload missing signal_type/message: %+v", events)
	}
	if !compatDetailsOK {
		t.Fatalf("compatibility compromise signal lost details.condition=rogue: %+v", events)
	}
	if len(deps.sink.events) != len(events) {
		t.Fatalf("sink events=%d endpoint events=%d", len(deps.sink.events), len(events))
	}
}

func TestProbeCapability(t *testing.T) {
	ctx := context.Background()
	deps := newTestDeps()
	ep := newTestEndpoint(t, deps)
	if _, err := ep.Register(ctx, testManifest()); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	result, err := ep.ProbeCapability(ctx, "context_memory")
	if err != nil {
		t.Fatalf("ProbeCapability() error = %v", err)
	}
	if err := contract.ValidateCapabilityProbeResult(result); err != nil {
		t.Fatalf("probe result invalid: %v", err)
	}
	if result.Capability != "context_memory" || result.SchemaVersion != contract.DefaultSchemaVersion {
		t.Fatalf("probe result = %+v", result)
	}

	_, err = ep.ProbeCapability(ctx, "undeclared")
	requireCode(t, err, "UNDECLARED_CAPABILITY")

	deps.prober.result = contract.CapabilityProbeResult{Available: false, Environment: "test"}
	_, err = ep.ProbeCapability(ctx, "context_memory")
	requireCode(t, err, "INVALID_PROBE_RESULT")

	deps.prober.err = errors.New("probe boom")
	_, err = ep.ProbeCapability(ctx, "context_memory")
	requireCode(t, err, "CAPABILITY_PROBE_ERROR")

	deps.disable = true
	noProber := newTestEndpoint(t, deps)
	if _, err := noProber.Register(ctx, testManifest()); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	_, err = noProber.ProbeCapability(ctx, "context_memory")
	requireCode(t, err, "CAPABILITY_PROBE_UNAVAILABLE")
}

func TestTelemetrySinkFailureIsBestEffortCounted(t *testing.T) {
	ctx := context.Background()
	deps := newTestDeps()
	ep := newTestEndpoint(t, deps)
	if _, err := ep.Register(ctx, testManifest()); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := ep.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	deps.sink.err = errors.New("sink down")
	if err := ep.EmitFailureSignal(ctx, contract.FailureSignal{
		SignalID:   "sig-001",
		SignalType: contract.SignalTypeFailure,
		Message:    "failure",
	}); err != nil {
		t.Fatalf("EmitFailureSignal(sink down) = %v, want best-effort success", err)
	}
	if ep.EventSinkFailures() == 0 {
		t.Fatal("EventSinkFailures() = 0, want counted failure")
	}
	// A registration with failing sink still succeeds; export is best-effort.
	rollbackDeps := newTestDeps()
	rollbackDeps.sink.err = errors.New("sink down")
	rollback := newTestEndpoint(t, rollbackDeps)
	if _, err := rollback.Register(ctx, testManifest()); err != nil {
		t.Fatalf("Register(sink down) = %v, want best-effort success", err)
	}
	if _, err := rollback.Health(ctx); err != nil {
		t.Fatalf("Health() after best-effort register = %v", err)
	}
}
