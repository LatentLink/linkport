package endpoint

import (
	"context"
	"fmt"
	"strings"

	json "encoding/json/v2"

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

	if err := e.checkMessageSize("coordination", message); err != nil {
		return err
	}
	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return err
	}
	if len(e.coordinationQueue) >= e.coordinationLimit {
		e.mu.Unlock()
		return e.newError(contract.ErrorCategoryDegraded, "COORDINATION_QUEUE_FULL", "coordination queue limit reached", "coordination", false, nil)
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
	if err := e.checkMessageSize("local_control", message); err != nil {
		return err
	}
	actuator := e.options.ControlActuator
	if message.Kind == "intervention" && actuator == nil {
		return e.newError(contract.ErrorCategoryNotSupported, "CONTROL_ACTUATION_UNAVAILABLE", "intervention control requires a configured local control actuator", "local_control", false, nil)
	}
	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return err
	}
	if len(e.controlQueue) >= e.controlLimit {
		e.mu.Unlock()
		return e.newError(contract.ErrorCategoryDegraded, "CONTROL_QUEUE_FULL", "control queue limit reached", "local_control", false, nil)
	}
	manifest := *e.manifest
	enrichProvenance(&message.Provenance, manifest)
	e.mu.Unlock()
	actuated := false
	if actuator != nil && message.Kind == "intervention" {
		if err := actuator(ctx, cloneControlMessage(message)); err != nil {
			return e.mapBackendError("local_control", "CONTROL_ACTUATION_ERROR", err)
		}
		actuated = true
	}
	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return err
	}
	if len(e.controlQueue) >= e.controlLimit {
		e.mu.Unlock()
		return e.newError(contract.ErrorCategoryDegraded, "CONTROL_QUEUE_FULL", "control queue limit reached", "local_control", false, nil)
	}
	e.controlQueue = append(e.controlQueue, cloneControlMessage(message))
	event := e.appendEventLocked("control_message", "info", map[string]any{
		"message_id": message.MessageID,
		"kind":       message.Kind,
		"actuated":   actuated,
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

func (e *Endpoint) checkMessageSize(capability string, value any) error {
	data, err := json.Marshal(value, json.Deterministic(true))
	if err != nil {
		return e.newError(contract.ErrorCategoryMalformedInput, "MALFORMED_INPUT", "message could not be encoded", capability, false, err)
	}
	if len(data) > e.maxMessageBytes {
		return e.newError(contract.ErrorCategoryMalformedInput, "MESSAGE_TOO_LARGE", fmt.Sprintf("message exceeds max_message_bytes %d", e.maxMessageBytes), capability, false, nil)
	}
	return nil
}
