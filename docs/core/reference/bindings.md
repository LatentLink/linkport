---
title: Reference Bindings and Profile Packs
status: draft
tags: [linkport, reference, adapters, bindings, domain-profiles]
---

# Reference Bindings and Profile Packs

Lookup summary of Linkport's reference adapters, bindings, and domain profile packs. These are provider-neutral reference implementations; concrete vendor/transport mappings stay in adapters or downstream modules and never alter northbound contract semantics (`LP-REQ-018`).

## Inference and access-profile adapters

- **`adapters/driven/inference/opendeep`** — engine-neutral open/deep adapter implementing `ports.AgentBackend` and `ports.CapabilityProber`. A minimal `Engine.Generate` surface is required; logits, activations, KV/context inspection, and steering hooks are optional interfaces. Probing an unconfigured hook returns `Available:false` with a reason; direct hook calls return structured `DEEP_HOOK_UNAVAILABLE` capability errors. A fallback capability prober covers non-inference capabilities without allowing deep-hook claims to bypass the adapter boundary.
- **`adapters/driven/inference/closedshallow`** — closed/shallow adapter over a minimal `AgentAPI.Respond` surface (with an `EchoAgentAPI` reference). It never requires model, wrapper, or engine internals and always reports deep capability names unavailable, even if a fallback prober claims otherwise.

## Driving adapters

- **`adapters/driving/inproc`** — strict in-process northbound facade that validates all public driving ports are present and delegates through them without transport/serialization assumptions.
- **`adapters/driving/testdriver`** — maps the public driving ports to the conformance harness `Subject` port; conformance tests verify reference, open/deep, closed/shallow, and in-process paths.
- **`adapters/driving/p2p`** — transport/codec-injected P2P bridge mapping inbound peer frames to the local coordination inbox and inter-agent mediation only; outbound forwarding drains local-adaptor-owned coordination messages (`PumpOutbound`) or sends one egress-gated message at a time (`SendOutbound` with allow callback/resolved peer and sent/egress_denied/non_local outcome) to explicit single peers with no broadcast/wire-format/central-registry behavior; see [P2P integration](../../usage/p2p-integration.md).

## Generic driven bindings

Provider-neutral southbound bindings behind public ports, with no vendor/transport assumptions:

- **Observation (`adapters/driven/observation`)** — `ports.ServiceProvider` for read-only query/observe/stream operations (subscribe/event descriptor modes route through observe/stream); effectful interfaces fail explicitly as unsupported.
- **Action/effector + mission/logistics (`adapters/driven/action`)** — `ports.ServiceProvider` over an `Executor` outcome with in-memory long-running operation tracking, deadline-expiry transition, `CompleteOperation`, idempotent cancellation hooks, and bounded retention (`MaxOperations`, default 1024; terminal records are evicted first and in-flight overflow fails explicitly rather than dropping cancellable operations); policy/authority decisions remain external and idempotency-key deduplication remains executor-owned.
- **Policy/authority (`adapters/driven/policy`)** — `ports.AuthorityPort` forwarding requests to an external `Decider` and `ports.ConstraintEvaluator` forwarding constraint/safety-envelope checks to an external `ConstraintDecider`, preserving explicit structured decisions/errors and mapping transport failures to structured errors for endpoint fail-closed/lease handling; no policy/ROE/engagement/safety-envelope decision logic in Linkport.
- **Link/resource/clock (`adapters/driven/link`)** — `ports.ResourceLinkTimeProvider` with valid deterministic defaults and normalized/validated callbacks.
- **Trust/identity (`adapters/driven/trust`)** — `ports.TrustProvider` with normalized evidence/provenance and validation.
- **Audit sink (`adapters/driven/audit`)** — `ports.EventSink` with validation, deep-cloned retention before optional downstream forwarding (evidence retained even when forwarding fails), cloned `Events()` access, and bounded retention (`MaxEvents`, default 1024, oldest evicted).
- **Simulation/mock** — `adapters/driven/simulation.Environment` supports registered tools, actuators, and sensors; `adapters/driven/mock.Backend` is the shipped reference mock backend. Perturbation injection and a dedicated evaluator-only channel are not yet modeled as public APIs.

## Domain profile packs

All seven reference packs are contract-only Go packages under `domainprofiles/`; metadata values are illustrative reference-pack values, not operational thresholds. Shared descriptor templates live in `domainprofiles/descriptor_templates.go`; pack metadata/validation lives in `domainprofiles/pack.go` (`Pack`, `Constraint`, `MockService`, `Criterion`, `ValidatePack`, `FindDescriptor`, `FindMockService`).

- **Generic (`generic`)** — read-only observation service (`platform.generic.observe`), authorization-gated generic action (`platform.generic.action`), opaque constraint refs, deterministic mock scenarios, criteria, binding assumptions, and traceability (`LP-REQ-031`).
- **Air (`air`)** — drone/UAV telemetry (`air.uav.telemetry`) and authorization-gated waypoint action (`air.uav.waypoint`), geofence/safety-envelope/battery-thermal/authorization/link-loss/freshness constraint refs, mock scenarios, and safety/offline/telemetry/trust criteria.
- **Land (`land`)** — ground-robot telemetry (`land.robot.telemetry`) and authorization-gated mobility (`land.robot.mobility`) with geofence/operating-envelope/terrain-obstacle/link-loss/safety-fallback/authorization constraints, offline store-forward metadata, and safety criteria.
- **Sea (`sea`)** — maritime sonar observation (`sea.vessel.sonar`) and authorization-gated maneuver (`sea.vessel.maneuver`) with comms-denied/offline, stale-context, safety-envelope, long-horizon-authority, and authorization constraints plus identity/attestation criteria.
- **Space (`space`)** — satellite telemetry (`space.satellite.telemetry`) and authorization-gated payload command (`space.satellite.payload`) with contact-window/store-forward/power-thermal/command-authorization/audit constraints, offline delay metadata, provenance/replay, and attestation criteria.
- **Logistics (`logistics`)** — fleet inventory observation (`logistics.fleet.inventory`) and authorization-gated dispatch (`logistics.fleet.dispatch`) with cargo-budget/route-dispatch/degraded-comms/task-reallocation/authorization constraints and resource/link criteria.
- **Effects (`effects`)** — track observation (`effects.track.observe`) and authorization-gated effect request (`effects.action.request`) with opaque authorization/ROE/human-gate/risk/audit references, `lease_allowed=false`, visibility/audit criteria, and explicit disclaimers that no targeting, engagement, policy, or ROE decision logic is implemented.

Domain conformance lives in `conformance/profiles/domain` (`New`, `NewGeneric`, `NewAir`, `NewLand`, `NewSea`, `NewSpace`, `NewLogistics`, `NewEffects`) and runs through `harnessports.Subject` with profile names `domain-<profile_id>`. Profile runs end contained/degraded after the shared containment check; repeat runs require a fresh subject or explicit caller re-registration.

## Related notes

- [Access profiles](../architecture/access-profiles.md)
- [Endpoint and service model](../architecture/endpoint-service-model.md)
- [Domain profiles](../architecture/domain-profiles.md)
- [Service descriptor](../contract/service-descriptor.md)
- [Open contract items](../architecture/service-taxonomy.md)
