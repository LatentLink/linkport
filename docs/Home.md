---
title: Linkport Documentation
status: active
tags: [linkport, home]
---

# Linkport Documentation

Linkport defines a vendor-agnostic Local Adaptor Contract and an independent conformance harness for heterogeneous agent collectives.

## Documentation areas

| Area | Purpose | Start here |
|---|---|---|
| **Core** | Normative contract, architecture, schemas, requirements, ADRs, and implementation reference | [Core Home](core/Home.md) |
| **Conformance** | Harness, profiles, validation scenarios, reports, and evidence | [Conformance Home](conformance/Home.md) |
| **Usage** | Quickstarts, API examples, recipes, troubleshooting, CLI, simulation, and P2P integration | [Usage Home](usage/Home.md) |
| **Program** | DICE context, failure/evaluation constraints, glossary, source map, and alignment | [Program Home](program/Home.md) |
| **Planning** | Milestone narrative, build-out slices, and evolution path | [Planning Home](planning/Home.md) |

Canonical repository planning lives in [ROADMAP.md](../ROADMAP.md) and [TASKS.md](../TASKS.md). Shared diagrams live in [`assets/images/`](assets/images/). Upstream program context: <https://github.com/LatentLink/latentlink-dice>.

## Recommended paths

- **Newcomer / researcher:** [Core Home](core/Home.md) → [Architecture overview](core/architecture/architecture-overview.md) → [Local Adaptor Contract](core/contract/local-adaptor-contract.md) → [Requirements](core/requirements/requirements.md).
- **Adapter implementer:** [Usage Home](usage/Home.md) → [Quickstart](usage/quickstart.md) → [Services and authorization](usage/services-and-authorization.md) → [Access-profile adapters](usage/access-profile-adapters.md) → [Custom conformance subject](usage/custom-subject.md).
- **Integration engineer (P2P / simulation):** [P2P integration](usage/p2p-integration.md) → [Local simulation demo](usage/simulation-demo.md) → [ADR-0003](core/decisions/ADR-0003-entry-points-and-transport-boundaries.md).
- **Conformance user / operator:** [Conformance Home](conformance/Home.md) → [Conformance CLI](usage/conformance-cli.md) → [Production profiles](conformance/production-conformance-profiles.md) → [Validation reports](conformance/validation/README.md).
