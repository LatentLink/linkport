package domain

import (
	"context"
	"maps"
	"sync"
	"time"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/domainprofiles"
)

type mockServiceProvider struct {
	descriptor contract.ServiceDescriptor
	mock       domainprofiles.MockService
	clock      harnessports.Clock

	mu           sync.Mutex
	commandCalls int
}

var _ harnessports.ServiceProvider = (*mockServiceProvider)(nil)

func newMockServiceProvider(descriptor contract.ServiceDescriptor, mock domainprofiles.MockService, clock harnessports.Clock) *mockServiceProvider {
	return &mockServiceProvider{descriptor: descriptor, mock: mock, clock: clock}
}

func (p *mockServiceProvider) Query(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	return p.interfaceResult(request, payloadOr(p.mock.QueryPayload, map[string]any{"domain": p.descriptor.DomainProfile, "service_id": p.descriptor.ServiceID})), nil
}

func (p *mockServiceProvider) Observe(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	return p.interfaceResult(request, payloadOr(p.mock.ObservePayload, map[string]any{"observed": true, "domain": p.descriptor.DomainProfile})), nil
}

func (p *mockServiceProvider) Stream(_ context.Context, request contract.ServiceInterfaceRequest) ([]contract.ServiceInterfaceResult, error) {
	frames := p.mock.StreamFrames
	if len(frames) == 0 {
		frames = []map[string]any{{"frame": 1, "domain": p.descriptor.DomainProfile}}
	}
	results := make([]contract.ServiceInterfaceResult, len(frames))
	for i := range frames {
		result := p.interfaceResult(request, payloadOr(frames[i], map[string]any{"frame": i + 1}))
		result.Sequence = new(int64(i + 1))
		results[i] = result
	}
	return results, nil
}

func (p *mockServiceProvider) Command(_ context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	p.mu.Lock()
	p.commandCalls++
	p.mu.Unlock()
	evidence := p.mock.CommandEvidence
	if evidence == nil {
		evidence = map[string]any{"domain": p.descriptor.DomainProfile, "completed": true}
	}
	status := contract.OperationStatusSucceeded
	var operationID *string
	if contract.ServiceDescriptorSupportsInterface(p.descriptor, contract.ServiceInterfaceLongRunning) {
		status = contract.OperationStatusAccepted
		operationID = new("domain-op-" + safeCheckName(p.descriptor.ServiceID))
	}
	return contract.CommandResult{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		CommandID:          request.CommandID,
		OperationID:        operationID,
		CorrelationID:      request.CorrelationID,
		Status:             status,
		CompletionEvidence: cloneMap(evidence),
		Provenance: contract.CommandResultProvenance{
			Source:  "domain-mock:" + p.descriptor.ServiceID,
			Version: new("1.0.0"),
		},
		Timestamp: p.timestamp(),
	}, nil
}

// CommandCalls returns the number of command invocations received.
func (p *mockServiceProvider) CommandCalls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.commandCalls
}

func (p *mockServiceProvider) Operation(_ context.Context, serviceID, operationID string) (contract.LongRunningOperation, error) {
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

func (p *mockServiceProvider) Cancel(_ context.Context, request contract.CancelRequest) (contract.LongRunningOperation, error) {
	terminal := p.mock.OperationTerminalResult
	if terminal == nil {
		terminal = map[string]any{"cancelled": true, "domain": p.descriptor.DomainProfile}
	}
	return contract.LongRunningOperation{
		SchemaVersion:       contract.DefaultSchemaVersion,
		ContractVersion:     contract.DefaultContractVersion,
		OperationID:         request.OperationID,
		ServiceID:           request.ServiceID,
		Status:              contract.OperationStatusCancelled,
		CancellationAllowed: false,
		Deadline:            p.deadline(),
		TerminalResult:      cloneMap(terminal),
	}, nil
}

func (p *mockServiceProvider) interfaceResult(request contract.ServiceInterfaceRequest, payload map[string]any) contract.ServiceInterfaceResult {
	return contract.ServiceInterfaceResult{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       request.RequestID,
		ServiceID:       request.ServiceID,
		Interface:       request.Interface,
		CorrelationID:   request.CorrelationID,
		Status:          contract.OperationStatusSucceeded,
		Payload:         cloneMap(payload),
		Visibility:      contract.VisibilityAgent,
		Provenance: contract.ServiceInterfaceResultProvenance{
			Source:  "domain-mock:" + p.descriptor.ServiceID,
			Version: new("1.0.0"),
		},
		Timestamp: p.timestamp(),
	}
}

func (p *mockServiceProvider) nowTime() time.Time {
	if p.clock != nil {
		return p.clock.Now().UTC()
	}
	return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
}

func (p *mockServiceProvider) timestamp() string {
	return p.nowTime().Format(time.RFC3339)
}

func (p *mockServiceProvider) deadline() string {
	return p.nowTime().Add(5 * time.Minute).Format(time.RFC3339)
}

func payloadOr(value, fallback map[string]any) map[string]any {
	if value != nil {
		return value
	}
	return fallback
}

func cloneMap(value map[string]any) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	return maps.Clone(value)
}
