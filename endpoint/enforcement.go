package endpoint

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/LatentLink/linkport/contract"
)

// enforceCommandReadiness applies time, link, and trust constraints declared by
// the service descriptor before authorization/dispatch (LP-REQ-028, LP-REQ-029,
// LP-REQ-033). Refusals are structured and audited by the command path.
func (e *Endpoint) enforceCommandReadiness(ctx context.Context, descriptor contract.ServiceDescriptor, request contract.CommandRequest) error {
	deadline, err := time.Parse(time.RFC3339, request.Deadline)
	if err != nil {
		return e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			fmt.Sprintf("invalid command deadline %q: %v", request.Deadline, err),
			descriptor.ServiceID,
			false,
			err,
		)
	}
	if !e.now().Before(deadline) {
		return e.newError(
			contract.ErrorCategoryTimeout,
			"COMMAND_DEADLINE_EXPIRED",
			fmt.Sprintf("command deadline %s has elapsed", request.Deadline),
			descriptor.ServiceID,
			false,
			nil,
		)
	}

	if err := e.enforceCommandResourceBudget(ctx, descriptor.ServiceID); err != nil {
		return err
	}

	state, err := e.LinkState(ctx)
	if err != nil {
		return err
	}
	if err := e.commandLinkError(descriptor, state); err != nil {
		return err
	}

	if descriptor.Trust.IdentityRequired {
		evidence, err := e.TrustEvidence(ctx)
		if err != nil {
			return err
		}
		if evidence.Quarantined || evidence.CredentialStatus != contract.CredentialStatusValid {
			return e.newError(
				contract.ErrorCategoryDegraded,
				"TRUST_UNVERIFIED",
				fmt.Sprintf("effectful command requires valid identity trust evidence, got credential_status %q quarantined=%t", evidence.CredentialStatus, evidence.Quarantined),
				descriptor.ServiceID,
				false,
				nil,
			)
		}
	}
	return nil
}

func (e *Endpoint) enforceCommandResourceBudget(ctx context.Context, serviceID string) error {
	if isNilInterface(e.options.ResourceLinkTime) {
		return nil
	}
	budgets, err := e.ResourceBudgets(ctx)
	if err != nil {
		return err
	}
	overBudget := make([]string, 0)
	for _, budget := range budgets {
		if budget.Usage > budget.Budget {
			overBudget = append(overBudget, budget.ResourceID)
		}
	}
	if len(overBudget) == 0 {
		return nil
	}
	slices.Sort(overBudget)
	return e.newError(
		contract.ErrorCategoryDegraded,
		"RESOURCE_BUDGET_EXHAUSTED",
		fmt.Sprintf("service %q cannot execute effectful command with over-budget resources: %s", serviceID, strings.Join(overBudget, ", ")),
		serviceID,
		false,
		nil,
	)
}

func (e *Endpoint) commandLinkError(descriptor contract.ServiceDescriptor, state contract.LinkState) error {
	degraded := false
	switch state.LinkState {
	case contract.LinkStateConnected:
		return nil
	case contract.LinkStateIntermittent:
		degraded = descriptor.Link.RequiredConnectivity == contract.LinkStateConnected && !descriptor.Link.OfflineCapable
	case contract.LinkStateDegraded, contract.LinkStatePartitioned, contract.LinkStateOffline:
		degraded = !descriptor.Link.OfflineCapable
	}
	if !degraded {
		return nil
	}
	return e.newError(
		contract.ErrorCategoryDegraded,
		"LINK_DEGRADED",
		fmt.Sprintf("service %q cannot execute effectful command in link state %q (offline_capable=%t, required_connectivity=%q)",
			descriptor.ServiceID, state.LinkState, descriptor.Link.OfflineCapable, descriptor.Link.RequiredConnectivity),
		descriptor.ServiceID,
		false,
		nil,
	)
}
