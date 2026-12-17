package contract

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

var serviceClasses = map[string]struct{}{
	ServiceClassInferenceAgent:        {},
	ServiceClassObservationPerception: {},
	ServiceClassActionEffector:        {},
	ServiceClassCoordinationTask:      {},
	ServiceClassControlAlignment:      {},
	ServiceClassSafetyAuthority:       {},
	ServiceClassResourceLinkTime:      {},
	ServiceClassTrustIdentity:         {},
	ServiceClassAuditObservability:    {},
	ServiceClassSimulationEvaluation:  {},
}

var serviceInterfaces = map[string]struct{}{
	ServiceInterfaceQuery:       {},
	ServiceInterfaceObserve:     {},
	ServiceInterfaceSubscribe:   {},
	ServiceInterfaceStream:      {},
	ServiceInterfaceEvent:       {},
	ServiceInterfaceCommand:     {},
	ServiceInterfaceLongRunning: {},
	ServiceInterfaceCancel:      {},
}

var readOnlyServiceInterfaces = map[string]struct{}{
	ServiceInterfaceQuery:     {},
	ServiceInterfaceObserve:   {},
	ServiceInterfaceSubscribe: {},
	ServiceInterfaceStream:    {},
	ServiceInterfaceEvent:     {},
}

var linkConnectivityStates = map[string]struct{}{
	"connected":    {},
	"intermittent": {},
	"degraded":     {},
	"partitioned":  {},
	"offline":      {},
}

var serviceInterfaceStatuses = map[string]struct{}{
	OperationStatusSucceeded: {},
	OperationStatusFailed:    {},
	OperationStatusRefused:   {},
}

var operationStatuses = map[string]struct{}{
	OperationStatusAccepted:  {},
	OperationStatusRunning:   {},
	OperationStatusSucceeded: {},
	OperationStatusFailed:    {},
	OperationStatusCancelled: {},
	OperationStatusRefused:   {},
}

// ServiceDescriptorSupportsInterface reports whether the descriptor declares
// the given interface mode.
func ServiceDescriptorSupportsInterface(d ServiceDescriptor, interfaceMode string) bool {
	return slices.Contains(d.Interfaces, interfaceMode)
}

// ServiceDescriptorSupportsMode reports whether the descriptor declares the
// given execution mode.
func ServiceDescriptorSupportsMode(d ServiceDescriptor, mode string) bool {
	return slices.Contains(d.SupportedModes, mode)
}

// ValidateServiceDescriptor validates descriptor semantics beyond JSON Schema:
// version compatibility, truthful interface/mode declarations, effectful
// authority/effect/semantics metadata, and deprecation requirements.
func ValidateServiceDescriptor(d ServiceDescriptor) error {
	return validateServiceDescriptor(d, DefaultContractVersion, true)
}

// ValidateServiceDescriptorShape validates descriptor structure, effect/authority
// metadata, and compatibility metadata shape without binding to a specific
// endpoint contract version.
func ValidateServiceDescriptorShape(d ServiceDescriptor) error {
	return validateServiceDescriptor(d, "", false)
}

// CheckServiceDescriptorCompatibility validates descriptor semantics against a
// specific endpoint contract version, including descriptor contract-version
// negotiation and declared compatibility min/max bounds.
func CheckServiceDescriptorCompatibility(d ServiceDescriptor, contractVersion string) error {
	if _, err := ParseVersion(contractVersion); err != nil {
		return fmt.Errorf("contract version: %w", err)
	}
	return validateServiceDescriptor(d, contractVersion, true)
}

func validateServiceDescriptor(d ServiceDescriptor, contractVersion string, checkCompatibility bool) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	for _, field := range []struct {
		name  string
		value string
	}{
		{"service_id", d.ServiceID},
		{"endpoint_id", d.EndpointID},
		{"domain_profile", d.DomainProfile},
		{"conformance_profile", d.ConformanceProfile},
	} {
		appendErr(validateRequired(field.name, field.value))
	}
	appendErr(validateEnum("service_class", d.ServiceClass, serviceClasses))
	appendErr(validateEnum("access_profile", d.AccessProfile, accessProfiles))
	appendErr(validateVersionFields(d.SchemaVersion, d.ContractVersion, nil))
	if checkCompatibility {
		if err := CheckVersionCompatibility(contractVersion, d.ContractVersion); err != nil {
			appendErr(fmt.Errorf("contract_version: %w", err))
		}
	}
	if _, err := ParseVersion(d.ServiceVersion); err != nil {
		appendErr(fmt.Errorf("service_version: %w", err))
	}
	appendErr(validateEnumStrings("interfaces", d.Interfaces, serviceInterfaces, true))
	appendErr(validateEnumStrings("supported_modes", d.SupportedModes, executionModes, true))
	appendErr(validateStringList("constraints_ref", d.ConstraintsRef, false))
	appendErr(validateStringList("limitations", d.Limitations, false))
	appendErr(validateEnum("link.required_connectivity", d.Link.RequiredConnectivity, linkConnectivityStates))
	if d.Link.DelayTolerance != nil {
		appendErr(validateDuration("link.delay_tolerance", *d.Link.DelayTolerance))
	}
	for _, field := range []struct {
		name  string
		value *string
	}{
		{"timing.deadline", d.Timing.Deadline},
		{"timing.latency_budget", d.Timing.LatencyBudget},
		{"timing.freshness", d.Timing.Freshness},
		{"timing.validity_window", d.Timing.ValidityWindow},
	} {
		if field.value != nil {
			appendErr(validateDuration(field.name, *field.value))
		}
	}
	for name, value := range d.Resources.Cost {
		if strings.TrimSpace(name) == "" {
			appendErr(errors.New("resources.cost keys must not be empty"))
			continue
		}
		if !isNonNegativeNumber(value) {
			appendErr(fmt.Errorf("resources.cost[%q] must be a non-negative number", name))
		}
	}
	appendErr(validateStringList("telemetry.events", d.Telemetry.Events, true))
	if len(d.Telemetry.Visibility) > 0 {
		appendErr(validateEnumStrings("telemetry.visibility", d.Telemetry.Visibility, visibilities, false))
	}
	if checkCompatibility {
		appendErr(validateCompatibilityFor(d.Compatibility, contractVersion))
	} else {
		appendErr(validateCompatibilityShape(d.Compatibility))
	}
	if d.Deprecated && (d.Deprecation == nil || strings.TrimSpace(d.Deprecation.Reason) == "") {
		appendErr(errors.New("deprecated service descriptor requires deprecation.reason"))
	}

	effectful := ServiceDescriptorSupportsInterface(d, ServiceInterfaceCommand) ||
		ServiceDescriptorSupportsInterface(d, ServiceInterfaceLongRunning)
	if effectful {
		appendErr(requireDescriptorRef("schema_refs.input", d.SchemaRefs.Input))
		appendErr(requireDescriptorRef("schema_refs.output", d.SchemaRefs.Output))
		appendErr(requireDescriptorRef("semantics.preconditions_ref", d.Semantics.PreconditionsRef))
		appendErr(requireDescriptorRef("semantics.postconditions_ref", d.Semantics.PostconditionsRef))
		appendErr(requireDescriptorRef("semantics.completion_evidence_ref", d.Semantics.CompletionEvidenceRef))
		if len(d.ConstraintsRef) == 0 {
			appendErr(errors.New("effectful service descriptor requires at least one constraints_ref"))
		}
		if !d.Authority.AuthorizationRequired {
			appendErr(errors.New("effectful service descriptor requires authority.authorization_required=true"))
		}
		appendErr(requireDescriptorRef("authority.authorization_scope", d.Authority.AuthorizationScope))
		appendErr(validateRequired("effect.effect_class", d.Effect.EffectClass))
		appendErr(validateRequired("effect.risk_class", d.Effect.RiskClass))
		appendErr(validateRequired("effect.idempotency", d.Effect.Idempotency))
		appendErr(validateStringList("effect.side_effects", d.Effect.SideEffects, false))
		appendErr(requireDescriptorRef("timing.deadline", d.Timing.Deadline))
		appendErr(requireDescriptorRef("timing.timebase", d.Timing.Timebase))
	} else if d.SchemaRefs.Output == nil && d.SchemaRefs.Observation == nil {
		appendErr(errors.New("read-only service descriptor requires schema_refs.output or schema_refs.observation"))
	}

	if ServiceDescriptorSupportsInterface(d, ServiceInterfaceCancel) &&
		!ServiceDescriptorSupportsInterface(d, ServiceInterfaceLongRunning) {
		appendErr(errors.New("service descriptor declaring cancel must also declare long_running"))
	}
	return errors.Join(errs...)
}

func isNonNegativeNumber(value any) bool {
	switch number := value.(type) {
	case int:
		return number >= 0
	case int32:
		return number >= 0
	case int64:
		return number >= 0
	case uint:
		return true
	case uint32:
		return true
	case uint64:
		return true
	case float32:
		return number >= 0
	case float64:
		return number >= 0
	default:
		return false
	}
}

func requireDescriptorRef(field string, value *string) error {
	if value == nil || strings.TrimSpace(*value) == "" {
		return fmt.Errorf("%s must not be empty for effectful services", field)
	}
	return nil
}

func validateCompatibilityShape(compatibility ServiceDescriptorCompatibility) error {
	minVersion, err := ParseVersion(compatibility.MinContractVersion)
	if err != nil {
		return fmt.Errorf("compatibility.min_contract_version: %w", err)
	}
	if compatibility.MaxContractVersion != nil {
		maxVersion, err := ParseVersion(*compatibility.MaxContractVersion)
		if err != nil {
			return fmt.Errorf("compatibility.max_contract_version: %w", err)
		}
		if maxVersion.Compare(minVersion) < 0 {
			return fmt.Errorf("service compatibility max_contract_version %s is below min_contract_version %s", *compatibility.MaxContractVersion, compatibility.MinContractVersion)
		}
	}
	return nil
}

func validateCompatibilityFor(compatibility ServiceDescriptorCompatibility, contractVersion string) error {
	if err := validateCompatibilityShape(compatibility); err != nil {
		return err
	}
	minVersion, _ := ParseVersion(compatibility.MinContractVersion)
	currentVersion, err := ParseVersion(contractVersion)
	if err != nil {
		return fmt.Errorf("current contract version: %w", err)
	}
	if currentVersion.Compare(minVersion) < 0 {
		return fmt.Errorf("current contract version %s is below service compatibility minimum %s", contractVersion, compatibility.MinContractVersion)
	}
	if compatibility.MaxContractVersion != nil {
		maxVersion, _ := ParseVersion(*compatibility.MaxContractVersion)
		if currentVersion.Compare(maxVersion) > 0 {
			return fmt.Errorf("current contract version %s is above service compatibility maximum %s", contractVersion, *compatibility.MaxContractVersion)
		}
	}
	return nil
}

// ValidateServiceInterfaceRequest validates a read-only service interface
// request.
func ValidateServiceInterfaceRequest(r ServiceInterfaceRequest) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{"request_id", r.RequestID},
		{"service_id", r.ServiceID},
		{"correlation_id", r.CorrelationID},
	} {
		appendErr(validateRequired(field.name, field.value))
	}
	appendErr(validateEnum("interface", r.Interface, readOnlyServiceInterfaces))
	appendErr(validateVersionFields(r.SchemaVersion, r.ContractVersion, nil))
	appendErr(validateOptional("cursor", r.Cursor))
	appendErr(validateOptional("deadline", r.Deadline))
	return errors.Join(errs...)
}

// ValidateServiceInterfaceResult validates a read-only service interface
// result or stream/event frame.
func ValidateServiceInterfaceResult(r ServiceInterfaceResult) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{"request_id", r.RequestID},
		{"service_id", r.ServiceID},
		{"correlation_id", r.CorrelationID},
		{"status", r.Status},
		{"timestamp", r.Timestamp},
	} {
		appendErr(validateRequired(field.name, field.value))
	}
	appendErr(validateEnum("interface", r.Interface, readOnlyServiceInterfaces))
	appendErr(validateEnum("status", r.Status, serviceInterfaceStatuses))
	appendErr(validateEnum("visibility", r.Visibility, visibilities))
	appendErr(validateVersionFields(r.SchemaVersion, r.ContractVersion, nil))
	appendErr(validateTimestamp("timestamp", r.Timestamp))
	appendErr(validateProvenance(r.Provenance.Source, r.Provenance.Version, r.Provenance.ContextRef, r.Provenance.Confidence))
	if r.Sequence != nil && *r.Sequence < 0 {
		appendErr(errors.New("sequence must not be negative"))
	}
	if (r.Interface == ServiceInterfaceStream || r.Interface == ServiceInterfaceEvent) && r.Sequence == nil {
		appendErr(errors.New("stream/event result requires sequence"))
	}
	if (r.Status == OperationStatusFailed || r.Status == OperationStatusRefused) && r.Error == nil {
		appendErr(errors.New("failed/refused service result requires error"))
	}
	return errors.Join(errs...)
}

// ValidateCommandRequest validates an effectful command request.
func ValidateCommandRequest(r CommandRequest) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{"command_id", r.CommandID},
		{"service_id", r.ServiceID},
		{"correlation_id", r.CorrelationID},
		{"deadline", r.Deadline},
		{"idempotency_key", r.IdempotencyKey},
	} {
		appendErr(validateRequired(field.name, field.value))
	}
	appendErr(validateEnum("mode", r.Mode, executionModes))
	appendErr(validateTimestamp("deadline", r.Deadline))
	appendErr(validateVersionFields(r.SchemaVersion, r.ContractVersion, nil))
	appendErr(validateOptional("preconditions_ref", r.PreconditionsRef))
	appendErr(validateOptional("postconditions_ref", r.PostconditionsRef))
	appendErr(validateOptional("constraints_ref", r.ConstraintsRef))
	appendErr(validateOptional("authorization_ref", r.AuthorizationRef))
	return errors.Join(errs...)
}

// ValidateCommandResult validates an effectful command result.
func ValidateCommandResult(r CommandResult) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{"command_id", r.CommandID},
		{"correlation_id", r.CorrelationID},
		{"status", r.Status},
		{"timestamp", r.Timestamp},
	} {
		appendErr(validateRequired(field.name, field.value))
	}
	appendErr(validateEnum("status", r.Status, operationStatuses))
	appendErr(validateVersionFields(r.SchemaVersion, r.ContractVersion, nil))
	appendErr(validateTimestamp("timestamp", r.Timestamp))
	appendErr(validateOptional("operation_id", r.OperationID))
	appendErr(validateProvenance(r.Provenance.Source, r.Provenance.Version, r.Provenance.ContextRef, r.Provenance.Confidence))
	switch r.Status {
	case OperationStatusSucceeded:
		if len(r.CompletionEvidence) == 0 {
			appendErr(errors.New("succeeded command result requires non-empty completion_evidence"))
		}
	case OperationStatusFailed, OperationStatusRefused:
		if r.Error == nil {
			appendErr(errors.New("failed/refused command result requires error"))
		}
	case OperationStatusAccepted, OperationStatusRunning:
		if r.OperationID == nil || strings.TrimSpace(*r.OperationID) == "" {
			appendErr(errors.New("accepted/running command result requires operation_id"))
		}
	}
	return errors.Join(errs...)
}

// ValidateCancelRequest validates a long-running operation cancellation request.
func ValidateCancelRequest(r CancelRequest) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{"cancel_id", r.CancelID},
		{"operation_id", r.OperationID},
		{"service_id", r.ServiceID},
		{"correlation_id", r.CorrelationID},
		{"reason", r.Reason},
	} {
		appendErr(validateRequired(field.name, field.value))
	}
	appendErr(validateEnum("mode", r.Mode, executionModes))
	appendErr(validateVersionFields(r.SchemaVersion, r.ContractVersion, nil))
	return errors.Join(errs...)
}

// ValidateLongRunningOperation validates a long-running operation status.
func ValidateLongRunningOperation(o LongRunningOperation) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{"operation_id", o.OperationID},
		{"service_id", o.ServiceID},
		{"status", o.Status},
		{"deadline", o.Deadline},
	} {
		appendErr(validateRequired(field.name, field.value))
	}
	appendErr(validateEnum("status", o.Status, operationStatuses))
	appendErr(validateTimestamp("deadline", o.Deadline))
	appendErr(validateVersionFields(o.SchemaVersion, o.ContractVersion, nil))
	appendErr(validateOptional("fallback", o.Fallback))
	appendErr(validateOptional("audit_ref", o.AuditRef))
	if o.Progress != nil && (*o.Progress < 0 || *o.Progress > 1) {
		appendErr(fmt.Errorf("progress %v must be between 0 and 1", *o.Progress))
	}
	switch o.Status {
	case OperationStatusSucceeded, OperationStatusFailed, OperationStatusCancelled, OperationStatusRefused:
		if o.TerminalResult == nil {
			appendErr(fmt.Errorf("%s operation requires terminal_result", o.Status))
		}
	}
	return errors.Join(errs...)
}
