---
title: Validation Scenario Reports
status: draft
tags: [linkport, conformance, validation, dice, production]
---

# Validation Scenario Reports

`conformance/validation` executes local, deterministic validation scenarios that are separate from contract verification. These scenarios exercise DICE-aligned simulation/controlled-emergence observations and production-assurance behavior against the reference subject, record observed metrics and checks, and archive separate reports.

## Harness surface

- `conformance/validation.New(Config{Subject, Validator, Clock, ReportSink, ...})` provides:
  - `RunDICE(ctx)` — DICE-track scenario (`LP-REQ-035`) with `report_type: validation`, `assurance_track: dice-program-simulation`, `certification_claim: none`, and metrics for role coherence, interaction turns, session-correlated events, local memory roundtrips, control messages/telemetry, sparse single-peer coordination, failure signals, and containment. It uses 8 deterministic interaction turns.
  - `RunProduction(ctx)` — production-assurance scenario with `assurance_track: production-assurance` and `certification_claim: none`, covering authorization refusal, lease-authorized effectful command, shadow-mode effectful refusal, trust/link/resource evidence, containment blocking, cancellation safety action, typed audit evidence, and domain pack validation.
- `conformance/dice.Run` is the shared `LP-REQ-035` property suite used by production profiles, domain profiles, and the DICE validation scenario. It snapshots telemetry/audit baselines by retained IDs so prior-run events cannot satisfy current checks. Production and domain profiles end contained/degraded after the shared containment check; use a fresh subject or explicitly re-register/restart with your own manifest between runs.
- `conformance/harnessports.Report` carries optional local `Metrics` and a machine-readable `Disclaimer`; `conformance/report` renders validation-specific titles and disclaimers. Requirement IDs in validation reports trace scenario intent and are not verification pass/fail claims.

## Archived reports

- [DICE-track simulation scenario report](dice-simulation-report.md)
- [Production-assurance scenario report](production-assurance-report.md)

Reports are generated deterministically with the fixed validation clock; `Generated at` is captured before scenario execution. Tests compare archived Markdown byte-for-byte. Regenerate when a scenario changes:

```bash
UPDATE_VALIDATION_REPORTS=1 go test ./conformance/validation
go test -race ./...
```

## Scope

Validation reports are local reference-harness observations only. DICE-track output is not DICE program simulation validation; production-assurance output is not operational certification, domain safety/legal review, or mission validation (`LP-CON-004`). Both remain distinct from conformance verification reports by profile name, `assurance_track`, disclaimer, metrics, and archived artifact.
