package endpoint_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/endpoint"
	"github.com/LatentLink/linkport/ports"
)

func TestQueueLimitsAndMessageSizeBounds(t *testing.T) {
	ctx := context.Background()
	deps := newTestDeps()
	opts := deps.options()
	opts.CoordinationQueueLimit = 1
	opts.ControlQueueLimit = 1
	opts.MaxMessageBytes = 512
	ep, err := endpoint.New(opts)
	if err != nil {
		t.Fatalf("endpoint.New() = %v", err)
	}
	registerAndStart(t, ep)
	message := contract.CoordinationMessage{
		MessageID: "coord-1", MessageType: "task", FromAdaptor: "a1", ToScope: "peer://p1",
		Payload: map[string]any{"k": "v"}, Provenance: contract.CoordinationMessageProvenance{Source: "test"},
		Visibility: contract.VisibilityAgent, SchemaVersion: contract.DefaultSchemaVersion, ContractVersion: contract.DefaultContractVersion,
	}
	if err := ep.SendCoordinationMessage(ctx, message); err != nil {
		t.Fatalf("SendCoordinationMessage() = %v", err)
	}
	message.MessageID = "coord-2"
	requireCode(t, ep.SendCoordinationMessage(ctx, message), "COORDINATION_QUEUE_FULL")
	big := message
	big.Payload = map[string]any{"data": strings.Repeat("x", 600)}
	requireCode(t, ep.SendCoordinationMessage(ctx, big), "MESSAGE_TOO_LARGE")

	control := contract.ControlMessage{MessageID: "ctrl-1", Kind: "expectation", Payload: map[string]any{"k": "v"}}
	if err := ep.SendControlMessage(ctx, control); err != nil {
		t.Fatalf("SendControlMessage() = %v", err)
	}
	control.MessageID = "ctrl-2"
	requireCode(t, ep.SendControlMessage(ctx, control), "CONTROL_QUEUE_FULL")
	control.MessageID = "ctrl-3"
	control.Payload = map[string]any{"data": strings.Repeat("x", 600)}
	requireCode(t, ep.SendControlMessage(ctx, control), "MESSAGE_TOO_LARGE")
}

func TestInterventionRequiresActuator(t *testing.T) {
	ctx := context.Background()
	deps := newTestDeps()
	ep := newTestEndpoint(t, deps)
	registerAndStart(t, ep)
	intervention := contract.ControlMessage{MessageID: "int-1", Kind: "intervention", Payload: map[string]any{"target": "x"}}
	requireCode(t, ep.SendControlMessage(ctx, intervention), "CONTROL_ACTUATION_UNAVAILABLE")

	opts := deps.options()
	actuated := false
	opts.ControlActuator = func(_ context.Context, message contract.ControlMessage) error {
		if message.Kind != "intervention" || message.MessageID != "int-1" {
			return errors.New("unexpected control message")
		}
		actuated = true
		return nil
	}
	actuatedEp, err := endpoint.New(opts)
	if err != nil {
		t.Fatalf("endpoint.New(actuator) = %v", err)
	}
	registerAndStart(t, actuatedEp)
	if err := actuatedEp.SendControlMessage(ctx, intervention); err != nil {
		t.Fatalf("SendControlMessage(intervention actuated) = %v", err)
	}
	if !actuated {
		t.Fatal("control actuator was not called")
	}
	opts.ControlActuator = func(context.Context, contract.ControlMessage) error { return errors.New("actuator failed") }
	failingEp, err := endpoint.New(opts)
	if err != nil {
		t.Fatalf("endpoint.New(failing actuator) = %v", err)
	}
	registerAndStart(t, failingEp)
	requireCode(t, failingEp.SendControlMessage(ctx, intervention), "CONTROL_ACTUATION_ERROR")
}

type interactOnlyBackend struct{}

func (interactOnlyBackend) Interact(_ context.Context, request contract.InteractionRequest) (contract.InteractionResult, error) {
	return contract.InteractionResult{Output: request.Input}, nil
}

var _ ports.AgentBackend = interactOnlyBackend{}

func TestMediationExplicitRefusalWithoutDeliveryCapability(t *testing.T) {
	ctx := context.Background()
	opts := endpoint.Options{AgentBackend: interactOnlyBackend{}}
	ep, err := endpoint.New(opts)
	if err != nil {
		t.Fatalf("endpoint.New() = %v", err)
	}
	if _, err := ep.Register(ctx, testManifest()); err != nil {
		t.Fatalf("Register() = %v", err)
	}
	if _, err := ep.Start(ctx); err != nil {
		t.Fatalf("Start() = %v", err)
	}
	err = ep.MediateInterAgentMessage(ctx, contract.InterAgentMessage{
		MessageID: "m1", FromAgentID: "a1", ToAgentID: "a2", Content: "hello",
	})
	ce := requireCode(t, err, "INTER_AGENT_DELIVERY_UNAVAILABLE")
	if ce.Envelope.Category != contract.ErrorCategoryNotSupported {
		t.Fatalf("category = %q", ce.Envelope.Category)
	}
}

func TestEvictionCountersExposeLoss(t *testing.T) {
	ctx := context.Background()
	deps := newTestDeps()
	opts := deps.options()
	opts.RetentionLimit = 2
	ep, err := endpoint.New(opts)
	if err != nil {
		t.Fatalf("endpoint.New() = %v", err)
	}
	registerAndStart(t, ep)
	for i := 0; i < 4; i++ {
		if err := ep.EmitFailureSignal(ctx, contract.FailureSignal{
			SignalID: "sig-" + string(rune('a'+i)), SignalType: contract.SignalTypeFailure, Message: "failure",
		}); err != nil {
			t.Fatalf("EmitFailureSignal(%d) = %v", i, err)
		}
	}
	if ep.EventsEvicted() == 0 {
		t.Fatal("EventsEvicted() = 0, want eviction count")
	}
	events, err := ep.Events(ctx)
	if err != nil || len(events) > 2 {
		t.Fatalf("Events() = %d, %v", len(events), err)
	}
	for i := 0; i < 3; i++ {
		if _, err := ep.Fallback(ctx, contract.FallbackRequest{RequestID: "fb-" + string(rune('a'+i)), Reason: "reason"}); err != nil {
			t.Fatalf("Fallback(%d) = %v", i, err)
		}
	}
	if ep.AuditEvicted() == 0 {
		t.Fatal("AuditEvicted() = 0, want audit eviction count")
	}
}
