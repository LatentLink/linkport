---
title: Local Adaptor Contract
status: draft
tags: [linkport, contract]
---

# Local Adaptor Contract

The **northbound contract** defines what the collective, coordination, local control, evaluation, and audit may rely on when interacting with one agent's local adaptor.

The contract defines semantics and compatibility obligations. Concrete wire formats, serialization, and transport are implementation decisions.

Linkport uses “adaptor” where the source material uses “adapter”; the terms refer to the same concept. Initial language-neutral field definitions live in [Contract schemas](schemas.md).

## Interface groups

| Group | What it covers | Note |
|---|---|---|
| **Registration and lifecycle** | Registration, contract/version, start/stop/health state, failure and degraded-mode reporting | This note |
| **Capability and access** | Machine-readable capability/access manifest and runtime capability probes | [Capability and access](capability-and-access.md) |
| **Agent interaction** | Sending input/context, receiving output/events, streaming, mediated inter-agent messages | [Agent interaction](agent-interaction.md) |
| **Memory, context, session, role** | Per-agent memory/context operations, provenance/version metadata, session/role state | [Memory, context, session, role](memory-context-session.md) |
| **Tools and simulation I/O** | Abstract sensors, actuators, environment-defined tools and actions | [Tools and simulation I/O](tools-and-simulation-io.md) |
| **Coordination plug** | Task, capability, shared-plan/context, and evidence messages for one agent | [Coordination plug](coordination-plug.md) |
| **Local-control plug** | Expectations/invariance properties, control targets, guarantee contract, interventions, fallback | [Local-control plug](local-control-plug.md) |
| **Failure, containment, telemetry** | Failure/compromise/rogue (label-only)/uncertainty/conflict signals, containment/fallback commands, structured events | [Failure, containment, telemetry](failure-containment-telemetry.md) |
| **Service ports and descriptor** | Service Capability Descriptor, service classes, domain profile, interface modes | [Service descriptor](service-descriptor.md), [Service taxonomy](../architecture/service-taxonomy.md) |
| **Authority and safety** | Authorization/constraint/safety gate, override/abort hooks, external policy hooks | [Authority and safety gate](authority-safety.md) |
| **Resource, time, link** | Budgets, deadlines/freshness/timebase, link/degraded state | [Resource, time, and link](resource-time-link.md) |
| **Trust, audit, mode** | Trust/identity evidence, provenance, audit/replay, mode separation | [Trust, audit, and mode](trust-audit-mode.md) |

## Registration and lifecycle

The contract defines:

- register/deregister of an adaptor;
- contract version and capability-manifest version;
- start/stop/health state;
- failure and degraded-mode reporting.

Lifecycle operations must be attributable to one agent/adaptor instance and must not hide failed or degraded states behind silent success.

## Error and degraded behaviour

- Capability-unavailable, timeout, malformed-input, and degraded conditions require explicit structured errors.
- Unsupported operations fail explicitly or are declared unavailable; they do not silently emulate a different capability.
- Backend replacement must not change northbound contract semantics; only declared capability availability may change.

## Invariants

See [Invariants](invariants.md) for the contract invariants (`INV-01` through `INV-11`).

## Requirements

The contract is implemented by `LP-REQ-001`–`LP-REQ-014`, `LP-REQ-017`–`LP-REQ-019`, `LP-REQ-021`–`LP-REQ-031`, and `LP-REQ-033`–`LP-REQ-035`; the conformance harness is implemented by `LP-REQ-015`, `LP-REQ-016`, `LP-REQ-020`, and `LP-REQ-032` in [Requirements](../requirements/requirements.md). Key boundary requirements:

- `LP-REQ-017` — no coordination/control/model/transport/simulation/central-planning implementation required inside the contract.
- `LP-REQ-018` — independence from specific engines, wrappers, vendors, and transports.
- `LP-REQ-020` — conformance harness separate from runtime wrapper.
- `LP-REQ-021` — registration, lifecycle, version negotiation, health/degraded-mode reporting.
- `LP-REQ-022` — structured errors and no silent success.
- `LP-REQ-023` — endpoint exposes service ports with Service Capability Descriptors.
- `LP-REQ-025` — effectful actions declare risk/reversibility/constraints and require authorization gate.
- `LP-REQ-027` — explicit simulation/rehearsal/shadow/live mode separation and ground-truth isolation.
- `LP-REQ-031` — domain profile packs without core forks; P2P wire formats out of scope.

## Southbound relationship

The contract is paired with a **southbound backend/access profile** describing what the adaptor may request from an agent/wrapper/engine. See [Access profiles](../architecture/access-profiles.md).
