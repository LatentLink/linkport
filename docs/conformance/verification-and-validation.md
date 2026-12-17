---
title: Verification and Validation
status: draft
tags: [linkport, conformance, evaluation]
---

# Verification and Validation

## Verification

**Verification asks:** does the implementation meet the contract, requirements, and interfaces?

The conformance harness and package tests perform verification and report pass/fail per `LP-REQ-*` and profile. Acceptance criteria are owned by [Acceptance and falsifying tests](acceptance-and-falsifying-tests.md).

Reports carry `report_type: verification`, `assurance_track` (`dice-program-simulation` or `production-assurance`), and `certification_claim: none`; verification Markdown includes the contract-verification disclaimer. A passing report is **contract verification only** — not DICE program simulation validation or operational certification (`LP-CON-004`).

## Validation

**Validation asks:** does the implementation help satisfy the mission need in the intended simulation/operational context?

Linkport alone cannot establish this. Validation requires integration into a collective run in a TA3-like simulated environment and evaluation against program-relevant outcomes, for example mission success rate and recovery, role coherence length, interaction density and sparse messaging, failure/compromise counts and containment, cross-vendor interoperability, and reproducibility/ground-truth separation. These metrics are notional and TA3/use-case dependent (`§14`; `Q77`); they belong to the evaluation layer, not the adaptor contract.

Production safety, legal, operational, and domain assurance remain outside Linkport.

### Local validation harness

`conformance/validation` provides deterministic local **validation-classified reports** (`report_type: validation`, `certification_claim: none`) separate from verification runs. The DICE-track and production-assurance scenario surfaces, shared DICE property suite, archived reports, and regeneration commands are owned by [Validation scenario reports](validation/README.md). `RunDICE` records `assurance_track: dice-program-simulation` local observations; `RunProduction` records `assurance_track: production-assurance` gate/degraded/trust/audit/containment observations. Neither is DICE program simulation validation or operational certification.

## What Linkport can claim

- **Can claim:** heterogeneous agents can be wrapped and controlled through one contract; access profiles are truthful; failure/telemetry hooks exist; mock and profile tests pass; local validation produces separate, reproducible DICE-track and production-assurance observations.
- **Cannot claim alone:** mission-level scalability, adaptability, resilience, controlled emergence, DICE program simulation validation, operational certification, or mission alignment.

See [Evaluation and simulation](../program/context/evaluation-and-simulation.md), [Acceptance and falsifying tests](acceptance-and-falsifying-tests.md), [Validation scenario reports](validation/README.md), and [Hardening assurance evidence](assurance-evidence.md).
