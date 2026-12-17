---
title: Resource, Trust, Audit, and Domain-Profile Objects
status: draft
tags: [linkport, contract, schemas, resource, trust, audit]
---

# Resource, Trust, Audit, and Domain-Profile Objects

Descriptive summaries of resource/time/link, trust, audit, and domain-profile reference objects; see [Contract schemas](../schemas.md) for schema status and the full subpage index.

## Resource, trust, audit, and domain-profile objects

| Object | Key fields |
|---|---|
| `ResourceBudget` / `LinkState` / `Timebase` | `resource_id`, `kind`, `budget`, `usage`, `unit`, `priority`, `updated_at`; `link_state` (`connected`, `intermittent`, `degraded`, `partitioned`, `offline`), `contact_window_ref`, `store_forward`, `offline_capable`, `updated_at`; `timebase_id`, `monotonic`, `timestamp`, `freshness`, `validity_window` |
| `TrustEvidence` | `evidence_id`, `identity_ref`, `attestation_ref`, `credential_status`, `revocation_ref`, `quarantined`, `provenance` (with confidence) |
| `AuditEvent` | `audit_id`, `event_type`, `actor`, `endpoint_id`, `service_id`, `correlation_id`, `operation_id`, `mode`, `visibility`, `provenance`, `timebase`, `timestamp`, `outcome`, `evidence` |
| `DomainProfileRef` | `profile_id`, `version`, `core_contract_version`, `capability/semantic extensions`, `conformance_profile_ref` |
