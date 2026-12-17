---
title: "ADR-0002: Schema Format, Codegen, and Validation"
status: accepted
tags: [linkport, adr, schemas]
---

# ADR-0002: Schema Format, Codegen, and Validation

- **Status:** Accepted
- **Date:** 2026-12-17
- **Confirmed:** 2026-12-17 (M0.0 `m0-schema-adr`)
- **Deciders:** LatentLink
- **Related:** [ADR-0001](ADR-0001-ports-and-adapters.md), [ROADMAP.md](../../../ROADMAP.md), [TASKS.md](../../../TASKS.md), [Contract schemas](../contract/schemas.md), [schemas/README.md](../../../schemas/README.md)

## Context

Linkport requires language-neutral normative schemas and Go implementation types without letting transport/RPC formats or vendor assumptions leak into the contract. The audit identified an unowned choice: schema format, code generation, runtime validation, and drift detection must be explicit before M0 implementation begins.

## Decision

### Normative schema format and layout

- Use **JSON Schema (Draft 2020-12)** under `schemas/` for normative data contracts (manifest, service descriptor, profile declaration, lifecycle/health, error, event/telemetry, session, coordination message, command/operation/authorization, resource/time/link, trust/audit, domain profile references, version block).
- Name schema files `schemas/<object>.schema.json`. Every document declares the 2020-12 `$schema` dialect and a stable `$id` identifier.
- Place valid/invalid fixtures under `schemas/fixtures/<object>/valid/*.json` and `schemas/fixtures/<object>/invalid/*.json` so they are language-neutral and shared across implementations and the conformance harness.
- **Do not use OpenAPI or Protobuf in `schemas/`.** Those are RPC/HTTP/transport binding artefacts and belong under `adapters/driving/*` or separate binding packages if/when chosen. The core contract remains transport-agnostic (`LP-CON-005`).
- Schemas are the normative definition; Go types are implementation/reference artefacts generated or validated from them.
- `$id`/`$ref` resolution is **offline**: the validator loader resolves documents from the local schema set or generated embedded bundle. Tests and CI must not perform network fetches.

### Deterministic generator and generated code

- Use an in-repo Go generator at `tools/schemagen/`, implemented with the standard library only (no third-party code-generation framework).
- Invoke it with a `//go:generate` directive in `contract/schema` so `go generate ./...` (Taskfile target `task gen`) regenerates all derived Go files.
- The generator must be deterministic: read `schemas/**/*.schema.json` in sorted order, emit no timestamps or random identifiers, and produce formatting-clean Go (`go/format` or gofmt-equivalent) with the standard `// Code generated ... DO NOT EDIT.` header.
- Generated outputs under `contract/schema/` include schema-bound Go types (`types_gen.go`) and a generated offline schema bundle (`schemas_gen.go`); the hand-written validator/loader lives in `contract/schema/validate.go`.
- Semantic validation that cannot be expressed in JSON Schema (cross-field invariants, profile compatibility, version negotiation rules, mode/authority gate rules) is implemented in `contract/` and tested against fixtures.

### Validator and validation commands

- Selected validator: **`github.com/santhosh-tekuri/jsonschema/v6 v6.0.3`** (Apache-2.0). Pin it in `go.mod`/`go.sum` in M0.1 when validation code first imports it; do not add an unused dependency earlier.
- `contract/schema/` is the only contract package allowed to import this validator; `.golangci.yml` depguard enforces this. `contract/` semantic validators use `contract/schema` plus the standard library.
- Schema validation runs with `go test ./contract/schema/...` once M0.1 adds fixtures/tests; it validates every valid fixture and rejects every invalid fixture. Core contract tests require no network access; validator dependencies are compile/runtime local only.

### Drift detection and commands

- `task gen` — runs `go generate ./...`, invoking `tools/schemagen` to regenerate `contract/schema/` from `schemas/`.
- `task gen:check` — runs `python3 tools/check_generated.py`, which snapshots SHA-256 hashes of `contract/` and `schemas/`, runs `go generate ./...`, and fails if any file is added, removed, or changed. CI runs `task gen:check`; `task check` includes it.
- Expected workflow: edit `schemas/` → `task gen` → `go test ./contract/schema/...` → `task check`.
- `schemas/README.md` documents these exact commands and layout conventions.

### Report formats

Conformance report output uses **JSON as the machine-readable source** and **Markdown as the human-readable rendering** derived from it. Reports carry contract/schema/profile versions and evidence references.

### Changes to ADR-0001 dependency rule

ADR-0001 rule 1 is amended: `contract` may import the standard library, its own helpers, and `contract/schema`; `contract/schema` may import **one** vetted pure-Go JSON Schema validator. No transport, RPC, vendor, model-runtime, adapter, or domain-profile dependencies are allowed.

## Consequences

### Positive

- Normative schemas are language-neutral and transport-agnostic.
- Codegen/drift checks prevent Go types and schemas from diverging.
- Runtime validation and semantic invariants have clear owners.
- OpenAPI/Protobuf binding choices remain outside the contract where they belong.

### Negative / risks

- Adds one vetted validation dependency under `contract/schema`.
- JSON Schema cannot express all invariants; semantic validation must be tested carefully.
- Codegen introduces a build step/CI drift gate.
- Schema evolution needs versioning/deprecation discipline (`LP-REQ-033`).

## Implementation tasks

- **M0.0** (`TASKS.md: m0-schema-adr`, confirmed): ADR confirmed, generator/drift-check/validation commands finalized, `schemas/README.md` updated; validator pin remains scheduled for M0.1 when validation code lands.
- **M0.1** (`TASKS.md: m0-schema-baseline`): implement initial JSON Schema files and valid/invalid fixtures.
- **M0.2** (`TASKS.md: m0-contract-model`): implement contract types/semantic validation bound to schemas.

## Alternatives considered

- **Hand-written Go structs only**: rejected; no language-neutral normative contract and drift is unmeasured.
- **Protobuf/OpenAPI as normative contract**: rejected; pulls RPC/HTTP/transport assumptions into the core and conflicts with transport-agnostic contract.
- **No runtime schema validation**: rejected; conformance harness needs machine-checkable validation and fixtures.
