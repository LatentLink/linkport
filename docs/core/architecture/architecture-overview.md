---
title: Architecture Overview
status: draft
tags: [linkport, architecture]
---

# Architecture Overview

![Linkport layered architecture](../../assets/images/linkport-architecture.svg)

![Linkport contract surface and conformance path](../../assets/images/linkport-contract-conformance.svg)

## Layered mental model

```text
Collective / evaluation side
  P2P overlay (01) · other agents · coordination (02) · local control (05)
  evaluation / simulation (07) · observability / audit (09) · mission (08)
                         ↕
              Northbound: Local Adaptor Contract
                         ↕
      ┌────────────────────────────────────────────┐
      │ Local Adaptor (per agent)                  │  layer 04
      │  - capability + access manifest            │
      │  - agent interaction / conversation        │
      │  - memory / context / session / role       │  layers 03/05
      │  - tools + simulation I/O                  │
      │  - coordination plug                       │  layer 02 plug
      │  - local-control plug                      │  layer 05 plug
      │  - failure / containment / telemetry hooks │  layers 06/09
      └────────────────────────────────────────────┘
                         ↕
            Southbound: backend / access profile
                         ↕
      ┌────────────────────────────────────────────┐
      │ Runtime wrapper / control-plane host       │  layers 00/04
      │  (optional pattern: lifecycle, sessions,   │
      │   scheduling, process/GPU isolation, API,  │
      │   capability probes, backend telemetry)    │
      └────────────────────────────────────────────┘
                         ↕
      ┌────────────────────────────────────────────┐
      │ Inference engine                           │  layer 00
      │  (token generation, logits/activations,    │
      │   KV/context, optional steering hooks)     │
      └────────────────────────────────────────────┘
```

This is a logical model, not a mandated deployment. Components may share a process, a host, or a service boundary. Physical placement must not change the northbound contract semantics.

## Relationship to the source framing

Source slides place both **peer-to-peer coordination** and **local inference control** inside the per-agent local adaptor (§07 slide 9; transcript `16:33–18:28`). Linkport follows the capability-stack separation: the contract boundary lives in the agent-execution/inference layer (`04`), while coordination (`02`) and local-control (`05`) implementations attach through contract plugs. An implementation may co-host both plug implementations inside one adaptor process; that is a deployment choice, not a requirement that their algorithms become part of the contract.

## Production and cross-domain extension

For production-grade coverage, the same model generalizes to **one endpoint with many service ports** (inference, observation, action/effect, coordination, control, safety/authority, resource/link/time, trust/identity, audit, simulation) with domain-neutral core semantics and **domain profile packs** behind them. See [Production context](../../program/context/production-context.md), [Endpoint and service model](endpoint-service-model.md), [Service taxonomy](service-taxonomy.md), and [Domain profiles](domain-profiles.md).

## Two contracts, two profiles, one boundary

- **Northbound — Local Adaptor Contract:** what the collective, coordination, local control, evaluation, and audit may rely on.
- **Southbound — backend/access profile:** what the adaptor is permitted to request from an agent API, runtime wrapper, or inference engine.
- **Access profiles:** at minimum, an open/deep profile (where activations/logits/KV/steering hooks may be available) and a closed/shallow profile (standard agentic API access only). Capabilities must be declared and probeable, not assumed.
- **External-agent case:** when an agent is supplied by TA3 or a vendor as an opaque package, the adaptor wraps that agent through its exposed interface without assuming access to its model, wrapper, or engine.
- **Mock/simulated profile:** supports development and conformance testing before external agents exist.

## Why the boundary exists

The program places a local adaptor at each agent with two components: peer-to-peer coordination and local inference control (§07 slide 9; transcript `16:33–18:28`). The adaptor interfaces locally with one agent, controls that agent, and mediates inter-agent conversation (§03 transcript `05:32–06:13`). It must support heterogeneous, multi-vendor agents, including both open-weight and closed models (Q47, Q65, Q69, Q75, Q79, Q107).

Linkport makes that boundary explicit, vendor-agnostic, and testable.

## Responsibilities

See [Separation of responsibilities](separation-of-responsibilities.md) for the ownership table and boundary consequences.

See also [Runtime wrapper vs conformance harness](runtime-wrapper-vs-conformance.md) and [Access profiles](access-profiles.md).
