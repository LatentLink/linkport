package observation_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/observation"
	"github.com/LatentLink/linkport/contract"
)

func queryRequest() contract.ServiceInterfaceRequest {
	return contract.ServiceInterfaceRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       "obs-request-1",
		ServiceID:       "platform.generic.observe",
		Interface:       contract.ServiceInterfaceQuery,
		CorrelationID:   "obs-corr-1",
		Parameters:      map[string]any{"key": "state"},
	}
}

func newFixedTime() func() time.Time {
	return func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }
}

func TestNewRequiresReadCallback(t *testing.T) {
	if _, err := observation.New(observation.Config{}); err == nil {
		t.Fatal("New() without callbacks returned nil error")
	}
}

func TestQueryObserveStreamAndUnsupportedInterfaces(t *testing.T) {
	ctx := context.Background()
	payload := map[string]any{"state": "nominal", "nested": map[string]any{"flag": true}}
	provider, err := observation.New(observation.Config{
		Query: func(context.Context, contract.ServiceInterfaceRequest) (map[string]any, error) {
			return payload, nil
		},
		Observe: func(context.Context, contract.ServiceInterfaceRequest) (map[string]any, error) {
			return map[string]any{"observed": true}, nil
		},
		Stream: func(context.Context, contract.ServiceInterfaceRequest) ([]map[string]any, error) {
			return []map[string]any{{"frame": 1}, {"frame": 2}}, nil
		},
		Now: newFixedTime(),
	})
	if err != nil {
		t.Fatalf("observation.New() error = %v", err)
	}

	result, err := provider.Query(ctx, queryRequest())
	if err != nil {
		t.Fatalf("Query() error = %v", err)
	}
	if err := contract.ValidateServiceInterfaceResult(result); err != nil {
		t.Fatalf("Query() result invalid: %v", err)
	}
	if result.Payload["state"] != "nominal" || result.Visibility != contract.VisibilityAgent || result.Provenance.Source != "observation-adapter" {
		t.Fatalf("Query() result = %+v", result)
	}
	result.Payload["state"] = "mutated"
	result.Payload["nested"].(map[string]any)["flag"] = false
	if payload["state"] != "nominal" || payload["nested"].(map[string]any)["flag"] != true {
		t.Fatal("Query() mutated callback payload map")
	}

	observeRequest := queryRequest()
	observeRequest.Interface = contract.ServiceInterfaceObserve
	observed, err := provider.Observe(ctx, observeRequest)
	if err != nil || observed.Payload["observed"] != true {
		t.Fatalf("Observe() = %+v, err = %v", observed, err)
	}

	streamRequest := queryRequest()
	streamRequest.Interface = contract.ServiceInterfaceStream
	frames, err := provider.Stream(ctx, streamRequest)
	if err != nil {
		t.Fatalf("Stream() error = %v", err)
	}
	if len(frames) != 2 || frames[0].Sequence == nil || *frames[0].Sequence != 1 || *frames[1].Sequence != 2 {
		t.Fatalf("Stream() frames = %+v", frames)
	}
	for _, frame := range frames {
		if err := contract.ValidateServiceInterfaceResult(frame); err != nil {
			t.Fatalf("stream frame invalid: %v", err)
		}
	}

	if _, err := provider.Command(ctx, contract.CommandRequest{ServiceID: "platform.generic.observe"}); err == nil {
		t.Fatal("Command() returned nil error")
	} else if structured, ok := errors.AsType[*contract.StructuredError](err); !ok || structured.Envelope.Code != "UNSUPPORTED_OBSERVATION_INTERFACE" {
		t.Fatalf("Command() error = %v", err)
	}
	if _, err := provider.Operation(ctx, "platform.generic.observe", "op"); err == nil {
		t.Fatal("Operation() returned nil error")
	}
	if _, err := provider.Cancel(ctx, contract.CancelRequest{ServiceID: "platform.generic.observe"}); err == nil {
		t.Fatal("Cancel() returned nil error")
	}
}

func TestObservationErrorsAndUnsupportedCallbacks(t *testing.T) {
	ctx := context.Background()
	provider, err := observation.New(observation.Config{
		Query: func(context.Context, contract.ServiceInterfaceRequest) (map[string]any, error) {
			return nil, context.DeadlineExceeded
		},
		Now: newFixedTime(),
	})
	if err != nil {
		t.Fatalf("observation.New() error = %v", err)
	}
	_, err = provider.Query(ctx, queryRequest())
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured.Envelope.Category != contract.ErrorCategoryTimeout || !structured.Envelope.Retryable {
		t.Fatalf("Query() timeout error = %v", err)
	}
	observeRequest := queryRequest()
	observeRequest.Interface = contract.ServiceInterfaceObserve
	if _, err := provider.Observe(ctx, observeRequest); err == nil {
		t.Fatal("unconfigured Observe() returned nil error")
	}
	streamRequest := queryRequest()
	streamRequest.Interface = contract.ServiceInterfaceStream
	if _, err := provider.Stream(ctx, streamRequest); err == nil {
		t.Fatal("unconfigured Stream() returned nil error")
	}
	malformed := queryRequest()
	malformed.RequestID = ""
	if _, err := provider.Query(ctx, malformed); err == nil {
		t.Fatal("malformed Query() returned nil error")
	}

	typedNilProvider, err := observation.New(observation.Config{
		Query: func(context.Context, contract.ServiceInterfaceRequest) (map[string]any, error) {
			var typedNil *contract.StructuredError
			return nil, typedNil
		},
		Now: newFixedTime(),
	})
	if err != nil {
		t.Fatalf("observation.New() error = %v", err)
	}
	_, err = typedNilProvider.Query(ctx, queryRequest())
	structured, ok = errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil || structured.Envelope.Code != "OBSERVATION_QUERY_ERROR" {
		t.Fatalf("typed-nil structured error = %v", err)
	}
}
