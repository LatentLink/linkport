---
title: Custom Conformance Subject
status: draft
tags: [linkport, conformance, guide]
---

# Custom Conformance Subject

The conformance harness drives implementations through the public `conformance/harnessports.Subject` interface. `adapters/driving/testdriver` maps a Go implementation's public driving ports to that interface without importing endpoint internals.

## 1. Implement or wrap the public ports

An implementation that satisfies all driving ports (for example `*endpoint.Endpoint`) can use `testdriver.NewFromAll`. Otherwise bundle only the ports your implementation exposes with `testdriver.New(testdriver.Ports{...})`; missing ports return explicit subject errors.

```go
subject := testdriver.NewFromAll(ep)
```

## 2. Choose a profile and run it

```go
import (
    "context"
    "fmt"
    "log"

    "github.com/LatentLink/linkport/conformance/profiles/core"
    "github.com/LatentLink/linkport/conformance/report"
    "github.com/LatentLink/linkport/conformance/runner"
    "github.com/LatentLink/linkport/conformance/harnessports"
)

func runProfile(ctx context.Context, subject harnessports.Subject) {
    r, err := runner.New(runner.Config{
        Subject: subject,
        Profile: core.New(), // or production.NewSafetyEffectful(), domain.NewGeneric(), etc.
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

Use a fresh subject per profile for production/domain profiles; they end contained/degraded after the containment check. Repeated runs require a fresh subject or explicit caller re-registration with the caller's own manifest: for an already-registered subject the harness does not substitute its reference manifest, while an unregistered subject receives the harness's reference manifest.

## 3. External/network implementations

The CLI runs the built-in reference subject only. To test an external/networked implementation, add a subject adapter/transport outside `conformance/` that maps that implementation's wire API to the public `harnessports.Subject` (or driving `ports`) operations, then inject it into `runner.Config{Subject: ...}` in Go. Do not add transport types to `contract/`, `ports/`, or `endpoint/`; follow [ADR-0001](../core/decisions/ADR-0001-ports-and-adapters.md) and [ADR-0003](../core/decisions/ADR-0003-entry-points-and-transport-boundaries.md).

## Report handling

Reports carry `report_type: verification`, an `assurance_track` (`dice-program-simulation` or `production-assurance`), `certification_claim: none`, and disclaimer metadata. Production/domain profiles include the shared `LP-REQ-035` checks. A passing report is contract verification only, not operational certification (`LP-CON-004`).

## Related notes

- [Conformance harness](../conformance/conformance-harness.md)
- [Profiles and tests](../conformance/profiles-and-tests.md)
- [Conformance CLI](conformance-cli.md)
- [Access profiles](../core/architecture/access-profiles.md)
