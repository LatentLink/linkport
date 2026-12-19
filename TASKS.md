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

### `linkport-control-auth-failure-signal-typing`

- **ID:** `linkport-control-auth-failure-signal-typing`
- **Tags:** linkport, audit-followup, contract, security, signals
- **Milestone:** Post-audit follow-up (non-PASO)
- **Details:** Add actor/provenance authentication boundary for `Abort`/`Override` (no hard-coded `"operator"` actor/Provenance; backward-compatible structured request or explicit authorization seam with fail-closed tests) and extend `FailureSignal` typing with optional subject/scope/severity/confidence fields while preserving compatibility and label-only rogue semantics; validate no silent policy/containment inference.
- **Files:** contract/, endpoint/, docs/
- **Acceptance:** Abort/Override audit actor/provenance explicit and fail-closed; typed failure signal fields optional/validated with compatibility tests; docs/evidence recorded; no PASO transport change.
- **Verification:** task check, task test:race, task cover; evidence recorded.
- **Blocked by:** —


### `linkport-quarantine-contract-path`

- **ID:** `linkport-quarantine-contract-path`
- **Tags:** linkport, audit-followup, contract, containment, non-paso
- **Milestone:** Post-audit follow-up (non-PASO)
- **Details:** Design and add an explicit contract-level quarantine path (for example optional quarantine intent/flag distinct from reversible containment, or typed control operation) so Quay context/memory/KV quarantine is reachable through the Linkport contract without blurring reversible containment; preserve release/recovery safety latches and evaluator visibility; add negative/audit tests and docs/ADRs as needed.
- **Files:** contract/, endpoint/, adapters/, docs/
- **Acceptance:** Quarantine reachable through public contract path or documented explicit refusal; no silent no-op; containment release does not clear quarantine; tests/evidence recorded.
- **Verification:** task check, task test:race, task cover; evidence recorded.
- **Blocked by:** —


### `linkport-p1-perf-fuzz-hardening`

- **ID:** `linkport-p1-perf-fuzz-hardening`
- **Tags:** linkport, audit-followup, performance, fuzz, modern-go
- **Milestone:** Post-audit P1 hardening (non-PASO)
- **Details:** Close audit P1 gaps: add benchmarks/fuzz targets for endpoint queue/bridge/p2p codec/contract validation, modernize remaining `errors.As`/sort patterns where safe, and add explicit perf smoke evidence; no DICE thresholds or behavior drift.
- **Files:** endpoint/, adapters/, contract/, Taskfile.yml, docs/
- **Acceptance:** Benchmarks/fuzz/modern-Go items implemented or explicitly documented; no races; evidence recorded.
- **Verification:** task check, task test:race, task cover; evidence recorded.
- **Blocked by:** —

