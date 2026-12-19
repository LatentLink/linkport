# Tasks

<!-- policy: Read AGENTS.md, ROADMAP.md, docs/Home.md, docs/core/requirements/requirements.md, and docs/core/decisions/ADR-0001/0002/0003 before starting work.
     policy: Use installed Go skills (use-modern-go, go) for all Go work.
     policy: P0 tasks are the M0 gate; order dependencies govern across priorities.
     policy: Enforce ports-and-adapters dependency rules from AGENTS.md and ADR-0001/ADR-0003.
     policy: Do not tick top-level checkboxes; claim with (@agent), then remove the whole task block on completion and record verification evidence in docs/conformance/evidence.md.
     policy: Update ROADMAP.md, docs/conformance/evidence.md, and requirements traceability when behavior or milestone status changes.
     policy: Do not mark a task complete without its Acceptance and Verification evidence.
     policy: Core contract stays domain-neutral; domain-specific work belongs in domain profile packs or adapters. -->

## P1
### `linkport-audit-false-assurance-and-lifespan`

- **ID:** `linkport-audit-false-assurance-and-lifespan`
- **Tags:** linkport, audit, conformance, correctness, non-paso
- **Milestone:** Audit remediation (before PASO enablement)
- **Details:** Fix audit false-assurance and local correctness items from `coord/docs/audits/2026-12-19-comprehensive-frontier-audit.md`: conformance `intervention` must actuate or explicitly refuse (no record-only pass); reconcile `Contain{Scope:"agent"}` with Quay binding adaptor scope; rename `role_coherence_steps` with inline non-claim; make `MediateInterAgentMessage` deliver to agent or explicitly refuse/structured error instead of silent record-only; make endpoint Fallback block effectful ops or document advisory; add endpoint event/audit eviction counters and make event dispatch/export best-effort with drop counters (after state mutation); bound/size-limit coordination/control queues; ReleaseContainment must not clear Abort/Override latch without auth; deep-clone gate message in `SendOutbound` and tighten peer ID charset.
- **Files:** `contract/`, `ports/`, `endpoint/`, `conformance/`, `adapters/driving/p2p/`, docs
- **Acceptance:** Negative/regression tests for intervention/scope/metric, mediation delivery/refusal, fallback semantics, eviction/drop counters, queue bounds, release latch, gate mutation/peer ID; no Quay/Linkport core policy/PASO transport; evidence recorded.
- **Verification:** `task check`, `task test:race`, `task cover`, docs links; evidence recorded.
- **Blocked by:** —

### `linkport-p2p-identity-binding` (deferred with PASO/network track)

- **ID:** `linkport-p2p-identity-binding`
- **Tags:** linkport, p2p, order-0, o0-05, deferred, pasol
- **Milestone:** Before any PASO transport enablement
- **Details:** Bind `Frame.PeerID` to payload `from_adaptor` before enqueue, reject local-adaptor-ID claims, add negative tests (foreign/local ID, empty PeerID, no echo on pump/SendOutbound), and consider `RequirePeerBinding` refusal until present. Deferred from current non-PASO audit sprint; must land before enabling PASO transport.
- **Files:** `adapters/driving/p2p/`, tests/docs/evidence
- **Acceptance:** Spoof/local-ID/empty identity refused before enqueue; zero echo/send; docs/evidence recorded.
- **Verification:** `task check`, `task test:race`, `task cover`; evidence recorded.
- **Blocked by:** PASO/network enablement track (design can proceed earlier).


## P2

## P3
