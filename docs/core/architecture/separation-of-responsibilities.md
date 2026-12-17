---
title: Separation of Responsibilities
status: draft
tags: [linkport, architecture, boundaries]
---

# Separation of Responsibilities

Linkport keeps concerns separated so the contract does not become a monolithic system spec.

| Component | Owns | Must not own |
|---|---|---|
| **Inference engine** | Model execution: tokens, logits, activations, KV/context, optional low-level hooks | Mission semantics, roles, coordination, control policy |
| **Runtime wrapper / control-plane host** | Model lifecycle, sessions, scheduling, process/GPU isolation, stable API, capability probes, backend telemetry | Peer coordination, mission alignment, controller algorithms |
| **Local adaptor** | Contract-defined boundary: capability/access, agent interaction, memory/context/session/role, tools/simulation I/O, coordination plug, local-control plug, failure/containment hooks, telemetry | Model execution internals, coordination/control algorithm internals |
| **Conformance harness** | Independent tests, mock/reference implementations, pass/fail conformance reporting | Runtime hosting, mission-performance evaluation |
| **Domain profile pack** | Domain-specific service descriptors, constraints, mock services, conformance criteria, binding assumptions | Core contract forks; P2P wire formats; autonomy/policy logic |
| **Southbound binding/driver** | Provider-specific adapter for a sensor, actuator, mission system, database, vendor API, link, or simulation | Northbound semantic contract; core branches |
| **Policy/authority service** | ROE, authorization, constraint/safety decisions | Linkport contract implementation; domain targeting/engagement logic |
| **P2P overlay/transport** | Wire formats, routing, discovery, transport | Service semantics; domain profiles |

## Boundary consequences

- The contract does not require coordination algorithms, local-control algorithms, model execution, transport implementation, simulation semantics, or centralized planning to reside inside the adaptor contract (`LP-REQ-017`).
- The contract is independent of any specific inference engine, runtime wrapper, model vendor, or transport (`LP-REQ-018`).
- Coordination and local-control implementations can be replaced behind their plugs without changing the agent-interaction or capability-manifest contracts.
- A runtime wrapper API is not the contract. The contract is defined first; backends implement profiles behind it.
- The local adaptor does not enforce policy-level containment or mission alignment itself; it exposes hooks and telemetry for the layers that do.
- P2P wire formats, transport, routing, and discovery are out of scope; the contract is transport-agnostic.
- Domain profile packs extend descriptors/conformance but never fork or bypass core northbound semantics (`LP-CON-006`).
- Policy/ROE/engagement decisions are external; the contract carries references and gates effectful actions (`LP-CON-005`).
- DICE program simulation conformance is distinct from production operational certification (`LP-CON-004`).

## Related notes

- [Architecture overview](architecture-overview.md)
- [Runtime wrapper vs conformance harness](runtime-wrapper-vs-conformance.md)
- [Access profiles](access-profiles.md)
- [Invariants](../contract/invariants.md)
- [Requirements](../requirements/requirements.md)
