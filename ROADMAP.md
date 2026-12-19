# Linkport Roadmap

**Canonical sequence, status, dependencies, and exit gates for Linkport engineering.**

- **Status:** Complete — all milestone gates verified; operator GitHub settings action pending
- **Current position:** M0–M8 complete and verified. M7 delivered ADR-0003, the reference conformance CLI, the finite local simulation demo, the transport/codec-injected P2P driving bridge, placeholder cleanup, and usage guides. M8 and the subsequent docs restructuring modularized the documentation into independent core, conformance, usage, program, and planning areas with shared assets while keeping canonical requirements/traceability/evidence single-source. Post-M8: Order-0 O0-03 label-only `rogue` signal implemented (`contract.SignalTypeRogue`) and `linkport-p2p-egress-send` egress-aware `SendOutbound` helper implemented. 2026-12-19 non-PASO audit remediation complete: bounded queues/sized messages, eviction/sink-drop counters, best-effort export, explicit mediation delivery/refusal, intervention actuator/refusal semantics, fallback effectful block, safety-latch release protection, SendOutbound deep clone/peer-ID charset, conformance metric/scope/intervention fixes and regenerated validation reports. Residual non-PASO follow-ups are queued in [TASKS.md](TASKS.md) (`linkport-control-auth-failure-signal-typing`, `linkport-quarantine-contract-path`, `linkport-p1-perf-fuzz-hardening`); bridge peer-identity binding remains explicitly deferred with the PASO/network track. See the milestone table and [docs/conformance/evidence.md](docs/conformance/evidence.md) for scope and verification evidence.
- **Active task queue:** [TASKS.md](TASKS.md)
- **Architecture decisions:** [ADR-0001](docs/core/decisions/ADR-0001-ports-and-adapters.md), [ADR-0002](docs/core/decisions/ADR-0002-schema-format-and-codegen.md), [ADR-0003](docs/core/decisions/ADR-0003-entry-points-and-transport-boundaries.md)
- **Last updated:** 2026-12-19

## How to use this roadmap

- This file is canonical for **milestone sequence, status, dependencies, and exit gates**.
- [TASKS.md](TASKS.md) is the active agent task queue (completed tasks are removed; evidence survives in this file and the evidence log).
- Requirements are canonical in [docs/core/requirements/requirements.md](docs/core/requirements/requirements.md).
- Detailed narrative and domain context remain in the [documentation](docs/Home.md).
- **Each `LP-REQ` is introduced in exactly one milestone**; later milestones may harden it but do not change its introduction point.
- A milestone is complete only when all its task IDs are verified and evidence is recorded in [docs/conformance/evidence.md](docs/conformance/evidence.md).
- Do not conflate DICE program simulation validation with production assurance or operational certification (`LP-CON-004`).

## Open questions that gate milestones

| Item | Gate / owner | Status |
|---|---|---|
| Schema format, validator, codegen, drift check | M0 — [ADR-0002](docs/core/decisions/ADR-0002-schema-format-and-codegen.md) | Confirmed in M0.0 and implemented in M0.1: JSON Schema 2020-12 + jsonschema/v6 v6.0.3; deterministic stdlib generator `tools/schemagen/`; drift check `task gen:check`; `contract/schema/` types/validator/tests |
| Guarantee-contract schema (LP-REQ-007) | M1 — contract/ports | Open |
| Ground-truth separation ownership (LP-REQ-011/027) | M3 — conformance/architecture | Open; engineering guard |
| Authorization lease / fail-closed model (LP-REQ-025) | M1/M5 — authority/safety | Contract gate defined; policy decision semantics external/open |
| Domain profile governance | M2 — domain profiles | Open |
| P2P wire formats/transport | Out of scope for core; M7 adds a transport-agnostic reference bridge with injected transport/codec | Out of scope for core; reference bridge boundary in M7 |
| DICE vs production validation reporting | M6 — validation | Separated by classification, validation-specific disclaimers, and archived reports (M6.1) |

## Accepted non-blocking follow-ups

These are tracked at the milestone where they must be resolved so they do not become implicit or forgotten:

| ID | Follow-up | Resolve by | Tracking |
|---|---|---|---|
| **GitHub settings** | Configure branch protection/required checks for `main` (required CI jobs: `format`, `vet`, `archtest`, `lint`, `test`, `build`, `docs`, `workflows`); enable Dependabot alerts/security updates, secret scanning, and read-only default token permissions; after first push update M0 gate evidence with commit SHA + CI run URL | **Before M1 implementation / after first push** | Operator action recorded in [evidence.md](docs/conformance/evidence.md) pending operator actions |


## Milestones

| ID | Milestone | Requirements introduced / hardened | Constraints / invariants | Primary slices | Code paths | Depends on | Exit criteria / gate | Status |
|---|---|---|---|---|---|---|---|---|
| **M0** | Core contract foundation | `LP-REQ-001`–`LP-REQ-022` | `LP-CON-001`–`LP-CON-003`; `INV-01`–`INV-07` | `linkport-contract`, `linkport-mock`, `linkport-conformance`, `linkport-telemetry`, `linkport-sim-io` | `schemas/`, `contract/`, `ports/`, `endpoint/`, `adapters/driven/mock/`, `adapters/driving/testdriver/`, `conformance/`, `testkit/`, `tools/archtest/` | — | All M0 task IDs verified; core schemas + validation; reference mock endpoint/backend; core conformance profile with per-`LP-REQ` report; mutant/failure detection; telemetry/ground-truth/sim I/O; open/deep + closed/shallow profile paths; architecture dependency test + CI; evidence linked; `gofmt`, `go vet`, `go test -race` clean | Complete |
| **M1** | Core v0.2 service model | Introduces `LP-REQ-023`–`LP-REQ-030`, `LP-REQ-033`–`LP-REQ-034` | `LP-CON-005`; `INV-08`–`INV-10` | `linkport-services` | `contract/`, `ports/`, `endpoint/`, `schemas/`, `conformance/profiles/core/` | M0 gate | Service port taxonomy + Service Capability Descriptor; query/observe/stream/command/long-running semantics; authority/safety gate + fail-closed/lease; mode separation; resource/time/link; trust/audit; dynamic service/version handling; tests pass | Complete |
| **M2** | Domain profiles | Introduces `LP-REQ-031` | `LP-CON-006`; `INV-11` | `linkport-domain-profiles` | `domainprofiles/`, `conformance/profiles/domain/`, `testkit/` | M1 gate | Generic + air/land/sea/space/logistics/effects profile packs; mock domain services; domain conformance criteria; core remains domain-neutral | Complete |
| **M3** | Production conformance | Introduces `LP-REQ-032`, `LP-REQ-035` | `LP-CON-004` | `linkport-production-conformance` | `conformance/profiles/production/`, `conformance/report/` | M2 gate | Safety/effectful, degraded/offline, resource/timing, live/sim separation, trust/audit, cross-domain profiles pass; DICE property tests preserved; reports separate DICE vs production | Complete |
| **M4** | Reference bindings | Hardens `LP-REQ-018`, `LP-REQ-019` | `INV-03` | `linkport-open-profile`, `linkport-closed-profile`, `linkport-bindings` | `adapters/driving/`, `adapters/driven/` | M1 gate | Open/deep, closed/shallow, generic sensor/actuator/mission/policy/link/trust/audit/simulation/mock bindings pass; backend/service replacement preserves northbound semantics | Complete |
| **M5** | Production hardening | Hardens `LP-REQ-025`–`LP-REQ-029`, `LP-REQ-033`–`LP-REQ-034` | — | Hardening (existing paths; no new slice) | `endpoint/`, `adapters/`, `conformance/profiles/production/` | M3 gate, M4 gate | Safety/authority/mode/trust/audit/degraded/resource/versioning tests pass; audit/replay evidence complete; no operational-certification overclaim | Complete |
| **M6** | Validation | Hardens `LP-REQ-035` | `LP-CON-004` | Validation (no new slice) | `conformance/`, `docs/conformance/`, `testkit/` | M3 gate, M5 gate | DICE simulation metrics and production assurance scenarios reported separately; no operational-certification overclaim; evidence archived | Complete |
| **M7** | Executable entry points and integration boundaries | Hardens/supports `LP-REQ-004`, `LP-REQ-005`, `LP-REQ-006`, `LP-REQ-007`, `LP-REQ-011`, `LP-REQ-012`, `LP-REQ-013`, `LP-REQ-015`, `LP-REQ-016`, `LP-REQ-017`, `LP-REQ-018`, `LP-REQ-020`, `LP-REQ-035` (no new contract requirements) | `LP-CON-004`, `LP-CON-005`; `INV-03`–`INV-06`, `INV-09` | `linkport-conformance-cli`, `linkport-simulation-demo`, `linkport-p2p-driving` | `cmd/linkport-conformance/`, `cmd/linkport-simulation-demo/`, `adapters/driving/p2p/`, `docs/core/decisions/ADR-0003-*`, `docs/usage/` | M0–M6 gates | ADR-0003 records entry-point/transport/simulation boundaries (including coordination plug as local inbox, local `from_adaptor` ownership, single-peer `to_scope` rule, no outbound inter-agent port, rogue-condition decision, and corrected DICE anchors) and dead placeholders are removed or explicitly deferred; explicit `cmd/*` architecture/depguard policy rejects third-party transport imports; conformance CLI runs core/domain/production profiles with fresh reference subjects, fixed reproducibility clock, reference constraint evaluator, JSON/Markdown output with populated verification disclaimer, nonzero failure exit, and preserved scope/classification; deterministic local simulation demo exercises simulation mode plus simulation I/O, local state/control expectations, DICE failure/containment/telemetry/ground-truth properties, and rogue mapping without live effects or daemon claims; transport-agnostic P2P driving bridge tests prove local ownership/non-echo loop, single-peer targeting/no broadcast, malformed/evaluator visibility refusal, structured error mapping, and no core/transport leaks; docs/usage/evidence/traceability updated with layers `01`/`02`/`03`/`04`/`05`/`06`/`07`/`09` and explicit `00`/`08` no-artifact boundaries; no operational-certification or DICE program validation overclaim | Complete |
| **M8** | Documentation modularization and DICE alignment | Supports traceability for `LP-REQ-001`–`LP-REQ-035` (documentation only; no new requirements) | `LP-CON-004`, `LP-CON-006` | Docs/information architecture (no code slice) | `docs/core/`, `docs/conformance/`, `docs/usage/`, `docs/program/`, `docs/planning/`, `docs/Home.md`, shared `docs/assets/images/` | M7 gate | Task-oriented guides and modular reference/DICE-alignment pages added; independent documentation areas and per-area Home pages; folder roles documented; canonical requirements/traceability/evidence remain single-source; schema section/row inventory proves no content loss; documented runnable commands executed; all links pass; no stale placeholder or implemented claims | Complete |

## Slice to code mapping

| Slice | Code paths |
|---|---|
| `linkport-contract` | `schemas/`, `contract/`, `contract/schema/` |
| `linkport-mock` | `endpoint/`, `adapters/driven/mock/`, `testkit/` |
| `linkport-conformance` | `conformance/`, `conformance/runner/`, `conformance/profiles/core/`, `conformance/report/`, `conformance/harnessports/`, `adapters/driving/testdriver/` |
| `linkport-telemetry` | `contract/schema/`, `adapters/driven/audit/`, `conformance/profiles/core/` |
| `linkport-sim-io` | `adapters/driven/simulation/`, `testkit/` |
| `linkport-services` | `contract/`, `ports/`, `endpoint/`, `schemas/` |
| `linkport-domain-profiles` | `domainprofiles/`, `conformance/profiles/domain/` |
| `linkport-production-conformance` | `conformance/profiles/production/`, `conformance/report/` |
| `linkport-open-profile` | `adapters/driven/inference/opendeep/` |
| `linkport-closed-profile` | `adapters/driven/inference/closedshallow/` |
| `linkport-bindings` | `adapters/driving/`, `adapters/driven/*` |
| `linkport-conformance-cli` | `cmd/linkport-conformance/` |
| `linkport-simulation-demo` | `cmd/linkport-simulation-demo/` |
| `linkport-p2p-driving` | `adapters/driving/p2p/` |
| Hardening / validation | Existing paths; no new slice |
| Documentation architecture | `docs/core/`, `docs/conformance/`, `docs/usage/`, `docs/program/`, `docs/planning/`, shared `docs/assets/images/` (M8) |

## Milestone detail

### M0 — Core contract foundation

- **M0.0** schema format/validation/codegen/drift-check ADR (`m0-schema-adr`).
- **M0.1** core schemas + fixtures (`m0-schema-baseline`).
- **M0.2** contract model/validation (`m0-contract-model`).
- **M0.2b** resolve R9 strict-package test imports (`m0-strict-test-imports`) before M0.3.
- **M0.3** core endpoint runtime + core interface-group ports (`m0-core-runtime`); re-verify R10 smoke fixture import-cycle and expand smoke cases (R14) as part of acceptance.
- **M0.4** reference mock endpoint/backend + testkit separation (`m0-mock-endpoint`).
- **M0.5** independent conformance runner/core profile + mutant (`m0-conformance-runner`); decide R11 testdriver test placement.
- **M0.6** telemetry/ground-truth/simulation I/O checks (`m0-telemetry-sim-io`).
- **M0.7** open/deep + closed/shallow profile paths + external-agent wrap (`m0-access-profiles`).
- **M0.8** architecture dependency test + CI + gate closure/evidence (`m0-arch-ci`); fold in R12 link-checker hardening, R13 coverage threshold/tool-version visibility/toolchain scope, and R14 remaining smoke expansion.
- Preserve DICE-aligned core: local adaptor dual components, open/closed access, sparse/partial/no-shared-truth assumptions, failure/adversary signals, controlled-emergence telemetry, simulation-only evaluation caveat.
- **M0 gate:** all M0 task IDs verified; evidence in `docs/conformance/evidence.md`; `gofmt`, `go vet`, `go test -race` clean; traceability/ROADMAP updated; GitHub branch protection/required checks configured and evidence row updated with commit SHA + CI run after first push.

### M1 — Core v0.2 service model

- Endpoint + service port model, Service Capability Descriptor, interface modes, action/operation/authorization/mode/resource/trust schemas.
- Authority/safety gate, external policy/ROE hooks, fail-closed/lease behavior, mode transitions, audit/replay.
- **M1 gate:** mock services pass descriptor validation and negative gate/mode tests; no adapter/vendor imports in `contract/`, `ports/`, or `endpoint/`.

### M2 — Domain profiles

- Build generic + air/land/sea/space/logistics/effects profile packs as semantic/conformance extensions.
- **M2 gate:** core conformance passes on the reference subject and each of the generic/air/land/sea/space/logistics/effects packs passes domain conformance with mock services; no core branches added for domain-specific logic.

### M3 — Production conformance

- Add production profiles alongside DICE-grade profiles, preserve DICE properties, separate reports.
- **M3 gate:** production profiles pass; DICE property tests pass; reports distinguish verification vs validation and DICE vs production.

### M4 — Reference bindings

- Implement representative driving/driven adapters behind ports: open/deep and closed/shallow inference, generic observation/action/policy/link/trust/audit/simulation, mocks.
- **M4 gate:** backend/service replacement does not change northbound contract semantics; architecture dependency test passes.

### M5 — Production hardening

- Harden security/trust integration, audit/replay, resource/time/link enforcement, degraded/offline behavior, versioning/deprecation, assurance evidence.
- **M5 gate:** negative/authorization/mode/resource/timing/degraded tests pass; audit/replay evidence complete.

### M6 — Validation

- Run DICE simulation metrics/controlled-emergence experiments and production assurance scenarios separately.
- **M6 gate:** validation report clearly separates DICE program simulation results from production assurance; no operational certification claim.

### M7 — Executable entry points and integration boundaries

Deliver the six recommended follow-ups without expanding the northbound contract: stay library-first, add the thin conformance CLI, remove premature endpoint/transport placeholders, add a transport-agnostic P2P driving bridge, and provide a finite local simulation demo separated from live simulation/TA3 semantics. Implementation boundaries are recorded in ADR-0003, including the coordination plug as a local inbox, local `from_adaptor` outbound ownership, single-peer `to_scope` resolution/refusal, no outbound inter-agent port, explicit rogue-condition handling, and corrected DICE source anchors.

- **M7.1** ADR-0003 entry-point/transport/simulation boundaries + placeholder cleanup (`m7-boundaries-adr-cleanup`).
- **M7.2** reference conformance CLI (`m7-conformance-cli`).
- **M7.3** finite local simulation demo runner (`m7-simulation-demo`).
- **M7.4** transport-agnostic P2P driving adapter bridge (`m7-p2p-driving-adapter`).
- **M7.5** usage docs, DICE alignment evidence, and M7 gate closure (`m7-integration-docs-gate`).
- Preserve DICE-aligned properties: no required central planner/broker or global truth (§08 slide 10 + `Q31`; `Q37`/`Q38` open); sparse/targeted peer communication (`Q72`, `Q73`, `Q97`); failure/compromise/rogue (label-only, O0-03)/uncertainty/conflict signals and containment hooks (`Q11`, `Q13`, `Q53`); local state/control/role continuity (`03`/`05`; `Q50`, `Q95`; guarantee-contract schema open); evaluator ground-truth separation (`07`/`09` engineering-synthesis guard, ownership open; `LP-REQ-011`); open/deep vs closed/shallow profile honesty (`Q65`, `Q69`); simulation-only evaluation caveat (`Q5`, `Q8`, `Q91`); no operational-certification claim (`LP-CON-004`, `LP-REQ-035`). Cite DICE stack layers (`01` local P2P/communication, `02` coordination, `03` state/context/memory, `04` local adaptor, `05` local control/alignment, `06` resilience/controlled emergence, `07` evaluation/simulation, `09` observability/interoperability) with explicit `00`/`08` external/no-Linkport-artifact boundaries in task details/evidence.
- **M7 gate:** all M7 task IDs verified; ADR-0003/plan settle plug direction/local-inbox ownership, single-peer scope handling, no outbound inter-agent port, rogue mapping, and corrected DICE anchors; `cmd/linkport-conformance` runs reference core/domain/production profiles with fresh subjects per profile, deterministic fixture clock, reference constraint evaluator, JSON/Markdown report output with populated verification disclaimer, nonzero failure exit, and preserved classification; `cmd/linkport-simulation-demo` runs a deterministic local simulation-mode scenario using `simulation.Environment` and DICE failure/containment/telemetry/ground-truth checks without network/live effects or daemon claims; `adapters/driving/p2p` passes fake transport/codec tests proving local ownership/non-echo, single-peer/no-broadcast behavior, malformed/evaluator visibility refusal, structured error mapping, and no endpoint/core/transport imports; explicit `cmd/*` architecture policy enforced; dead placeholders removed or explicitly deferred; ADR/README/AGENTS/guides/Home/traceability/evidence updated; `task check`, `task cover`, `task vuln` pass; no external/network conformance or operational-certification claim.

### M8 — Documentation modularization and DICE alignment

Modularize documentation into independent areas (`docs/core/`, `docs/conformance/`, `docs/usage/`, `docs/program/`, `docs/planning/`) with shared `docs/assets/`; add task-oriented usage guides/examples, reference bindings/DICE alignment, and grouped schema reference pages behind the existing index; canonical requirements, traceability, constraints, open questions, and conformance evidence remain single-source.

- **M8.1** task-oriented guides and navigation (`m8-docs-guides`): quickstart, custom subject, conformance CLI, simulation demo, P2P integration, and folder-role map from `docs/Home.md`.
- **M8.2** reference/DICE modularization (`m8-docs-modularization`): `docs/core/reference/bindings.md`, `docs/program/dice-alignment.md` (layers `01`/`02`/`03`/`04`/`05`/`06`/`07`/`09` plus explicit `00`/`08` no-artifact rows), split `contract/schemas.md` into index + grouped subpages covering all 15 existing sections (including coordination message, open guarantee contract, simulation I/O, versioning policy), summarize (not hollow) reference lists in architecture notes, update Home navigation and all links.
- **M8.3** independent documentation areas and visual alignment (`m8-docs-vaults-visuals-review`): move contract/architecture/requirements/decisions/reference bindings to `docs/core/`, conformance profiles/reports/evidence to `docs/conformance/`, task guides and API examples to `docs/usage/`, DICE context/alignment to `docs/program/`, and build-out narrative to `docs/planning/`; add per-area `Home.md` pages and umbrella `docs/Home.md`; cover services/authorization, access-profile adapters, recipes, and troubleshooting in `docs/usage/`; align the three architecture/conformance/service-model SVGs with the banner palette and match banner logo scale to the LatentLink visual system; refresh README and evidence/traceability.
- **M8 gate:** docs are navigable by role/task; DICE stack/property alignment is traceable to the latentlink-dice source with `03`/`05` included and `00`/`08` marked no-artifact; canonical requirements/traceability/evidence remain single-source; schema section inventory proves no content loss; documented runnable examples are executed during verification; `task docs:links` passes; no stale placeholder or implemented claims.

## Dependency and ordering rules

- M7 requires all M0–M6 gates. M7.1 precedes M7.2–M7.4; M7.5 requires M7.2–M7.4. M7.4 must not start until ADR-0003's local-inbox/from_adaptor ownership and single-peer `to_scope` rules are settled.
- M8 requires the M7 gate; M8.2 requires M8.1; M8.3 follows M8.1 and M8.2.
- M0 precedes all implementation milestones.
- M1 requires M0 gate.
- M2 and M4 can run in parallel after M1 gate, but M3 requires M2 gate.
- M5 requires M3 gate and M4 gate.
- M6 requires M3 gate and M5 gate.
- A milestone may start only when its dependencies are complete or explicitly waived in an ADR.
- Dependencies and gates govern across task priorities.

## Status update procedure

1. Pick/claim tasks from [TASKS.md](TASKS.md) (claim syntax `(@agent)`).
2. Record acceptance/verification evidence and remove completed task blocks from `TASKS.md` per the tasks.md convention; record evidence in [docs/conformance/evidence.md](docs/conformance/evidence.md).
3. Update the milestone table/status/current position here when a task changes milestone state.
4. Update `docs/core/requirements/requirements.md` and [traceability](docs/core/requirements/traceability.md) when behavior/requirements change.
5. Flag blockers in `TASKS.md` (`Blocked by` / `Blocked`) and update current position here if a milestone is blocked.
