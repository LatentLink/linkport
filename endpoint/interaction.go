package endpoint

import (
	"context"
	"errors"
	"strings"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// Interact sends input/context to the wrapped agent through the southbound
// agent backend and returns its output (LP-REQ-004).
func (e *Endpoint) Interact(ctx context.Context, request contract.InteractionRequest) (contract.InteractionResult, error) {
	if strings.TrimSpace(request.Input) == "" {
		return contract.InteractionResult{}, e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			"interaction input must not be empty",
			"agent_interaction",
			false,
			nil,
		)
	}

	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return contract.InteractionResult{}, err
	}
	manifest := *e.manifest
	sessionID := e.session.SessionID
	backend := e.options.AgentBackend
	e.mu.Unlock()

	if len(request.Input) > e.maxMessageBytes {
		return contract.InteractionResult{}, e.newError(contract.ErrorCategoryMalformedInput, "MESSAGE_TOO_LARGE", "interaction input exceeds max_message_bytes", "agent_interaction", false, nil)
	}
	if request.SessionID == "" {
		request.SessionID = sessionID
	}
	enrichProvenance(&request.Provenance, manifest)
	if backend == nil {
		ce := e.newError(
			contract.ErrorCategoryNotSupported,
			"AGENT_BACKEND_UNAVAILABLE",
			"agent backend is not configured",
			"agent_interaction",
			false,
			nil,
		)
		return contract.InteractionResult{}, e.recordFailure(ctx, "agent_interaction", ce, nil)
	}

	result, err := backend.Interact(ctx, request)
	if err != nil {
		ce := e.mapBackendError("agent_interaction", "AGENT_INTERACTION_ERROR", err)
		return contract.InteractionResult{}, e.recordFailure(ctx, "agent_interaction", ce, nil)
	}
	enrichProvenance(&result.Provenance, manifest)
	if err := e.recordEvent(ctx, "interaction", "info", map[string]any{
		"input_length":  len(request.Input),
		"output_length": len(result.Output),
	}); err != nil {
		return contract.InteractionResult{}, err
	}
	return result, nil
}

// MediateInterAgentMessage mediates an inter-agent message without exposing
// transport mechanics to the caller (LP-REQ-004).
func (e *Endpoint) MediateInterAgentMessage(ctx context.Context, message contract.InterAgentMessage) error {
	switch {
	case strings.TrimSpace(message.MessageID) == "":
		return e.malformed("message_id must not be empty", "agent_interaction")
	case strings.TrimSpace(message.FromAgentID) == "":
		return e.malformed("from_agent_id must not be empty", "agent_interaction")
	case strings.TrimSpace(message.ToAgentID) == "":
		return e.malformed("to_agent_id must not be empty", "agent_interaction")
	case strings.TrimSpace(message.Content) == "":
		return e.malformed("content must not be empty", "agent_interaction")
	}

	if len(message.Content) > e.maxMessageBytes {
		return e.malformed("inter-agent content exceeds max_message_bytes", "agent_interaction")
	}
	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return err
	}
	manifest := *e.manifest
	backend := e.options.AgentBackend
	e.mu.Unlock()
	sink, ok := backend.(ports.InterAgentMessageSink)
	if !ok || isNilInterface(sink) {
		return e.newError(contract.ErrorCategoryNotSupported, "INTER_AGENT_DELIVERY_UNAVAILABLE", "agent backend does not support inter-agent message delivery", "agent_interaction", false, nil)
	}
	enrichProvenance(&message.Provenance, manifest)
	if err := sink.DeliverInterAgentMessage(ctx, message); err != nil {
		ce := e.mapBackendError("agent_interaction", "INTER_AGENT_DELIVERY_ERROR", err)
		return e.recordFailure(ctx, "agent_interaction", ce, nil)
	}
	return e.recordEvent(ctx, "inter_agent_message", "info", map[string]any{
		"message_id":     message.MessageID,
		"from_agent_id":  message.FromAgentID,
		"to_agent_id":    message.ToAgentID,
		"content_length": len(message.Content),
		"delivered":      true,
	})
}

func (e *Endpoint) malformed(message, capability string) *contract.StructuredError {
	return e.newError(
		contract.ErrorCategoryMalformedInput,
		"MALFORMED_INPUT",
		message,
		capability,
		false,
		nil,
	)
}

func (e *Endpoint) recordFailure(ctx context.Context, capability string, ce *contract.StructuredError, payload map[string]any) error {
	if payload == nil {
		payload = map[string]any{}
	}
	payload["capability"] = capability
	payload["code"] = ce.Envelope.Code
	if err := e.recordEvent(ctx, "failure", "error", payload); err != nil {
		return errors.Join(ce, err)
	}
	return ce
}
