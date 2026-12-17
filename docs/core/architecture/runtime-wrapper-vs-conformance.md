---
title: Runtime Wrapper vs Conformance Harness
status: draft
tags: [linkport, architecture, terminology]
---

# Runtime Wrapper vs Conformance Harness

These are different artifacts and must not be conflated.

## Runtime wrapper / control-plane host

An optional runtime service that owns:

- model or engine lifecycle and loading;
- sessions and state isolation;
- scheduling and process/GPU isolation;
- a stable API into an engine or agent;
- capability probes;
- backend telemetry.

It may resemble the Ollama pattern (a control plane around an inference engine), but no particular engine, wrapper, or vendor is assumed.

## Conformance harness

An independent test suite and reporting artifact that:

- executes schema checks, capability-probe checks, behavioural tests, failure/containment tests, telemetry checks, and reproducibility checks;
- runs against mock/simulated, open/deep, and closed/shallow implementations;
- produces per-requirement pass/fail results.

The harness tests contract compliance. It does not host models, run production agents, or establish mission performance.

## Why the distinction matters

A runtime wrapper API must not become the contract merely because one prototype uses it. The Local Adaptor Contract is defined first; a runtime wrapper or engine adapter is one implementation behind the southbound access profile.

Related requirement: `LP-REQ-020` in [Requirements](../requirements/requirements.md).

See [Conformance harness](../../conformance/conformance-harness.md) and [Architecture overview](architecture-overview.md).
