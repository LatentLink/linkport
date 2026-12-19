# Linkport Validation Report

- **Profile:** validation-dice-simulation-scenario
- **Profile version:** 1.0.0
- **Report type:** validation
- **Assurance track:** dice-program-simulation
- **Certification claim:** none
- **Contract version:** 0.1.0
- **Schema version:** 1.0.0
- **Result:** PASS
- **Generated at:** 2026-12-17T12:00:00Z

> Linkport DICE-track validation records local, deterministic reference-harness scenario observations only. It is not DICE program simulation validation, mission validation, or operational certification (`LP-CON-004`).

## Metrics

| Metric | Value | Unit | Description |
|---|---|---|---|
| session_identity_stable_turns | 8 | turns | Interaction turns where per-turn session/RoleIdentity stability was observed (local identity check, not a DICE role-coherence horizon claim). |
| interaction_turns | 8 | turns | Long-horizon interaction turns completed in the controlled-emergence scenario. |
| session_correlated_events | 8 | events | Telemetry events correlated to the session across interaction turns. |
| local_memory_roundtrips | 1 | roundtrips | Local memory write/read roundtrips with provenance in the no-global-truth scenario. |
| control_messages | 1 | messages | Expectation control messages queued through the local-control plug with verified telemetry; intervention intent refusal is checked separately (no record-only actuation pass). |
| control_telemetry_events | 1 | events | Control-action telemetry events referencing the corresponding control message. |
| sparse_peer_messages | 1 | messages | Single-peer coordination messages kept local without global broadcast. |
| failure_signals_emitted | 5 | signals | Failure, compromise, rogue (label-only), uncertainty, and conflict signals accepted and verified in telemetry. |
| containment_events | 1 | events | Containment hook activations resulting in degraded health and audit evidence. |

| Requirement | Profile | Check | Result | Detail |
|---|---|---|---|---|
| LP-REQ-035 | validation-dice-simulation-scenario | dice_properties_subject_ready | PASS |  |
| LP-REQ-035 | validation-dice-simulation-scenario | dice_no_central_planner_or_global_truth | PASS |  |
| LP-REQ-035 | validation-dice-simulation-scenario | dice_sparse_partial_operation | PASS |  |
| LP-REQ-035 | validation-dice-simulation-scenario | dice_controlled_emergence_telemetry | PASS |  |
| LP-REQ-035 | validation-dice-simulation-scenario | dice_failure_signals_and_containment | PASS |  |
