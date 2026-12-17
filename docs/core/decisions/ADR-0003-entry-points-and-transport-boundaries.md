---
title: "ADR-0003: Entry Points, Simulation, and Transport Boundaries"
status: accepted
tags: [linkport, adr, architecture, transport, simulation]
---

# ADR-0003: Entry Points, Simulation, and Transport Boundaries

- **Status:** Accepted
- **Date:** 2026-12-17
- **Deciders:** LatentLink
- **Related:** [ADR-0001](ADR-0001-ports-and-adapters.md), [ADR-0002](ADR-0002-schema-format-and-codegen.md), [ROADMAP.md](../../../ROADMAP.md), [TASKS.md](../../../TASKS.md), [Runtime wrapper vs conformance harness](../architecture/runtime-wrapper-vs-conformance.md), [Separation of responsibilities](../architecture/separation-of-responsibilities.md), [AGENTS.md](../../../AGENTS.md)

## Context

Earlier milestones established the Local Adaptor Contract, core endpoint runtime, reference adapters/mocks, domain profile packs, conformance profiles, and validation reports. The repository also carried empty `.gitkeep` placeholders for `cmd/linkport-endpoint`, `cmd/linkport-conformance`, and `adapters/driving/http`/`grpc`, leaving unclear:

- how a user runs conformance from the command line;
- whether a standalone simulation mode or endpoint daemon exists;
- how a future northbound P2P network connects to the transport-agnostic contract;
- which placeholders are intended work and which are dead layout noise.

DICE requires a vendor-agnostic local adaptor in layer `04` with peer-to-peer coordination in `01`/`02`, local state/context/memory in `03`, local control/alignment in `05`, resilience/controlled-emergence instrumentation in `06`, simulation-only evaluation with separated ground truth in `07`/`09` (ground-truth isolation is an engineering-synthesis guard with open ownership), mission/authority boundaries in `08`, and conformance/observability/interoperability in `09`. Layers `00`/`08` remain external/out-of-scope boundaries for Linkport (no adapter artifact or external policy/mission logic). The contract itself must not absorb transport, coordination algorithms, local-control algorithms, runtime wrappers, simulation semantics, or policy decisions (`LP-REQ-017`, `LP-REQ-018`, `LP-CON-005`).

## Decision

### 1. Library-first default

The Go packages are Linkport's primary integration surface. Linkport does not ship an inference engine, runtime wrapper/control-plane daemon, concrete P2P transport, or TA3 simulator. Composition-root binaries are thin wiring shells over public packages; they contain flag parsing, composition, and exit-code mapping only.

### 2. `cmd/linkport-conformance` is the first executable composition root

`cmd/linkport-conformance` wires the reference mock backend, reference endpoint, `testdriver`, selected conformance profile(s), `runner`, and report renderer. It runs the reference subject with a fresh subject per profile (production/domain profiles end contained/degraded), emits JSON or Markdown reports, and exits nonzero on failure.

It does not define a network subject protocol or claim conformance of arbitrary external implementations; that requires a subject adapter/transport outside this binary. Reports retain their `report_type`, `assurance_track`, and `certification_claim: none` classification and disclaimers (`LP-CON-004`).

### 3. `cmd/linkport-endpoint` is deferred and its placeholder is removed

A standalone endpoint binary has no external API without a chosen driving transport or interactive scenario interface. The empty placeholder is removed. `cmd/linkport-endpoint` may be added later only when a concrete transport or local interaction use case is selected; if added, it remains a composition root with mock/in-memory backends and is not a runtime wrapper/control-plane daemon.

### 4. Local simulation is a finite demo/provider boundary, not a live simulator

`cmd/linkport-simulation-demo` is a finite deterministic local scenario over `mock.Backend`, `simulation.Environment`, and `endpoint` in contract `simulation` mode. It exercises abstract simulation I/O, session/role/memory continuity (layer `03`), local-control expectations/interventions (layer `05`), failure/compromise/uncertainty/conflict signals, containment/fallback, telemetry/audit, and agent-vs-evaluator visibility separation. DICE also lists a **rogue** agent condition (§03 slide 5; `Q13`); Linkport's signal enum has `failure`, `compromise`, `uncertainty`, and `conflict` only. The demo represents rogue as `compromise` plus identifying `details` (`condition=rogue`) without changing the contract; a dedicated rogue signal remains an open gap if distinct routing/policy semantics are needed. This demo is not a daemon, live simulator, or TA3 evaluation harness.

External simulator integration stays behind `ports.SimulationProvider` with an external execution loop. Simulation domain semantics, scenarios, perturbations, and evaluator ground truth remain TA3/environment-owned (`Q5` environment ownership; `Q8` physical platforms/simulation-only; `Q91`, `Q108`, `Q114`), while ground-truth isolation is a stack `07`/`09` engineering-synthesis guard with open ownership (`LP-REQ-011`). Linkport makes no DICE program simulation validation or operational certification claim.

### 5. Northbound P2P integration is a transport/codec-injected driving adapter

Concrete P2P wire formats, routing, discovery, and topology remain outside the core contract (`LP-CON-005`). P2P integration lives under `adapters/driving/p2p` (or another driving adapter package) and depends only on public `contract`/`ports` (and `conformance/harnessports` where needed); it never imports `endpoint`, `conformance` internals, `domainprofiles`, or `testkit` in production files.

The reference bridge:

- accepts injected transport and frame-codec interfaces; no wire format is prescribed;
- treats `ports.CoordinationPort` as a **local inbox queue**: inbound peer frames map to `SendCoordinationMessage` for the local coordination component to consume; the bridge must never echo its own inbound frames back to the wire;
- drains outbound coordination only for messages owned by the local adaptor (`from_adaptor` equals a configured local adaptor ID) and uses an explicit single-peer routing rule; if draining encounters a message owned by another adaptor, it does not forward it (the implementation must preserve it for local consumption per its documented requeue/single-consumer rule);
- requires `to_scope` to resolve to exactly one peer (for example an explicit `peer://<id>` form); refuses empty, group, broadcast, or otherwise unresolvable scopes with a structured contract error, exposing no broadcast/all-peers primitive;
- maps inbound inter-agent frames to `AgentInteractionPort.MediateInterAgentMessage` only; `MediateInterAgentMessage` is validate/record/telemetry and there is **no** outbound inter-agent port, so the bridge must not add one or assume a wire response;
- exposes no central registry or shared global truth and relies on sparse/partial peer communication (`Q72`/`Q73` sparsity/partial observability, `Q97` comms-degraded operation; no-central-planner anchor is §08 slide 10 with `Q31`, while `Q37`/`Q38` remain open; `LP-CON-001`);
- preserves message IDs, correlation, provenance, and visibility; rejects malformed frames and evaluator-only peer visibility with structured contract errors;
- maps structured errors to wire envelopes without leaking provider internals;
- leaves coordination algorithms, peer identity/trust, and policy decisions external (`LP-CON-003`, `LP-CON-005`).

### 6. HTTP/gRPC placeholders are removed until a transport is selected

`adapters/driving/http` and `adapters/driving/grpc` empty placeholders are removed. If an HTTP/gRPC binding is needed later, it is added as a separate driving adapter behind public `ports` without changing contract semantics or adding transport types to `contract/`, `ports/`, or `endpoint/` (`INV-04`, `LP-REQ-018`, `LP-REQ-020`).

### 7. Simplicity and side-absence are explicit

The absence of an endpoint daemon, concrete P2P protocol, or live simulation service is intentional, not missing core work. Future additions require a concrete use case and must preserve contract/transport separation and DICE properties: sparse/partial/no-shared-truth operation (§03/§08; `Q31`, `Q72`, `Q73`, `Q97`; `Q37`/`Q38` open), failure/compromise/conflict signals and containment (`Q13`; rogue mapping documented), long-horizon memory/session/role/control telemetry (layers `03`/`05`; `LP-REQ-005`, `LP-REQ-007`, `LP-REQ-013`; guarantee-contract schema open), open/deep vs closed/shallow honesty (`Q65`, `Q69`; `LP-REQ-002`), evaluator ground-truth separation (stack `07`/`09` synthesis ownership open; `LP-REQ-011`), and no operational-certification or DICE-program-validation overclaim (`LP-REQ-035`, `LP-CON-004`).

## Consequences

### Positive

- The repository stops implying capabilities that do not exist; implemented entry points are explicit.
- The conformance CLI and local simulation demo give runnable reference workflows without turning Linkport into a runtime wrapper or simulator.
- P2P integration has a clear boundary: transport/codec/overlay outside, contract ports inside, no central broker or global truth.
- Core/contract/ports stay free of transport, vendor, and domain-profile dependencies (`task archtest` remains enforceable).
- A concrete simulation provider or P2P adapter can be developed externally or added under `adapters/` without changing the contract.

### Negative / risks

- Users wanting a long-running endpoint daemon or out-of-the-box simulator still need an external composition/transport layer.
- The P2P bridge reference package is not a full P2P implementation; wire format, discovery, routing, peer trust, and coordination algorithms remain external.
- Documentation must clearly separate contract verification, local validation scenarios, local simulation demo, and any future TA3/external simulation work.

## Status and tracking

Milestone sequence, status, and gates live in [ROADMAP.md](../../../ROADMAP.md); active work lives in [TASKS.md](../../../TASKS.md).
