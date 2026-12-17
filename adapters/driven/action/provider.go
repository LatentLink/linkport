package action

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

const categoryOperationNotFound = "operation_not_found"

// DefaultMaxOperations is the default bound on retained in-memory operation
// records.
const DefaultMaxOperations = 1024

// Outcome is the provider result of executing an effectful command. A non-empty
// OperationID starts a long-running operation tracked by the adapter; otherwise
// the command completes immediately with CompletionEvidence.
type Outcome struct {
	OperationID        string
	CompletionEvidence map[string]any
}

// Executor executes one effectful command behind the adapter boundary.
type Executor interface {
	Execute(ctx context.Context, request contract.CommandRequest) (Outcome, error)
}

// ExecutorFunc adapts a function to Executor.
type ExecutorFunc func(ctx context.Context, request contract.CommandRequest) (Outcome, error)

// Execute invokes f.
func (f ExecutorFunc) Execute(ctx context.Context, request contract.CommandRequest) (Outcome, error) {
	return f(ctx, request)
}

// Config configures a generic action/effector provider.
type Config struct {
	Executor Executor
	Cancel   func(ctx context.Context, request contract.CancelRequest) error
	Now      func() time.Time
	Source   string
	Version  string
	// MaxOperations bounds retained operation records; values <= 0 use
	// DefaultMaxOperations.
	MaxOperations int
}

type operationRecord struct {
	operationID         string
	serviceID           string
	schemaVersion       string
	contractVersion     string
	status              string
	progress            *float64
	deadline            string
	cancellationAllowed bool
	terminalResult      map[string]any
	fallback            *string
	auditRef            *string
}

// Provider adapts an Executor to ports.ServiceProvider with in-memory
// long-running operation tracking.
type Provider struct {
	executor      Executor
	cancel        func(ctx context.Context, request contract.CancelRequest) error
	now           func() time.Time
	source        string
	version       string
	maxOperations int
	errorSeq      atomic.Uint64

	mu             sync.Mutex
	operations     map[string]operationRecord
	operationOrder []string
}

var _ ports.ServiceProvider = (*Provider)(nil)

// New constructs an action provider. An Executor is required.
func New(config Config) (*Provider, error) {
	if isNilExecutor(config.Executor) {
		return nil, errors.New("action: executor is required")
	}
	now := config.Now
	if now == nil {
		now = time.Now
	}
	source := config.Source
	if source == "" {
		source = "action-adapter"
	}
	version := config.Version
	if version == "" {
		version = "1.0.0"
	}
	maxOperations := config.MaxOperations
	if maxOperations <= 0 {
		maxOperations = DefaultMaxOperations
	}
	return &Provider{
		executor:      config.Executor,
		cancel:        config.Cancel,
		now:           func() time.Time { return now().UTC() },
		source:        source,
		version:       version,
		maxOperations: maxOperations,
		operations:    make(map[string]operationRecord),
	}, nil
}

// Query is not supported by action providers.
func (p *Provider) Query(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	return contract.ServiceInterfaceResult{}, p.unsupported(request.ServiceID, contract.ServiceInterfaceQuery)
}

// Observe is not supported by action providers.
func (p *Provider) Observe(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	return contract.ServiceInterfaceResult{}, p.unsupported(request.ServiceID, contract.ServiceInterfaceObserve)
}

// Stream is not supported by action providers.
func (p *Provider) Stream(_ context.Context, request contract.ServiceInterfaceRequest) ([]contract.ServiceInterfaceResult, error) {
	return nil, p.unsupported(request.ServiceID, contract.ServiceInterfaceStream)
}

// Command validates the request, invokes the executor, and returns a succeeded
// result or an accepted long-running operation.
func (p *Provider) Command(ctx context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	if err := contract.ValidateCommandRequest(request); err != nil {
		return contract.CommandResult{}, p.newError(contract.ErrorCategoryMalformedInput, "MALFORMED_INPUT", err.Error(), request.ServiceID, false, err)
	}
	outcome, err := p.executor.Execute(ctx, request)
	if err != nil {
		return contract.CommandResult{}, p.mapBackendError(request.ServiceID, "ACTION_EXECUTE_ERROR", err)
	}
	schemaVersion := request.SchemaVersion
	if schemaVersion == "" {
		schemaVersion = contract.DefaultSchemaVersion
	}
	contractVersion := request.ContractVersion
	if contractVersion == "" {
		contractVersion = contract.DefaultContractVersion
	}
	result := contract.CommandResult{
		SchemaVersion:      schemaVersion,
		ContractVersion:    contractVersion,
		CommandID:          request.CommandID,
		CorrelationID:      request.CorrelationID,
		Status:             contract.OperationStatusSucceeded,
		CompletionEvidence: cloneMap(outcome.CompletionEvidence),
		Provenance:         contract.CommandResultProvenance{Source: p.source, Version: new(p.version)},
		Timestamp:          p.now().Format(time.RFC3339),
	}
	if strings.TrimSpace(outcome.OperationID) != "" {
		operationID := strings.TrimSpace(outcome.OperationID)
		key := operationKey(request.ServiceID, operationID)
		p.mu.Lock()
		if _, exists := p.operations[key]; exists {
			p.mu.Unlock()
			return contract.CommandResult{}, p.newError(
				contract.ErrorCategoryBackendError,
				"DUPLICATE_OPERATION_ID",
				fmt.Sprintf("operation %q for service %q is already tracked", operationID, request.ServiceID),
				request.ServiceID,
				false,
				nil,
			)
		}
		if len(p.operationOrder) >= p.maxOperations {
			evicted := false
			for i, oldKey := range p.operationOrder {
				if isTerminalOperationStatus(p.operations[oldKey].status) {
					delete(p.operations, oldKey)
					p.operationOrder = slices.Delete(p.operationOrder, i, i+1)
					evicted = true
					break
				}
			}
			if !evicted {
				p.mu.Unlock()
				return contract.CommandResult{}, p.newError(
					contract.ErrorCategoryBackendError,
					"OPERATION_RETENTION_FULL",
					fmt.Sprintf("operation retention is full of in-flight operations for service %q", request.ServiceID),
					request.ServiceID,
					false,
					nil,
				)
			}
		}
		p.operations[key] = operationRecord{
			operationID:         operationID,
			serviceID:           request.ServiceID,
			schemaVersion:       schemaVersion,
			contractVersion:     contractVersion,
			status:              contract.OperationStatusAccepted,
			progress:            new(0.0),
			deadline:            request.Deadline,
			cancellationAllowed: true,
		}
		p.operationOrder = append(p.operationOrder, key)
		p.mu.Unlock()
		result.Status = contract.OperationStatusAccepted
		result.OperationID = new(operationID)
	} else if len(result.CompletionEvidence) == 0 {
		result.CompletionEvidence = map[string]any{"completed": true}
	}
	if err := contract.ValidateCommandResult(result); err != nil {
		return contract.CommandResult{}, p.newError(contract.ErrorCategoryBackendError, "INVALID_ACTION_RESULT", err.Error(), request.ServiceID, false, err)
	}
	return result, nil
}

// Operation returns the tracked long-running operation state, marking expired
// in-flight operations failed when the deadline has passed.
func (p *Provider) Operation(_ context.Context, serviceID, operationID string) (contract.LongRunningOperation, error) {
	key := operationKey(serviceID, operationID)
	p.mu.Lock()
	record, ok := p.operations[key]
	if !ok {
		p.mu.Unlock()
		return contract.LongRunningOperation{}, p.notFound(serviceID, operationID)
	}
	if (record.status == contract.OperationStatusAccepted || record.status == contract.OperationStatusRunning) &&
		deadlinePassed(record.deadline, p.now()) {
		record.status = contract.OperationStatusFailed
		record.progress = nil
		record.cancellationAllowed = false
		record.terminalResult = map[string]any{"outcome": contract.OperationStatusFailed, "reason": "deadline_exceeded"}
		p.operations[key] = record
	}
	p.mu.Unlock()
	return p.longRunningOperation(record)
}

// CompleteOperation transitions a tracked operation to a terminal status with
// result evidence.
func (p *Provider) CompleteOperation(serviceID, operationID, status string, terminalResult map[string]any) (contract.LongRunningOperation, error) {
	switch status {
	case contract.OperationStatusSucceeded, contract.OperationStatusFailed, contract.OperationStatusCancelled, contract.OperationStatusRefused:
	default:
		return contract.LongRunningOperation{}, p.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			fmt.Sprintf("terminal operation status %q is not valid", status),
			serviceID,
			false,
			nil,
		)
	}
	key := operationKey(serviceID, operationID)
	p.mu.Lock()
	record, ok := p.operations[key]
	if !ok {
		p.mu.Unlock()
		return contract.LongRunningOperation{}, p.notFound(serviceID, operationID)
	}
	record.status = status
	record.progress = nil
	record.cancellationAllowed = false
	record.terminalResult = cloneMap(terminalResult)
	if record.terminalResult == nil {
		record.terminalResult = map[string]any{"outcome": status}
	}
	p.operations[key] = record
	p.mu.Unlock()
	return p.longRunningOperation(record)
}

// Cancel invokes the optional cancel hook once and marks the tracked operation
// cancelled with terminal evidence. Repeated cancel requests return the
// existing operation without re-invoking the hook.
func (p *Provider) Cancel(ctx context.Context, request contract.CancelRequest) (contract.LongRunningOperation, error) {
	if err := contract.ValidateCancelRequest(request); err != nil {
		return contract.LongRunningOperation{}, p.newError(contract.ErrorCategoryMalformedInput, "MALFORMED_INPUT", err.Error(), request.ServiceID, false, err)
	}
	key := operationKey(request.ServiceID, request.OperationID)
	p.mu.Lock()
	defer p.mu.Unlock()
	record, ok := p.operations[key]
	if !ok {
		return contract.LongRunningOperation{}, p.notFound(request.ServiceID, request.OperationID)
	}
	if record.status == contract.OperationStatusCancelled || !record.cancellationAllowed {
		return p.longRunningOperation(record)
	}
	if p.cancel != nil {
		if err := p.cancel(ctx, request); err != nil {
			return contract.LongRunningOperation{}, p.mapBackendError(request.ServiceID, "ACTION_CANCEL_ERROR", err)
		}
	}
	record.status = contract.OperationStatusCancelled
	record.progress = nil
	record.cancellationAllowed = false
	record.terminalResult = map[string]any{"cancelled": true, "reason": request.Reason}
	p.operations[key] = record
	return p.longRunningOperation(record)
}

func (p *Provider) notFound(serviceID, operationID string) *contract.StructuredError {
	return p.newError(
		categoryOperationNotFound,
		"OPERATION_NOT_FOUND",
		fmt.Sprintf("operation %q for service %q is not tracked", operationID, serviceID),
		serviceID,
		false,
		nil,
	)
}

func deadlinePassed(deadline string, now time.Time) bool {
	parsed, err := time.Parse(time.RFC3339, deadline)
	return err == nil && !now.Before(parsed)
}

func (p *Provider) longRunningOperation(record operationRecord) (contract.LongRunningOperation, error) {
	schemaVersion := record.schemaVersion
	if schemaVersion == "" {
		schemaVersion = contract.DefaultSchemaVersion
	}
	contractVersion := record.contractVersion
	if contractVersion == "" {
		contractVersion = contract.DefaultContractVersion
	}
	operation := contract.LongRunningOperation{
		SchemaVersion:       schemaVersion,
		ContractVersion:     contractVersion,
		OperationID:         record.operationID,
		ServiceID:           record.serviceID,
		Status:              record.status,
		Progress:            clonePtr(record.progress),
		CancellationAllowed: record.cancellationAllowed,
		Deadline:            record.deadline,
		TerminalResult:      cloneMap(record.terminalResult),
		Fallback:            clonePtr(record.fallback),
		AuditRef:            clonePtr(record.auditRef),
	}
	if err := contract.ValidateLongRunningOperation(operation); err != nil {
		return contract.LongRunningOperation{}, p.newError(contract.ErrorCategoryBackendError, "INVALID_OPERATION_RESULT", err.Error(), record.serviceID, false, err)
	}
	return operation, nil
}

func operationKey(serviceID, operationID string) string {
	return serviceID + "\x00" + operationID
}

func isTerminalOperationStatus(status string) bool {
	switch status {
	case contract.OperationStatusSucceeded, contract.OperationStatusFailed, contract.OperationStatusCancelled, contract.OperationStatusRefused:
		return true
	default:
		return false
	}
}

func cloneMap(value map[string]any) map[string]any {
	if value == nil {
		return nil
	}
	cloned := make(map[string]any, len(value))
	for key, nested := range value {
		cloned[key] = cloneAnyValue(nested)
	}
	return cloned
}

func cloneAnyValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return cloneMap(typed)
	case []any:
		cloned := make([]any, len(typed))
		for i, nested := range typed {
			cloned[i] = cloneAnyValue(nested)
		}
		return cloned
	case []string:
		return slices.Clone(typed)
	default:
		return typed
	}
}

func clonePtr[T any](value *T) *T {
	if value == nil {
		return nil
	}
	return new(*value)
}

func isNilExecutor(executor Executor) bool {
	if executor == nil {
		return true
	}
	value := reflect.ValueOf(executor)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func (p *Provider) unsupported(serviceID, interfaceMode string) *contract.StructuredError {
	return p.newError(
		contract.ErrorCategoryNotSupported,
		"UNSUPPORTED_ACTION_INTERFACE",
		fmt.Sprintf("action provider does not support %s", interfaceMode),
		serviceID,
		false,
		nil,
	)
}

func (p *Provider) mapBackendError(serviceID, code string, err error) *contract.StructuredError {
	if structured, ok := errors.AsType[*contract.StructuredError](err); ok && structured != nil {
		return structured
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
	return p.newError(category, code, err.Error(), serviceID, retryable, err)
}

func (p *Provider) newError(category, code, message, serviceID string, retryable bool, cause error) *contract.StructuredError {
	details := map[string]any{}
	if cause != nil {
		details["cause"] = cause.Error()
	}
	envelope := contract.ErrorEnvelope{
		ErrorID:         fmt.Sprintf("action-err-%d", p.errorSeq.Add(1)),
		Code:            code,
		Category:        category,
		Message:         message,
		Retryable:       retryable,
		Details:         details,
		Timestamp:       p.now().Format(time.RFC3339),
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
	if serviceID != "" {
		envelope.Capability = new(serviceID)
	}
	return contract.NewStructuredError(envelope, cause)
}
