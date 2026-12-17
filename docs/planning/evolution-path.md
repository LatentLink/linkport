---
title: Evolution Path
status: draft
tags: [linkport, build-out, roadmap, production]
---

# Evolution Path

Canonical milestone status, dependencies, and exit gates are tracked in [ROADMAP.md](../../ROADMAP.md); active agent work is in [TASKS.md](../../TASKS.md).

Path from research-grade contract to production-grade, cross-domain Linkport adapter.

## Stage 0 — Core contract foundation

- Finalize core terminology, manifests, interface groups, schemas, invariants, and access profiles.
- Mock/reference endpoint/backend and conformance harness.
- Lock `LP-REQ-001`–`LP-REQ-022` IDs and traceability.

## Stage 1 — Core v0.2 service model

- Add endpoint + service-port model and service taxonomy.
- Extend capability manifest into Service Capability Descriptor (`LP-REQ-023`–`LP-REQ-025`).
- Add query/observe/subscribe/stream/event/command/long-running semantics and dynamic service/version handling (`LP-REQ-024`, `LP-REQ-026`, `LP-REQ-030`, `LP-REQ-033`).
- Add authority/safety gate, modes/visibility, resource/time/link envelope, trust/audit fields (`LP-REQ-025`–`LP-REQ-029`, `LP-REQ-034`).
- Update schemas, invariants, and mock services.

## Stage 2 — Domain profile packs

- Define generic profile + air/land/sea/space/logistics/effects profiles.
- Add descriptors, mock domain services, and domain conformance criteria (`LP-REQ-031`).
- Keep core domain-neutral; review taxonomy for any gap before adding core branches.

## Stage 3 — Production conformance harness

- Add production profiles: safety/effectful, degraded/offline, resource/timing, live/sim separation, trust/audit, cross-domain (`LP-REQ-032`).
- Preserve DICE-grade tests: sparse comms, partial observability, failure/compromise fractions, role coherence, controlled emergence, recovery (`LP-REQ-035`).
- Add negative tests: missing/expired authorization, invalid mode transition, stale data, resource budget violation, ground-truth leak.

## Stage 4 — Reference bindings

- Open/deep model backend and closed/shallow agent API.
- Generic sensor/perception, actuator/effector, mission/logistics, policy/authority, link/resource, simulation bindings.
- Southbound bindings remain separate packages; wire formats/transports are not core contract.

## Stage 5 — Production hardening

- Security/trust integration, audit/replay, versioning/deprecation, resource budgets, fail-safe/degraded behavior, assurance evidence.
- Domain bindings and operational integration (separate from core).
- Cross-domain interoperability demonstrations.

## Stage 6 — Validation

- DICE simulation metrics and controlled-emergence experiments.
- Production assurance scenarios and domain safety/legal/operational review.
- Do not conflate DICE program simulation conformance with operational certification.

## Stage 7 — Executable entry points and integration boundaries

- Record entry-point/transport/simulation decisions in an ADR; stay library-first.
- Add the reference conformance CLI and remove premature endpoint/transport placeholders.
- Add a finite local simulation-mode demo runner and transport-agnostic P2P driving bridge outside core.
- Preserve DICE sparse/partial/no-shared-truth, failure/containment, controlled-emergence telemetry, and ground-truth separation properties.

## Stage 8 — Documentation modularization and DICE alignment

- Separate task-oriented guides, reference material, and DICE alignment mapping from conceptual/normative notes.
- Keep requirements, traceability, constraints, open questions, and conformance evidence canonical and single-source.

## Related notes

- [Roadmap](roadmap.md)
- [Build-out slices](build-out-slices.md)
- [Production context](../program/context/production-context.md)
- [Requirements](../core/requirements/requirements.md)
- [Production conformance profiles](../conformance/production-conformance-profiles.md)
