package contract

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/LatentLink/linkport/contract/schema"
)

var severities = map[string]struct{}{
	"debug":    {},
	"info":     {},
	"warning":  {},
	"error":    {},
	"critical": {},
}

var visibilities = map[string]struct{}{
	VisibilityAgent:     {},
	VisibilityEvaluator: {},
}

// ValidateEventEnvelope validates telemetry/event semantics beyond JSON Schema,
// including mode, visibility, timestamp, and provenance checks.
func ValidateEventEnvelope(e schema.EventEnvelope) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	appendErr(validateRequired("event_id", e.EventID))
	appendErr(validateTimestamp("timestamp", e.Timestamp))
	appendErr(validateRequired("event_type", e.EventType))
	appendErr(validateRequired("agent_id", e.AgentID))
	appendErr(validateRequired("adaptor_id", e.AdaptorID))
	appendErr(validateOptional("session_id", e.SessionID))
	appendErr(validateOptional("service_id", e.ServiceID))
	appendErr(validateOptional("correlation_id", e.CorrelationID))
	appendErr(validateOptional("operation_id", e.OperationID))
	appendErr(validateOptional("timebase", e.Timebase))
	appendErr(validateEnum("mode", e.Mode, executionModes))
	appendErr(validateEnum("severity", e.Severity, severities))
	appendErr(validateEnum("visibility", e.Visibility, visibilities))
	appendErr(validateProvenance(e.Provenance.Source, e.Provenance.Version, e.Provenance.ContextRef, e.Provenance.Confidence))
	appendErr(validateVersionFields(e.SchemaVersion, e.ContractVersion, nil))
	return errors.Join(errs...)
}

// ValidateSessionState validates per-agent session/role state semantics.
func ValidateSessionState(s schema.SessionState) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	appendErr(validateRequired("session_id", s.SessionID))
	appendErr(validateRequired("endpoint_id", s.EndpointID))
	appendErr(validateRequired("agent_id", s.AgentID))
	appendErr(validateEnum("mode", s.Mode, executionModes))
	appendErr(validateRequired("role_state_ref", s.RoleStateRef))
	appendErr(validateRequired("context_ref", s.ContextRef))
	appendErr(validateRequired("memory_ref", s.MemoryRef))
	appendErr(validateTimestamp("started_at", s.StartedAt))
	appendErr(validateTimestamp("updated_at", s.UpdatedAt))
	if started, err := time.Parse(time.RFC3339, s.StartedAt); err == nil {
		if updated, err := time.Parse(time.RFC3339, s.UpdatedAt); err == nil && updated.Before(started) {
			appendErr(fmt.Errorf("updated_at must not be before started_at"))
		}
	}
	appendErr(validateEnum("visibility", s.Visibility, visibilities))
	appendErr(validateProvenance(s.Provenance.Source, s.Provenance.Version, s.Provenance.ContextRef, s.Provenance.Confidence))
	appendErr(validateVersionFields(s.SchemaVersion, s.ContractVersion, s.ManifestVersion))
	return errors.Join(errs...)
}

// ValidateCoordinationMessage validates coordination-message envelope semantics.
func ValidateCoordinationMessage(m schema.CoordinationMessage) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	appendErr(validateRequired("message_id", m.MessageID))
	appendErr(validateRequired("message_type", m.MessageType))
	appendErr(validateRequired("from_adaptor", m.FromAdaptor))
	appendErr(validateRequired("to_scope", m.ToScope))
	appendErr(validateOptional("task_id", m.TaskID))
	appendErr(validateProvenance(m.Provenance.Source, m.Provenance.Version, m.Provenance.ContextRef, m.Provenance.Confidence))
	appendErr(validateEnum("visibility", m.Visibility, visibilities))
	appendErr(validateVersionFields(m.SchemaVersion, m.ContractVersion, nil))
	return errors.Join(errs...)
}

// ValidateSimulationIO validates simulation action/observation semantics beyond
// JSON Schema, including requiring a tool or actuator and non-empty names.
func ValidateSimulationIO(s schema.SimulationIO) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	appendErr(validateRequired("action_id", s.ActionID))
	appendErr(validateOptional("tool", s.Tool))
	appendErr(validateOptional("actuator", s.Actuator))
	hasTool := s.Tool != nil && strings.TrimSpace(*s.Tool) != ""
	hasActuator := s.Actuator != nil && strings.TrimSpace(*s.Actuator) != ""
	if !hasTool && !hasActuator {
		appendErr(fmt.Errorf("either tool or actuator must be set"))
	}
	appendErr(validateProvenance(s.Provenance.Source, s.Provenance.Version, s.Provenance.ContextRef, s.Provenance.Confidence))
	appendErr(validateEnum("visibility", s.Visibility, visibilities))
	appendErr(validateVersionFields(s.SchemaVersion, s.ContractVersion, nil))
	return errors.Join(errs...)
}
