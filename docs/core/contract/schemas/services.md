---
title: Service Schema Objects
status: draft
tags: [linkport, contract, schemas, services]
---

# Service Schema Objects

Descriptive summary of the Service Capability Descriptor; see [Contract schemas](../schemas.md) for schema status and the full subpage index.

## Service Capability Descriptor

Production/domain extension: every service port has a descriptor. Field-level detail is in [Service descriptor](../service-descriptor.md).

| Field group | Meaning |
|---|---|
| `service_id`, `endpoint_id`, `service_class`, `domain_profile` | Service identity and class |
| `schema_version`, `service_version`, `contract_version` | Version block (plus `compatibility` min/max) |
| `access_profile` | `open_deep`, `closed_shallow`, or `mock_simulated` |
| `conformance_profile` | Declared core/domain/production conformance profile |
| `interfaces` / `modes` | Supported query, observe, command, long-running, stream, event modes and schema refs |
| `semantics` | Preconditions, postconditions, effects, completion evidence |
| `constraints`, `authority` | Constraint refs, ROE/policy refs, authorization requirement/scope, human override capability |
| `effect` | `effect_class`/`risk_class`, reversibility, idempotency, side effects |
| `timing`, `resources`, `link` | Deadlines, latency, freshness, timebase; resource budgets; link dependence |
| `failure` | Failure modes, degraded mode, fallback/safe behavior, abort behavior |
| `telemetry`, `trust` | Events/provenance/visibility; identity/attestation evidence requirements |
| `supported_modes` | `simulation`, `rehearsal`, `shadow`, `live` |
| `limitations` | Unsupported operations and known limits |
