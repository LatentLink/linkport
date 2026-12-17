---
title: Production and Cross-Domain Context
status: draft
tags: [linkport, context, production, domains]
---

# Production and Cross-Domain Context

Linkport starts from DICE-aligned research requirements and targets a production-grade adapter that can serve heterogeneous mission systems across domains.

## Two scopes, clearly separated

| Scope | What it means | Constraint |
|---|---|---|
| **DICE-aligned program context** | Requirements and properties reconstructed from the LatentLink DICE repository: sparse communication, partial observability, no shared truth, heterogeneous agents, failure/adversary conditions, long-horizon role coherence, controlled emergence, simulation-only evaluation. | Program metrics/targets are notional; the program is simulation-only and does not supply physical platforms, hardware, or GFE compute (`Q8`, `Q17`, `Q32`, `Q42`). |
| **Linkport production extension** | Domain-neutral contract and conformance work that extends the same architecture to production mission systems: drones, targeting/engagement workflows, submarines, logistics vehicles, satellites, and other service-providing platforms. | **Not a DICE program requirement or operational certification.** Production safety, security, authority, and domain assurance must be validated separately. |

Linkport preserves DICE-aligned properties while adding production-grade service semantics. It must never present production extension conformance as DICE program validation or operational certification.

## Why production needs more than an agent-centric contract

The research-grade contract treats an endpoint as an agent with capabilities/tools. Production platforms are composites:

- decision-making agents (LLM/VLM/VLA/classical autonomy);
- observation/perception services;
- actuators/effectors;
- communication/link state;
- safety and authority constraints;
- resource envelopes (compute, energy/fuel, thermal, storage, bandwidth);
- mission/logistics services;
- trust/identity and audit services.

A production-grade adapter therefore generalizes to **one endpoint with many service ports** and keeps the core contract domain-neutral. Domain-specific semantics belong in **domain profile packs** and southbound bindings.

## Production-grade principles

- **Domain-neutral core:** service classes, descriptors, profiles, and semantic contracts; no drone/submarine/satellite branches in the core.
- **P2P wire formats out of scope:** transport, routing, discovery protocol, and serialization are bindings/overlay concerns. The contract defines semantic interfaces and constraints.
- **Effectful actions are gated:** query/observe is separated from command/action; effectful services declare risk, reversibility, preconditions, constraints, and authorization requirements. External policy/authority services decide; the adaptor refuses ungated effectful actions.
- **Mode separation:** `simulation`, `rehearsal`, `shadow`, and `live` are explicit. Evaluator ground truth never crosses into live/agent-visible interfaces.
- **Resources and time are first-class:** budgets, deadlines, freshness, timebase, link state, and degraded/offline operation are declared and respected.
- **Audit and provenance are mandatory:** commands, authorizations, interventions, fallbacks, and mode transitions produce structured evidence; classification/visibility is explicit.
- **No central planner or global truth:** production extensions preserve DICE sparse/partial/no-shared-truth assumptions and do not introduce required central orchestration.

## Domain examples

See [Domain profiles](../../core/architecture/domain-profiles.md) for drone, targeting, submarine, logistics vehicle, and satellite mappings.

## Related notes

- [Endpoint and service model](../../core/architecture/endpoint-service-model.md)
- [Service taxonomy](../../core/architecture/service-taxonomy.md)
- [Domain profiles](../../core/architecture/domain-profiles.md)
- [Service descriptor](../../core/contract/service-descriptor.md)
- [Authority and safety gate](../../core/contract/authority-safety.md)
- [Production conformance profiles](../../conformance/production-conformance-profiles.md)
- [Evolution path](../../planning/evolution-path.md)
