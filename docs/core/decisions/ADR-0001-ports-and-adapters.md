---
title: "ADR-0001: Ports and Adapters Architecture"
status: accepted
tags: [linkport, adr, architecture]
---

# ADR-0001: Ports and Adapters Architecture

- **Status:** Accepted
- **Date:** 2026-12-17
- **Deciders:** LatentLink
- **Related:** [ADR-0002](ADR-0002-schema-format-and-codegen.md), [ADR-0003](ADR-0003-entry-points-and-transport-boundaries.md), [ROADMAP.md](../../../ROADMAP.md), [TASKS.md](../../../TASKS.md), [Endpoint and service model](../architecture/endpoint-service-model.md), [Separation of responsibilities](../architecture/separation-of-responsibilities.md), [AGENTS.md](../../../AGENTS.md)

## Context

Linkport must remain modular, clean, and maintainable while spanning:

- a domain-neutral contract (descriptors, service classes, profiles, invariants, schemas);
- northbound service ports for coordination/control/evaluation callers;
- southbound provider bindings for models, sensors, actuators, mission/logistics, policy/authority, link/resource, trust, audit, simulation, and legacy/domain gateways;
- an independent conformance harness;
- domain profile packs (generic, air, land, sea, space, logistics, effects);
- explicit boundaries: P2P wire formats/transport out of scope; policy/ROE/engagement decisions external; DICE program simulation validation distinct from production assurance.

Alistair Cockburn’s Ports and Adapters (Hexagonal) architecture separates an application’s inside from the outside. Ports define purposeful conversations (APIs); adapters translate technology-specific signals to/from port APIs. Primary/driving adapters drive the application through primary ports; secondary/driven ports are called by the application to reach external entities. Multiple adapters can fit one port, including mocks and test harnesses, allowing isolated/headless testing.

## Decision

Use **Ports and Adapters** as Linkport’s architecture, implemented pragmatically in Go with domain-named packages and a strict dependency rule.

### Inside/outside

- **Shared vocabulary/validation:** `contract/` (types, descriptors, profiles, invariants, validation) and `schemas/` (normative JSON Schema 2020-12 data contracts per [ADR-0002](ADR-0002-schema-format-and-codegen.md)).
- **Ports:** root `ports/` package defines the public driving (northbound service) and driven (southbound provider) interfaces.
- **Inside:** `endpoint/` is the core Linkport application/hexagon (registry, lifecycle, dispatch, gates, audit/telemetry, failure mapping). Pure Go; no transport, vendor, model-runtime, or domain-profile imports.
- **Outside:** `adapters/` (driving/northbound and driven/southbound technology adapters), `conformance/` (separate hexagon with its own `conformance/harnessports/`), `domainprofiles/` (semantic/conformance packs), `testkit/` (test-only fakes/fixtures), `cmd/` (composition roots), `tools/archtest/` (dependency-rule enforcement).

### Ports

- **Driving/primary ports — northbound service ports (`ports/`):** interfaces through which external callers (coordination, local control, evaluation, other agents, tests) drive the endpoint:
  - lifecycle/registration/registry/probes;
  - inference/agent, observation/perception, action/effector, coordination/task, control/alignment, safety/authority, resource/link/time, trust/identity, audit/observability, simulation/evaluation.
- **Driven/secondary ports — southbound provider interfaces (`ports/`):** interfaces the endpoint core calls to reach technologies:
  - inference backend (open/deep, closed/shallow, mock);
  - observation provider;
  - action/effector executor;
  - policy/authority service;
  - link/resource/clock provider;
  - trust/identity provider;
  - audit/event sink;
  - simulation environment;
  - memory/context store where applicable.

### Adapters, conformance, profiles

- `adapters/driving/` adapts external callers to driving ports (in-process, transport/codec-injected P2P bridge, test driver; wire formats are binding details, not contract). `adapters/driving/testdriver/` implements the conformance subject/driver port by adapting public `ports/`. Concrete HTTP/gRPC transport adapters are deferred until selected (see [ADR-0003](ADR-0003-entry-points-and-transport-boundaries.md)).
- `adapters/driven/` implements driven ports for concrete providers (inference open/closed, sensors, actuators, policy, link, trust, audit, simulation). `adapters/driven/mock/` is the **shipped reference mock backend/adapter** (importable by conformance tests and `cmd`; not imported by core).
- `conformance/` is a **separate application/hexagon** with its own `conformance/harnessports/` (subject/test-driver port, report/evidence sink, clock/version inputs, schema validation hooks). It drives an adaptor-under-test through `ports/`, and must not import `endpoint/` internals. Conformance production code may import contract-only `domainprofiles/` pack packages (the domain profile path is the primary consumer); `domainprofiles/` must not import `conformance/` (avoiding cycles).
- `domainprofiles/` contains descriptor/constraint/fixture/conformance profile packs; it imports `contract/` only and extends descriptors/tests, never forks core behavior.
- `testkit/` contains **test-only** in-memory fakes/fixtures/assertions implementing public ports; core/ports/contract must not import it. Core conformance tests require no live models or network.

### Go package layout

```text
cmd/
  linkport-conformance/      # reference conformance CLI
  linkport-simulation-demo/  # finite deterministic local simulation demo
contract/                    # public contract model, validation, schema helpers
  schema/                    # generated/validated helpers from schemas; may import one vetted JSON Schema validator
ports/                       # public driving + driven interfaces
endpoint/                    # core hexagon: registry, lifecycle, dispatch, gates, resource/time, audit, failure
adapters/
  driving/                   # inproc, p2p bridge (injected transport/codec), testdriver; HTTP/gRPC deferred
  driven/                    # inference/{opendeep,closedshallow}, observation, action, policy, link, trust, audit, simulation, mock
conformance/
  harnessports/              # conformance hexagon ports: subject/driver, report/evidence, clock/schema
  runner/, profiles/{core,production,domain}/, report/
domainprofiles/              # generic, air, land, sea, space, logistics, effects (imports contract only)
schemas/                     # language-neutral normative JSON Schema 2020-12 data contracts
testkit/                     # test-only fakes/fixtures
tools/archtest/              # dependency-rule architecture test
docs/                        # independent documentation areas (core, conformance, usage, program, planning) + shared assets
```

Avoid `pkg/` and deep `internal/` hierarchy layers; keep domain-named packages and interfaces at the public boundary.

### Port and error conventions

- Effectful and long-running port methods accept `context.Context` and honor deadline/cancellation (`LP-REQ-024`/`LP-REQ-028`).
- Ports return structured contract errors (mapped to the contract error envelope) or explicit result types where richer evidence is required.
- Ports document concurrency/idempotency expectations; idempotency keys are part of command semantics.
- Port contracts carry version/compatibility expectations; incompatible versions fail explicitly (`LP-REQ-033`).
- Interfaces are discovered where practical, but this repo uses a public `ports/` package because multiple external implementers and an independent conformance hexagon must agree without importing each other. This is a deliberate deviation from the usual consumer-local interface rule.

### Deliberate deviations from Cockburn

1. **Conformance harness is a separate hexagon**, not merely a test adapter inside the endpoint. This is required by `LP-REQ-020` (independent artifact, usable against multiple implementations).
2. **Public `ports/` package** rather than consumer-local interfaces, for multi-implementer/vendor interoperability and independent conformance.
3. **`contract/` is shared vocabulary/validation**, not an adapter; `ports/` are the port definitions; `endpoint/` is the application inside.

## Dependency rules

1. **`contract/`** imports only the standard library and its own helpers. `contract/schema/` may import **one** vetted pure-Go JSON Schema validator recorded in ADR-0002. `contract/schema/` holds generated schema-bound Go types and the offline schema loader; the deterministic generator lives in `tools/schemagen/` (standard library only) and drift is checked by `task gen:check` (ADR-0002). No adapter, transport, RPC, vendor, model-runtime, or domain-profile imports.
2. **`ports/`** imports `contract/` only; defines public driving and driven interfaces; imports no implementations or adapters.
3. **`endpoint/`** imports `contract/` and `ports/` only. It must not import `adapters/`, `conformance/`, `domainprofiles/`, `testkit/`, transports, vendor SDKs, or model runtimes.
4. **`adapters/driving/`** imports `ports/` and `contract/` plus optional transport libraries. `testdriver` may also import `conformance/harnessports/` to implement the subject/driver port. The P2P bridge uses injected transport/codec interfaces and stays transport-agnostic; concrete HTTP/gRPC transport adapters are deferred until selected ([ADR-0003](ADR-0003-entry-points-and-transport-boundaries.md)).
5. **`adapters/driven/`** imports `ports/` and `contract/` plus vendor/protocol libraries; implements southbound ports. `adapters/driven/mock/` is the shipped reference mock backend.
6. **`conformance/` library** imports `contract/` (including `contract/schema`), `ports/`, `conformance/harnessports/`, conformance-local packages, and contract-only `domainprofiles/` pack packages; never `endpoint/` internals or adapters in production files. `conformance/harnessports/` imports `contract/` only. Conformance **test files** and `cmd/*` may import `testkit/`, reference mock adapters, reference adapters under `adapters/driven/*` and `adapters/driving/{inproc,testdriver}` (depguard and `tools/archtest` enumerate the sanctioned packages), and the reference endpoint implementation for subject-wiring tests (R11 decision: wiring tests live under `conformance/`). `conformance/profiles/domain/` is the primary domain pack consumer.
7. **`domainprofiles/`** imports `contract/` only; no `conformance/`, `endpoint/`, adapter, or vendor imports.
8. **`testkit/`** may implement public ports and import `contract/`/`ports/`; production `contract/`, `ports/`, `endpoint/` files must not import `testkit/` (architecture defect). Strict-package `_test.go` files (`contract`, `contract/schema`, `ports`, `endpoint`, `domainprofiles`, `testkit`, `conformance/harnessports`) may import `testkit/` under scoped depguard `<pkg>-tests` rules; tests must use an external `<pkg>_test` package where importing `testkit` would create an import cycle. Only tests and `cmd/*` wire it.
9. **`cmd/*`** is composition-root only: explicit wiring/configuration, no business logic. `cmd/linkport-conformance` is the reference conformance CLI and `cmd/linkport-simulation-demo` is a finite local simulation demo; `cmd/linkport-endpoint` is deferred/removed until a concrete driving transport or local interaction use case exists, not a full runtime wrapper/control-plane daemon ([ADR-0003](ADR-0003-entry-points-and-transport-boundaries.md)).
10. **`schemas/`** is language-neutral JSON Schema 2020-12; no OpenAPI/Protobuf/transport/RPC definitions. It does not depend on Go implementation packages.
11. **`tools/archtest/`** enforces these rules via `go list -deps -json ./...` import allowlists (implemented in M0.8; `task archtest`); depguard in `.golangci.yml` enforces package-level rules. CI runs both.
12. Cross-boundary imports that violate these rules are architecture defects unless an ADR explicitly changes them.

## Consequences

### Positive

- Core contract/runtime stays independent of Ollama/llama.cpp, transports, vendor SDKs, and domain-specific logic.
- Adapters, domain profiles, and conformance harness can evolve/replace independently.
- Mocks/test drivers allow isolated testing without live models or network.
- Northbound semantics remain stable across open/closed models and cross-domain bindings.
- Domain-specific profiles cannot silently fork core behavior.
- Matches the separate-artifact requirement between runtime and conformance harness.
- Dependency-rule test + CI prevents architecture erosion.

### Negative / risks

- More explicit interfaces and composition wiring than a monolithic package.
- Risk of port explosion; keep ports purposeful and small, aligned to service classes/use cases.
- Risk of adapter leakage if core imports convenience types from adapters; enforced by `tools/archtest`.
- Risk of duplicated models between JSON Schema and Go types; ADR-0002 codegen/drift check addresses.
- Conformance needs its own ports/driver direction; cycle risk documented in rules 6–7.

## Implementation phases

1. **M0:** skeleton packages, ADR-0002 schema baseline, core runtime/ports, reference mock backend + testkit, conformance runner + mutant, telemetry/ground-truth/sim I/O, open/closed profile paths, dependency test + CI.
2. **M1:** service descriptor/interface semantics, authority/safety gate, mode/resource/trust/audit contracts.
3. **M2:** domain profile packs and domain conformance.
4. **M3:** production conformance profiles and DICE property preservation.
5. **M4:** reference driving/driven bindings.
6. **M5:** production hardening.
7. **M6:** validation with separate DICE vs production reports.

## Alternatives considered

- **Layered Clean Architecture folders (`service/`, `repository/`, `controller/`)**: rejected; duplicates concepts, encourages Java-style layers in Go, fights Go package simplicity, and conflicts with domain-named packages.
- **Monolithic runtime**: rejected; couples transport/vendor/domain logic into contract/core and breaks plug-and-play/conformance independence.
- **Plugin-only architecture**: rejected as sole model; plugins are adapters, but explicit port contracts, mocks, and conformance still needed.
- **Single shared conformance/runtime binary**: rejected; conformance harness must remain an independent artifact and test external implementations.
- **`adaptor/` vs `adapters/` naming**: rejected due to near-homograph; core uses `endpoint/` and public boundary uses `ports/`.

## Compliance

- No production core import may violate the dependency rules in `AGENTS.md` or `tools/archtest/`.
- ADRs record any new boundary/port that cannot be expressed through existing service classes.
- `ROADMAP.md` tracks milestone gates; `TASKS.md` tracks active work; `docs/conformance/evidence.md` records evidence.
