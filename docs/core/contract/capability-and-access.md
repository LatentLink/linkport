---
title: Capability and Access
status: draft
tags: [linkport, contract, capability]
---

# Capability and Access

## Purpose

Every local adaptor declares what it is and what it can do before other layers depend on it. Declarations must be machine-readable and comparable with runtime probe results.

For production/cross-domain endpoints, the manifest generalizes to a **Service Capability Descriptor per service port** (see [Service descriptor](service-descriptor.md)). Access profiles apply per service: one endpoint may expose an open/deep inference service and a shallow/restricted sensor or actuator service.

## Capability and access manifest

A manifest identifies:

- agent/model identity and version;
- supported modalities;
- tool and simulation I/O support;
- memory/context operations;
- control hooks;
- access class/profile (open/deep, closed/shallow, mock/simulated);
- declared limitations and unsupported operations;
- contract and manifest versions.

## Capability probes

When a capability is declared, the adaptor exposes a probe whose result reports whether that capability is available in the current runtime and environment. The conformance harness compares manifest claims with probe results and reports mismatches.

## Access rules

- The closed/shallow profile never requires access to model internals (`Q69`).
- Closed-model access is limited to standard agentic-framework capabilities, not deep internal states (`Q69`).
- Open/deep features such as logits, activations, KV/context, or steering hooks are optional and must be declared; they are not assumed.
- Capability declarations are not trust assertions. A peer claiming a capability or identity is not thereby trusted; trust/containment policy is owned outside this contract.

## Requirements

- `LP-REQ-001` — machine-readable capability and access manifest on registration.
- `LP-REQ-002` — open/deep and closed/shallow profiles; shallow profile does not require internals.
- `LP-REQ-003` — capability probe reports runtime availability; harness reports mismatches.
- `LP-REQ-014` — profile-specific conformance criteria.

See [Access profiles](../architecture/access-profiles.md), [Profiles and tests](../../conformance/profiles-and-tests.md), and [Requirements](../requirements/requirements.md).
