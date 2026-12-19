---
title: Production Conformance Profiles
status: draft
tags: [linkport, conformance, production, profiles]
---

# Production Conformance Profiles

Production profiles extend the core conformance harness while preserving DICE-aligned properties.

## Production profiles

`conformance/profiles/production` implements six `harnessports.Profile` categories with suite version `1.0.0`. Each profile expects a fresh registered/running/stopped subject, snapshots event/audit baselines so prior-run events cannot satisfy current checks, and ends degraded/contained because the shared `LP-REQ-035` containment check runs last. Use a fresh subject or re-register between profile runs.

| Profile name | Focus |
|---|---|
| `production-safety-effectful` | unauthorized/expired/out-of-scope authorization refusal, lease authorization + audit, constraint-hook audit evidence, mode-mismatch/shadow/invalid-transition refusal, override latch/provider non-dispatch |
| `production-degraded-offline` | offline-capable service metadata, failure signal, unreachable-authority refusal + valid lease, fallback/containment degraded reporting and events/audits, local interaction in degraded mode, cancel safety action after containment without authorization |
| `production-resource-timing` | resource budget/timebase schema, over-budget degraded-reporting consistency, long-running command/operation/deadline/cancel flow, command audit |
| `production-live-simulation` | evaluator ground-truth isolation, evaluator-only result refusal, live transition authorization, live effectful gate + audit, return-to-simulation mode verification, shadow effectful refusal |
| `production-trust-audit` | trust evidence schema/provenance, revoked/quarantined degraded reporting consistency, typed audit event schema/fields, audit envelope correlation/timebase/visibility/provenance |
| `production-cross-domain` | all seven domain packs validate/core-compatible, globally unique service IDs, multi-pack service registration/query, service substitution and version negotiation |

Negative conformance tests wrap the reference subject with per-profile mutants (authorization bypass, unreported offline link, unreported over-budget resource, visibility leak, unreported revoked trust, descriptor tamper, dropped constraint audit, incomplete constraint-audit content, dropped mode-transition refusal audit) and verify each profile fails at the expected check.

### DICE property preservation checks

Every production profile also runs the shared `LP-REQ-035` checks in `conformance/dice` after its category checks. Domain profiles and the DICE-track validation scenario use the same suite.

| Check | Property |
|---|---|
| `dice_no_central_planner_or_global_truth` | Local session/role state, local memory, and local interaction work without a central planner/broker; unknown service queries fail explicitly rather than resolving against global truth/registry |
| `dice_sparse_partial_operation` | Single-peer coordination messages stay local (no global broadcast), single-peer mediation works, and missing local memory fails explicitly rather than falling back to global truth |
| `dice_failure_signals_and_containment` | Failure, compromise, rogue (label-only), uncertainty, and conflicting-information signals produce validated telemetry events; malformed signals fail explicitly; containment reports degraded health with `audit_containment` evidence |
| `dice_controlled_emergence_telemetry` | Multi-turn interactions and local control expectation messages preserve session/role state, emit per-action telemetry correlated with the session, keep telemetry schema/provenance valid, and verify intervention intent is explicitly refused when no actuator is available (no record-only pass); metric `session_identity_stable_turns` is local identity stability, not DICE role-coherence length |

Negative mutants cover global-broker query fallback, global coordination broadcast, dropped failure/compromise-signal telemetry, and dropped control-action telemetry. The no-central-planner check proves observable local-only operation and explicit refusal of unknown-service/global fallback; it cannot prove the absence of hidden topology.

## Report classification

| Field | Values / meaning |
|---|---|
| `report_type` | `verification` (conformance harness); `validation` (local deterministic validation scenarios) |
| `assurance_track` | `dice-program-simulation` or `production-assurance` |
| `certification_claim` | `none` — reports are not DICE program simulation validation or operational certification (`LP-CON-004`) |

Markdown reports render the classification and disclaimer; validation reports use a track-specific disclaimer. A passing production-profile run verifies preservation of DICE-aligned properties during production-extension verification; it does not claim DICE program validation or operational certification.

## Domain profile conformance

Each domain profile pack supplies descriptors/semantics, mock services/scenarios, domain tests, and traceability to core requirements and DICE properties. Targeting/engagement domain tests verify authorization gating, refusal, audit, and separation; they do not test or implement targeting logic.

## Requirements

- `LP-REQ-031` — domain profile packs without core fork.
- `LP-REQ-032` — production conformance profiles in harness.
- `LP-REQ-035` — preserve DICE-aligned properties across profiles.

See [Profiles and tests](profiles-and-tests.md), [Conformance harness](conformance-harness.md), [Domain profiles](../core/architecture/domain-profiles.md), and [Requirements](../core/requirements/requirements.md).
