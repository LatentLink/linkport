---
title: Traceability
status: draft
tags: [linkport, requirements, traceability]
---

# Traceability

Requirement-to-source mapping for Linkport. Upstream source material: <https://github.com/LatentLink/latentlink-dice>.

| Requirement | Primary source anchors | Linkport notes |
|---|---|---|
| `LP-REQ-001` | §03 slide 5; §04 slide 6; Q47, Q65, Q69, Q75, Q79, Q107; stack `04`/`09` | [Capability and access](../contract/capability-and-access.md), [Access profiles](../architecture/access-profiles.md) |
| `LP-REQ-002` | Q65, Q69; §10 slide 12; §11 slide 13 | [Access profiles](../architecture/access-profiles.md) |
| `LP-REQ-003` | §03 slide 5; Q47, Q65, Q69; stack `04`/`09` | [Capability and access](../contract/capability-and-access.md) |
| `LP-REQ-004` | §03 transcript `05:32–06:13`; §07 slide 9; Q76 | [Agent interaction](../contract/agent-interaction.md) |
| `LP-REQ-005` | §10 slide 12; Q95; §03 slide 5; stack `03` | [Memory, context, session, role](../contract/memory-context-session.md) |
| `LP-REQ-006` | §07 slide 9; §08 slide 10; Q31, Q98 | [Coordination plug](../contract/coordination-plug.md) |
| `LP-REQ-007` | §12 slide 14; transcript `31:06–31:46`; §10 slide 12 | [Local-control plug](../contract/local-control-plug.md) |
| `LP-REQ-008` | §03 slide 5; §06 slide 8; §08 slide 10; Q4, Q11, Q13, Q53; stack `06` | [Failure, containment, telemetry](../contract/failure-containment-telemetry.md); Order-0 O0-03 label-only `rogue` signal implemented as `contract.SignalTypeRogue` with no distinct routing/containment/policy semantics; `compromise` + `details.condition=rogue` remains an accepted payload convention (not automatic translation) |
| `LP-REQ-009` | §03 slide 5; Q13; §06 slide 8; stack `06` | [Failure, containment, telemetry](../contract/failure-containment-telemetry.md) |
| `LP-REQ-010` | §10 slide 12; §13/§14; stack `07`/`09` | [Failure, containment, telemetry](../contract/failure-containment-telemetry.md) |
| `LP-REQ-011` | stack `07`/`09` (engineering synthesis; ground-truth isolation open question; ownership unconfirmed) | [Failure, containment, telemetry](../contract/failure-containment-telemetry.md), [Verification and validation](../../conformance/verification-and-validation.md) |
| `LP-REQ-012` | Q85, Q108, Q114; §13 slide 15 | [Tools and simulation I/O](../contract/tools-and-simulation-io.md) |
| `LP-REQ-013` | §06 slide 8; Q11, Q50; §10 slide 12; §14 slide 16 | [Memory, context, session, role](../contract/memory-context-session.md) |
| `LP-REQ-014` | Q65, Q69, Q79; stack `09` | [Profiles and tests](../../conformance/profiles-and-tests.md) |
| `LP-REQ-015` | stack `07`/`09`; Q91 | [Conformance harness](../../conformance/conformance-harness.md) |
| `LP-REQ-016` | Q79; Q5, Q91 | [Conformance harness](../../conformance/conformance-harness.md) |
| `LP-REQ-017` | §07 slide 9; §12 slide 14; stack scope boundaries; Q37/Q38 open | [Local Adaptor Contract](../contract/local-adaptor-contract.md), [Separation of responsibilities](../architecture/separation-of-responsibilities.md) |
| `LP-REQ-018` | Q65, Q76; §03 slide 5 | [Local Adaptor Contract](../contract/local-adaptor-contract.md), [Access profiles](../architecture/access-profiles.md) |
| `LP-REQ-019` | Q69, Q79 | [Agent interaction](../contract/agent-interaction.md), [Access profiles](../architecture/access-profiles.md) |
| `LP-REQ-020` | stack `09`; engineering synthesis | [Runtime wrapper vs conformance harness](../architecture/runtime-wrapper-vs-conformance.md) |
| `LP-REQ-021` | §03 slide 5; §07 slide 9; Q65, Q79; stack `04`/`09` | [Local Adaptor Contract](../contract/local-adaptor-contract.md), [Contract schemas](../contract/schemas.md) |
| `LP-REQ-022` | §03 slide 5; Q13; stack `06`/`09` | [Local Adaptor Contract](../contract/local-adaptor-contract.md), [Contract schemas](../contract/schemas.md) |
| `LP-REQ-023` | Linkport production extension (proposal); [Service descriptor](../contract/service-descriptor.md), [Service taxonomy](../architecture/service-taxonomy.md) | [Endpoint and service model](../architecture/endpoint-service-model.md), [Contract schemas](../contract/schemas.md) |
| `LP-REQ-024` | Linkport production extension (proposal); [Service taxonomy](../architecture/service-taxonomy.md), [Service descriptor](../contract/service-descriptor.md) | [Service descriptor](../contract/service-descriptor.md) |
| `LP-REQ-025` | Linkport production extension (proposal); §03 slide 5; Q11; [Authority and safety gate](../contract/authority-safety.md) | [Authority and safety gate](../contract/authority-safety.md) |
| `LP-REQ-026` | Linkport production extension (proposal); Q3, Q90; stack `08`; [Authority and safety gate](../contract/authority-safety.md) | [Authority and safety gate](../contract/authority-safety.md), [Constraints](constraints.md) |
| `LP-REQ-027` | Linkport production extension (proposal); Q5, Q11; LP-REQ-011; [Trust, audit, and mode](../contract/trust-audit-mode.md) | [Trust, audit, and mode](../contract/trust-audit-mode.md) |
| `LP-REQ-028` | Linkport production extension (proposal); Q72, Q73, Q97; stack `00`/`01`; [Resource, time, and link](../contract/resource-time-link.md) | [Resource, time, and link](../contract/resource-time-link.md) |
| `LP-REQ-029` | Linkport production extension (proposal); Q13, Q53; stack `06`/`09`; [Trust, audit, and mode](../contract/trust-audit-mode.md) | [Trust, audit, and mode](../contract/trust-audit-mode.md) |
| `LP-REQ-030` | Linkport production extension (proposal); §03 slide 5; Q65; [Endpoint and service model](../architecture/endpoint-service-model.md) | [Endpoint and service model](../architecture/endpoint-service-model.md) |
| `LP-REQ-031` | Linkport production extension (proposal); §03 slide 5; Q65, Q76; [Domain profiles](../architecture/domain-profiles.md) | [Domain profiles](../architecture/domain-profiles.md) |
| `LP-REQ-032` | Linkport production extension (proposal); [Production conformance profiles](../../conformance/production-conformance-profiles.md) | [Production conformance profiles](../../conformance/production-conformance-profiles.md) |
| `LP-REQ-033` | Linkport production extension (proposal); [Contract schemas](../contract/schemas.md), [Local Adaptor Contract](../contract/local-adaptor-contract.md) | [Contract schemas](../contract/schemas.md) |
| `LP-REQ-034` | Linkport production extension (proposal); §10/§14; stack `09`; [Trust, audit, and mode](../contract/trust-audit-mode.md) | [Trust, audit, and mode](../contract/trust-audit-mode.md) |
| `LP-REQ-035` | §03 slide 5; §05; §07; §08; §10; §12; §14; Q11, Q72, Q73, Q97; Linkport production extension | [Production conformance profiles](../../conformance/production-conformance-profiles.md), [Requirements](requirements.md) |

## Invariant mapping

| Invariant | Primary requirement(s) |
|---|---|
| `INV-01` | `LP-REQ-001`, `LP-REQ-021` |
| `INV-02` | `LP-REQ-003` |
| `INV-03` | `LP-REQ-018`, `LP-REQ-030` |
| `INV-04` | `LP-REQ-004` |
| `INV-05` | `LP-REQ-011`, `LP-REQ-027` |
| `INV-06` | `LP-REQ-017`, `LP-REQ-031` |
| `INV-07` | `LP-REQ-022` |
| `INV-08` | `LP-REQ-025`, `LP-REQ-027` |
| `INV-09` | `LP-REQ-027`, `LP-REQ-034` |
| `INV-10` | `LP-REQ-024`, `LP-REQ-025`, `LP-REQ-034` |
| `INV-11` | `LP-REQ-031`, `LP-REQ-035` |

Implementation and verification evidence is recorded in the [Conformance and Milestone Evidence Log](../../conformance/evidence.md).

## Broader source map

See [Source map](../../program/context/source-map.md) for DICE section/Q&A mapping to Linkport context notes.
