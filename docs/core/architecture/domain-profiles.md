---
title: Domain Profiles
status: draft
tags: [linkport, architecture, domains, profiles]
---

# Domain Profiles

Domain profile packs extend the domain-neutral Linkport core for a family of mission systems. They define semantic capability descriptors, constraints, mock services, and conformance criteria — not wire formats, autonomy algorithms, or policy decisions.

## Domain map

| Profile ID | Example systems | Northbound service ports | Southbound bindings | Critical metadata/hooks |
|---|---|---|---|---|
| **`generic`** | any endpoint; reference baseline | read-only observation, authorization-gated generic action | provider-neutral observation/action adapters, mock/reference bindings | generic safety-envelope/authorization/visibility refs, effect/authority metadata, read-only boundary |
| **`air`** | drones/UAVs | observation/telemetry, flight action, mission/task, safety/authority, resource/link | autopilot/flight controller, sensor suite, VLA/LLM agent, simulation API | geofence, flight safety envelope, battery/thermal, link loss, abort/return capability, mode |
| **`land`** | ground vehicles/robots | observation/telemetry, mobility action, mission/task, safety/authority | vehicle controller, sensor suite, mission service, simulation | geofence/operating envelope, terrain/obstacle constraints, link loss, safety fallback |
| **`sea`** | submarines/surface vessels | sonar/observation, navigation state, maneuvering action, safety/authority, link/time | sonar suite, navigation/control system, comms gateway, simulation | comms-denied/offline operation, safety envelope, stale-context handling, long-horizon authority constraints |
| **`space`** | satellites | payload observation/command, telemetry, link/time, resource, safety/authority | payload controller, bus/telemetry, ground-link gateway, orbit/contact scheduler | contact windows, long latency/offline, power/thermal budgets, command authorization, store-and-forward, audit |
| **`logistics`** | logistics vehicles/fleets | observation/inventory, task/dispatch, action/resource, link/resource | fleet/dispatch service, vehicle sensors/controller, database | cargo/resource budgets, route/dispatch constraints, degraded comms, task reallocation |
| **`effects`** | targeting/engagement workflows (authorization-gated effectful actions) | observation/track, query/classification, effectful action request, authority/safety, audit | sensor feed, mission system, policy/authorization service, effector interface | `authorization_required`, ROE/constraint references, human authorization gate, risk/reversibility, audit evidence with integrity references; **Linkport does not implement targeting logic** |

## What a domain profile contains

- **Service descriptors** for the domain's capability classes.
- **Semantics and constraints** (e.g., geofence, contact window, safety envelope, authorization gate).
- **Access profiles and conformance profile references**.
- **Mock domain services** and scenario adapters.
- **Southbound binding assumptions** (protocol-neutral).
- **Domain conformance tests** (DICE-grade properties plus production behavior).
- **Traceability** to DICE-aligned requirements/properties and Linkport production requirements.

## What a domain profile must not contain

- P2P wire formats, transport, routing, or discovery protocol implementation.
- Domain autonomy algorithms (flight control, navigation, targeting logic, engagement decisions).
- Policy/ROE decision logic (external authority/policy service owns decisions).
- Platform-specific driver implementation (separate southbound binding packages).
- Changes that fork or bypass the core northbound contract.

## Reference packs

Seven contract-only reference packs are implemented: `generic`, `air`, `land`, `sea`, `space`, `logistics`, and `effects`. Their descriptors, constraints, mock scenarios, criteria, and binding assumptions are summarized in [Reference bindings and profile packs](../reference/bindings.md#domain-profile-packs).

All packs share the contract-only descriptor templates in `domainprofiles/descriptor_templates.go`; metadata values are illustrative reference-pack values, not operational thresholds.
- Pack metadata/validation lives in `domainprofiles/pack.go` (`Pack`, `Constraint`, `MockService`, `Criterion`, `ValidatePack`, `FindDescriptor`, `FindMockService`); pack packages import only `contract` and the shared `domainprofiles` package.
- **Pack representation decision:** in-repo domain packs remain Go packages whose criteria are contract-only `Validate([]contract.ServiceDescriptor) error` functions. This keeps packs strongly typed and testable for Linkport validation; a language-neutral serialized pack schema/criteria DSL is not required for the current validation harness and remains a future option only if non-Go implementers need pack interchange. Cross-domain validation and reports consume the in-repo packs directly.
- Mock scenarios must provide data for each declared interface (`query_payload`, `observe_payload`, `stream_frames`, `command_evidence`, and `operation_terminal_result` when a cancel interface is declared). Long-running mock commands return `accepted` + `operation_id` so `Operation`/`Cancel` are exercised; terminal operations need not accept cancellation. Lease-allowed descriptors exercise lease-authorized commands; lease-disallowed descriptors verify structured authorization refusal at lease provisioning or at command dispatch.
- Domain conformance lives in `conformance/profiles/domain` (`New`, `NewGeneric`, `NewAir`, `NewLand`, `NewSea`, `NewSpace`, `NewLogistics`, `NewEffects`) and runs through `harnessports.Subject` with profile names `domain-<profile_id>`. It validates pack/descriptor schemas and semantics, registers mock services, exercises declared query/observe/stream/command/long-running/cancel interfaces, verifies unauthenticated commands are refused and lease-authorized commands succeed (or lease-disallowed provisioning is refused), checks command audit events, evaluates pack criteria, and runs the shared `conformance/dice` `LP-REQ-035` property suite directly. Like production profiles, a domain profile run ends contained/degraded after the shared containment check; repeat runs require a fresh subject or explicit caller re-registration/restart with the caller's own manifest. The effects action is lease-disallowed, so its command path verifies authorization refusal rather than an authorized execution; production validation validates all seven packs for compatibility and exercises multi-pack observation services. Live-authority command exercise for the effects action remains a future extension if needed.

## Profile governance

- Core contract semantics are governed centrally by Linkport requirements/invariants.
- Domain profiles may add descriptors and constraints but must declare compatibility with the core contract version.
- Profiles must pass `LP-REQ-023` through `LP-REQ-035` where applicable, plus the core requirement set.
- A profile that cannot fit the service taxonomy should trigger a taxonomy review before adding a core branch.

## Safety and authority note

Targeting/engagement is modeled as an authorization-gated effectful action class with external policy/ROE decision and audit hooks. Linkport defines the contract, not the decision logic. Production use requires domain safety, legal, and operational assurance outside Linkport.

## Related notes

- [Production and cross-domain context](../../program/context/production-context.md)
- [Endpoint and service model](endpoint-service-model.md)
- [Service taxonomy](service-taxonomy.md)
- [Service descriptor](../contract/service-descriptor.md)
- [Authority and safety gate](../contract/authority-safety.md)
- [Production conformance profiles](../../conformance/production-conformance-profiles.md)
