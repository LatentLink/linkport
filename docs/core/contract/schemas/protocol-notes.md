---
title: Schema Protocol Notes
status: draft
tags: [linkport, contract, schemas, versioning, guarantee]
---

# Schema Protocol Notes

Open contract items and versioning policy; see [Contract schemas](../schemas.md) for schema status and the full subpage index.

## Local-control guarantee contract (open)

The guarantee contract schema remains open. The current Go plug carries generic `contract.ControlMessage` values (`message_id`, `kind`, `payload`, `provenance`); no typed guarantee-contract schema or validator is implemented yet. Initial required categories are:

- controller/adaptor identity and contract version;
- the coordination expectations/invariance properties it responds to;
- the guarantees it provides;
- assumptions and failure modes under which guarantees hold;
- intervention/fallback behavior and validity window.

## Versioning and compatibility policy (proposal)

- Contract versions follow semantic versioning; breaking changes require a major version.
- Additive fields are backward-compatible within a major version.
- Capability and manifest versions are negotiated or checked at registration.
- Unsupported capabilities fail explicitly with structured errors.
- Deprecations are declared before removal.
- Conformance harness results record contract/schema versions used.
