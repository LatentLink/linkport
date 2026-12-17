package production

import (
	"context"
	"maps"
	"strings"
	"sync"
	"time"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/contract"
)

type productionServiceProvider struct {
	descriptor          contract.ServiceDescriptor
	clock               harnessports.Clock
	evaluatorVisibility bool

	mu           sync.Mutex
	commandCalls int
	queryCalls   int
}

var _ harnessports.ServiceProvider = (*productionServiceProvider)(nil)

func newProductionServiceProvider(descriptor contract.ServiceDescriptor, clock harnessports.Clock) *productionServiceProvider {
	return &productionServiceProvider{descriptor: descriptor, clock: clock}
}

func (p *productionServiceProvider) Query(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	p.mu.Lock()
	p.queryCalls++
	p.mu.Unlock()
	return p.interfaceResult(request, map[string]any{"production": true, "service_id": p.descriptor.ServiceID}), nil
}

func (p *productionServiceProvider) QueryCalls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.queryCalls
}

func (p *productionServiceProvider) Observe(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	return p.interfaceResult(request, map[string]any{"observed": true, "production": true}), nil
}

func (p *productionServiceProvider) Stream(_ context.Context, request contract.ServiceInterfaceRequest) ([]contract.ServiceInterfaceResult, error) {
	first := p.interfaceResult(request, map[string]any{"frame": 1, "production": true})
	first.Sequence = new(int64(1))
	second := p.interfaceResult(request, map[string]any{"frame": 2, "production": true})
	second.Sequence = new(int64(2))
	return []contract.ServiceInterfaceResult{first, second}, nil
}

func (p *productionServiceProvider) Command(_ context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	p.mu.Lock()
	p.commandCalls++
	p.mu.Unlock()
	status := contract.OperationStatusSucceeded
	var operationID *string
	if contract.ServiceDescriptorSupportsInterface(p.descriptor, contract.ServiceInterfaceLongRunning) {
		status = contract.OperationStatusAccepted
		operationID = new("production-op-" + checkName(p.descriptor.ServiceID))
	}
	return contract.CommandResult{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		CommandID:          request.CommandID,
		OperationID:        operationID,
		CorrelationID:      request.CorrelationID,
		Status:             status,
		CompletionEvidence: map[string]any{"production": true},
		Provenance:         contract.CommandResultProvenance{Source: "production-mock:" + p.descriptor.ServiceID, Version: new("1.0.0")},
		Timestamp:          p.timestamp(),
	}, nil
}

func (p *productionServiceProvider) CommandCalls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.commandCalls
}

func (p *productionServiceProvider) Operation(_ context.Context, serviceID, operationID string) (contract.LongRunningOperation, error) {
	return contract.LongRunningOperation{
		SchemaVersion:       contract.DefaultSchemaVersion,
		ContractVersion:     contract.DefaultContractVersion,
		OperationID:         operationID,
		ServiceID:           serviceID,
		Status:              contract.OperationStatusRunning,
		Progress:            new(0.5),
		CancellationAllowed: true,
		Deadline:            p.deadline(),
	}, nil
}

func (p *productionServiceProvider) Cancel(_ context.Context, request contract.CancelRequest) (contract.LongRunningOperation, error) {
	return contract.LongRunningOperation{
		SchemaVersion:       contract.DefaultSchemaVersion,
		ContractVersion:     contract.DefaultContractVersion,
		OperationID:         request.OperationID,
		ServiceID:           request.ServiceID,
		Status:              contract.OperationStatusCancelled,
		CancellationAllowed: false,
		Deadline:            p.deadline(),
		TerminalResult:      map[string]any{"cancelled": true, "production": true},
	}, nil
}

func (p *productionServiceProvider) interfaceResult(request contract.ServiceInterfaceRequest, payload map[string]any) contract.ServiceInterfaceResult {
	visibility := contract.VisibilityAgent
	if p.evaluatorVisibility {
		visibility = contract.VisibilityEvaluator
	}
	return contract.ServiceInterfaceResult{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       request.RequestID,
		ServiceID:       request.ServiceID,
		Interface:       request.Interface,
		CorrelationID:   request.CorrelationID,
		Status:          contract.OperationStatusSucceeded,
		Payload:         cloneMap(payload),
		Visibility:      visibility,
		Provenance:      contract.ServiceInterfaceResultProvenance{Source: "production-mock:" + p.descriptor.ServiceID, Version: new("1.0.0")},
		Timestamp:       p.timestamp(),
	}
}

func (p *productionServiceProvider) nowTime() time.Time {
	if p.clock != nil {
		return p.clock.Now().UTC()
	}
	return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
}

func (p *productionServiceProvider) timestamp() string {
	return p.nowTime().Format(time.RFC3339)
}

func (p *productionServiceProvider) deadline() string {
	return p.nowTime().Add(5 * time.Minute).Format(time.RFC3339)
}

func cloneMap(value map[string]any) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	return maps.Clone(value)
}

func checkName(value string) string {
	var builder strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			builder.WriteRune(r)
		default:
			builder.WriteByte('_')
		}
	}
	return builder.String()
}
