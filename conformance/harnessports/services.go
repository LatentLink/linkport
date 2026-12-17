package harnessports

import (
	"context"

	"github.com/LatentLink/linkport/contract"
)

// ServiceProvider is the conformance-side driven service provider interface.
// It mirrors ports.ServiceProvider using contract types so harnessports stays
// contract-only.
type ServiceProvider interface {
	Query(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error)
	Observe(ctx context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error)
	Stream(ctx context.Context, request contract.ServiceInterfaceRequest) ([]contract.ServiceInterfaceResult, error)
	Command(ctx context.Context, request contract.CommandRequest) (contract.CommandResult, error)
	Operation(ctx context.Context, serviceID, operationID string) (contract.LongRunningOperation, error)
	Cancel(ctx context.Context, request contract.CancelRequest) (contract.LongRunningOperation, error)
}
