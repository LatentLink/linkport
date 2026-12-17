---
title: Endpoint and Service Model
status: draft
tags: [linkport, architecture, services]
---

# Endpoint and Service Model

![Linkport service model](../../assets/images/linkport-service-model.svg)

## Core model

Linkport wraps **one endpoint** that exposes one or more **service ports**. An endpoint may be an agent, a platform, a vehicle, a satellite payload, a mission service, or a composite system.

```text
Collective / mission / evaluation
                ↕
Northbound semantic service contract
┌──────────────────────────────────────────────────────────┐
│ Linkport Endpoint Adaptor                                │
│  service registry · service descriptors · state          │
│  modes · authorization/constraint gate · telemetry       │
│                                                          │
│  Northbound service classes:                             │
│   inference · observation · action/effector ·            │
│   coordination · control · safety/authority ·            │
│   resource/link/time · trust/identity · audit ·          │
│   simulation/evaluation                                  │
└──────────────────────────────────────────────────────────┘
                ↕
Southbound provider binding profiles
  open/deep model backend · closed/shallow API ·
  sensors/perception · actuators/effectors ·
  mission/logistics · policy/authority · link/resource ·
  simulation adapter · legacy/domain gateway
```

## Domain-neutral core + domain profile packs

The core contract defines the **service classes, descriptor semantics, interface modes, invariants, and conformance profiles**. It does not contain drone-, submarine-, satellite-, or targeting-specific logic.

Domain profile packs add:

- domain-specific service descriptors and semantics;
- domain-specific constraints, risk/authority metadata conventions;
- mock domain services and scenario adapters;
- domain-specific conformance criteria;
- mappings to southbound bindings/drivers.

P2P/transport formats remain outside the core. See [Domain profiles](domain-profiles.md) and [Service taxonomy](service-taxonomy.md).

## Per-service access profiles

Access profiles apply **per service**, not only per endpoint. One endpoint may expose:

- an open/deep inference service with activations/logits;
- a closed/shallow agent service through a vendor API;
- a shallow/restricted sensor or actuator binding;
- a simulation/evaluation service with evaluator-only visibility separation (dedicated evaluator-only channels are not yet modeled; agent-visible read ports refuse evaluator-visible results).

Each service descriptor declares its own access profile and supported modes.

## Reference generic bindings

Provider-neutral southbound bindings exist for observation, action/effector + mission/logistics, policy/authority + constraint evaluation, link/resource/clock, trust/identity, audit sink, simulation/mock, and the transport/codec-injected P2P driving bridge. Detailed responsibilities and limits are in [Reference bindings and profile packs](../reference/bindings.md) and [P2P integration](../../usage/p2p-integration.md).

## Endpoint lifecycle

- registration/deregistration of the endpoint and its service ports;
- service registration/deregistration and version negotiation;
- health and degraded-mode reporting;
- mode transitions (`simulation`, `rehearsal`, `shadow`, `live`);
- explicit failure, containment, and fallback behavior.

Dynamic service changes must not change northbound contract semantics; only declared availability/versions may change.

## Related notes

- [Architecture overview](architecture-overview.md)
- [Service taxonomy](service-taxonomy.md)
- [Domain profiles](domain-profiles.md)
- [Service descriptor](../contract/service-descriptor.md)
- [Authority and safety gate](../contract/authority-safety.md)
- [Production context](../../program/context/production-context.md)
