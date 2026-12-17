# Schemas

Normative **JSON Schema (Draft 2020-12)** data contracts for Linkport, corresponding to [docs/core/contract/schemas.md](../docs/core/contract/schemas.md), [service descriptor](../docs/core/contract/service-descriptor.md), and [ADR-0002](../docs/core/decisions/ADR-0002-schema-format-and-codegen.md).

## Rules

- `schemas/` is the normative data-schema layer; Go types under `contract/` are generated/validated from it (see ADR-0002).
- **OpenAPI and Protobuf are not normative contract schemas.** RPC/HTTP/wire bindings, if needed, belong under `adapters/driving/*` or separate binding packages.
- No transport, vendor, model-runtime, or domain-specific wire format belongs here. P2P wire formats are out of scope (`LP-CON-005`).
- Schema `$id`/`$ref` resolution is offline; tests and CI must not fetch schemas from the network.

## Layout

```text
schemas/
  <object>.schema.json                    # normative JSON Schema 2020-12 document
  fixtures/<object>/valid/*.json          # fixtures that must validate
  fixtures/<object>/invalid/*.json        # fixtures that must be rejected
```

Every schema declares `$schema` for Draft 2020-12 and a stable `$id` under `https://latentlink.github.io/linkport/schemas/`. Fixtures are language-neutral so the conformance harness and external implementations can reuse them.

The generator writes generated files under `contract/schema/`: `types_gen.go` (schema-bound Go types) and `schemas_gen.go` (offline schema bundle). The validator and fixture tests live in `contract/schema/validate.go` and `contract/schema/validate_test.go`.

## Commands

```bash
task gen                         # go generate ./... (runs in-repo tools/schemagen)
task gen:check                   # snapshot contract/ + schemas/, regenerate, fail on drift
go test ./contract/schema/...    # validate all valid/invalid fixtures (M0.1+)
task check                       # full local gate, includes gen:check
```

`task gen:check` (`tools/check_generated.py`) hashes every file under `contract/` and `schemas/`, runs `go generate ./...`, and fails if any file was added, removed, or changed. The generator at `tools/schemagen/` is deterministic: sorted inputs, no timestamps/random identifiers, formatting-clean output with the standard `// Code generated ... DO NOT EDIT.` header.

Workflow: edit `schemas/` → `task gen` → `go test ./contract/schema/...` → `task check`.

## Validator

- `github.com/santhosh-tekuri/jsonschema/v6 v6.0.3` (Apache-2.0) is selected in ADR-0002.
- Only `contract/schema/` may import it (enforced by `.golangci.yml` depguard).
- It is pinned in `go.mod`/`go.sum` in M0.1 when validation code first imports it.

## Status

M0.0 confirmed the schema format, validator, deterministic generator, and drift-check commands. M0.1 provides the initial core schemas, valid/invalid fixtures, generated Go types, offline schema loader/validator, and schema tests. M1.1 adds Service Capability Descriptor and service-interface/command/cancel/long-running operation schemas with fixtures. M1.2 adds authorization request/decision and mode transition schemas with fixtures. M1.3 adds resource budget, link state, timebase, trust evidence, and structured audit event schemas with fixtures plus optional audit correlation/timebase fields on the event envelope.
