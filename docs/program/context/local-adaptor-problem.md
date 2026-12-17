---
title: What the Local Adaptor Solves
status: draft
tags: [linkport, context, scope]
---

# What the Local Adaptor Solves

## The problem

The program requires heterogeneous, multi-vendor, open-weight and closed agents to be composed into a collective that coordinates over long horizons, tolerates failures and adversarial information, and remains under control. Source material places a **local adaptor** at each agent to provide a stable local boundary for:

- interfacing with one agent;
- controlling that agent;
- mediating conversations with other agents;
- supporting local peer-to-peer coordination and local inference control.

Without a shared boundary, every coordination, control, evaluation, or observability package must know the details of every agent, model, runtime wrapper, and vendor API. That undermines plug-and-play integration and makes conformance, evaluation, and replacement difficult.

## What Linkport defines

Linkport defines the boundary between a single heterogeneous agent and the collective and specifies an independent conformance harness to verify implementations against it.

### Local Adaptor Contract

A vendor-agnostic interface and behaviour contract for the per-agent local adaptor. It covers:

- registration and lifecycle;
- capability and access manifest, plus runtime probes;
- agent interaction and mediated inter-agent messages;
- per-agent memory, context, session, and role;
- tools and simulation I/O;
- coordination plug;
- local-control plug, including expectations ↔ guarantee contract exchange;
- failure, containment, and telemetry hooks;
- invariants and access profiles.

### Conformance Harness

An independent test suite, mock/reference implementations, and pass/fail reporting that verifies whether an adaptor implementation honours the contract. The harness tests contract compliance; it does not establish mission performance.

## What Linkport is not

Linkport is **not**:

- a peer-to-peer coordination protocol or distributed planner (coordination layer, `02`);
- a local inference control algorithm or controller implementation (local-control layer, `05`);
- an inference engine or model runtime implementation (compute/execution layers, `00`/`04`);
- a runtime wrapper/control-plane daemon implementation;
- a P2P transport/overlay implementation (communication layer, `01`);
- a simulation environment or TA3 evaluation harness (evaluation layer, `07`);
- a central orchestrator, broker, auctioneer, or planner;
- a trust, attestation, or governance mechanism;
- a policy/ROE engine, mission-authority system, targeting/engagement decision system, or domain autonomy algorithm;
- a model training or fine-tuning framework.

For production/cross-domain endpoints, Linkport also exposes service ports, authority/safety gate hooks, resource/time/link metadata, trust/audit evidence, and explicit modes; see [Production and cross-domain context](production-context.md).

## Key assumptions

- Evaluation agents are supplied by the TA3/evaluation performer (`Q79`).
- Agents may be heterogeneous and multimodal (`Q47`, `Q75`, `Q107`).
- Agents may be open-weight or closed; closed-model access is limited to standard agentic-framework capabilities, not deep internal states (`Q69`).
- The collective operates with sparse communication (`Q72`), partial observability (`Q73`), and no shared truth (§03 slide 5; transcript `03:54–04:28`).
- Underlying models are fixed; learning may occur through adaptor-controlled memory (`Q95`). Fine-tuning/adaptation questions (`Q24`, `Q25`) remain unresolved.
- Evaluation is simulation-only (`Q8`, `Q17`, `Q32`, `Q42`).
- Program metrics are notional (`§14`; `Q77`), and the BAA supersedes briefing details.

See [Requirements](../../core/requirements/requirements.md) for the testable obligations and [Architecture overview](../../core/architecture/architecture-overview.md) for the proposed boundary.
