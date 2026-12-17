package inproc_test

import (
	"context"
	"strings"
	"testing"

	"github.com/LatentLink/linkport/adapters/driving/inproc"
	"github.com/LatentLink/linkport/contract"
)

type allStub struct {
	inproc.All
	health contract.LifecycleHealth
}

func (s *allStub) Health(context.Context) (contract.LifecycleHealth, error) {
	return s.health, nil
}

func fullPorts(stub *allStub) inproc.Ports {
	return inproc.Ports{
		Lifecycle:        stub,
		Capability:       stub,
		Interaction:      stub,
		Memory:           stub,
		Simulation:       stub,
		Coordination:     stub,
		Control:          stub,
		Failure:          stub,
		Telemetry:        stub,
		Services:         stub,
		Query:            stub,
		Observe:          stub,
		Stream:           stub,
		Command:          stub,
		Authority:        stub,
		Mode:             stub,
		ResourceLinkTime: stub,
		Trust:            stub,
		Audit:            stub,
	}
}

func TestNewRejectsIncompletePorts(t *testing.T) {
	_, err := inproc.New(inproc.Ports{})
	if err == nil || !strings.Contains(err.Error(), "missing required port lifecycle") {
		t.Fatalf("New(empty) error = %v", err)
	}
	_, err = inproc.NewFromAll(nil)
	if err == nil || !strings.Contains(err.Error(), "must not be nil") {
		t.Fatalf("NewFromAll(nil) error = %v", err)
	}
	var typedNil *allStub
	ports := fullPorts(&allStub{})
	ports.Lifecycle = typedNil
	if _, err := inproc.New(ports); err == nil || !strings.Contains(err.Error(), "missing required port lifecycle") {
		t.Fatalf("New(typed-nil lifecycle) error = %v", err)
	}
}

func TestNewFromAllDelegatesPorts(t *testing.T) {
	health := contract.LifecycleHealth{
		State:           contract.LifecycleRunning,
		Health:          contract.LifecycleHealthHealth{Status: contract.HealthOK},
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		Since:           "2026-12-17T12:00:00Z",
	}
	stub := &allStub{health: health}
	adapter, err := inproc.NewFromAll(stub)
	if err != nil {
		t.Fatalf("NewFromAll() error = %v", err)
	}
	got, err := adapter.Health(context.Background())
	if err != nil {
		t.Fatalf("Health() error = %v", err)
	}
	if got.State != contract.LifecycleRunning {
		t.Fatalf("Health() state = %q, want %q", got.State, contract.LifecycleRunning)
	}
	explicit, err := inproc.New(fullPorts(stub))
	if err != nil {
		t.Fatalf("New(fullPorts) error = %v", err)
	}
	if _, err := explicit.Health(context.Background()); err != nil {
		t.Fatalf("explicit Health() error = %v", err)
	}
	var _ inproc.All = adapter
}
