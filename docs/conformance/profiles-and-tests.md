---
title: Profiles and Tests
status: draft
tags: [linkport, conformance, testing]
---

# Profiles and Tests

## Profiles

The harness tests at least three profiles:

| Profile | Test expectation |
|---|---|
| **Mock / simulated** | Reference/mock agent and backend satisfy the contract; used for downstream package development and fault injection |
| **Open / deep** | Declared open-weight hooks are probed and behaviourally tested; unsupported hooks are declared, not assumed |
| **Closed / shallow** | Standard agentic API only; no internal model access; capability limits are declared and tested |

External TA3-provided agents are wrapped through their exposed interface without assuming access to their model, runtime wrapper, or engine (`LP-REQ-019`). Reference open/deep and closed/shallow inference adapters are exercised through the core profile and a backend-replacement check confirms conformance results stay stable across backend swaps (`LP-REQ-018`, `LP-REQ-019`). The closed/shallow conformance fixture does not declare deep capabilities; adapter-level tests separately verify that deep capability probes are always reported unavailable even when a fallback prober claims otherwise.

Production profiles add safety/effectful, degraded/offline, resource/timing, live/simulation separation, trust/audit, and cross-domain coverage. See [Production conformance profiles](production-conformance-profiles.md).

## Test categories

1. **Schema and manifest checks** — required fields, versions, profiles, limitations.
2. **Capability-probe consistency** — manifest claims compared with runtime probe outcomes.
3. **Behavioural interface checks** — agent interaction, memory/context, tools/simulation I/O, coordination plug, local-control plug, lifecycle, version negotiation, and structured errors.
4. **Failure and containment injection** — agent failure, broken link, conflicting information, compromised and rogue (label-only) output, degraded mode; containment/fallback command handling.
5. **Telemetry and ground-truth separation** — events, provenance, version metadata; negative test that evaluator-only data does not reach the agent-visible interface.
6. **Reproducibility and backend replacement** — same contract/version/configuration yields comparable results; swapping backend does not alter northbound contract semantics.

## Negative tests

- A manifest claim is false or unsupported — harness must detect the mismatch.
- Capability-unavailable action is invoked — implementation must return an explicit error, not silent success.
- Evaluator ground truth is present in the environment — agent-visible interface must not expose it unless explicitly provided by the environment (`LP-REQ-011`).
- Backend lacks deep hooks — closed/shallow profile must still pass without requiring internals.
- Failure/compromise/rogue/conflict occurs — implementation must emit signals and accept containment/fallback commands.

## Related notes

- [Conformance harness](conformance-harness.md)
- [Access profiles](../core/architecture/access-profiles.md)
- [Failure and adversary model](../program/context/failure-and-adversary-model.md)
- [Acceptance and falsifying tests](acceptance-and-falsifying-tests.md)
