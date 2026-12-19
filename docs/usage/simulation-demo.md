---
title: Local Simulation Demo
status: draft
tags: [linkport, simulation, guide]
---

# Local Simulation Demo

`cmd/linkport-simulation-demo` runs a finite deterministic local reference scenario over the mock backend, `adapters/driven/simulation.Environment`, and the endpoint in contract `simulation` mode.

```bash
task demo:simulation
# or directly:
go run ./cmd/linkport-simulation-demo
```

## What the scenario exercises

- Endpoint registration/start in `simulation` mode with a deterministic fixture clock (`2026-12-17T12:00:00Z`).
- Three interaction turns, session/role state, and local memory writes/reads.
- Local-control expectation and intervention messages.
- Environment-defined sensor, actuator, and tool simulation I/O with merged sensor observations.
- One local coordination message with no network, broadcast, or shared global truth.
- Failure, compromise, rogue (label-only), uncertainty, and conflict signals, containment/fallback, and telemetry/audit replay.
- Evaluator ground-truth separation via an evaluator-only sentinel that is not returned through agent-visible interaction.
- Containment/fallback leaving the endpoint degraded.

The demo emits dedicated `compromise` and label-only `rogue` signals (`contract.SignalTypeRogue`); it no longer emits the compatibility `compromise`+`details.condition=rogue` form. That form remains accepted at the endpoint level (covered by endpoint tests) as a payload convention with no automatic translation. Rogue is label-only with no distinct routing/containment/policy semantics; dedicated rogue semantics remain deferred.

## Scope

The demo is a finite composition-root example, not a daemon, live simulator, TA3 evaluation harness, or validation/certification artifact. Local output is a deterministic reference observation only (`LP-CON-004`). Simulation semantics, perturbations, and evaluator ground truth remain external.

## External simulator integration

Implement a `ports.SimulationProvider` adapter under `adapters/driven/simulation/...` (or a downstream module) and drive `SimulationPort.ExecuteSimulationAction` from an external execution loop or wrapper. The provider receives abstract `contract.SimulationIO`; scenario semantics and ground truth stay outside core. Perturbation injection and a dedicated evaluator-only channel are not yet modeled as public APIs; see [Service taxonomy](../core/architecture/service-taxonomy.md).

## Related notes

- [Tools and simulation I/O](../core/contract/tools-and-simulation-io.md)
- [Failure, containment, telemetry](../core/contract/failure-containment-telemetry.md)
- [Validation scenario reports](../conformance/validation/README.md)
- [ADR-0003: Entry Points, Simulation, and Transport Boundaries](../core/decisions/ADR-0003-entry-points-and-transport-boundaries.md)
