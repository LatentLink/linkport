package endpoint

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// DefaultRetentionLimit is the default maximum number of telemetry events and
// typed audit events retained by an endpoint for replay/evidence inspection.
const DefaultRetentionLimit = 1024

// DefaultQueueLimit bounds local coordination/control queues unless configured.
const DefaultQueueLimit = 1024

// DefaultMaxMessageBytes bounds one coordination/control/inter-agent message.
const DefaultMaxMessageBytes = 1 << 20

// Options configures the core Endpoint and its southbound driven ports.
type Options struct {
	RequiredContractVersion string
	AgentBackend            ports.AgentBackend
	CapabilityProber        ports.CapabilityProber
	MemoryStore             ports.MemoryStore
	SimulationProvider      ports.SimulationProvider
	EventSink               ports.EventSink
	Authority               ports.AuthorityPort
	Constraints             ports.ConstraintEvaluator
	ResourceLinkTime        ports.ResourceLinkTimeProvider
	Trust                   ports.TrustProvider
	// Containment optionally receives southbound Containment/Release callbacks
	// so endpoint containment and runtime/backend containment stay paired.
	Containment ports.ContainmentProvider
	Now         func() time.Time
	// RetentionLimit bounds retained telemetry and typed audit events; values
	// <= 0 use DefaultRetentionLimit.
	RetentionLimit int
	// CoordinationQueueLimit/ControlQueueLimit bound local plug queues; <= 0
	// use DefaultQueueLimit.
	CoordinationQueueLimit int
	ControlQueueLimit      int
	// MaxMessageBytes bounds one queued/inter-agent message; <= 0 uses
	// DefaultMaxMessageBytes.
	MaxMessageBytes int
	// ControlActuator optionally executes local-control interventions; when nil
	// the endpoint explicitly refuses intervention control messages.
	ControlActuator func(context.Context, contract.ControlMessage) error
}

// Endpoint is the core Linkport endpoint runtime. It is safe for concurrent
// use; external driven ports are called without holding the endpoint lock.
type Endpoint struct {
	mu                      sync.Mutex
	options                 Options
	requiredContractVersion string
	retentionLimit          int
	coordinationLimit       int
	controlLimit            int
	maxMessageBytes         int
	now                     func() time.Time

	manifest          *contract.CapabilityManifest
	health            contract.LifecycleHealth
	session           *contract.SessionState
	events            []contract.EventEnvelope
	auditEvents       []contract.AuditEvent
	coordinationQueue []contract.CoordinationMessage
	controlQueue      []contract.ControlMessage
	services          map[string]serviceEntry
	authorityLeases   map[string]contract.AuthorizationDecision
	effectfulBlocked  bool
	safetyLatched     bool
	degradedSources   map[string]string
	operatorDegraded  bool
	fallbackDegraded  bool
	fallbackReason    string
	eventsEvicted     uint64
	auditEvicted      uint64
	timebaseID        string
	timebaseResolved  bool

	eventSeq          atomic.Uint64
	auditSeq          atomic.Uint64
	errorSeq          atomic.Uint64
	authSeq           atomic.Uint64
	serviceSeq        atomic.Uint64
	eventSinkFailures atomic.Uint64
}

var (
	_ ports.LifecyclePort                 = (*Endpoint)(nil)
	_ ports.CapabilityPort                = (*Endpoint)(nil)
	_ ports.AgentInteractionPort          = (*Endpoint)(nil)
	_ ports.MemoryContextPort             = (*Endpoint)(nil)
	_ ports.SimulationPort                = (*Endpoint)(nil)
	_ ports.CoordinationPort              = (*Endpoint)(nil)
	_ ports.LocalControlPort              = (*Endpoint)(nil)
	_ ports.FailureContainmentPort        = (*Endpoint)(nil)
	_ ports.FailureContainmentReleasePort = (*Endpoint)(nil)
	_ ports.TelemetryPort                 = (*Endpoint)(nil)
)

// New constructs a core Endpoint. RequiredContractVersion defaults to
// contract.DefaultContractVersion when empty.
func New(options Options) (*Endpoint, error) {
	required := options.RequiredContractVersion
	if required == "" {
		required = contract.DefaultContractVersion
	}
	if _, err := contract.ParseVersion(required); err != nil {
		return nil, fmt.Errorf("endpoint: invalid required contract version %q: %w", required, err)
	}
	if err := validatePortOptions(options); err != nil {
		return nil, err
	}
	now := options.Now
	if now == nil {
		now = time.Now
	}
	retentionLimit := options.RetentionLimit
	if retentionLimit <= 0 {
		retentionLimit = DefaultRetentionLimit
	}
	coordinationLimit := options.CoordinationQueueLimit
	if coordinationLimit <= 0 {
		coordinationLimit = DefaultQueueLimit
	}
	controlLimit := options.ControlQueueLimit
	if controlLimit <= 0 {
		controlLimit = DefaultQueueLimit
	}
	maxMessageBytes := options.MaxMessageBytes
	if maxMessageBytes <= 0 {
		maxMessageBytes = DefaultMaxMessageBytes
	}
	return &Endpoint{
		options:                 options,
		requiredContractVersion: required,
		retentionLimit:          retentionLimit,
		coordinationLimit:       coordinationLimit,
		controlLimit:            controlLimit,
		maxMessageBytes:         maxMessageBytes,
		now:                     func() time.Time { return now().UTC() },
		services:                make(map[string]serviceEntry),
		authorityLeases:         make(map[string]contract.AuthorizationDecision),
		degradedSources:         make(map[string]string),
		timebaseID:              contract.DefaultTimebaseID,
	}, nil
}

func (e *Endpoint) newError(category, code, message, capability string, retryable bool, cause error) *contract.StructuredError {
	details := map[string]any{}
	if cause != nil {
		details["cause"] = cause.Error()
	}
	envelope := contract.ErrorEnvelope{
		ErrorID:         fmt.Sprintf("err-%d", e.errorSeq.Add(1)),
		Code:            code,
		Category:        category,
		Message:         message,
		Retryable:       retryable,
		Details:         details,
		Timestamp:       e.now().Format(time.RFC3339),
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: e.requiredContractVersion,
	}
	if capability != "" {
		envelope.Capability = new(capability)
	}
	return contract.NewStructuredError(envelope, cause)
}

func (e *Endpoint) mapBackendError(capability, code string, err error) *contract.StructuredError {
	var contractErr *contract.StructuredError
	if errors.As(err, &contractErr) && contractErr != nil {
		return contractErr
	}
	category := contract.ErrorCategoryBackendError
	retryable := false
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		category = contract.ErrorCategoryTimeout
		retryable = true
	case errors.Is(err, context.Canceled):
		category = contract.ErrorCategoryTimeout
	}
	return e.newError(category, code, err.Error(), capability, retryable, err)
}

func (e *Endpoint) requireRegisteredLocked() error {
	if e.manifest == nil || e.session == nil {
		return e.newError(contract.ErrorCategoryNotSupported, "NOT_REGISTERED", "endpoint is not registered", "", false, nil)
	}
	return nil
}

func (e *Endpoint) requireActiveLocked() error {
	if err := e.requireRegisteredLocked(); err != nil {
		return err
	}
	if e.health.State != contract.LifecycleRunning && e.health.State != contract.LifecycleDegraded {
		return e.newError(
			contract.ErrorCategoryNotSupported,
			"INVALID_LIFECYCLE_STATE",
			fmt.Sprintf("operation requires running or degraded state, current state is %q", e.health.State),
			"",
			false,
			nil,
		)
	}
	return nil
}

func (e *Endpoint) effectfulBlockedError(serviceID string) error {
	return e.newError(
		contract.ErrorCategoryDegraded,
		"EFFECTFUL_BLOCKED",
		"effectful operations are blocked after containment, abort, or override until re-registration",
		serviceID,
		false,
		nil,
	)
}

func (e *Endpoint) clearRegistrationStateLocked() {
	e.manifest = nil
	e.session = nil
	e.health = contract.LifecycleHealth{}
	e.coordinationQueue = nil
	e.controlQueue = nil
	e.services = make(map[string]serviceEntry)
	e.authorityLeases = make(map[string]contract.AuthorizationDecision)
	e.effectfulBlocked = false
	e.safetyLatched = false
	e.resetOperationalTrackingLocked()
	e.timebaseID = contract.DefaultTimebaseID
	e.timebaseResolved = false
}

func (e *Endpoint) resetOperationalTrackingLocked() {
	e.degradedSources = make(map[string]string)
	e.operatorDegraded = false
	e.fallbackDegraded = false
	e.fallbackReason = ""
}

func (e *Endpoint) appendEventLocked(eventType, severity string, payload map[string]any) contract.EventEnvelope {
	event := e.buildEventLocked(eventType, severity, payload)
	e.events = append(e.events, event)
	e.trimEventLogLocked()
	return event
}

func (e *Endpoint) appendAuditLocked(audit contract.AuditEvent) {
	e.auditEvents = append(e.auditEvents, audit)
	e.trimAuditLogLocked()
}

func (e *Endpoint) trimEventLogLocked() {
	if limit := e.retentionLimit; limit > 0 && len(e.events) > limit {
		dropped := len(e.events) - limit
		if dropped > 0 {
			e.eventsEvicted += uint64(dropped)
		}
		e.events = slices.Clone(e.events[len(e.events)-limit:])
	}
}

func (e *Endpoint) trimAuditLogLocked() {
	if limit := e.retentionLimit; limit > 0 && len(e.auditEvents) > limit {
		dropped := len(e.auditEvents) - limit
		if dropped > 0 {
			e.auditEvicted += uint64(dropped)
		}
		e.auditEvents = slices.Clone(e.auditEvents[len(e.auditEvents)-limit:])
	}
}

// EventsEvicted reports how many retained telemetry events were dropped by the
// retention bound.
func (e *Endpoint) EventsEvicted() uint64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.eventsEvicted
}

// AuditEvicted reports how many retained typed audit events were dropped by the
// retention bound.
func (e *Endpoint) AuditEvicted() uint64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.auditEvicted
}

// EventSinkFailures reports best-effort telemetry export failures counted
// after state mutations.
func (e *Endpoint) EventSinkFailures() uint64 {
	return e.eventSinkFailures.Load()
}

func (e *Endpoint) buildEventLocked(eventType, severity string, payload map[string]any) contract.EventEnvelope {
	now := e.now()
	if e.session != nil {
		e.session.UpdatedAt = now.Format(time.RFC3339)
	}
	if payload == nil {
		payload = map[string]any{}
	}
	provenance := contract.EventEnvelopeProvenance{}
	mode := contract.ModeSimulation
	if e.manifest != nil {
		provenance.Source = e.manifest.AdaptorID
		if e.manifest.Version != "" {
			provenance.Version = new(e.manifest.Version)
		}
		if len(e.manifest.SupportedModes) > 0 {
			mode = e.manifest.SupportedModes[0]
		}
	}
	if e.session != nil {
		if e.session.Mode != "" {
			mode = e.session.Mode
		}
		if e.session.ContextRef != "" {
			provenance.ContextRef = new(e.session.ContextRef)
		}
	}

	event := contract.EventEnvelope{
		EventID:       fmt.Sprintf("evt-%d", e.eventSeq.Add(1)),
		Timestamp:     now.Format(time.RFC3339),
		EventType:     eventType,
		Severity:      severity,
		Visibility:    contract.VisibilityEvaluator,
		Payload:       cloneAnyMap(payload),
		Provenance:    provenance,
		Mode:          mode,
		SchemaVersion: contract.DefaultSchemaVersion,
	}
	if e.manifest != nil {
		event.AgentID = e.manifest.AgentID
		event.AdaptorID = e.manifest.AdaptorID
		event.SchemaVersion = e.manifest.SchemaVersion
		event.ContractVersion = e.manifest.ContractVersion
	}
	if e.session != nil && e.session.SessionID != "" {
		event.SessionID = new(e.session.SessionID)
	}
	if value := eventPayloadString(payload, "service_id"); value != "" {
		event.ServiceID = new(value)
	}
	if value := eventPayloadString(payload, "correlation_id"); value != "" {
		event.CorrelationID = new(value)
	}
	if value := eventPayloadString(payload, "operation_id"); value != "" {
		event.OperationID = new(value)
	}
	if value := eventPayloadString(payload, "timebase"); value != "" {
		event.Timebase = new(value)
	}
	return event
}

func eventPayloadString(payload map[string]any, key string) string {
	value, ok := payload[key].(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(value)
}

func (e *Endpoint) dispatchEvent(ctx context.Context, event contract.EventEnvelope) error {
	sink := e.options.EventSink
	if isNilInterface(sink) {
		return nil
	}
	if err := sink.Emit(ctx, event); err != nil {
		// Telemetry/export is best-effort after state mutation; count drops so
		// sink outages cannot fail agent operations or cause retry duplicates.
		e.eventSinkFailures.Add(1)
	}
	return nil
}

func (e *Endpoint) recordEvent(ctx context.Context, eventType, severity string, payload map[string]any) error {
	e.mu.Lock()
	if e.manifest == nil || e.session == nil {
		e.mu.Unlock()
		return nil
	}
	event := e.appendEventLocked(eventType, severity, payload)
	e.mu.Unlock()
	return e.dispatchEvent(ctx, event)
}

// recordAuditEvent records a structured audit event in both the EventEnvelope
// telemetry stream and the typed AuditEvent replay log (LP-REQ-034).
func (e *Endpoint) recordAuditEvent(ctx context.Context, eventType, severity string, payload map[string]any) error {
	e.resolveProviderTimebaseID(ctx)
	e.mu.Lock()
	if e.manifest == nil || e.session == nil {
		e.mu.Unlock()
		return nil
	}
	event, audit, err := e.appendAuditEventLocked(eventType, severity, payload)
	if err != nil {
		e.mu.Unlock()
		return err
	}
	e.appendAuditLocked(audit)
	e.mu.Unlock()
	return e.dispatchEvent(ctx, event)
}

// appendAuditEventLocked appends telemetry plus a typed audit record. The
// caller must hold e.mu and is responsible for appending the returned audit to
// e.auditEvents.
func (e *Endpoint) appendAuditEventLocked(eventType, severity string, payload map[string]any) (contract.EventEnvelope, contract.AuditEvent, error) {
	auditPayload := cloneAnyMap(payload)
	if auditPayload == nil {
		auditPayload = map[string]any{}
	}
	seq := e.auditSeq.Add(1)
	correlationID := eventPayloadString(auditPayload, "correlation_id")
	if correlationID == "" {
		correlationID = fmt.Sprintf("audit-corr-%d", seq)
		auditPayload["correlation_id"] = correlationID
	}
	timebase := eventPayloadString(auditPayload, "timebase")
	if timebase == "" {
		timebase = e.timebaseID
		if timebase == "" {
			timebase = contract.DefaultTimebaseID
		}
		auditPayload["timebase"] = timebase
	}
	outcome := eventPayloadString(auditPayload, "outcome")
	if outcome == "" {
		outcome = "recorded"
		auditPayload["outcome"] = outcome
	}
	event := e.buildEventLocked(eventType, severity, auditPayload)
	actor := eventPayloadString(auditPayload, "actor")
	if actor == "" {
		actor = e.manifest.AgentID
	}
	if actor == "" {
		actor = e.manifest.AdaptorID
	}
	audit := contract.AuditEvent{
		SchemaVersion:   e.manifest.SchemaVersion,
		ContractVersion: e.manifest.ContractVersion,
		AuditID:         fmt.Sprintf("audit-%d", seq),
		EventType:       eventType,
		Actor:           actor,
		EndpointID:      e.manifest.AdaptorID,
		CorrelationID:   correlationID,
		Mode:            event.Mode,
		Visibility:      event.Visibility,
		Provenance: contract.AuditEventProvenance{
			Source:     event.Provenance.Source,
			Version:    clonePtr(event.Provenance.Version),
			ContextRef: clonePtr(event.Provenance.ContextRef),
			Confidence: clonePtr(event.Provenance.Confidence),
		},
		Timebase:  timebase,
		Timestamp: event.Timestamp,
		Outcome:   outcome,
		Evidence:  cloneAnyMap(auditPayload),
	}
	if serviceID := eventPayloadString(auditPayload, "service_id"); serviceID != "" {
		audit.ServiceID = new(serviceID)
	}
	if operationID := eventPayloadString(auditPayload, "operation_id"); operationID != "" {
		audit.OperationID = new(operationID)
	}
	if err := contract.ValidateAuditEvent(audit); err != nil {
		return contract.EventEnvelope{}, contract.AuditEvent{}, e.newError(
			contract.ErrorCategoryBackendError,
			"INVALID_AUDIT_EVENT",
			err.Error(),
			eventType,
			false,
			err,
		)
	}
	e.events = append(e.events, event)
	e.trimEventLogLocked()
	return event, audit, nil
}

func cloneManifest(m contract.CapabilityManifest) contract.CapabilityManifest {
	m.Modalities = slices.Clone(m.Modalities)
	m.Capabilities = slices.Clone(m.Capabilities)
	tools := slices.Clone(m.Tools)
	for i := range tools {
		if tools[i].Kind != nil {
			tools[i].Kind = new(*tools[i].Kind)
		}
		if tools[i].Description != nil {
			tools[i].Description = new(*tools[i].Description)
		}
	}
	m.Tools = tools
	m.SimulationIO.Sensors = slices.Clone(m.SimulationIO.Sensors)
	m.SimulationIO.Actuators = slices.Clone(m.SimulationIO.Actuators)
	m.SimulationIO.Tools = slices.Clone(m.SimulationIO.Tools)
	m.MemoryContextOps = slices.Clone(m.MemoryContextOps)
	m.ControlHooks = slices.Clone(m.ControlHooks)
	m.SupportedModes = slices.Clone(m.SupportedModes)
	m.Limitations = slices.Clone(m.Limitations)
	return m
}

func cloneHealth(h contract.LifecycleHealth) contract.LifecycleHealth {
	h.ManifestVersion = clonePtr(h.ManifestVersion)
	h.Reason = clonePtr(h.Reason)
	h.Health.Reference = clonePtr(h.Health.Reference)
	return h
}

func cloneSession(s contract.SessionState) contract.SessionState {
	s.ManifestVersion = clonePtr(s.ManifestVersion)
	s.Provenance = contract.SessionStateProvenance{
		Source:     s.Provenance.Source,
		Version:    clonePtr(s.Provenance.Version),
		ContextRef: clonePtr(s.Provenance.ContextRef),
		Confidence: clonePtr(s.Provenance.Confidence),
	}
	return s
}

func cloneEvent(event contract.EventEnvelope) contract.EventEnvelope {
	event.SessionID = clonePtr(event.SessionID)
	event.ServiceID = clonePtr(event.ServiceID)
	event.CorrelationID = clonePtr(event.CorrelationID)
	event.OperationID = clonePtr(event.OperationID)
	event.Timebase = clonePtr(event.Timebase)
	event.Payload = cloneAnyMap(event.Payload)
	event.Provenance = contract.EventEnvelopeProvenance{
		Source:     event.Provenance.Source,
		Version:    clonePtr(event.Provenance.Version),
		ContextRef: clonePtr(event.Provenance.ContextRef),
		Confidence: clonePtr(event.Provenance.Confidence),
	}
	return event
}

func cloneCoordinationMessage(message contract.CoordinationMessage) contract.CoordinationMessage {
	message.TaskID = clonePtr(message.TaskID)
	message.Payload = maps.Clone(message.Payload)
	message.Provenance = contract.CoordinationMessageProvenance{
		Source:     message.Provenance.Source,
		Version:    clonePtr(message.Provenance.Version),
		ContextRef: clonePtr(message.Provenance.ContextRef),
		Confidence: clonePtr(message.Provenance.Confidence),
	}
	return message
}

func cloneControlMessage(message contract.ControlMessage) contract.ControlMessage {
	message.Payload = maps.Clone(message.Payload)
	message.Provenance = contract.Provenance{
		Source:     message.Provenance.Source,
		Version:    message.Provenance.Version,
		ContextRef: message.Provenance.ContextRef,
		Confidence: clonePtr(message.Provenance.Confidence),
	}
	return message
}

func clonePtr[T any](value *T) *T {
	if value == nil {
		return nil
	}
	return new(*value)
}

func isNilInterface(value any) bool {
	if value == nil {
		return true
	}
	typed := reflect.ValueOf(value)
	switch typed.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return typed.IsNil()
	default:
		return false
	}
}

func isTypedNil(value any) bool {
	return value != nil && isNilInterface(value)
}

func validatePortOptions(options Options) error {
	for _, field := range []struct {
		name  string
		value any
	}{
		{"agent backend", options.AgentBackend},
		{"capability prober", options.CapabilityProber},
		{"memory store", options.MemoryStore},
		{"simulation provider", options.SimulationProvider},
		{"event sink", options.EventSink},
		{"authority port", options.Authority},
		{"constraint evaluator", options.Constraints},
		{"resource/link/time provider", options.ResourceLinkTime},
		{"trust provider", options.Trust},
	} {
		if isTypedNil(field.value) {
			return fmt.Errorf("endpoint: %s must not be a typed nil", field.name)
		}
	}
	return nil
}

func cloneAnyMap(values map[string]any) map[string]any {
	if values == nil {
		return nil
	}
	cloned := make(map[string]any, len(values))
	for key, value := range values {
		cloned[key] = cloneAnyValue(value)
	}
	return cloned
}

func cloneAnyValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return cloneAnyMap(typed)
	case map[string]string:
		return maps.Clone(typed)
	case []any:
		cloned := make([]any, len(typed))
		for i := range typed {
			cloned[i] = cloneAnyValue(typed[i])
		}
		return cloned
	case []string:
		return slices.Clone(typed)
	case []map[string]any:
		cloned := make([]map[string]any, len(typed))
		for i := range typed {
			cloned[i] = cloneAnyMap(typed[i])
		}
		return cloned
	case []byte:
		return slices.Clone(typed)
	case []int:
		return slices.Clone(typed)
	case []float64:
		return slices.Clone(typed)
	case []bool:
		return slices.Clone(typed)
	default:
		return value
	}
}

func enrichProvenance(provenance *contract.Provenance, manifest contract.CapabilityManifest) {
	if provenance.Source == "" {
		provenance.Source = manifest.AdaptorID
	}
	if provenance.Version == "" {
		provenance.Version = manifest.Version
	}
}
