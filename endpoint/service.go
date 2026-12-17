package endpoint

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

type serviceEntry struct {
	descriptor contract.ServiceDescriptor
	provider   ports.ServiceProvider
	generation uint64
}

var (
	_ ports.ServiceRegistryPort = (*Endpoint)(nil)
	_ ports.ServiceQueryPort    = (*Endpoint)(nil)
	_ ports.ServiceObservePort  = (*Endpoint)(nil)
	_ ports.ServiceStreamPort   = (*Endpoint)(nil)
	_ ports.ServiceCommandPort  = (*Endpoint)(nil)
)

// RegisterService registers or substitutes a northbound service port and its
// descriptor. Re-registering an existing service_id performs a dynamic
// substitution while keeping northbound semantics unchanged (LP-REQ-030).
func (e *Endpoint) RegisterService(ctx context.Context, descriptor contract.ServiceDescriptor, provider ports.ServiceProvider) (contract.ServiceDescriptor, error) {
	if err := contract.ValidateServiceDescriptorShape(descriptor); err != nil {
		return contract.ServiceDescriptor{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"INVALID_SERVICE_DESCRIPTOR",
			err.Error(),
			descriptor.ServiceID,
			false,
			err,
		)
	}
	if err := contract.CheckServiceDescriptorCompatibility(descriptor, e.requiredContractVersion); err != nil {
		return contract.ServiceDescriptor{}, e.newError(
			contract.ErrorCategoryNotSupported,
			"UNSUPPORTED_SERVICE_VERSION",
			err.Error(),
			descriptor.ServiceID,
			false,
			err,
		)
	}
	if provider == nil {
		return contract.ServiceDescriptor{}, e.malformed("service provider must not be nil", descriptor.ServiceID)
	}

	e.mu.Lock()
	if err := e.requireRegisteredLocked(); err != nil {
		e.mu.Unlock()
		return contract.ServiceDescriptor{}, err
	}
	e.mu.Unlock()

	if descriptor.Deprecated {
		payload := map[string]any{
			"service_id":      descriptor.ServiceID,
			"service_version": descriptor.ServiceVersion,
			"reason":          descriptor.Deprecation.Reason,
		}
		if descriptor.Deprecation.RemovalContractVersion != nil {
			payload["removal_contract_version"] = *descriptor.Deprecation.RemovalContractVersion
		}
		if descriptor.Deprecation.ReplacementServiceID != nil {
			payload["replacement_service_id"] = *descriptor.Deprecation.ReplacementServiceID
		}
		if err := e.recordEvent(ctx, contract.EventTypeServiceDeprecated, "warning", payload); err != nil {
			return contract.ServiceDescriptor{}, err
		}
	}

	e.mu.Lock()
	if err := e.requireRegisteredLocked(); err != nil {
		e.mu.Unlock()
		return contract.ServiceDescriptor{}, err
	}
	if _, exists := e.services[descriptor.ServiceID]; exists {
		e.dropServiceLeasesLocked(descriptor.ServiceID)
	}
	cloned := cloneServiceDescriptor(descriptor)
	e.services[descriptor.ServiceID] = serviceEntry{
		descriptor: cloned,
		provider:   provider,
		generation: e.serviceSeq.Add(1),
	}
	e.mu.Unlock()
	return cloneServiceDescriptor(cloned), nil
}

// DeregisterService removes a dynamically registered service port.
func (e *Endpoint) DeregisterService(_ context.Context, serviceID string) error {
	if strings.TrimSpace(serviceID) == "" {
		return e.malformed("service_id must not be empty", "service_registry")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.requireRegisteredLocked(); err != nil {
		return err
	}
	if _, err := e.serviceEntryLocked(serviceID); err != nil {
		return err
	}
	delete(e.services, serviceID)
	e.dropServiceLeasesLocked(serviceID)
	return nil
}

func (e *Endpoint) dropServiceLeasesLocked(serviceID string) {
	for id, lease := range e.authorityLeases {
		if lease.ServiceID == serviceID {
			delete(e.authorityLeases, id)
		}
	}
}

// Services returns all registered service descriptors sorted by service_id.
func (e *Endpoint) Services(_ context.Context) ([]contract.ServiceDescriptor, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.requireRegisteredLocked(); err != nil {
		return nil, err
	}
	descriptors := make([]contract.ServiceDescriptor, 0, len(e.services))
	for _, entry := range e.services {
		descriptors = append(descriptors, cloneServiceDescriptor(entry.descriptor))
	}
	slices.SortFunc(descriptors, func(a, b contract.ServiceDescriptor) int {
		return strings.Compare(a.ServiceID, b.ServiceID)
	})
	return descriptors, nil
}

// Service returns one registered service descriptor.
func (e *Endpoint) Service(_ context.Context, serviceID string) (contract.ServiceDescriptor, error) {
	if strings.TrimSpace(serviceID) == "" {
		return contract.ServiceDescriptor{}, e.malformed("service_id must not be empty", "service_registry")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.requireRegisteredLocked(); err != nil {
		return contract.ServiceDescriptor{}, err
	}
	entry, err := e.serviceEntryLocked(serviceID)
	if err != nil {
		return contract.ServiceDescriptor{}, err
	}
	return cloneServiceDescriptor(entry.descriptor), nil
}

// NegotiateServiceVersion checks compatibility between a required service
// version and the registered descriptor's service_version, returning the
// selected version or an explicit unsupported-version error (LP-REQ-033).
func (e *Endpoint) NegotiateServiceVersion(_ context.Context, serviceID, requiredVersion string) (string, error) {
	if _, err := contract.ParseVersion(requiredVersion); err != nil {
		return "", e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			fmt.Sprintf("invalid required service version %q: %v", requiredVersion, err),
			serviceID,
			false,
			err,
		)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.requireRegisteredLocked(); err != nil {
		return "", err
	}
	entry, err := e.serviceEntryLocked(serviceID)
	if err != nil {
		return "", err
	}
	if err := contract.CheckVersionCompatibility(requiredVersion, entry.descriptor.ServiceVersion); err != nil {
		return "", e.newError(
			contract.ErrorCategoryNotSupported,
			"UNSUPPORTED_SERVICE_VERSION",
			err.Error(),
			serviceID,
			false,
			err,
		)
	}
	return entry.descriptor.ServiceVersion, nil
}

// Query invokes a registered service's read-only query interface (LP-REQ-024).
func (e *Endpoint) Query(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	if err := contract.ValidateServiceInterfaceRequest(request); err != nil {
		return contract.ServiceInterfaceResult{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			err.Error(),
			request.ServiceID,
			false,
			err,
		)
	}
	if request.Interface != contract.ServiceInterfaceQuery {
		return contract.ServiceInterfaceResult{}, e.unsupportedInterface(request.ServiceID, contract.ServiceInterfaceQuery, request.Interface)
	}
	provider, err := e.providerForInterface(request.ServiceID, request.Interface)
	if err != nil {
		return contract.ServiceInterfaceResult{}, err
	}
	result, err := provider.Query(ctx, request)
	if err != nil {
		return contract.ServiceInterfaceResult{}, e.mapBackendError(request.ServiceID, "SERVICE_QUERY_ERROR", err)
	}
	if err := e.validateInterfaceResult(request, result); err != nil {
		return contract.ServiceInterfaceResult{}, err
	}
	return result, nil
}

// Observe invokes a registered service's observe/subscribe interface
// (LP-REQ-024).
func (e *Endpoint) Observe(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	if err := contract.ValidateServiceInterfaceRequest(request); err != nil {
		return contract.ServiceInterfaceResult{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			err.Error(),
			request.ServiceID,
			false,
			err,
		)
	}
	if request.Interface != contract.ServiceInterfaceObserve && request.Interface != contract.ServiceInterfaceSubscribe {
		return contract.ServiceInterfaceResult{}, e.unsupportedInterface(request.ServiceID, "observe/subscribe", request.Interface)
	}
	provider, err := e.providerForInterface(request.ServiceID, request.Interface)
	if err != nil {
		return contract.ServiceInterfaceResult{}, err
	}
	result, err := provider.Observe(ctx, request)
	if err != nil {
		return contract.ServiceInterfaceResult{}, e.mapBackendError(request.ServiceID, "SERVICE_OBSERVE_ERROR", err)
	}
	if err := e.validateInterfaceResult(request, result); err != nil {
		return contract.ServiceInterfaceResult{}, err
	}
	return result, nil
}

// Stream invokes a registered service's stream/event interface (LP-REQ-024).
func (e *Endpoint) Stream(ctx context.Context, request contract.ServiceInterfaceRequest) ([]contract.ServiceInterfaceResult, error) {
	if err := contract.ValidateServiceInterfaceRequest(request); err != nil {
		return nil, e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			err.Error(),
			request.ServiceID,
			false,
			err,
		)
	}
	if request.Interface != contract.ServiceInterfaceStream && request.Interface != contract.ServiceInterfaceEvent {
		return nil, e.unsupportedInterface(request.ServiceID, "stream/event", request.Interface)
	}
	provider, err := e.providerForInterface(request.ServiceID, request.Interface)
	if err != nil {
		return nil, err
	}
	results, err := provider.Stream(ctx, request)
	if err != nil {
		return nil, e.mapBackendError(request.ServiceID, "SERVICE_STREAM_ERROR", err)
	}
	var previousSequence *int64
	for i := range results {
		if err := e.validateInterfaceResult(request, results[i]); err != nil {
			return nil, err
		}
		if results[i].Sequence != nil {
			if previousSequence != nil && *results[i].Sequence < *previousSequence {
				return nil, e.newError(
					contract.ErrorCategoryBackendError,
					"OUT_OF_ORDER_STREAM_RESULT",
					fmt.Sprintf("stream result %d sequence %d is before %d", i, *results[i].Sequence, *previousSequence),
					request.ServiceID,
					false,
					nil,
				)
			}
			previousSequence = new(*results[i].Sequence)
		}
	}
	return results, nil
}

// Command invokes a registered service's effectful command interface after
// enforcing mode separation and the authority/safety gate (LP-REQ-024,
// LP-REQ-025, LP-REQ-026, LP-REQ-027).
func (e *Endpoint) Command(ctx context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	if err := contract.ValidateCommandRequest(request); err != nil {
		return contract.CommandResult{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			err.Error(),
			request.ServiceID,
			false,
			err,
		)
	}
	provider, entry, currentMode, adaptorID, err := e.commandProvider(request.ServiceID, request.Mode)
	if err != nil {
		e.auditCommandError(ctx, request, "refused", err)
		return contract.CommandResult{}, err
	}
	if request.Mode != currentMode {
		ce := e.newError(
			contract.ErrorCategoryNotSupported,
			"MODE_MISMATCH",
			fmt.Sprintf("command mode %q does not match current endpoint mode %q", request.Mode, currentMode),
			request.ServiceID,
			false,
			nil,
		)
		e.auditCommandError(ctx, request, "refused", ce)
		return contract.CommandResult{}, ce
	}
	if currentMode == contract.ModeShadow {
		ce := e.newError(
			contract.ErrorCategoryNotSupported,
			"EFFECTFUL_NOT_ALLOWED_IN_MODE",
			"shadow mode is advisory and does not allow effectful commands",
			request.ServiceID,
			false,
			nil,
		)
		e.auditCommandError(ctx, request, "refused", ce)
		return contract.CommandResult{}, ce
	}
	if request.AuthorizationRef == nil || strings.TrimSpace(*request.AuthorizationRef) == "" {
		ce := e.newError(
			contract.ErrorCategoryAuthorizationRequired,
			"AUTHORIZATION_REQUIRED",
			"effectful command requires authorization_ref",
			request.ServiceID,
			false,
			nil,
		)
		e.auditCommandError(ctx, request, "refused", ce)
		return contract.CommandResult{}, ce
	}
	if err := e.enforceCommandReadiness(ctx, entry.descriptor, request); err != nil {
		e.auditCommandError(ctx, request, "refused", err)
		return contract.CommandResult{}, err
	}
	authorizationID := *request.AuthorizationRef
	scope := ""
	if entry.descriptor.Authority.AuthorizationScope != nil {
		scope = *entry.descriptor.Authority.AuthorizationScope
	}
	constraints := slices.Clone(entry.descriptor.ConstraintsRef)
	if request.ConstraintsRef != nil {
		extra := strings.TrimSpace(*request.ConstraintsRef)
		if extra != "" && !slices.Contains(constraints, extra) {
			constraints = append(constraints, extra)
		}
	}
	authorizationRequest := contract.AuthorizationRequest{
		SchemaVersion:   entry.descriptor.SchemaVersion,
		ContractVersion: entry.descriptor.ContractVersion,
		AuthorizationID: authorizationID,
		Subject:         adaptorID,
		ServiceID:       request.ServiceID,
		ActionClass:     entry.descriptor.Effect.EffectClass,
		Scope:           scope,
		ConstraintsRef:  constraints,
		Mode:            request.Mode,
		PolicyRef:       clonePtr(entry.descriptor.Authority.PolicyRef),
		CorrelationID:   request.CorrelationID,
	}
	decision, err := e.requireAuthorization(ctx, authorizationRequest)
	if err != nil {
		e.auditCommandError(ctx, request, "refused", err)
		return contract.CommandResult{}, err
	}
	if decision.Source == contract.AuthorizationSourcePreAuthorizedLease &&
		entry.descriptor.Authority.LeaseAllowed != nil && !*entry.descriptor.Authority.LeaseAllowed {
		ce := e.newError(
			contract.ErrorCategoryAuthorizationDenied,
			"AUTHORIZATION_LEASE_NOT_ALLOWED",
			"service descriptor does not allow pre-authorized lease authorization",
			request.ServiceID,
			false,
			nil,
		)
		e.auditCommandError(ctx, request, "refused", ce)
		return contract.CommandResult{}, ce
	}
	// Evaluate descriptor + request constraint/safety-envelope hooks after
	// authorization and before dispatch. Denial, evaluator failure, or
	// incomplete reference coverage fails closed with no provider dispatch.
	if err := e.evaluateConstraints(ctx, adaptorID, entry.descriptor, request, constraints); err != nil {
		e.auditCommandError(ctx, request, "refused", err)
		return contract.CommandResult{}, err
	}
	// Re-check lifecycle, mode, service registration, the abort/override latch,
	// and command readiness immediately before dispatch so a mode transition,
	// substitution, safety hook, deadline expiry, or link/trust change that
	// raced the external authority or constraint calls cannot be bypassed.
	if err := e.verifyServiceDispatch(request.ServiceID, request.Mode, entry.generation, false); err != nil {
		e.auditCommandError(ctx, request, "refused", err)
		return contract.CommandResult{}, err
	}
	if err := e.enforceCommandReadiness(ctx, entry.descriptor, request); err != nil {
		e.auditCommandError(ctx, request, "refused", err)
		return contract.CommandResult{}, err
	}

	result, err := provider.Command(ctx, request)
	if err != nil {
		ce := e.mapBackendError(request.ServiceID, "SERVICE_COMMAND_ERROR", err)
		e.auditCommandError(ctx, request, "failed", ce)
		return contract.CommandResult{}, ce
	}
	if err := contract.ValidateCommandResult(result); err != nil {
		ce := e.newError(
			contract.ErrorCategoryBackendError,
			"INVALID_COMMAND_RESULT",
			err.Error(),
			request.ServiceID,
			false,
			err,
		)
		e.auditCommandError(ctx, request, "failed", ce)
		return contract.CommandResult{}, ce
	}
	if result.CommandID != request.CommandID || result.CorrelationID != request.CorrelationID {
		ce := e.newError(
			contract.ErrorCategoryBackendError,
			"MISMATCHED_COMMAND_RESULT",
			fmt.Sprintf("result ids (%s/%s) do not match request (%s/%s)", result.CommandID, result.CorrelationID, request.CommandID, request.CorrelationID),
			request.ServiceID,
			false,
			nil,
		)
		e.auditCommandError(ctx, request, "failed", ce)
		return contract.CommandResult{}, ce
	}
	payload := commandAuditPayload(request, result.Status, "")
	payload["authorization_id"] = decision.AuthorizationID
	payload["authorization_source"] = decision.Source
	if err := e.recordAuditEvent(ctx, contract.AuditEventTypeCommand, "info", payload); err != nil {
		return contract.CommandResult{}, err
	}
	return result, nil
}

func commandAuditPayload(request contract.CommandRequest, outcome, code string) map[string]any {
	payload := map[string]any{
		"command_id":     request.CommandID,
		"service_id":     request.ServiceID,
		"correlation_id": request.CorrelationID,
		"mode":           request.Mode,
		"outcome":        outcome,
	}
	if code != "" {
		payload["code"] = code
	}
	return payload
}

func (e *Endpoint) auditCommandError(ctx context.Context, request contract.CommandRequest, outcome string, err error) {
	_ = e.recordAuditEvent(ctx, contract.AuditEventTypeCommand, "warning", commandAuditPayload(request, outcome, structuredErrorCode(err)))
}

func structuredErrorCode(err error) string {
	if structured, ok := errors.AsType[*contract.StructuredError](err); ok && structured != nil {
		return structured.Envelope.Code
	}
	return ""
}

// Operation returns the status of a registered long-running operation
// (LP-REQ-024).
func (e *Endpoint) Operation(ctx context.Context, serviceID, operationID string) (contract.LongRunningOperation, error) {
	if strings.TrimSpace(serviceID) == "" || strings.TrimSpace(operationID) == "" {
		return contract.LongRunningOperation{}, e.malformed("service_id and operation_id must not be empty", "service_operation")
	}
	provider, err := e.providerForInterface(serviceID, contract.ServiceInterfaceLongRunning)
	if err != nil {
		return contract.LongRunningOperation{}, err
	}
	operation, err := provider.Operation(ctx, serviceID, operationID)
	if err != nil {
		return contract.LongRunningOperation{}, e.mapBackendError(serviceID, "SERVICE_OPERATION_ERROR", err)
	}
	if err := contract.ValidateLongRunningOperation(operation); err != nil {
		return contract.LongRunningOperation{}, e.newError(
			contract.ErrorCategoryBackendError,
			"INVALID_OPERATION_RESULT",
			err.Error(),
			serviceID,
			false,
			err,
		)
	}
	if operation.OperationID != operationID || operation.ServiceID != serviceID {
		return contract.LongRunningOperation{}, e.newError(
			contract.ErrorCategoryBackendError,
			"MISMATCHED_OPERATION_RESULT",
			fmt.Sprintf("operation result ids (%s/%s) do not match request (%s/%s)", operation.ServiceID, operation.OperationID, serviceID, operationID),
			serviceID,
			false,
			nil,
		)
	}
	return operation, nil
}

// Cancel requests cancellation of a registered long-running operation
// (LP-REQ-024). Cancellation is a safety action and intentionally does not
// require an authorization_ref (M5.2 decision); it remains available after
// containment/abort/override and is governed by lifecycle, mode, registration,
// and audit checks so an operator can stop an in-flight operation without an
// authority round trip.
func (e *Endpoint) Cancel(ctx context.Context, request contract.CancelRequest) (contract.LongRunningOperation, error) {
	if err := contract.ValidateCancelRequest(request); err != nil {
		return contract.LongRunningOperation{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			err.Error(),
			request.ServiceID,
			false,
			err,
		)
	}
	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		e.auditCancelError(ctx, request, "refused", err)
		return contract.LongRunningOperation{}, err
	}
	entry, err := e.serviceEntryLocked(request.ServiceID)
	if err != nil {
		e.mu.Unlock()
		e.auditCancelError(ctx, request, "refused", err)
		return contract.LongRunningOperation{}, err
	}
	if !contract.ServiceDescriptorSupportsInterface(entry.descriptor, contract.ServiceInterfaceCancel) &&
		!contract.ServiceDescriptorSupportsInterface(entry.descriptor, contract.ServiceInterfaceLongRunning) {
		e.mu.Unlock()
		err := e.unsupportedInterface(request.ServiceID, contract.ServiceInterfaceCancel, "")
		e.auditCancelError(ctx, request, "refused", err)
		return contract.LongRunningOperation{}, err
	}
	if !contract.ServiceDescriptorSupportsMode(entry.descriptor, request.Mode) {
		e.mu.Unlock()
		err := e.unsupportedMode(request.ServiceID, request.Mode)
		e.auditCancelError(ctx, request, "refused", err)
		return contract.LongRunningOperation{}, err
	}
	if e.session == nil || e.session.Mode != request.Mode {
		currentMode := ""
		if e.session != nil {
			currentMode = e.session.Mode
		}
		e.mu.Unlock()
		err := e.newError(
			contract.ErrorCategoryNotSupported,
			"MODE_MISMATCH",
			fmt.Sprintf("cancel mode %q does not match current endpoint mode %q", request.Mode, currentMode),
			request.ServiceID,
			false,
			nil,
		)
		e.auditCancelError(ctx, request, "refused", err)
		return contract.LongRunningOperation{}, err
	}
	provider := entry.provider
	generation := entry.generation
	e.mu.Unlock()

	// Cancellation remains available after abort/override/containment so an
	// operator can stop an in-flight operation; mode and registration checks
	// still apply.
	if err := e.verifyServiceDispatch(request.ServiceID, request.Mode, generation, true); err != nil {
		e.auditCancelError(ctx, request, "refused", err)
		return contract.LongRunningOperation{}, err
	}

	operation, err := provider.Cancel(ctx, request)
	if err != nil {
		ce := e.mapBackendError(request.ServiceID, "SERVICE_CANCEL_ERROR", err)
		e.auditCancelError(ctx, request, "failed", ce)
		return contract.LongRunningOperation{}, ce
	}
	if err := contract.ValidateLongRunningOperation(operation); err != nil {
		ce := e.newError(
			contract.ErrorCategoryBackendError,
			"INVALID_OPERATION_RESULT",
			err.Error(),
			request.ServiceID,
			false,
			err,
		)
		e.auditCancelError(ctx, request, "refused", ce)
		return contract.LongRunningOperation{}, ce
	}
	if operation.OperationID != request.OperationID || operation.ServiceID != request.ServiceID {
		ce := e.newError(
			contract.ErrorCategoryBackendError,
			"MISMATCHED_OPERATION_RESULT",
			fmt.Sprintf("cancel result ids (%s/%s) do not match request (%s/%s)", operation.ServiceID, operation.OperationID, request.ServiceID, request.OperationID),
			request.ServiceID,
			false,
			nil,
		)
		e.auditCancelError(ctx, request, "refused", ce)
		return contract.LongRunningOperation{}, ce
	}
	_ = e.recordAuditEvent(ctx, contract.AuditEventTypeCancel, "info", map[string]any{
		"cancel_id":      request.CancelID,
		"operation_id":   request.OperationID,
		"service_id":     request.ServiceID,
		"correlation_id": request.CorrelationID,
		"mode":           request.Mode,
		"outcome":        "cancelled",
	})
	return operation, nil
}

func (e *Endpoint) auditCancelError(ctx context.Context, request contract.CancelRequest, outcome string, err error) {
	_ = e.recordAuditEvent(ctx, contract.AuditEventTypeCancel, "warning", map[string]any{
		"cancel_id":      request.CancelID,
		"operation_id":   request.OperationID,
		"service_id":     request.ServiceID,
		"correlation_id": request.CorrelationID,
		"mode":           request.Mode,
		"outcome":        outcome,
		"code":           structuredErrorCode(err),
	})
}

func (e *Endpoint) providerForInterface(serviceID, interfaceMode string) (ports.ServiceProvider, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.requireActiveLocked(); err != nil {
		return nil, err
	}
	entry, err := e.serviceEntryLocked(serviceID)
	if err != nil {
		return nil, err
	}
	if !contract.ServiceDescriptorSupportsInterface(entry.descriptor, interfaceMode) {
		return nil, e.newError(
			contract.ErrorCategoryCapabilityUnavailable,
			"UNSUPPORTED_INTERFACE",
			fmt.Sprintf("service %q does not declare interface %q", serviceID, interfaceMode),
			serviceID,
			false,
			nil,
		)
	}
	return entry.provider, nil
}

func (e *Endpoint) commandProvider(serviceID, mode string) (ports.ServiceProvider, serviceEntry, string, string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.requireActiveLocked(); err != nil {
		return nil, serviceEntry{}, "", "", err
	}
	if e.effectfulBlocked {
		return nil, serviceEntry{}, "", "", e.effectfulBlockedError(serviceID)
	}
	entry, err := e.serviceEntryLocked(serviceID)
	if err != nil {
		return nil, serviceEntry{}, "", "", err
	}
	if !contract.ServiceDescriptorSupportsInterface(entry.descriptor, contract.ServiceInterfaceCommand) {
		return nil, serviceEntry{}, "", "", e.newError(
			contract.ErrorCategoryCapabilityUnavailable,
			"UNSUPPORTED_INTERFACE",
			fmt.Sprintf("service %q does not declare interface %q", serviceID, contract.ServiceInterfaceCommand),
			serviceID,
			false,
			nil,
		)
	}
	if !contract.ServiceDescriptorSupportsMode(entry.descriptor, mode) {
		return nil, serviceEntry{}, "", "", e.unsupportedMode(serviceID, mode)
	}
	currentMode := ""
	if e.session != nil {
		currentMode = e.session.Mode
	}
	adaptorID := ""
	if e.manifest != nil {
		adaptorID = e.manifest.AdaptorID
	}
	return entry.provider, entry, currentMode, adaptorID, nil
}

func (e *Endpoint) verifyServiceDispatch(serviceID, mode string, generation uint64, allowBlocked bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.requireActiveLocked(); err != nil {
		return err
	}
	if e.effectfulBlocked && !allowBlocked {
		return e.effectfulBlockedError(serviceID)
	}
	if e.session == nil || e.session.Mode != mode {
		currentMode := ""
		if e.session != nil {
			currentMode = e.session.Mode
		}
		return e.newError(
			contract.ErrorCategoryNotSupported,
			"MODE_MISMATCH",
			fmt.Sprintf("request mode %q does not match current endpoint mode %q", mode, currentMode),
			serviceID,
			false,
			nil,
		)
	}
	current, ok := e.services[serviceID]
	if !ok || current.generation != generation {
		return e.newError(
			contract.ErrorCategoryCapabilityUnavailable,
			"SERVICE_CHANGED",
			fmt.Sprintf("service %q changed or was deregistered before dispatch", serviceID),
			serviceID,
			false,
			nil,
		)
	}
	return nil
}

func (e *Endpoint) validateInterfaceResult(request contract.ServiceInterfaceRequest, result contract.ServiceInterfaceResult) error {
	if err := contract.ValidateServiceInterfaceResult(result); err != nil {
		return e.newError(
			contract.ErrorCategoryBackendError,
			"INVALID_SERVICE_RESULT",
			err.Error(),
			request.ServiceID,
			false,
			err,
		)
	}
	if result.RequestID != request.RequestID ||
		result.ServiceID != request.ServiceID ||
		result.Interface != request.Interface ||
		result.CorrelationID != request.CorrelationID {
		return e.newError(
			contract.ErrorCategoryBackendError,
			"MISMATCHED_SERVICE_RESULT",
			fmt.Sprintf("result ids (%s/%s/%s/%s) do not match request (%s/%s/%s/%s)",
				result.RequestID, result.ServiceID, result.Interface, result.CorrelationID,
				request.RequestID, request.ServiceID, request.Interface, request.CorrelationID),
			request.ServiceID,
			false,
			nil,
		)
	}
	if result.Visibility == contract.VisibilityEvaluator {
		return e.newError(
			contract.ErrorCategoryNotSupported,
			"EVALUATOR_ONLY_RESULT",
			"evaluator-only service results must not be exposed through agent-visible service read interfaces",
			request.ServiceID,
			false,
			nil,
		)
	}
	return nil
}

func (e *Endpoint) serviceEntryLocked(serviceID string) (serviceEntry, error) {
	entry, ok := e.services[serviceID]
	if !ok {
		return serviceEntry{}, e.newError(
			contract.ErrorCategoryCapabilityUnavailable,
			"SERVICE_NOT_FOUND",
			fmt.Sprintf("service %q is not registered", serviceID),
			serviceID,
			false,
			nil,
		)
	}
	return entry, nil
}

func (e *Endpoint) unsupportedInterface(serviceID, expected, got string) *contract.StructuredError {
	message := fmt.Sprintf("service %q does not support requested interface %q", serviceID, expected)
	if got != "" {
		message = fmt.Sprintf("service %q does not support interface %q on this port", serviceID, got)
	}
	return e.newError(
		contract.ErrorCategoryCapabilityUnavailable,
		"UNSUPPORTED_INTERFACE",
		message,
		serviceID,
		false,
		nil,
	)
}

func (e *Endpoint) unsupportedMode(serviceID, mode string) *contract.StructuredError {
	return e.newError(
		contract.ErrorCategoryCapabilityUnavailable,
		"UNSUPPORTED_MODE",
		fmt.Sprintf("service %q does not support mode %q", serviceID, mode),
		serviceID,
		false,
		nil,
	)
}

func cloneServiceDescriptor(d contract.ServiceDescriptor) contract.ServiceDescriptor {
	d.Interfaces = slices.Clone(d.Interfaces)
	d.SupportedModes = slices.Clone(d.SupportedModes)
	d.ConstraintsRef = slices.Clone(d.ConstraintsRef)
	d.Limitations = slices.Clone(d.Limitations)
	d.Effect.SideEffects = slices.Clone(d.Effect.SideEffects)
	d.Failure.FailureModes = slices.Clone(d.Failure.FailureModes)
	d.Telemetry.Events = slices.Clone(d.Telemetry.Events)
	d.Telemetry.Visibility = slices.Clone(d.Telemetry.Visibility)

	d.Authority.AuthorizationScope = clonePtr(d.Authority.AuthorizationScope)
	d.Authority.PolicyRef = clonePtr(d.Authority.PolicyRef)
	d.Authority.HumanOverride = clonePtr(d.Authority.HumanOverride)
	d.Authority.LeaseAllowed = clonePtr(d.Authority.LeaseAllowed)
	d.Compatibility.MaxContractVersion = clonePtr(d.Compatibility.MaxContractVersion)
	if d.Deprecation != nil {
		deprecation := *d.Deprecation
		deprecation.RemovalContractVersion = clonePtr(deprecation.RemovalContractVersion)
		deprecation.ReplacementServiceID = clonePtr(deprecation.ReplacementServiceID)
		d.Deprecation = &deprecation
	}
	d.Failure.Abort = clonePtr(d.Failure.Abort)
	d.Failure.DegradedMode = clonePtr(d.Failure.DegradedMode)
	d.Failure.Fallback = clonePtr(d.Failure.Fallback)
	d.Link.DelayTolerance = clonePtr(d.Link.DelayTolerance)
	d.Link.StoreForward = clonePtr(d.Link.StoreForward)
	d.Resources.BudgetRef = clonePtr(d.Resources.BudgetRef)
	d.Resources.Cost = cloneAnyMap(d.Resources.Cost)
	d.SchemaRefs.Input = clonePtr(d.SchemaRefs.Input)
	d.SchemaRefs.Observation = clonePtr(d.SchemaRefs.Observation)
	d.SchemaRefs.Output = clonePtr(d.SchemaRefs.Output)
	d.Semantics.CompletionEvidenceRef = clonePtr(d.Semantics.CompletionEvidenceRef)
	d.Semantics.PostconditionsRef = clonePtr(d.Semantics.PostconditionsRef)
	d.Semantics.PreconditionsRef = clonePtr(d.Semantics.PreconditionsRef)
	d.Telemetry.Provenance = clonePtr(d.Telemetry.Provenance)
	d.Telemetry.Replay = clonePtr(d.Telemetry.Replay)
	d.Timing.Deadline = clonePtr(d.Timing.Deadline)
	d.Timing.Freshness = clonePtr(d.Timing.Freshness)
	d.Timing.LatencyBudget = clonePtr(d.Timing.LatencyBudget)
	d.Timing.Timebase = clonePtr(d.Timing.Timebase)
	d.Timing.ValidityWindow = clonePtr(d.Timing.ValidityWindow)
	d.Trust.AttestationRef = clonePtr(d.Trust.AttestationRef)
	d.Trust.RevocationHandling = clonePtr(d.Trust.RevocationHandling)
	return d
}
