---
title: Access Profiles
status: draft
tags: [linkport, architecture, access]
---

# Access Profiles

Linkport does not assume every agent exposes the same depth of access. The contract defines profiles so capabilities can be declared and tested honestly.

Access profiles apply **per service port**, not only per endpoint. A production endpoint may expose mixed profiles, for example an open/deep model service alongside closed/shallow sensor and actuator services. See [Service descriptor](../contract/service-descriptor.md) and [Domain profiles](domain-profiles.md).

## Profiles

| Profile | Meaning | Examples |
|---|---|---|
| **Open / deep** | Deeper model/runtime hooks may be available: logits, activations, KV/context, steering hooks | Local open-weight runtime, patched engine, custom wrapper |
| **Closed / shallow** | Standard agentic API only; no deep internal-state requirement | Vendor API, TA3-provided opaque agent, framework-mediated agent |
| **Mock / simulated** | Test-double implementation for development and conformance | Reference agent/backend, fault-injection stubs |

## Southbound capability matrix

What an adaptor may request from an agent/wrapper/engine is declared through its access profile. This is a declaration of allowed access, not a requirement that every backend support everything.

| Capability | Open / deep profile | Closed / shallow profile |
|---|---|---|
| Token generation / streaming | Available | Available via standard agentic API |
| Tool calls / actions | Per interface | Per exposed framework |
| Logits / token probabilities | May be available | Limited or unavailable |
| Hidden states / activations | May be available | Not available (`Q69`) |
| KV/context inspection or steering hooks | May be available | Not available |
| Memory/context read/write | Adaptor-mediated or engine-mediated | Limited to framework-provided memory/context |
| Role/session state | Exposed by adaptor/engine | Limited to framework-visible state |
| Uncertainty / semantic entropy | Direct tokens or multi-query UQ | Proxy/UQ via multiple queries |
| Backend telemetry | Engine/wrapper metrics | Framework/API-visible events |

**Caveat (§11 slide 13):** current role/activation steering methods assume simple single-request prompts rather than multi-turn tasks requiring continuous control. Open/deep availability of hooks does not imply long-horizon control is solved.

## Reference adapters

Reference implementations cover engine-neutral open/deep hooks, closed/shallow agent APIs, strict in-process driving, conformance testdriver, and the transport/codec-injected P2P bridge. Their detailed surfaces and limits live in [Reference bindings and profile packs](../reference/bindings.md).

## Rules

- Capabilities declared in the manifest must be probeable at runtime (`LP-REQ-003`).
- The closed/shallow profile must not require access to model internals (`LP-REQ-002`).
- Unsupported operations must fail explicitly or be declared unavailable; they must not silently degrade into misleading behaviour.
- The same northbound contract semantics apply across profiles; only declared capability availability may differ.
- External TA3-provided agents are wrapped through their exposed interface without assuming access to their model, runtime wrapper, or engine (`LP-REQ-019`).

## Related requirements

`LP-REQ-001`, `LP-REQ-002`, `LP-REQ-003`, `LP-REQ-014`, `LP-REQ-018`, `LP-REQ-019` in [Requirements](../requirements/requirements.md).

See [Conformance profiles and tests](../../conformance/profiles-and-tests.md) and [Capability and access](../contract/capability-and-access.md).
