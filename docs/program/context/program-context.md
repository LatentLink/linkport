---
title: Program Context
status: draft
tags: [linkport, context, requirements]
---

# Program Context

This note summarizes the program constraints that Linkport is designed to respect. “The program” refers to the DARPA DICE context reconstructed in the LatentLink DICE source repository. Linkport is DICE-aligned research, but Linkport packages use their own names.

Upstream source material: <https://github.com/LatentLink/latentlink-dice>

## Core objective

The program targets **theory and algorithms for decentralized coordination and local inference control** so that heterogeneous AI agents can form a **scalable, adaptive, and resilient collective** that autonomously executes sustained, long-horizon missions in contested environments while remaining under control (§02 slide 4; §03 slide 5).

The intended human role is high-level mission assignment. After the initial mission assignment, the collective should operate without continuous human intervention (`Q3`, `Q90`).

## Controlled emergence

The program targets **controlled emergence**, not unmanaged emergence (§02 slide 4). Source material states:

- Isolated, self-evolving collectives of agents are expected to experience alignment drift, coherence loss, forked/impaired reasoning, entropy growth, and emergent misbehaviour over time (§06 slide 8; transcript `13:11–16:05`).
- “Controlled” means **stochastic convergence with statistical guarantees**, maintaining mission alignment and role coherence within bounds — not forcing a single predictable outcome (`Q11`).
- Controlled emergence is evaluated through a structured, metric-driven TA3 process based primarily on measurable collective performance (`Q4`).

This is why Linkport requires failure/uncertainty signals (`LP-REQ-008`), persistent session/role state (`LP-REQ-013`), and telemetry for drift, conflict, and control interventions (`LP-REQ-010`).

## Required collective properties

| Property | Program expectation | Source anchor |
|---|---|---|
| **Scalable** | Long-horizon complex missions; share mission goals and intent across many role-specialized agents; maintain coherence | §03 slide 5 |
| **Adaptable** | Rapid decentralized decisions and role reconfiguration in high-tempo environments | §03 slide 5 |
| **Resilient** | Tolerate uncertainty; survive drop-offs under contested/degraded conditions; handle failures, compromise, rogue agents, broken links, conflicting information | §03 slide 5; transcript `04:43–05:16` |
| **Plug-and-play** | Integrate heterogeneous, multi-vendor, multimodal agents across architectures and vendors | §03 slide 5; Q47, Q65, Q75, Q107 |

## System assumptions

- **Partial observability:** agents have local views and partially synchronized world models; agents are not aware of the full collective state (§03 slide 5; transcript `03:54–04:28`; `Q73`).
- **Sparse communication:** agents do not communicate with everyone (`Q72`).
- **No shared truth:** bandwidth limits prevent a single shared world model; the collective must operate without assuming one global truth (§03 slide 5; transcript `03:54–04:28`).
- **Local decisions:** each agent decides from its local observation and world model (§03 slide 5).
- **Comms-limited/denied environments** are in scope (`Q97`).

## Local adaptor

Each agent has a **local adaptor** containing two components:

1. **Peer-to-peer coordination** — distributed task planning and robust fusion of context/information.
2. **Local inference control** — constrain emergent behavior, keep individual agents coherent over time, and keep the collective mission-aligned.

The adaptor interfaces locally with one agent, controls that agent, and mediates conversations between agents (§03 transcript `05:32–06:13`; §07 slide 9; transcript `16:33–18:28`).

## Coordination–control coupling

TA1 coordination and TA2 local inference control are deeply coupled:

- Coordination sets expectations/invariance properties for the controller.
- The controller returns a **guarantee contract** describing what it can achieve.
- Coordination is designed around that guarantee.
- Coordination and control are jointly developed (§12 slide 14; transcript `31:06–31:46`; Q30, Q61).

## Heterogeneity and access

- Agents may be LLMs, VLMs, VLAs, and mixed modalities (`Q47`, `Q75`, `Q107`).
- Agents are supplied by the TA3/evaluation performer, not constructed by TA1/TA2 teams (`Q79`).
- Closed-model access is limited to standard agentic-framework capabilities, not deep internal states (`Q69`).
- Underlying models are fixed; learning may occur through adaptor-controlled memory (`Q95`). Fine-tuning/adaptation questions (`Q24`, `Q25`) remain unresolved.
- The local adaptor should be vendor-agnostic; multi-vendor interoperability is a strength (`Q65`).

## Failure and evaluation constraints

- Failure conditions include agent failure/drop-off, compromise, rogue agents, broken links, benign and malicious conflicting information, and adversarial manipulation of local models/information (`§03 slide 5`; `Q13`, `Q15`, `Q53`).
- Evaluation is simulation-only; physical platforms, real-world experiments, hardware acquisition, and GFE compute are out of scope (`Q8`, `Q17`, `Q32`, `Q42`).
- Program scale and metric targets are notional and may be refined by TA3 use cases (`§14`; `Q77`).

See also: [Failure and adversary model](failure-and-adversary-model.md), [Evaluation and simulation](evaluation-and-simulation.md), [What the local adaptor solves](local-adaptor-problem.md).
