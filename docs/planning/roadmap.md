---
title: Roadmap Narrative
status: draft
tags: [linkport, planning, roadmap]
---

# Roadmap

Canonical milestone status, dependencies, current position, and exit gates are tracked in [ROADMAP.md](../../ROADMAP.md). Active agent work is in [TASKS.md](../../TASKS.md); verification evidence is in [docs/conformance/evidence.md](../conformance/evidence.md).

For the staged rationale and scope behind the milestones, see [Evolution path](evolution-path.md).

## Ongoing risks to track

- Q95 vs Q24/Q25 fixed-model vs adaptation tension.
- Q37/Q38 hybrid/centralized coordination.
- Unknown TA3-provided agent interfaces (Q79).
- Simulation I/O and ground-truth-separation ownership.
- Backend hook availability and closed-model limits.
- Authorization lease/fail-closed semantics in degraded/offline operation.
- Schema/codegen drift and dependency-rule erosion.
- Keeping DICE program simulation validation separate from production assurance.
- Entry-point/transport boundary drift: CLI/demo/P2P bridges must stay outside core and avoid implying external/network conformance.
- Documentation sprawl or duplicated canonical contract/traceability content.
