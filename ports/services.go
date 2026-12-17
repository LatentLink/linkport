package ports

import (
	"context"

	"github.com/LatentLink/linkport/contract"
)

// ServiceProvider is the southbound provider port behind a registered service
// port. Implementations map provider/protocol details into contract types.
type ServiceProvider interface {
	Query(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error)
	Observe(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error)
	Stream(ctx context.Context, request contract.ServiceInterfaceRequest) ([]contract.ServiceInterfaceResult, error)
	Command(ctx context.Context, request contract.CommandRequest) (contract.CommandResult, error)
	Operation(ctx context.Context, serviceID, operationID string) (contract.LongRunningOperation, error)
	Cancel(ctx context.Context, request contract.CancelRequest) (contract.LongRunningOperation, error)
}

// ServiceRegistryPort exposes dynamic service registration/deregistration,
// descriptor inspection, and service version negotiation (LP-REQ-030,
// LP-REQ-033).
type ServiceRegistryPort interface {
	RegisterService(ctx context.Context, descriptor contract.ServiceDescriptor, provider ServiceProvider) (contract.ServiceDescriptor, error)
	DeregisterService(ctx context.Context, serviceID string) error
	Services(ctx context.Context) ([]contract.ServiceDescriptor, error)
	Service(ctx context.Context, serviceID string) (contract.ServiceDescriptor, error)
	NegotiateServiceVersion(ctx context.Context, serviceID, requiredVersion string) (string, error)
}

// ServiceQueryPort exposes point-in-time read-only query semantics
// (LP-REQ-024).
type ServiceQueryPort interface {
	Query(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error)
}

// ServiceObservePort exposes read-only observe/subscribe snapshot and refresh
// semantics (LP-REQ-024).
type ServiceObservePort interface {
	Observe(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error)
}

// ServiceStreamPort exposes ordered stream/event frame semantics (LP-REQ-024).
type ServiceStreamPort interface {
	Stream(ctx context.Context, request contract.ServiceInterfaceRequest) ([]contract.ServiceInterfaceResult, error)
}

// ServiceCommandPort exposes effectful command, long-running operation, and
// cancellation semantics (LP-REQ-024).
type ServiceCommandPort interface {
	Command(ctx context.Context, request contract.CommandRequest) (contract.CommandResult, error)
	Operation(ctx context.Context, serviceID, operationID string) (contract.LongRunningOperation, error)
	Cancel(ctx context.Context, request contract.CancelRequest) (contract.LongRunningOperation, error)
}
