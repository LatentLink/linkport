---
title: Constraints
status: draft
tags: [linkport, requirements, constraints]
---

# Constraints

These constraints bound the Linkport contract and build-out.

| ID | Constraint | Rationale / source |
|---|---|---|
| **LP-CON-001** | No requirement in this specification authorizes implementing a centralized planner, broker, or auctioneer inside the adaptor. The program's only-peer-to-peer interaction requirement also applies to the coordination component plugged in behind the plug (§08 slide 10). Coordination-topology questions `Q37`/`Q38` remain open/boilerplate-only. | §08 slide 10; Q37, Q38 |
| **LP-CON-002** | This specification sets no numeric performance thresholds. Program scale/metric values (§14) are notional and depend on TA3 use cases. | §14; Q77 |
| **LP-CON-003** | Capability declarations are not trust assertions. A peer or agent claiming a capability or identity is not thereby trusted; trust/containment policy is owned outside this contract. | §03 slide 5; Q13, Q53; stack `06`/`08` |
| **LP-CON-004** | The DICE program context is simulation-only. The production/domain extension is Linkport engineering scope, not a DICE program requirement or operational certification. | Q8, Q17, Q32, Q42; production extension |
| **LP-CON-005** | Linkport does not implement policy/ROE/engagement decisions, targeting logic, domain autonomy algorithms, P2P wire formats/transport/routing/discovery, or platform-specific driver internals. External services/bindings own them. | Linkport production extension; Q53; §08 slide 10 |
| **LP-CON-006** | Domain profile packs are semantic/conformance extensions and must not fork or bypass core contract semantics or introduce domain branches into the core. | Linkport production extension; [Domain profiles](../architecture/domain-profiles.md) |

## Scope boundaries

- Linkport does not define coordination/control algorithms, inference engines, runtime wrappers, transports, simulation semantics, or evaluation experiments.
- Linkport does not define mission assignment, ROE, or policy/authority decision logic; those live in mission/policy services (`Q3`, `Q90`; stack `08`). For production domains, the contract exposes authorization/constraint/safety-gate inputs and hooks.
- Linkport does not assume a specific engine, wrapper, vendor, or model family.
- Linkport does not assume deep internal access for closed models.
- Linkport does not impose central orchestration.

See [Requirements](requirements.md) and [Open questions and tensions](open-questions-and-tensions.md).
