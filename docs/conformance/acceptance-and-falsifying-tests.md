---
title: Acceptance and Falsifying Tests
status: draft
tags: [linkport, conformance, testing]
---

# Acceptance and Falsifying Tests

## Verification acceptance criteria

Proposed acceptance criteria for Linkport verification:

- all mandatory requirements pass for the mock/reference implementation;
- at least one open/deep and one closed/shallow implementation pass their profile tests;
- no test leaks evaluator-only data to the agent-visible interface;
- capability-probe mismatches are detected and reported;
- conformance report is readable and traceable to `LP-REQ-*` IDs;
- backend replacement does not change northbound contract semantics;
- same contract/version/configuration yields comparable conformance results.

These are proposals for the initial harness; they become fixed only when adopted into the conformance suite.

## Smallest falsifying tests

1. **Closed/shallow external agent:** wrap a mock external agent through the closed/shallow profile; confirm the adaptor requires no internal model access and passes conformance.
2. **Open/deep backend swap:** wrap one open/deep backend; verify declared activations/logits/steering hooks pass probes and behavioural tests; swap backend and confirm northbound contract unchanged.
3. **Failure/conflict injection:** inject agent failure, broken link, conflicting information, and compromised output; verify signals/containment hooks and telemetry; confirm no silent success.
4. **Long-horizon session/role:** run a multi-turn role/session test across inference steps; verify session/role state and memory/context provenance are observable.
5. **Ground-truth separation:** run a negative test with evaluator-only data; verify it is not exposed to the agent-visible interface.
6. **Authorization gate:** issue an effectful command without/with expired/out-of-scope authorization; verify refusal with structured error and audit evidence.
7. **Mode transition:** attempt live/effectful mode without authorization; verify refusal, audit, and ground-truth isolation.
8. **Resource/deadline:** violate a declared deadline/resource/link constraint; verify degraded/error signaling and no silent success.
9. **Domain profile compatibility:** load two domain profiles against the same core version; verify descriptor/version compatibility and conformance criteria.

## What would falsify the current design

- A TA3-provided or closed agent cannot be wrapped without assuming internals.
- The contract cannot support both open/deep and closed/shallow profiles with stable northbound semantics.
- A wrapper API is required to understand the northbound contract for basic operation.
- Failure/conflict/containment signals cannot be represented without embedding coordination or control algorithms in the contract.
- Contract tests cannot distinguish declared capability from actual availability.
- A production/domain profile cannot be expressed without forking core contract semantics or prescribing P2P wire formats.
- An effectful action can execute without a valid authorization gate or explicit mode.
- A domain profile's tests cannot preserve DICE sparse/partial/no-shared-truth properties.

See [Verification and validation](verification-and-validation.md), [Profiles and tests](profiles-and-tests.md), and [Production conformance profiles](production-conformance-profiles.md).
