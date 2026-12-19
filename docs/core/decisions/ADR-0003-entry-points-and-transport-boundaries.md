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

`cmd/linkport-simulation-demo` is a finite deterministic local scenario over `mock.Backend`, `simulation.Environment`, and `endpoint` in contract `simulation` mode. It exercises abstract simulation I/O, session/role/memory continuity (layer `03`), local-control expectations/interventions (layer `05`), failure/compromise/rogue/uncertainty/conflict signals, containment/fallback, telemetry/audit, and agent-vs-evaluator visibility separation. DICE also lists a **rogue** agent condition (§03 slide 5; `Q13`). Order-0 O0-03 added `rogue` as a **label-only** v1 signal type with no distinct routing/containment/policy semantics; the contract constant `contract.SignalTypeRogue` and endpoint validator now accept `rogue`, and `compromise` plus identifying `details` (`condition=rogue`) remains accepted as a compatibility convention (no automatic translation). Dedicated rogue semantics remain deferred. This demo is not a daemon, live simulator, or TA3 evaluation harness.

External simulator integration stays behind `ports.SimulationProvider` with an external execution loop. Simulation domain semantics, scenarios, perturbations, and evaluator ground truth remain TA3/environment-owned (`Q5` environment ownership; `Q8` physical platforms/simulation-only; `Q91`, `Q108`, `Q114`), while ground-truth isolation is a stack `07`/`09` engineering-synthesis guard with open ownership (`LP-REQ-011`). Linkport makes no DICE program simulation validation or operational certification claim.

### 5. Northbound P2P integration is a transport/codec-injected driving adapter

Concrete P2P wire formats, routing, discovery, and topology remain outside the core contract (`LP-CON-005`). P2P integration lives under `adapters/driving/p2p` (or another driving adapter package) and depends only on public `contract`/`ports` (and `conformance/harnessports` where needed); it never imports `endpoint`, `conformance` internals, `domainprofiles`, or `testkit` in production files.

The reference bridge:

- accepts injected transport and frame-codec interfaces; no wire format is prescribed;
- treats `ports.CoordinationPort` as a **local inbox queue**: inbound peer frames map to `SendCoordinationMessage` for the local coordination component to consume; the bridge must never echo its own inbound frames back to the wire;
- drains outbound coordination only for messages owned by the local adaptor (`from_adaptor` equals a configured local adaptor ID) and uses an explicit single-peer routing rule; `PumpOutbound` preserves non-local messages by local requeue, while the per-message `SendOutbound` helper never mutates the queue and reports `OutboundNonLocal` so the caller decides local consumption/drop;
- requires `to_scope` to resolve to exactly one peer (for example an explicit `peer://<id>` form); refuses empty, group, broadcast, or otherwise unresolvable scopes with a structured contract error, exposing no broadcast/all-peers primitive; `SendOutbound` passes the resolved peer ID to its egress gate and refuses a nil gate before any validation or side effect;
- maps inbound inter-agent frames to `AgentInteractionPort.MediateInterAgentMessage` only; `MediateInterAgentMessage` is validate/record/telemetry and there is **no** outbound inter-agent port, so the bridge must not add one or assume a wire response;
- exposes no central registry or shared global truth and relies on sparse/partial peer communication (`Q72`/`Q73` sparsity/partial observability, `Q97` comms-degraded operation; no-central-planner anchor is §08 slide 10 with `Q31`, while `Q37`/`Q38` remain open; `LP-CON-001`);
- preserves message IDs, correlation, provenance, and visibility; rejects malformed frames and evaluator-only peer visibility with structured contract errors;
- maps structured errors to wire envelopes without leaking provider internals;
- leaves coordination algorithms, peer identity/trust, and policy decisions external (`LP-CON-003`, `LP-CON-005`).

### 6. HTTP/gRPC placeholders are removed until a transport is selected

`adapters/driving/http` and `adapters/driving/grpc` empty placeholders are removed. If an HTTP/gRPC binding is needed later, it is added as a separate driving adapter behind public `ports` without changing contract semantics or adding transport types to `contract/`, `ports/`, or `endpoint/` (`INV-04`, `LP-REQ-018`, `LP-REQ-020`).

### 7. Simplicity and side-absence are explicit

The absence of an endpoint daemon, concrete P2P protocol, or live simulation service is intentional, not missing core work. Future additions require a concrete use case and must preserve contract/transport separation and DICE properties: sparse/partial/no-shared-truth operation (§03/§08; `Q31`, `Q72`, `Q73`, `Q97`; `Q37`/`Q38` open), failure/compromise/rogue/conflict signals and containment (`Q13`; O0-03 label-only rogue implemented), long-horizon memory/session/role/control telemetry (layers `03`/`05`; `LP-REQ-005`, `LP-REQ-007`, `LP-REQ-013`; guarantee-contract schema open), open/deep vs closed/shallow honesty (`Q65`, `Q69`; `LP-REQ-002`), evaluator ground-truth separation (stack `07`/`09` synthesis ownership open; `LP-REQ-011`), and no operational-certification or DICE-program-validation overclaim (`LP-REQ-035`, `LP-CON-004`).

### 8. Order-0 cross-repo boundary decisions (2026-12-18)

Confirmed Order-0 resolutions that constrain Linkport boundaries (full cross-repo register in the LatentLink coordination workspace; this ADR records Linkport-owned/affected decisions):

- **O0-01 Provider mode:** v1 is embedded/in-process only; Linkport adds no provider RPC server/port surface in v1. A future sidecar/remote provider protocol requires its own ADR/contract decision.
- **O0-03 Rogue signal (implemented):** `contract.SignalTypeRogue = "rogue"` is a label-only v1 `FailureSignal` type with no distinct routing/containment/policy semantics; endpoint validation/event emission accepts it, `details.condition=rogue` on `compromise` remains an accepted compatibility convention (consumers inspect it explicitly; no automatic translation), and unknown types are still rejected. Dedicated rogue semantics remain deferred.
- **O0-04 Coordination drainer (Design A):** Convoy owns its own single serialized drain/send loop and is the only `ReceiveCoordinationMessages` caller; it must not call `Bridge.PumpOutbound` (destructive drain, no per-message egress hook, requeue on send failure). Linkport coordination/control queues are bounded (`CoordinationQueueLimit`/`ControlQueueLimit`, default 1024) with `MaxMessageBytes` enforced; requeues are pending/not delivered with fresh event IDs; bridge errors remain structured as documented. Linkport now provides the egress-aware per-message `SendOutbound(ctx, message, allow func(contract.CoordinationMessage, peerID string) bool) (OutboundResult, error)` helper (implemented `linkport-p2p-egress-send`): it enforces bridge outbound rules (evaluator refusal, validation, exact single-peer resolution, encoding, structured errors), never drains or mutates the queue, returns `OutboundNonLocal` without send/requeue for non-local messages (caller decides local handoff/drop, avoiding an internal drain/requeue loop), invokes the composition-root `allow` gate with the resolved peer ID before encoding/sending, returns `OutboundEgressDenied` fail-closed without send/requeue when denied so the caller owns drop-with-audit, refuses a nil gate first with structured `P2P_EGRESS_GATE_REQUIRED`, and leaves requeue/drop decisions on non-nil errors to the caller. Convoy calls `SendOutbound` per message in its sole serialized drain loop instead of duplicating bridge rules; `PumpOutbound` remains the reference queue-draining helper and must not be called by Convoy. A future inbox/outbox split or broader requeue API requires an explicit Linkport decision.
- **O0-05 Peer identity binding:** no Linkport **contract** change in v1. PASO must supply authenticated transport peer identity in `Frame.PeerID`; v1 enforcement is **reject, not taint** at the bridge boundary (Linkport `adapters/driving/p2p` adapter change or a Convoy/PASO `Transport` decorator that decodes and compares). Any inbound frame whose payload `from_adaptor` cannot be bound to the authenticated peer — including one claiming the local adaptor ID — is refused before enqueue. The contract has no unverified/taint field; carrying taint would require a future contract extension. This closes the current local-ID echo/relay path and is a precondition for enabling PASO.
- **O0-06 Quarantine/no-egress:** Linkport's containment latch is unchanged and covers **effectful service commands and live-mode transitions only**; it does not gate `Interact`/`MediateInterAgentMessage`, memory I/O, or coordination enqueue/drain. Convoy's own drain/send loop (O0-04 Design A) owns outbound gating (`Host.EgressAllowed` with a `SessionRef` or `ScopeEgressAllowed` checked inside the `SendOutbound` allow callback (which also receives the resolved peer ID for route policy) before every send, fail closed, drop-with-audit for queued/denied messages; do not call `PumpOutbound`); Quay runtime scope containment is the generation-stop mechanism; route exclusion remains external policy.
- **O0-07 Control/guarantee return path:** no Linkport control-result port or typed guarantee-contract schema in v1. Control-apply stays the Quay binding method `ApplyControl`; outcomes and guarantee metadata return to coordination through existing generic `ControlMessage` kinds (payload convention, no contract/port change).
- **O0-08 Trust signals/trust evidence:** v1 keeps host-local Quay trust signals and embedded `TrustProvider` binding; no remote trust-admin protocol and no Linkport `TrustEvidence` scope/observation-time fields in v1. One endpoint/binding per agent is the v1 model (O0-22); `TrustEvidence.quarantined` reflects trust quarantine, not containment; northbound evidence is intentionally lossy relative to Vouch store metadata.
- **O0-09 Runtime telemetry/EventSink:** no southbound runtime-telemetry port in v1. The endpoint `ports.EventSink` slot is wired by Quay to its binding/hub fan-in; the external export slot is `binding.Config.EventExporter`/`composition.Config.EventSink` (Beacon provides the external `ports.EventSink`). Hub polling is restricted to `Source=runtime`; endpoint telemetry/audit via `TelemetryPort.Events()`/`Endpoint.AuditEvents` is bounded/trimmed (no eviction counter in v1) and therefore best-effort with silent-loss risk; all endpoint events are `Visibility=evaluator`.
- **O0-10 Deep hooks:** no typed Linkport deep-hook port in v1; deep hooks stay Quay engine/runtime-local (`Host.DeepHook`/`DeepHookProvider`). No external intervention authority/audit over latent-space control; `steering` is not advertised.
- **O0-13 Deferred extensions:** resource unknown Option A, streaming/turn/deadline fields, typed guarantee-contract schema, evaluator-only channel, telemetry wire formats, and profile registration remain deferred candidates; the guarantee-contract return path is closed in v1 via generic `ControlMessage` kinds (O0-07).
- **O0-14 Outbound inter-agent mediation:** no outbound inter-agent port/codec in v1; inbound inter-agent frames remain validate/record/telemetry via `MediateInterAgentMessage`; future outbound route requires an explicit contract/bridge decision.
- **O0-15 Correlation/idempotency/dedup/TTL:** v1 uses a payload convention for reply-to/correlation/idempotency/dedup/TTL (no Linkport contract change); it is part of the PASO v0 gate; bridge dedup/TTL and contract fields remain deferred.
- **O0-16 Mode/honesty:** default endpoint mode is simulation; rehearsal/shadow/live require explicit mode transitions and live authorization; `certification_claim: none`; turn counters are proxies, not DICE role-coherence inference-step metrics.
- **O0-17 Authority/lease provenance:** `contract.AuthorizationDecision` remains unsigned and has no issuer field in v1; Mandate owns the signed/portable envelope and verifies it before provisioning mapped decisions; endpoint validates fields/source/validity and trusts the authority/composition path; residual offline attribution gap is explicit.
- **O0-22 Agent/binding scoping:** v1 is one agent/binding per Linkport endpoint; multi-agent-per-endpoint is prohibited and is the trigger for deferred `TrustEvidence` scope/time fields; shared Quay hosts use separate endpoints/bindings with isolated scopes.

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
