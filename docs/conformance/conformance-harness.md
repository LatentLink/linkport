---
title: Conformance Harness
status: draft
tags: [linkport, conformance, harness]
---

# Conformance Harness

![Linkport contract surface and conformance path](../assets/images/linkport-contract-conformance.svg)

## Purpose

The conformance harness is an **independent test suite and reporting artifact** that verifies whether a local adaptor implementation honours the Local Adaptor Contract.

It is separate from any runtime wrapper/control-plane host. A runtime wrapper hosts or mediates an engine/agent; the conformance harness tests contract compliance offline or in a test run.

## What the harness checks

- schema validation of manifests, events, errors, lifecycle/profile declarations;
- capability-probe consistency with manifest claims;
- behavioural tests for each required interface group using mock agent/backend;
- open/deep, closed/shallow, and mock/simulated profile tests;
- lifecycle, version negotiation, health/degraded reporting, and structured-error checks;
- failure, containment, and fallback injection tests;
- telemetry capture and schema tests;
- ground-truth-separation negative tests;
- backend-replacement test confirming northbound contract stability;
- report metadata records contract/schema/profile versions, report classification (`report_type`, `assurance_track`, `certification_claim`), and check results so identical inputs can be compared across runs.

## Conformance pipeline

The intended pipeline is:

1. **Mock / simulated** — reference/mock agent, backend, and plugs; no live model required.
2. **Open / deep** — probe and behavioural checks; declared hooks verified.
3. **Closed / shallow** — standard agentic API only; no internal access assumed.
4. **Failure injection** — failure, conflict, broken link, containment/fallback hooks.
5. **Telemetry and ground truth** — events, provenance, versions, ground-truth separation.
6. **Report** — pass/fail per requirement, profiles, mismatch evidence, reproducibility metadata (contract/schema/profile versions, `generated_at`, and check results). The CLI uses fixed fixture timing, so its `generated_at` is a deterministic reproducibility field; see [Conformance CLI](../usage/conformance-cli.md).

## Production conformance

Production profiles extend the harness without replacing DICE-grade checks: safety/effectful gate tests, degraded/offline, resource/timing, live/simulation separation, trust/audit, and cross-domain profile tests. See [Production conformance profiles](production-conformance-profiles.md).

Validation scenario reports are a separate artifact in `conformance/validation`: they run local deterministic DICE-track and production-assurance scenarios and archive reports separately from verification; see [Verification and validation](verification-and-validation.md) and [Validation scenario reports](validation/README.md).

## Reference artefacts

Linkport provides a mock/reference agent, mock backend, and test driver that satisfy the contract (`LP-REQ-016`) so downstream packages can be tested independently of external agents or live models.

The reference conformance CLI (`go run ./cmd/linkport-conformance --profile core`) runs profiles against the reference subject and renders JSON/Markdown reports; see [Conformance CLI](../usage/conformance-cli.md). It is contract verification only and does not define an external network subject protocol.

## Requirements

- `LP-REQ-014` — profile-specific conformance criteria.
- `LP-REQ-015` — execute checks and produce per-requirement pass/fail report.
- `LP-REQ-016` — provide mock/reference agent and backend.
- `LP-REQ-020` — conformance harness separate from runtime wrapper and usable against multiple implementations.

See [Profiles and tests](profiles-and-tests.md), [Verification and validation](verification-and-validation.md), and [Requirements](../core/requirements/requirements.md).
