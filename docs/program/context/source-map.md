---
title: Source Map
status: draft
tags: [linkport, context, traceability]
---

# Source Map

Upstream program source material is maintained in the LatentLink DICE source repository:

**<https://github.com/LatentLink/latentlink-dice>**

Linkport summarizes only the program context relevant to the local adaptor boundary. This note maps the relevant source anchors to Linkport notes.

| Source / note | What it informs | Linkport notes |
|---|---|---|
| §02 slide 4; §03 slide 5; transcript `03:54–04:28`, `04:43–05:16` | Collective objective/properties, partial observability, sparse comms, no shared truth, failure/adversary conditions | [Program context](program-context.md), [Failure and adversary model](failure-and-adversary-model.md) |
| §03 transcript `05:32–06:13`; §07 slide 9; transcript `16:33–18:28` | Local adaptor per agent; interfaces/controls agent; mediates inter-agent conversation; coordination + local inference control components | [What the local adaptor solves](local-adaptor-problem.md), [Architecture overview](../../core/architecture/architecture-overview.md), [Local Adaptor Contract](../../core/contract/local-adaptor-contract.md) |
| §04 slide 6; transcript `06:25–07:00` | Foundation model → agent wrapping with roles, memory, tools; heterogeneous modalities | [Agent interaction](../../core/contract/agent-interaction.md), [Memory, context, session, role](../../core/contract/memory-context-session.md) |
| §05 slide 7; transcript `08:38–12:30` | Scalability/adaptability/resilience limitations, mission complexity, compromise propagation, attention/context and hallucination bottlenecks | [Program context](program-context.md), [Requirements](../../core/requirements/requirements.md), [Open questions and tensions](../../core/requirements/open-questions-and-tensions.md) |
| §06 slide 8; transcript `13:11–16:05`; `Q11` | Controlled emergence, drift/entropy, misaligned emergent behaviours, statistical bounds | [Program context](program-context.md), [Failure and adversary model](failure-and-adversary-model.md), [Requirements](../../core/requirements/requirements.md) |
| §08 slide 10; transcript `19:17–22:21` | Peer-to-peer coordination protocol, distributed decomposition, adaptation/containment, TA1 metrics | [Coordination plug](../../core/contract/coordination-plug.md), [Requirements](../../core/requirements/requirements.md) |
| §09 slide 11; transcript `22:30–24:33` | Decentralized decomposition evidence; consensus robustness to false information; mechanism design and gaming concerns | [Coordination plug](../../core/contract/coordination-plug.md), [Constraints](../../core/requirements/constraints.md) |
| §10 slide 12; §11 slide 13; transcript `24:44–29:28` | TA2 local control, open/closed access, role/activation steering, proxy/UQ, single-request limitation | [Local-control plug](../../core/contract/local-control-plug.md), [Access profiles](../../core/architecture/access-profiles.md) |
| §12 slide 14; transcript `31:06–31:46` | Coordination↔control expectations/invariance properties ↔ guarantee contract; integrated local adaptor | [Local-control plug](../../core/contract/local-control-plug.md), [Coordination plug](../../core/contract/coordination-plug.md) |
| §13 slide 15; §14 slide 16; transcript `31:54–37:29` | TA3 simulation/experiments, failure/adversary injection, metrics/notional targets, interaction complexity | [Evaluation and simulation](evaluation-and-simulation.md) |
| `Q3`, `Q90`, `Q11`, `Q13`, `Q15`, `Q26`, `Q53`, `Q65`, `Q69`, `Q72`, `Q73`, `Q79`, `Q85`, `Q95`, `Q97`, `Q107`, `Q108`, `Q114` | Human mission role; controlled emergence; resilience levels; adversary focus; heterogeneity; closed-model access; sparse/partial comms; TA3-provided agents; simulation I/O; fixed models/memory; comms-denied scope; modalities | [Program context](program-context.md), [Failure and adversary model](failure-and-adversary-model.md), [Evaluation and simulation](evaluation-and-simulation.md), [Requirements](../../core/requirements/requirements.md) |

## Related LatentLink capability-stack notes

The capability-stack documentation lives in the LatentLink DICE repository. Relevant layers:

- `04 — Agent Execution / Inference` — primary layer ownership: heterogeneous agent/model adapters, local adaptor boundary, capability manifests, access probes, simulation I/O, vendor-agnostic interoperability.
- `09 — Observability / Audit / Interoperability` — conformance test suite, capability registry, assumptions/configuration traceability, reproducibility.
- `07 — Evaluation / Digital Society`, `06 — Resilience / Trust / Controlled Emergence`, `02 — Coordination / Agreement`, `05 — Local Control / Alignment` — evaluation ownership, resilience/adversary hooks, coordination/control interfaces and boundaries.

## Production extension note

Production/cross-domain requirements (`LP-REQ-023`–`LP-REQ-035`) are Linkport engineering extension proposals, not DICE program requirements. They are anchored to DICE properties where applicable (sparse/partial operation, resilience, failure/adversary handling, controlled emergence, no central planner/global truth) but must not be presented as DICE program validation. See [Production and cross-domain context](production-context.md) and [Requirements](../../core/requirements/requirements.md).

See [Traceability](../../core/requirements/traceability.md) for requirement-to-source mapping.
