---
title: Quickstart
status: draft
tags: [linkport, guide, quickstart]
---

# Quickstart

Linkport is library-first. The shortest paths are:

```bash
# Run the reference conformance CLI
go run ./cmd/linkport-conformance --profile core

# Run the finite local simulation demo
go run ./cmd/linkport-simulation-demo

# Run all Go tests
go test -race ./...
```

## Wire the reference endpoint in Go

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/LatentLink/linkport/adapters/driven/mock"
    "github.com/LatentLink/linkport/contract"
    "github.com/LatentLink/linkport/endpoint"
)

func main() {
    ctx := context.Background()
    now := func() time.Time {
        return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
    }

    backend := mock.New(mock.Config{Now: now})
    ep, err := endpoint.New(endpoint.Options{
        Now:                now,
        AgentBackend:       backend,
        CapabilityProber:   backend,
        MemoryStore:        backend,
        SimulationProvider: backend,
        EventSink:          backend,
        ResourceLinkTime:   backend,
        Trust:              backend,
    })
    if err != nil {
        log.Fatal(err)
    }

    manifest := mock.DefaultManifest(contract.AccessProfileMockSimulated)
    if _, err := ep.Register(ctx, manifest); err != nil {
        log.Fatal(err)
    }
    if _, err := ep.Start(ctx); err != nil {
        log.Fatal(err)
    }

    reply, err := ep.Interact(ctx, contract.InteractionRequest{
        Input:      "hello",
        Provenance: contract.Provenance{Source: "quickstart"},
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(reply.Output)
}
```

## Add a service port or custom provider

- Implement `ports.ServiceProvider` and register a service descriptor with `ep.RegisterService` (effectful descriptors require full effect/authority metadata; see [Service descriptor](../core/contract/service-descriptor.md)).
- Replace a southbound binding through `endpoint.Options` with a provider/fake implementing the relevant `ports` interface.
- Use `mock.Backend` for reference behavior/fault injection, `simulation.Environment` for registered tools/actuators/sensors, or `testkit` in tests.

## Run conformance on a Go implementation

```go
import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/LatentLink/linkport/adapters/driving/testdriver"
    "github.com/LatentLink/linkport/conformance/profiles/core"
    "github.com/LatentLink/linkport/conformance/report"
    "github.com/LatentLink/linkport/conformance/runner"
    "github.com/LatentLink/linkport/endpoint"
)

type fixedClock struct{}

func (fixedClock) Now() time.Time {
    return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
}

func runConformance(ctx context.Context, ep *endpoint.Endpoint) {
    subject := testdriver.NewFromAll(ep) // *endpoint.Endpoint satisfies testdriver.All
    r, err := runner.New(runner.Config{
        Subject: subject,
        Profile: core.New(),
        Clock:   fixedClock{}, // omit to use the system clock
    })
    if err != nil {
        log.Fatal(err)
    }
    rep, err := r.Run(ctx)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(report.Markdown(rep))
}
```

The library runner defaults to the system clock when `Clock` is omitted; the CLI passes a fixed fixture clock so `generated_at` is deterministic. Use a fresh subject or explicit re-registration between production/domain profile runs because those profiles end contained/degraded after the containment check. For an already-registered subject the harness keeps the caller's manifest; an unregistered subject receives the harness's reference manifest.

## Boundaries and next reading

- Linkport supplies the contract, reference adapters/mocks, and conformance harness; runtime wrappers, engines, P2P transports, and TA3 simulators stay external (see [ADR-0003](../core/decisions/ADR-0003-entry-points-and-transport-boundaries.md)).
- P2P integration carries coordination/mediation frames only; see [P2P integration](p2p-integration.md).
- Requirements and constraints live in [Requirements](../core/requirements/requirements.md) and [Constraints](../core/requirements/constraints.md).
