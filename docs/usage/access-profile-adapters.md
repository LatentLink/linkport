---
title: Access-Profile Adapters
status: draft
tags: [linkport, usage, adapters, access-profiles, guide]
---

# Access-Profile Adapters

Linkport supports three access profiles per endpoint/service: `open_deep`, `closed_shallow`, and `mock_simulated`. The reference adapters in `adapters/driven/inference/` and `adapters/driven/mock/` show how to wire each profile without leaking engine or vendor types into `contract/`, `ports/`, or `endpoint/`.

Use this guide with [Access profiles](../core/architecture/access-profiles.md) and [Reference bindings and profile packs](../core/reference/bindings.md).

## Open/deep adapter

`adapters/driven/inference/opendeep.Adapter` requires only a minimal `Engine.Generate(ctx, input)` surface. Logits, activations, KV/context inspection, and steering hooks are optional interfaces declared in `opendeep.Config`; probing an unconfigured hook reports `Available:false` with a reason, and direct hook calls return structured `DEEP_HOOK_UNAVAILABLE` capability errors. An optional `Fallback` capability prober is used only for non-deep capabilities.

```go
type openEngine struct{}

func (openEngine) Generate(_ context.Context, input string) (string, error) {
    return "open:" + input, nil
}

type logitsHook struct{}

func (logitsHook) Logits(_ context.Context, _ string) ([]float64, error) {
    return []float64{0.25, 0.75}, nil
}

open, err := opendeep.New(opendeep.Config{
    Engine: openEngine{},
    Logits: logitsHook{}, // optional deep hook
    Now:    now,
})
```

## Closed/shallow adapter

`adapters/driven/inference/closedshallow.Adapter` wraps only a standard `AgentAPI.Respond(ctx, input)` surface. It never requires model, wrapper, or engine internals and always reports deep-hook capabilities (`deep_hooks`, `logits`, `activations`, `kv_cache`, `steering_hooks`, and related names) unavailable — even if a configured `Fallback` prober claims otherwise.

```go
closed, err := closedshallow.New(closedshallow.Config{
    Agent: &closedshallow.EchoAgentAPI{Prefix: "closed:"},
    Now:   now,
})
```

For an externally provided/opaque agent that exposes only `Respond`, use `mock.WrapExternalAgent`:

```go
external := mock.WrapExternalAgent(&closedshallow.EchoAgentAPI{Prefix: "external:"})
reply, err := external.Interact(ctx, contract.InteractionRequest{Input: "hello"})
```

Or implement `closedshallow.AgentAPI` directly; the adapter maps provider errors into structured contract errors at the boundary.

## Manifest and probe honesty

Access-profile choice is declared in the capability manifest and per-service descriptors. Keep the manifest truthful:

- `open_deep` manifests may declare `deep_hooks`; probe deep capabilities only through the open/deep adapter's configured hooks.
- `closed_shallow` manifests must not claim deep-internal capabilities; the adapter refuses them even if a fallback prober is over-eager.
- `mock_simulated` uses the shipped reference backend for deterministic offline tests and demos.

The endpoint refuses probes for capabilities not declared in the manifest (`UNDECLARED_CAPABILITY`) before asking the prober, so declare only capabilities the implementation actually provides.

## Complete wiring example

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/LatentLink/linkport/adapters/driven/inference/closedshallow"
    "github.com/LatentLink/linkport/adapters/driven/inference/opendeep"
    "github.com/LatentLink/linkport/adapters/driven/mock"
    "github.com/LatentLink/linkport/contract"
    "github.com/LatentLink/linkport/endpoint"
)

type openEngine struct{}

func (openEngine) Generate(_ context.Context, input string) (string, error) {
    return "open:" + input, nil
}

type logitsHook struct{}

func (logitsHook) Logits(_ context.Context, _ string) ([]float64, error) {
    return []float64{0.25, 0.75}, nil
}

func main() {
    ctx := context.Background()
    now := func() time.Time {
        return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
    }

    open, err := opendeep.New(opendeep.Config{
        Engine: openEngine{},
        Logits: logitsHook{},
        Now:    now,
    })
    if err != nil {
        log.Fatal(err)
    }
    openEP, err := endpoint.New(endpoint.Options{
        Now:              now,
        AgentBackend:     open,
        CapabilityProber: open,
    })
    if err != nil {
        log.Fatal(err)
    }
    if _, err := openEP.Register(ctx, mock.DefaultManifest(contract.AccessProfileOpenDeep)); err != nil {
        log.Fatal(err)
    }
    if _, err := openEP.Start(ctx); err != nil {
        log.Fatal(err)
    }
    reply, err := openEP.Interact(ctx, contract.InteractionRequest{Input: "hello"})
    if err != nil {
        log.Fatal(err)
    }
    deepProbe, err := openEP.ProbeCapability(ctx, "deep_hooks")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("open:", reply.Output, "deep_hooks:", deepProbe.Available)

    closed, err := closedshallow.New(closedshallow.Config{
        Agent: &closedshallow.EchoAgentAPI{Prefix: "closed:"},
        Now:   now,
    })
    if err != nil {
        log.Fatal(err)
    }
    closedEP, err := endpoint.New(endpoint.Options{
        Now:              now,
        AgentBackend:     closed,
        CapabilityProber: closed,
    })
    if err != nil {
        log.Fatal(err)
    }
    if _, err := closedEP.Register(ctx, mock.DefaultManifest(contract.AccessProfileClosedShallow)); err != nil {
        log.Fatal(err)
    }
    if _, err := closedEP.Start(ctx); err != nil {
        log.Fatal(err)
    }
    reply, err = closedEP.Interact(ctx, contract.InteractionRequest{Input: "hello"})
    if err != nil {
        log.Fatal(err)
    }
    closedProbe, err := closed.ProbeCapability(ctx, "deep_hooks")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("closed:", reply.Output, "deep_hooks:", closedProbe.Available)

    external := mock.WrapExternalAgent(&closedshallow.EchoAgentAPI{Prefix: "external:"})
    reply, err = external.Interact(ctx, contract.InteractionRequest{Input: "hello"})
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("external:", reply.Output)
}
```

Expected output:

```text
open: open:hello deep_hooks: true
closed: closed:hello deep_hooks: false
external: external:hello
```

## Swapping backends

Replace `AgentBackend` and `CapabilityProber` in `endpoint.Options` with another implementation of the same southbound ports; northbound contract behavior, manifest/descriptor validation, events, and conformance reports remain unchanged. Keep provider DTOs and errors inside the adapter and map failures to `contract.StructuredError` at the boundary.

## Related notes

- [Access profiles](../core/architecture/access-profiles.md)
- [Quickstart](quickstart.md)
- [Services and authorization](services-and-authorization.md)
- [Reference bindings and profile packs](../core/reference/bindings.md)
- [ADR-0001: Ports and Adapters](../core/decisions/ADR-0001-ports-and-adapters.md)
