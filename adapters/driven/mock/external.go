package mock

import (
	"context"
	"errors"
	"fmt"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// ExternalAgent is the minimal exposed interface required from an externally
// provided/opaque agent. Wrapping it does not assume access to its model,
// runtime wrapper, or engine (LP-REQ-019).
type ExternalAgent interface {
	Respond(ctx context.Context, input string) (string, error)
}

// ExternalAgentBackend adapts an ExternalAgent to the southbound AgentBackend
// port without requiring model internals.
type ExternalAgentBackend struct {
	agent ExternalAgent
}

var (
	_ ports.AgentBackend          = (*ExternalAgentBackend)(nil)
	_ ports.InterAgentMessageSink = (*ExternalAgentBackend)(nil)
)

// WrapExternalAgent adapts an externally provided agent through only its
// exposed Respond interface.
func WrapExternalAgent(agent ExternalAgent) *ExternalAgentBackend {
	return &ExternalAgentBackend{agent: agent}
}

// DeliverInterAgentMessage accepts a validated mediated message at the wrapped
// external-agent boundary without requiring internals.
func (b *ExternalAgentBackend) DeliverInterAgentMessage(_ context.Context, message contract.InterAgentMessage) error {
	if b.agent == nil {
		return errors.New("mock: external agent is nil")
	}
	if message.MessageID == "" || message.FromAgentID == "" || message.ToAgentID == "" || message.Content == "" {
		return errors.New("mock: malformed inter-agent message")
	}
	return nil
}

// Interact forwards the interaction input to the wrapped external agent and
// returns its output with adapter provenance.
func (b *ExternalAgentBackend) Interact(ctx context.Context, request contract.InteractionRequest) (contract.InteractionResult, error) {
	if b.agent == nil {
		return contract.InteractionResult{}, errors.New("mock: external agent is nil")
	}
	output, err := b.agent.Respond(ctx, request.Input)
	if err != nil {
		return contract.InteractionResult{}, fmt.Errorf("external agent: %w", err)
	}
	return contract.InteractionResult{
		Output: output,
		Provenance: contract.Provenance{
			Source:  "external-agent-adapter",
			Version: "1.0.0",
		},
	}, nil
}
