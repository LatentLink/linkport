---
title: Service Taxonomy
status: draft
tags: [linkport, architecture, services, taxonomy]
---

# Service Taxonomy

Linkport defines **northbound service ports** (collective-facing semantic interfaces) and **southbound binding profiles** (provider-facing access declarations). Neither prescribes a wire format or transport.

## Northbound service classes

| Service class | Purpose | Example capabilities |
|---|---|---|
| **Inference / agent** | Model/agent reasoning and generation | plan, classify, embed, reason, VLA policy, classical autonomy policy |
| **Observation / perception** | Read-only sensing and state | telemetry, imagery, radar/sonar, tracks, GPS/INS, inventory, payload data |
| **Action / effector** | Effectful commands with risk/authority metadata | waypoint/flight command, course/speed, payload command, dispatch, logistics action, authorization-gated engagement request |
| **Coordination / task** | Distributed planning and context | task bid, capability discovery, shared plan/context, evidence, subtask/team messages |
| **Control / alignment** | Local control and coherence | role/session state, uncertainty, expectations ↔ guarantee contract, interventions, fallback |
| **Safety / authority** | Constraints and authorization gates | mission constraints, ROE/constraint references, authorization leases, geofence/safety envelope, human override/abort hooks |
| **Resource / link / time** | Operating envelope | compute, energy/fuel, thermal, storage, bandwidth, link state, contact windows, monotonic time, deadlines, freshness |
| **Trust / identity** | Identity and assurance inputs | identity, attestation evidence, credential/key status, revocation/quarantine signals, provenance |
| **Audit / observability** | Evidence and evaluation support | event streams, provenance, replay, ground-truth separation, metrics export |
| **Simulation / evaluation** | Test and scenario interfaces | simulation environment I/O, abstract sensors/actuators, perturbation injection, evaluator-only channels |

### Current implementation boundary

Some taxonomy capabilities are contract targets rather than dedicated public interfaces today:

- **Perturbation injection** is a taxonomy capability; `adapters/driven/simulation.Environment` currently supports registered tools, actuators, and sensors only.
- **Dedicated evaluator-only channels** are not yet modeled as a separate northbound interface. Standard service read ports are agent-visible and refuse evaluator-visible results; evaluator-only telemetry remains supported.
- **Observe/subscribe and stream semantics** are contract obligations. The current endpoint delegates observe/stream calls to the registered provider, validates requests/results, and enforces stream sequence ordering, but does not yet implement a subscription lifecycle, backpressure, or cursor-resume state machine.

## Southbound binding profiles

Southbound profiles declare what the adaptor may request from a provider. They do not define wire formats.

- open/deep model or agent backend;
- closed/shallow vendor API or externally supplied agent;
- sensor/perception service;
- actuator/platform/effector controller;
- mission/logistics/database service;
- safety/policy/authority service;
- link/telemetry/resource service;
- simulation environment adapter;
- legacy or domain-specific gateway.

## Service interface modes

Every service port declares its supported interaction modes:

| Mode | Meaning | Required semantics |
|---|---|---|
| **Query** | Point-in-time read of current state/attribute | correlation ID; freshness/validity; error envelope |
| **Observe / subscribe** | Subscribe to state/observation updates or snapshot refresh | subscription lifecycle; snapshot/refresh semantics; staleness; backpressure/limits; provenance |
| **Command / action** | Request an effect | preconditions/postconditions; constraints; authorization gate; idempotency/reversibility; completion/evidence |
| **Long-running operation** | Asynchronous action | operation ID; status/progress; cancellation; deadline; terminal result; fallback |
| **Stream / event** | Continuous ordered data/event stream | ordering/timebase; cursor/resume; visibility; drop/degraded reporting |

Query/observe modes are **read-only** by contract. Effectful modes require explicit risk/authority/constraint metadata and gate semantics.

## Domain neutrality

Service classes are deliberately broad. Domain profiles specialize semantics through descriptors without adding new core branches or transport formats. If a new domain needs a capability that does not fit a class, add a domain profile first and evaluate whether the core taxonomy genuinely needs extending.

## Related notes

- [Endpoint and service model](endpoint-service-model.md)
- [Domain profiles](domain-profiles.md)
- [Service descriptor](../contract/service-descriptor.md)
- [Authority and safety gate](../contract/authority-safety.md)
- [Resource, time, and link envelope](../contract/resource-time-link.md)
