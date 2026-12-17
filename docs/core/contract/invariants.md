---
title: Invariants
status: draft
tags: [linkport, contract, invariants]
---

# Invariants

These invariants hold across profiles and implementations.

| ID | Invariant |
|---|---|
| **INV-01** | Every successful operation on a declared capability is attributable to one agent/adaptor instance. |
| **INV-02** | Capability-manifest claims and runtime probe outcomes are traceable and comparable. |
| **INV-03** | Backend replacement does not change northbound contract semantics; only declared capability availability may change. |
| **INV-04** | The adaptor does not expose transport-specific mechanics to northbound callers. |
| **INV-05** | Agent-visible state and evaluator-only state remain distinguishable. |
| **INV-06** | Coordination and local-control implementations can be replaced behind their plugs without changing the agent-interaction or capability-manifest contracts. |
| **INV-07** | Contract failures are reported as structured events/errors, not hidden in logs. |
| **INV-08** | Effectful actions require a valid authorization gate and explicit mode; otherwise they are refused with a structured error. |
| **INV-09** | Live mode never exposes evaluator ground truth; mode and visibility are explicit and audited. |
| **INV-10** | Query/observe interfaces are read-only; effectful operations use command/long-running semantics and emit audit evidence. |
| **INV-11** | Domain profile packs extend descriptors and conformance only; they do not alter core northbound semantics or prescribe wire formats. |

## Invariant-to-requirement mapping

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

## Related

- [Local Adaptor Contract](local-adaptor-contract.md)
- [Requirements](../requirements/requirements.md)
- [Conformance harness](../../conformance/conformance-harness.md)
