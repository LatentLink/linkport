---
title: Glossary
status: draft
tags: [linkport, context, glossary]
---

# Glossary

## Core terms

- **Local adaptor** — the per-agent boundary component described by DICE source material: peer-to-peer coordination + local inference control (§07 slide 9).
- **Endpoint adaptor** — Linkport's production generalization of the local adaptor for a multi-service endpoint; the contract name remains **Local Adaptor Contract**.
- **Local Adaptor Contract** — the northbound contract exposed by an endpoint adaptor to the collective.
- **Southbound backend/access profile** — what the adaptor may request from an agent, runtime wrapper, or engine; no wire format/transport prescribed.
- **Conformance harness** — independent test suite/reporting artifact; separate from any runtime wrapper.
- **Access profiles** — `open_deep`, `closed_shallow`, `mock_simulated`; applied per service port in production endpoints.
- **Service port** — a northbound semantic interface on an endpoint; belongs to a service class.
- **Service class** — inference/agent, observation/perception, action/effector, coordination/task, control/alignment, safety/authority, resource/link/time, trust/identity, audit/observability, simulation/evaluation.
- **Service Capability Descriptor** — machine-readable descriptor for one service port (class, domain profile, access, interfaces/modes, constraints, authority, effect/risk, timing, resources, link, failure, telemetry, trust, modes, limitations).
- **Southbound binding profile** — provider-facing declaration for models/agents, sensors, actuators, mission/logistics, policy/authority, link/resource, simulation, or legacy gateways.
- **Domain profile pack** — semantic/conformance extension for a domain family (air, land, sea, space, logistics, effects); never a core fork.
- **Mode** — `simulation`, `rehearsal`, `shadow`, or `live`.
- **Effect/risk class** — declared risk/effect metadata for an action, with reversibility/idempotency.
- **Authority/safety gate** — contract-level authorization/constraint gate; policy/ROE/engagement decisions stay external.
- **Guarantee contract** — controller-returned statement of what local control can achieve under coordination expectations/invariance properties (§12).

## Boundary terms

- **Wire format / transport / routing / discovery** — out of scope for the core contract; owned by P2P overlay/transport.
- **Policy/ROE/engagement decision** — external authority/policy service; not implemented by Linkport.
- **Operational certification** — separate from Linkport production conformance and from DICE program simulation validation.
