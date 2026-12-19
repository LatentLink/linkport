---
title: Failure and Adversary Model
status: draft
tags: [linkport, context, resilience, adversary]
---

# Failure and Adversary Model

This note states what the Linkport boundary must expose and what it does not own. The adaptive/control/evaluation policies themselves live outside this package.

## Scope

### In scope for the adaptor boundary

- Agent failure, drop-off, or degraded operation.
- Compromised or rogue agent behaviour insofar as the adaptor can expose signals and accept containment/fallback commands.
- Broken links and communication degradation as surfaced by the adaptor or surrounding transport.
- Benign and malicious conflicting information.
- Adversarial manipulation of local models and the information they receive (`Q53`).
- Sparse communication, partial observability, no shared truth (`Q72`, `Q73`, `Q97`).
- Uncertainty, context inconsistency/incompleteness, and drift signals relevant to telemetry.

### Out of scope as primary focus

- Attacks on underlying network infrastructure (`Q53`).
- Physical platforms, real-world experiments, hardware acquisition (`Q8`, `Q17`, `Q32`).
- GFE compute (`Q42`, `Q56`, `Q89`, `Q96`, `Q106`).
- Specific trust, attestation, or governance mechanisms (BAA-dependent/open: `Q27`, `Q49`, `Q93`).

## Failure and adversary table

| Condition | Mechanism / example | Impact at boundary | Adaptor hook / expectation | Resilience level | Evaluation hook |
|---|---|---|---|---|---|
| Agent failure / drop-off | Agent stops responding or returns degraded results | Missing/stale outputs, session interruption | Failure signal; session/health state; fallback request; explicit errors | Substrate + instrumentation | Fault injection; session/recovery behavior |
| Compromised agent | Agent outputs manipulated or leaks information | Corrupted messages, invalid capability claims, leakage | Failure/compromise signal; provenance metadata; containment/fallback hooks | Instrumentation + policy hook | Compromise-propagation experiment; provenance checks |
| Rogue agent | Agent behaves contrary to mission | Misaligned outputs or coordination bids | Signal to surrounding coordination/control; no self-certification | Policy hook + instrumentation | Rogue/misinformation injection; containment behavior |
| Broken link / comms degradation | Disconnection, partition, dropped messages | Delayed/missing messages; stale context | Explicit degraded state; no false success; local operation supported | Substrate | Degraded-link test; recovery behavior |
| Conflicting information (benign) | Different partial observations | Ambiguous/contradictory context | Attach provenance/confidence/source; expose conflict signal | Substrate + instrumentation | Context-conflict fusion tests |
| Conflicting information (malicious) | Misleading or injected information | Corrupted reasoning, propagation risk | Provenance/conflict metadata; failure/compromise signal; containment hook | Substrate + instrumentation | Adversarial injection experiments; propagation containment |
| Local-model / input attack | Adversarial prompt/context; model manipulation | Unsafe or misaligned output; coherence loss | Uncertainty/attack/coherence signals; intervention hooks; audit events | Instrumentation + substrate | TA3-style resilience experiments (`Q53`) |
| Sparse/partial observation | Agent sees only local state | Local-only decisions; no global state | No global-truth assumption; local context only; provenance attached | Substrate | Sparse-comm/partial-observation runs (`Q72`/`Q73`) |
| Context inconsistency / incompleteness | Missing/stale/contradictory context | Hallucination risk, role drift | Context-consistency telemetry; invalidation/versioning metadata | Substrate + instrumentation | Role coherence over inference steps; context-quality metrics |
| Misaligned emergent behaviour / leakage | Covert agent-only language, credential/API-key leakage, drift amplification | Hidden channels, sensitive data exposure, opacity | Telemetry for anomalous communication/leakage signals; intervention/fallback hooks | Instrumentation + policy hook | Drift/misbehaviour monitoring; leakage detection; controlled-emergence experiments (`Q11`, §06 slide 8) |

## Resilience levels

The program includes resilience at policy, substrate, and instrumentation levels (`Q13`). Linkport contributes to:

- **Substrate:** structured signalling, honest capability/error behaviour, provenance/conflict metadata, no silent success.
- **Instrumentation:** failure/uncertainty/conflict/event telemetry and audit hooks.

Policy-level decisions — how to route around, isolate, contain, or reconstitute agents — belong to coordination, local control, resilience, and evaluation packages, not to the contract itself.

## Important limitation

The adaptor contract does not itself detect every compromise or rogue agent, and it does not enforce mission alignment. It provides the hooks and telemetry that other layers use. Policy-level decisions remain outside this package.

## Related requirements

- `LP-REQ-008` — emit failure, compromise, rogue (label-only), uncertainty, and conflicting-information signals.
- `LP-REQ-009` — accept health, containment, and fallback commands.
- `LP-REQ-010` — structured telemetry/event interface.
- `LP-REQ-011` — distinguish agent-visible data from evaluator-only data.

See [Requirements](../../core/requirements/requirements.md) and [Open questions and tensions](../../core/requirements/open-questions-and-tensions.md).
