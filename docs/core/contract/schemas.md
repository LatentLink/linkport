---
title: Contract Schemas
status: draft
tags: [linkport, contract, schemas]
---

# Contract Schemas

This note provides **language-neutral initial field definitions** for the main contract objects. Normative data schemas use **JSON Schema (Draft 2020-12)** under `schemas/` per [ADR-0002](../decisions/ADR-0002-schema-format-and-codegen.md). RPC/HTTP/transport schema formats (OpenAPI/Protobuf) belong to adapters/bindings, not the normative contract.

## Status

- Normative data schemas live under `schemas/` as JSON Schema 2020-12; Go types under `contract/` are generated/validated from them (ADR-0002). The pages below remain descriptive summaries.
- Core, service/authority/mode, and resource/time/link, trust/evidence, and audit schemas (`LP-REQ-001`–`LP-REQ-034` where applicable) are implemented, fixture-tested, and exercised by the conformance profiles.
- Duration fields in service descriptors and timebases use an explicit non-negative duration grammar (`ns`, `us`, `µs`, `ms`, `s`, `m`, `h` compounds) declared in the schemas; semantic validation matches it.
- Constraint/safety-envelope execution is exposed through `ports.ConstraintEvaluator` (`ConstraintRequest`/`ConstraintDecision`) and enforced at the command authority gate with `audit_constraint` evidence; descriptor/request constraint references remain opaque strings and Linkport does not decide policy, ROE, safety-envelope, or engagement logic.
- The `ConstraintRef`/`SafetyEnvelope` and `DomainProfileRef` rows are descriptive summaries: current normative schemas carry opaque `constraints_ref` strings and domain packs are contract-only Go packages under `domainprofiles/`; there is no standalone JSON Schema object for `ConstraintRef`, `SafetyEnvelope`, or `DomainProfileRef` in this schema set yet.

## Schema reference pages

| Section | Page |
|---|---|
| Version block; Capability and access manifest; Capability probe result; Profile declaration; Lifecycle and health; Error envelope; Event/telemetry envelope; Session state; Coordination message envelope; Simulation action/observation | [Core schema objects](schemas/core.md) |
| Service Capability Descriptor | [Service schema objects](schemas/services.md) |
| Action, operation, authorization, constraint, and mode envelopes | [Action, operation, and authorization envelopes](schemas/authority-modes.md) |
| ResourceBudget/LinkState/Timebase; TrustEvidence; AuditEvent; DomainProfileRef | [Resource, trust, audit, and domain-profile objects](schemas/resource-trust-audit.md) |
| Local-control guarantee contract (open); Versioning and compatibility policy (proposal) | [Schema protocol notes](schemas/protocol-notes.md) |

See [Local Adaptor Contract](local-adaptor-contract.md), [Requirements](../requirements/requirements.md), and [Conformance harness](../../conformance/conformance-harness.md).
