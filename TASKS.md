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

### `linkport-rogue-label`

- **ID:** `linkport-rogue-label`
- **Tags:** linkport, contract, resilience, order-0, o0-03
- **Milestone:** Post-M8 follow-up (Order-0 O0-03)
- **Details:** Add `rogue` as a label-only `contract.FailureSignal` type (contract constant + endpoint `failureSignalTypes` map/validator + schema/validation if applicable) with no distinct routing/containment/policy semantics; keep `compromise` + `details.condition=rogue` accepted for compatibility. Update simulation demo/docs/traceability/evidence so they no longer claim no dedicated type or pending decision.
- **Files:** `contract/operations.go`, `endpoint/failure.go`, tests/conformance, `docs/usage/simulation-demo.md`, `docs/core/contract/failure-containment-telemetry.md`, `docs/core/requirements/requirements.md`/traceability, evidence
- **Acceptance:** `FailureSignal{SignalType: "rogue"}` validates/emits event; unknown types still rejected; compatibility mapping still accepted; tests/docs aligned.
- **Verification:** `task check`, `task cover`, `task vuln`, docs links; evidence recorded.
- **Blocked by:** —
- **Blocked:** —

## P2

## P3
