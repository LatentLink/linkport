---
title: Action, Operation, and Authorization Envelopes
status: draft
tags: [linkport, contract, schemas, authority, modes]
---

# Action, Operation, and Authorization Envelopes

Descriptive summaries of command, operation, authorization, constraint, and mode envelopes; see [Contract schemas](../schemas.md) for schema status and the full subpage index.

## Action, operation, and authorization envelopes

| Object | Key fields |
|---|---|
| `CommandRequest` | `command_id`, `service_id`, `mode`, `correlation_id`, `deadline`, `idempotency_key`, `preconditions_ref`, `postconditions_ref`, `constraints_ref`, `authorization_ref`, `arguments`, `contract_version` |
| `CommandResult` | `command_id`, `operation_id`, `correlation_id`, `status` (`accepted`, `running`, `succeeded`, `failed`, `cancelled`, `refused`), `completion_evidence`, `provenance`, `error`, `timestamp` |
| `CancelRequest` | `cancel_id`, `operation_id`, `service_id`, `correlation_id`, `reason`, `mode`, `contract_version` |
| `LongRunningOperation` | `operation_id`, `service_id`, `status`, `progress`, `cancellation_allowed`, `deadline`, `terminal_result`, `fallback`, `audit_ref` |
| `AuthorizationRequest` / `Decision` | `authorization_id`, `subject`, `service_id`, `action_class`, `scope`, `constraints_ref`, `mode`, `decision` (`granted`, `denied`, `expired`, `unknown`), `policy_ref`, `validity`, `reason`, `correlation_id` |
| `ConstraintRef` / `SafetyEnvelope` | `constraint_id`, `policy_ref` (opaque), `bounds`, `geofence`/operation envelope refs, `human_override` capability, `abort` capability |
| `ModeTransition` | `from_mode`, `to_mode`, `authorization_ref`, `reason`, `timestamp`, `audit_ref` |
