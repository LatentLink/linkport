---
title: Service Descriptor
status: draft
tags: [linkport, contract, services, descriptor]
---

# Service Descriptor

The Service Capability Descriptor is the generalization of the capability/access manifest for multi-service endpoints.

Every service port exposed by an endpoint carries a descriptor. The descriptor makes capabilities, constraints, authority requirements, resources, timing, and conformance obligations machine-readable.

## Required descriptor fields

| Field | Meaning |
|---|---|
| **Identity and version** | `service_id`, `endpoint_id`, `service_class`, `domain_profile`, `service_version`, `contract_version` |
| **Access profile** | `open_deep`, `closed_shallow`, or `mock_simulated`; per-service, not only per endpoint |
| **Conformance profile** | which core/domain/production conformance profile the service claims |
| **Interfaces and modes** | `query`, `observe`, `subscribe`, `stream`, `event`, `command`, `long_running`, `cancel`; input/output/observation schema references |
| **Semantics** | preconditions, postconditions, effects, completion evidence |
| **Constraints** | safety, geographic/geofence, timing, classification/visibility, mission/ROE references (opaque references) |
| **Authority** | `authorization_required`, `authorization_scope`, `policy_ref`, `human_override` capability, `lease_allowed` (enforced for pre-authorized leases) |
| **Effect metadata** | `effect_class`/`risk_class`, `reversible`, `idempotency`, `side_effects` |
| **Timing** | `deadline`, `latency_budget`, `freshness`, `timebase`, `validity_window` |
| **Resources** | `resources.cost` and `resources.budget_ref` (compute, energy/fuel, thermal, storage, bandwidth) |
| **Link dependence** | required connectivity class, tolerance for delay/disruption, store-and-forward support |
| **Failure/fallback** | declared failure modes, degraded mode, fallback/safe behavior, abort behavior |
| **Telemetry/audit** | emitted events, provenance, visibility, replay support |
| **Trust/identity** | identity/attestation evidence requirements, revocation handling |
| **Modes** | `simulation`, `rehearsal`, `shadow`, `live` support |
| **Limitations** | unsupported operations and known limits |

## Interface modes

- **Query** — point-in-time read of current state/attribute.
- **Observe / subscribe** — subscribe to state/observation updates or snapshot refresh, with subscription lifecycle, staleness, and backpressure semantics.
- **Command / action** — request an effect with preconditions, constraints, authorization gate, idempotency/reversibility, completion evidence.
- **Long-running operation** — operation ID, progress/status, cancellation, deadline, terminal result, fallback.
- **Cancel** — request cancellation of a long-running operation with correlation, mode, and audit evidence.
- **Stream / event** — continuous ordered data/event stream with ordering/timebase, cursor/resume, and visibility.

Query/observe is read-only by contract. Command/action and long-running operations are effectful and require full effect/authority metadata.

Standard northbound query/observe/subscribe/stream/event ports are **agent-visible**. Service results declaring `visibility: evaluator` must not be returned through those ports; the endpoint refuses them with a structured error until an explicit evaluator-only channel is modeled (`LP-REQ-011`, `LP-REQ-027`, `INV-09`).

**Current implementation boundary:** the endpoint validates query/observe/stream requests and results, delegates observe/stream calls to the registered provider, and enforces stream sequence ordering. Subscription lifecycle, backpressure, and cursor/resume semantics remain contract obligations not yet implemented as an endpoint state machine.

## Dynamic service changes

Endpoints may register/deregister services and negotiate service versions at runtime. Dynamic changes must not alter northbound contract semantics; only declared availability and versions may change. Unsupported service versions or capabilities fail explicitly with structured errors.

## Descriptor validation

The conformance harness verifies:

- required descriptor fields are present and versioned;
- declared interfaces/modes are schema-validated and dispatched or refused explicitly;
- access profile is truthful;
- effectful services declare risk/reversibility/authorization/preconditions;
- resource/time/link metadata is present where required;
- modes and visibility rules are declared;
- domain profile references a compatible core contract version.

## Worked example

This is the reference `air.uav.waypoint` effectful service descriptor from `domainprofiles/air` (illustrative metadata, not operational thresholds). It is accepted by `contract.ValidateServiceDescriptor` and the `service-descriptor.schema.json` schema.

```yaml
schema_version: 1.0.0
contract_version: 0.1.0
service_id: air.uav.waypoint
endpoint_id: air-endpoint
service_class: action_effector
domain_profile: air
service_version: 1.0.0
access_profile: mock_simulated
conformance_profile: domain-air
interfaces: [command, long_running, cancel]
supported_modes: [simulation, rehearsal, shadow, live]
schema_refs:
  input: schema://air/waypoint-input
  output: schema://air/waypoint-output
  observation: schema://air/waypoint-observation
semantics:
  preconditions_ref: schema://air/waypoint-precondition
  postconditions_ref: schema://air/waypoint-postcondition
  completion_evidence_ref: schema://air/waypoint-evidence
constraints_ref:
  - schema://constraint/air-geofence
  - schema://constraint/air-safety-envelope
  - schema://constraint/air-battery-thermal
  - schema://constraint/air-authorization
authority:
  authorization_required: true
  authorization_scope: air-waypoint
  policy_ref: policy://air/waypoint/1
  human_override: true
  lease_allowed: true
effect:
  effect_class: motion
  risk_class: safety_critical
  reversible: true
  idempotency: idempotent_key
  side_effects: [motion]
timing:
  deadline: 30s
  latency_budget: 5s
  freshness: 5s
  timebase: monotonic
  validity_window: 60s
resources:
  budget_ref: schema://budget/air-battery-thermal
  cost:
    energy: 1
    thermal: 1
link:
  required_connectivity: intermittent
  offline_capable: true
  store_forward: true
  delay_tolerance: 60s
failure:
  failure_modes: [timeout, unavailable, link_loss]
  degraded_mode: hold
  fallback: hold_and_report
  abort: true
telemetry:
  events: [command, authorization, state_transition, cancel, fallback, abort]
  visibility: [agent, evaluator]
  provenance: true
  replay: true
trust:
  identity_required: true
  attestation_ref: attestation://air/platform/1
  revocation_handling: quarantine
limitations:
  - No payload release without separate authority; no targeting logic in pack
deprecated: false
compatibility:
  min_contract_version: 0.1.0
  max_contract_version: 0.9.0
```

A corresponding effectful command carries `mode`, `correlation_id`, `deadline`, `authorization_ref`, and `postconditions_ref`; the result carries `correlation_id`, `operation_id`, `completion_evidence`, and `provenance`; an `AuditEvent` records the authorization decision, mode, outcome, and evidence. If authority is unreachable and no valid lease exists, the command is refused with a structured error and audited.

For a copy-paste Go wiring example using this pattern, see [Services and authorization](../../usage/services-and-authorization.md).

## Compatibility and deprecation

- Service registration/substitution validates the descriptor against the endpoint's required contract version as well as the descriptor's declared compatibility min/max range; incompatible descriptors fail with structured `UNSUPPORTED_SERVICE_VERSION`.
- Descriptor deadline/timing values follow duration grammar; command/operation deadline timestamps are validated.
- Deprecated descriptors require deprecation reason metadata and emit a `service_deprecated` warning event when registered.

## Requirements

- `LP-REQ-023` — endpoint exposes service ports with Service Capability Descriptors.
- `LP-REQ-024` — distinct query/observe/command/long-running/stream/event interface semantics.
- `LP-REQ-030` — dynamic service registration/substitution/version negotiation/fallback.
- `LP-REQ-033` — versioning/deprecation/compatibility metadata and negotiation.
- `LP-REQ-035` — preserve DICE-aligned properties across profiles.

See [Contract schemas](schemas.md), [Service taxonomy](../architecture/service-taxonomy.md), [Authority and safety gate](authority-safety.md), and [Requirements](../requirements/requirements.md).
