---
title: DICE Alignment
status: draft
tags: [linkport, reference, dice, alignment]
---

# DICE Alignment

Mapping of the DARPA DICE program context to Linkport's contract, adapters, profiles, and entry points. Upstream source context is maintained in the LatentLink DICE source repository: <https://github.com/LatentLink/latentlink-dice> (stack layers under `docs/stack/`, presentation reconstruction and Q&A under `dice-vault/`).

Linkport is a LatentLink research project informed by DICE-aligned requirements. Production/cross-domain requirements (`LP-REQ-023`–`LP-REQ-035`) are Linkport engineering proposals, not DICE program requirements or operational certification (`LP-CON-004`).

## Stack layer alignment

| DICE layer | Linkport responsibility/artifact | Requirements/notes |
|---|---|---|
| **`01` P2P / Communication** | Transport-agnostic contract boundary; P2P driving bridge with injected transport/codec; sparse/peer-targeted coordination messaging; no broadcast/all-peers primitive; link state/degraded reporting | `LP-REQ-006`, `LP-REQ-028`, `adapters/driving/p2p`, [P2P integration](../usage/p2p-integration.md), `Q72`, `Q73`, `Q97` |
| **`02` Coordination / Agreement (TA1)** | Coordination plug for task/capability/shared-plan/context/evidence messages; no required central planner/broker/auctioneer; governance/open topology tensions preserved | `LP-REQ-006`, `LP-CON-001`, `Q31`, `Q98`; no-central-planner anchor §08 slide 10; `Q37`/`Q38` open |
| **`03` State / Context / Memory** | Per-agent memory/context/session/role state, provenance/version metadata, local-only state, coordination envelope provenance | `LP-REQ-005`, `LP-REQ-013`, `Q95`, `Q50`; [Memory, context, session, role](../core/contract/memory-context-session.md) |
| **`04` Agent Execution / Inference** | Local adaptor boundary, capability/access manifest and probes, open/deep vs closed/shallow reference adapters, abstract simulation I/O, external/TA3 agent wrapping | `LP-REQ-001`–`LP-REQ-004`, `LP-REQ-012`, `LP-REQ-014`, `LP-REQ-018`, `LP-REQ-019`, `LP-REQ-021`, `Q65`, `Q69`, `Q79`, `Q85`, `Q95`, `Q107`, `Q108`, `Q114` |
| **`05` Local Control / Alignment (TA2)** | Local-control plug for expectations/invariance properties, control targets, interventions/fallback; session/role state and uncertainty/coherence telemetry; guarantee-contract exchange obligation whose schema remains open | `LP-REQ-007`, `LP-REQ-013`, `Q11`, `Q50`, `Q69`, `Q95`; [Local-control plug](../core/contract/local-control-plug.md), [Schema protocol notes](../core/contract/schemas/protocol-notes.md) |
| **`06` Resilience / Trust / Controlled Emergence** | Failure/compromise/rogue (label-only)/uncertainty/conflict signals, containment/fallback hooks, trust/identity evidence and revocation/quarantine signals, bounded audit/replay, controlled-emergence telemetry, mode/authority gates | `LP-REQ-008`, `LP-REQ-009`, `LP-REQ-025`–`LP-REQ-029`, `LP-REQ-034`, `LP-REQ-035`, `Q11`, `Q13`, `Q53`; O0-03 label-only `rogue` v1 signal implemented; compromise+details remains an accepted payload convention (no automatic translation) |
| **`07` Evaluation / Digital Society (TA3)** | Verification vs validation separation, deterministic local validation scenarios, separate DICE-track/production-assurance reports, evaluator ground-truth separation guard, simulation-only caveat; Linkport does not own TA3 scenarios/metrics/truth | `LP-REQ-011`, `LP-REQ-027`, `LP-REQ-032`, `LP-REQ-035`, `LP-CON-004`, `Q4`, `Q5`, `Q8`, `Q11`, `Q26`, `Q77`, `Q91`; ground-truth ownership open |
| **`09` Observability / Audit / Interoperability** | Structured telemetry/events, typed audit/replay evidence, capability/conformance registry and profiles, reproducible report metadata/disclaimers, interface/schema conformance | `LP-REQ-010`, `LP-REQ-011`, `LP-REQ-014`–`LP-REQ-016`, `LP-REQ-020`, `LP-REQ-029`, `LP-REQ-034`, `LP-REQ-035`, `Q91` |
| **`00` Compute & Scale Runtime** | **No Linkport artifact** — runtime/inference scheduling/compute capacity remains external; Linkport doesn't define numeric thresholds (`LP-CON-002`) | Out of scope; Q42/Q56/Q77/Q89/Q96/Q106 |
| **`08` Mission / Application** | **No Linkport artifact** — human mission intent, policy/ROE/engagement decisions, and mission oversight remain external; contract exposes authority/constraint reference and gate hooks only | `LP-REQ-025`, `LP-REQ-026`, `LP-CON-005`, `Q3`, `Q14`, `Q27`, `Q29`, `Q90`, `Q93` |

## Required DICE properties and failure conditions

| DICE property/condition | Linkport mechanism/tests | Gaps/limits |
|---|---|---|
| **Scalable / Adaptable / Resilient / Plug-and-play** | Protocol-agnostic contract, dynamic service registration/substitution/versioning, backend replacement tests, degraded/offline/resource/timing profiles, open/closed/mock access profiles | Scale targets are notional/TA3-owned; Linkport does not provide a 100K-agent runtime (`LP-CON-002`) |
| **Sparse communication / partial observability / no shared truth** | Local decisions/interaction/memory, coordination queue without global broadcast, P2P bridge requires explicit single-peer scopes and rejects broadcasts, no central broker/registry | P2P topology/routing/discovery external; `Q37`/`Q38` open |
| **Failure / compromise / rogue / conflicting information** | Failure/compromise/uncertainty/conflict signals, containment/fallback, trust degraded reporting, audit evidence, DICE property suite (`LP-REQ-035`) | O0-03 label-only `rogue` v1 signal implemented in contract/endpoint; compromise+details remains an accepted convention (no automatic translation); dedicated semantics deferred |
| **Broken link / comms-degraded/denied** | Link state schemas, degraded/offline health/events, command readiness enforcement, offline-capable descriptor metadata | Transport/overlay detection external |
| **Controlled emergence / long-horizon coherence** | Session/role/memory state, role-coherence telemetry, local-control plug expectations/interventions, multi-turn checks | Controller algorithms external; guarantee-contract schema open; novelty/agility metrics TA3-owned |
| **Ground-truth separation** | Agent/evaluator visibility schemas, read-port evaluator refusal, negative conformance checks, simulation demo sentinel check | Engineering-synthesis guard, not a direct slide claim; ownership between environment/evaluation/adaptor open (`LP-REQ-011`) |
| **Simulation-only evaluation** | Abstract simulation I/O, deterministic mocks, local simulation demo, classified validation reports | Physical platforms/real-world experiments out of scope (`Q8`, `Q17`, `Q32`, `Q42`) |
| **Heterogeneous open/deep vs closed/shallow** | Access profiles, honest capability probes, open/deep optional hooks, closed/shallow deep refusal, external-agent wrapper | Long-horizon steering not assumed (`§11 slide 13`); model adaptation `Q95` vs `Q24`/`Q25` open |

## TA boundaries

- **TA1 (coordination):** coordination plug, P2P alignment, local-only/sparse behavior, no central planner/broker.
- **TA2 (local inference control):** local-control plug, session/role/memory state, uncertainty/coherence telemetry, open/closed hook honesty; control algorithms external.
- **TA3 (test/evaluation):** Linkport conformance verifies contract compliance; validation scenarios are local deterministic observations; TA3 owns simulation environments, scenarios, metrics, and ground truth.

## Source anchors

- DICE stack: `docs/stack/Home.md`, `docs/stack/Coverage Matrix.md`, layer directories `01`, `02`, `03`, `04`, `05`, `06`, `07`, `08`, `09`, `00`.
- Presentation anchors: §03 slide 5 (properties/no shared truth/local adaptor), §05, §06 slide 8, §07 slide 9, §08 slide 10, §10 slide 12, §12 slide 14, §13 slide 15, §14 slide 16.
- Q&A anchors: `Q3`, `Q4`, `Q5`, `Q8`, `Q11`, `Q13`, `Q14`, `Q17`, `Q24`, `Q25`, `Q26`, `Q27`, `Q29`, `Q31`, `Q32`, `Q37`, `Q38`, `Q42`, `Q50`, `Q53`, `Q56`, `Q65`, `Q69`, `Q72`, `Q73`, `Q77`, `Q79`, `Q85`, `Q89`, `Q90`, `Q91`, `Q93`, `Q95`, `Q96`, `Q97`, `Q98`, `Q106`, `Q107`, `Q108`, `Q114`.

See [Traceability](../core/requirements/traceability.md), [Constraints](../core/requirements/constraints.md), and [Open questions and tensions](../core/requirements/open-questions-and-tensions.md).
