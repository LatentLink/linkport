---
title: Build-Out Slices
status: draft
tags: [linkport, build-out, packages]
---

# Build-Out Slices

Small, independently testable packages that can follow the initial contract. Milestone sequencing/status is canonical in [ROADMAP.md](../../ROADMAP.md); active work is in [TASKS.md](../../TASKS.md).

| Slice | Code paths | Responsibility | Depends on | Primary verification |
|---|---|---|---|---|
| **`linkport-contract`** | `schemas/`, `contract/`, `contract/schema/` | Terminology, capability/access manifest schema, interface group specifications, profile definitions, error/event schemas, versioning rules | — | Schema tests; contract review |
| **`linkport-mock`** | `endpoint/`, `adapters/driven/mock/`, `testkit/` | Reference mock endpoint/backend, mock coordination plug, mock local-control plug, mock environment I/O; open/deep, closed/shallow, and failure scenarios | `linkport-contract` | Behavioural tests; fault injection |
| **`linkport-conformance`** | `conformance/`, `conformance/harnessports/`, `conformance/runner/`, `conformance/profiles/core/`, `conformance/report/`, `adapters/driving/testdriver/` | Conformance harness library and runner with per-requirement pass/fail reports and profile selection (the standalone CLI is the separate `linkport-conformance-cli` composition root) | `linkport-contract`, `linkport-mock` | Self-test; mutant failure; multi-implementation run |
| **`linkport-open-profile`** | `adapters/driven/inference/opendeep/` | Backend adapter/probe for an open-weight runtime; declared hooks optional; no specific engine assumed; native/FFI boundary for deep activation/logit/KV/steering hooks with Go control plane | `linkport-contract` | Probe + behavioural tests |
| **`linkport-closed-profile`** | `adapters/driven/inference/closedshallow/` | Backend adapter/probe for closed/standard agentic APIs and externally supplied agents | `linkport-contract` | Probe + behavioural tests; no-internal-access check |
| **`linkport-telemetry`** | `contract/schema/`, `adapters/driven/audit/`, `conformance/profiles/core/` | Event schema, capture, provenance/version metadata, reproducibility metadata, ground-truth separation checks | `linkport-contract` | Event-capture tests; negative ground-truth test |
| **`linkport-sim-io`** | `adapters/driven/simulation/`, `testkit/` | Abstract sensor/actuator/tool interface testbed and environment adapter shim | `linkport-contract` | Mock environment tests |
| **`linkport-services`** | `contract/`, `ports/`, `schemas/` | Service port taxonomy, Service Capability Descriptor schemas, query/observe/command/long-running/stream/event semantics, authorization/mode/resource/trust fields | `linkport-contract` | Schema/interface tests; negative gate tests |
| **`linkport-domain-profiles`** | `domainprofiles/`, `conformance/profiles/domain/` | Generic + air/land/sea/space/logistics/effects domain profile packs, mock domain services, domain conformance criteria | `linkport-services` | Domain profile conformance |
| **`linkport-production-conformance`** | `conformance/profiles/production/`, `conformance/report/` | Safety/effectful, degraded/offline, resource/timing, live/sim separation, trust/audit, cross-domain test suites | `linkport-services`, `linkport-domain-profiles` | Harness run/report |
| **`linkport-bindings`** | `adapters/driving/`, `adapters/driven/*` | Provider bindings for sensors, actuators/effectors, mission/logistics, policy/authority, link/resource, simulation, legacy gateways | `linkport-services` | Binding tests |
| **`linkport-conformance-cli`** | `cmd/linkport-conformance/` | Thin conformance CLI composition root over the reference subject, profiles, runner, and report renderer (no business logic) | `linkport-conformance`, `linkport-mock` | CLI smoke/failure tests; JSON/Markdown report checks |
| **`linkport-simulation-demo`** | `cmd/linkport-simulation-demo/` | Finite deterministic local simulation-mode demo runner over simulation I/O and reference mock; not a daemon/TA3 simulator | `linkport-mock`, `linkport-sim-io` | Deterministic demo tests; DICE grounding/containment/telemetry checks |
| **`linkport-p2p-driving`** | `adapters/driving/p2p/` | Transport/codec-injected P2P driving bridge mapping peer frames to coordination/inter-agent mediation ports; no core transport or wire format | `linkport-contract`, `linkport-services` | Fake transport/codec tests; targeted/no-broadcast; visibility/error mapping; archtest |

## Boundary reminders

- Do not let a runtime wrapper API become the northbound contract.
- Do not implement coordination/control algorithms inside `linkport-contract`.
- Do not require a live model for core conformance tests.
- Do not assume deep model access in the closed/shallow profile.

See [Roadmap](roadmap.md) and [Requirements](../core/requirements/requirements.md).
