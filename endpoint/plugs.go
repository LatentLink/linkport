package endpoint

import (
	"context"
	"strings"

	"github.com/LatentLink/linkport/contract"
)

// SendCoordinationMessage validates and enqueues a coordination message on the
// coordination plug (LP-REQ-006).
func (e *Endpoint) SendCoordinationMessage(ctx context.Context, message contract.CoordinationMessage) error {
	if err := contract.ValidateCoordinationMessage(message); err != nil {
		return e.newError(
			contract.ErrorCategoryMalformedInput,
			"MALFORMED_INPUT",
			err.Error(),
			"coordination",
			false,
			err,
		)
	}

	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return err
	}
	e.coordinationQueue = append(e.coordinationQueue, cloneCoordinationMessage(message))
	event := e.appendEventLocked("coordination_message", "info", map[string]any{
		"message_id":   message.MessageID,
		"message_type": message.MessageType,
	})
	e.mu.Unlock()
	return e.dispatchEvent(ctx, event)
}

// ReceiveCoordinationMessages drains coordination messages queued on the plug
// (LP-REQ-006).
func (e *Endpoint) ReceiveCoordinationMessages(_ context.Context) ([]contract.CoordinationMessage, error) {
	e.mu.Lock()
	if err := e.requireRegisteredLocked(); err != nil {
		e.mu.Unlock()
		return nil, err
	}
	queued := e.coordinationQueue
	e.coordinationQueue = nil
	out := make([]contract.CoordinationMessage, len(queued))
	for i := range queued {
		out[i] = cloneCoordinationMessage(queued[i])
	}
	e.mu.Unlock()
	return out, nil
}

// SendControlMessage validates and enqueues a local-control message on the
// local-control plug (LP-REQ-007).
func (e *Endpoint) SendControlMessage(ctx context.Context, message contract.ControlMessage) error {
	if strings.TrimSpace(message.MessageID) == "" {
		return e.malformed("message_id must not be empty", "local_control")
	}
	if strings.TrimSpace(message.Kind) == "" {
		return e.malformed("kind must not be empty", "local_control")
	}

	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return err
	}
	manifest := *e.manifest
	enrichProvenance(&message.Provenance, manifest)
	e.controlQueue = append(e.controlQueue, cloneControlMessage(message))
	event := e.appendEventLocked("control_message", "info", map[string]any{
		"message_id": message.MessageID,
		"kind":       message.Kind,
	})
	e.mu.Unlock()
	return e.dispatchEvent(ctx, event)
}

// ReceiveControlMessages drains control messages queued on the local-control
// plug (LP-REQ-007).
func (e *Endpoint) ReceiveControlMessages(_ context.Context) ([]contract.ControlMessage, error) {
	e.mu.Lock()
	if err := e.requireRegisteredLocked(); err != nil {
		e.mu.Unlock()
		return nil, err
	}
	queued := e.controlQueue
	e.controlQueue = nil
	out := make([]contract.ControlMessage, len(queued))
	for i := range queued {
		out[i] = cloneControlMessage(queued[i])
	}
	e.mu.Unlock()
	return out, nil
}
