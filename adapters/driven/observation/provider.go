package observation

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// Config configures a generic observation provider. Query, Observe, and
// Stream callbacks return payload data; the provider attaches contract
// metadata, sequence numbers, provenance, and structured errors.
type Config struct {
	Query   func(ctx context.Context, request contract.ServiceInterfaceRequest) (map[string]any, error)
	Observe func(ctx context.Context, request contract.ServiceInterfaceRequest) (map[string]any, error)
	Stream  func(ctx context.Context, request contract.ServiceInterfaceRequest) ([]map[string]any, error)
	Now     func() time.Time
	Source  string
	Version string
}

// Provider adapts observation callbacks to ports.ServiceProvider.
type Provider struct {
	query    func(ctx context.Context, request contract.ServiceInterfaceRequest) (map[string]any, error)
	observe  func(ctx context.Context, request contract.ServiceInterfaceRequest) (map[string]any, error)
	stream   func(ctx context.Context, request contract.ServiceInterfaceRequest) ([]map[string]any, error)
	now      func() time.Time
	source   string
	version  string
	errorSeq atomic.Uint64
}

var _ ports.ServiceProvider = (*Provider)(nil)

// New constructs an observation provider. At least one read callbacks must be
// configured; unsupported interfaces fail explicitly when called.
func New(config Config) (*Provider, error) {
	if config.Query == nil && config.Observe == nil && config.Stream == nil {
		return nil, errors.New("observation: at least one of query, observe, or stream callbacks is required")
	}
	now := config.Now
	if now == nil {
		now = time.Now
	}
	source := config.Source
	if source == "" {
		source = "observation-adapter"
	}
	version := config.Version
	if version == "" {
		version = "1.0.0"
	}
	return &Provider{
		query:   config.Query,
		observe: config.Observe,
		stream:  config.Stream,
		now:     func() time.Time { return now().UTC() },
		source:  source,
		version: version,
	}, nil
}

// Query invokes the configured query callback.
func (p *Provider) Query(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	if err := contract.ValidateServiceInterfaceRequest(request); err != nil {
		return contract.ServiceInterfaceResult{}, p.newError(contract.ErrorCategoryMalformedInput, "MALFORMED_INPUT", err.Error(), request.ServiceID, false, err)
	}
	if p.query == nil {
		return contract.ServiceInterfaceResult{}, p.unsupported(request.ServiceID, contract.ServiceInterfaceQuery)
	}
	payload, err := p.query(ctx, request)
	if err != nil {
		return contract.ServiceInterfaceResult{}, p.mapBackendError(request.ServiceID, "OBSERVATION_QUERY_ERROR", err)
	}
	return p.interfaceResult(request, payload)
}

// Observe invokes the configured observe/subscribe callback.
func (p *Provider) Observe(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	if err := contract.ValidateServiceInterfaceRequest(request); err != nil {
		return contract.ServiceInterfaceResult{}, p.newError(contract.ErrorCategoryMalformedInput, "MALFORMED_INPUT", err.Error(), request.ServiceID, false, err)
	}
	if p.observe == nil {
		return contract.ServiceInterfaceResult{}, p.unsupported(request.ServiceID, contract.ServiceInterfaceObserve)
	}
	payload, err := p.observe(ctx, request)
	if err != nil {
		return contract.ServiceInterfaceResult{}, p.mapBackendError(request.ServiceID, "OBSERVATION_OBSERVE_ERROR", err)
	}
	return p.interfaceResult(request, payload)
}

// Stream invokes the configured stream/event callback and assigns ordered
// sequence numbers to frames.
func (p *Provider) Stream(ctx context.Context, request contract.ServiceInterfaceRequest) ([]contract.ServiceInterfaceResult, error) {
	if err := contract.ValidateServiceInterfaceRequest(request); err != nil {
		return nil, p.newError(contract.ErrorCategoryMalformedInput, "MALFORMED_INPUT", err.Error(), request.ServiceID, false, err)
	}
	if p.stream == nil {
		return nil, p.unsupported(request.ServiceID, contract.ServiceInterfaceStream)
	}
	frames, err := p.stream(ctx, request)
	if err != nil {
		return nil, p.mapBackendError(request.ServiceID, "OBSERVATION_STREAM_ERROR", err)
	}
	results := make([]contract.ServiceInterfaceResult, len(frames))
	for i := range frames {
		result := p.newInterfaceResult(request, frames[i])
		result.Sequence = new(int64(i + 1))
		if resultErr := contract.ValidateServiceInterfaceResult(result); resultErr != nil {
			return nil, p.newError(contract.ErrorCategoryBackendError, "INVALID_OBSERVATION_RESULT", resultErr.Error(), request.ServiceID, false, resultErr)
		}
		results[i] = result
	}
	return results, nil
}

// Command is not supported by read-only observation providers.
func (p *Provider) Command(_ context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	return contract.CommandResult{}, p.unsupported(request.ServiceID, contract.ServiceInterfaceCommand)
}

// Operation is not supported by read-only observation providers.
func (p *Provider) Operation(_ context.Context, serviceID, _ string) (contract.LongRunningOperation, error) {
	return contract.LongRunningOperation{}, p.unsupported(serviceID, contract.ServiceInterfaceLongRunning)
}

// Cancel is not supported by read-only observation providers.
func (p *Provider) Cancel(_ context.Context, request contract.CancelRequest) (contract.LongRunningOperation, error) {
	return contract.LongRunningOperation{}, p.unsupported(request.ServiceID, contract.ServiceInterfaceCancel)
}

func (p *Provider) interfaceResult(request contract.ServiceInterfaceRequest, payload map[string]any) (contract.ServiceInterfaceResult, error) {
	result := p.newInterfaceResult(request, payload)
	if err := contract.ValidateServiceInterfaceResult(result); err != nil {
		return contract.ServiceInterfaceResult{}, p.newError(contract.ErrorCategoryBackendError, "INVALID_OBSERVATION_RESULT", err.Error(), request.ServiceID, false, err)
	}
	return result, nil
}

func (p *Provider) newInterfaceResult(request contract.ServiceInterfaceRequest, payload map[string]any) contract.ServiceInterfaceResult {
	schemaVersion := request.SchemaVersion
	if schemaVersion == "" {
		schemaVersion = contract.DefaultSchemaVersion
	}
	contractVersion := request.ContractVersion
	if contractVersion == "" {
		contractVersion = contract.DefaultContractVersion
	}
	return contract.ServiceInterfaceResult{
		SchemaVersion:   schemaVersion,
		ContractVersion: contractVersion,
		RequestID:       request.RequestID,
		ServiceID:       request.ServiceID,
		Interface:       request.Interface,
		CorrelationID:   request.CorrelationID,
		Status:          contract.OperationStatusSucceeded,
		Payload:         clonePayload(payload),
		Visibility:      contract.VisibilityAgent,
		Provenance:      contract.ServiceInterfaceResultProvenance{Source: p.source, Version: new(p.version)},
		Timestamp:       p.now().Format(time.RFC3339),
	}
}

func clonePayload(payload map[string]any) map[string]any {
	if payload == nil {
		return map[string]any{}
	}
	cloned := make(map[string]any, len(payload))
	for key, value := range payload {
		cloned[key] = cloneAnyValue(value)
	}
	return cloned
}

func cloneAnyValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return clonePayload(typed)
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

func (p *Provider) unsupported(serviceID, interfaceMode string) *contract.StructuredError {
	return p.newError(
		contract.ErrorCategoryNotSupported,
		"UNSUPPORTED_OBSERVATION_INTERFACE",
		fmt.Sprintf("observation provider does not support %s", interfaceMode),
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
		ErrorID:         fmt.Sprintf("observation-err-%d", p.errorSeq.Add(1)),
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
