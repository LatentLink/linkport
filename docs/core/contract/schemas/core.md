---
title: Core Schema Objects
status: draft
tags: [linkport, contract, schemas, core]
---

# Core Schema Objects

Descriptive summaries of core contract objects; see [Contract schemas](../schemas.md) for schema status and the full subpage index.

## Version block

Every contract object carries a version block.

| Field | Meaning |
|---|---|
| `schema_version` | Version of the object schema |
| `contract_version` | Version of the Local Adaptor Contract |
| `manifest_version` | Version of the capability/access manifest (where applicable) |

## Capability and access manifest

| Field | Meaning |
|---|---|
| `adaptor_id` | Stable identifier for the adaptor instance |
| `agent_id` | Identifier of the wrapped agent |
| `agent_class` | Agent/model family or description |
| `version` | Agent/model or wrapper version |
| `modalities` | Supported input/output modalities |
| `access_profile` | `open_deep`, `closed_shallow`, or `mock_simulated` |
| `capabilities` | Declared capabilities, each with name, hook kind, and availability claim |
| `tools` | Tool/action capabilities exposed |
| `simulation_io` | Abstract sensor/actuator/simulation I/O support |
| `memory_context_ops` | Supported memory/context operations |
| `control_hooks` | Control/intervention hooks exposed |
| `supported_modes` | `simulation`, `rehearsal`, `shadow`, `live`; mode is also carried by descriptors, commands, sessions, and audit events |
| `limitations` | Declared unsupported operations and known limits |
| `contract_version`, `manifest_version` | Version block |

## Capability probe result

| Field | Meaning |
|---|---|
| `capability` | Capability name being probed |
| `available` | Boolean runtime availability |
| `reason` | Why unavailable, if applicable |
| `checked_at` | Time of probe |
| `environment` | Runtime/environment identifier |
| `evidence` | Optional probe evidence or diagnostic code |

## Profile declaration

| Field | Meaning |
|---|---|
| `profile_id` | Profile identifier |
| `kind` | `open_deep`, `closed_shallow`, or `mock_simulated` |
| `required_access` | Access required to operate the profile |
| `optional_features` | Features that may be available |
| `unsupported` | Explicitly unsupported features |

## Lifecycle and health

| Field | Meaning |
|---|---|
| `state` | lifecycle state (`registered`, `starting`, `running`, `degraded`, `stopping`, `stopped`, `failed`) |
| `reason` | Reason for state, especially degraded/failed |
| `since` | Time state was entered |
| `health` | Health summary or reference to health check result |

## Error envelope

| Field | Meaning |
|---|---|
| `error_id` | Unique error event identifier |
| `code` | Stable machine-readable code |
| `category` | `capability_unavailable`, `not_supported`, `timeout`, `malformed_input`, `degraded`, `backend_error`, `authorization_unknown`, or other declared category |
| `message` | Human-readable message |
| `capability` | Capability/interface involved, if any |
| `retryable` | Whether retry may help |
| `details` | Structured details |
| `timestamp` | Time of error |

## Event / telemetry envelope

| Field | Meaning |
|---|---|
| `event_id` | Unique event identifier |
| `timestamp` | Event time |
| `event_type` | Event type (interaction, session/role, control action, failure, conflict, configuration, etc.) |
| `agent_id`, `adaptor_id` | Attribution |
| `session_id` | Session identifier where applicable |
| `service_id`, `correlation_id`, `operation_id`, `timebase` | Optional service/correlation/operation references and explicit timebase for audit/trace events |
| `mode` | `simulation`, `rehearsal`, `shadow`, or `live` |
| `severity` | Severity/level |
| `visibility` | `agent` or `evaluator` — preserves ground-truth separation |
| `payload` | Event-specific data |
| `provenance` | Source/version/context metadata |
| `schema_version`, `contract_version` | Version block |

## Session state (initial)

| Field | Meaning |
|---|---|
| `session_id`, `endpoint_id`, `agent_id` | Identity |
| `mode` | Current mode: `simulation`, `rehearsal`, `shadow`, or `live` |
| `role_state_ref`, `context_ref`, `memory_ref` | References to per-agent role/context/memory state |
| `started_at`, `updated_at` | Timebase/timestamps |
| `visibility`, `provenance`, `contract_version` | Visibility, provenance, version block |

Mode is also carried by service descriptors, commands, and audit events; core objects that lack a mode field refer to the session/descriptor mode.

## Coordination message envelope (initial)

| Field | Meaning |
|---|---|
| `message_id` | Unique message identifier |
| `message_type` | `task`, `capability`, `shared_plan`, `context`, `evidence`, or other declared type |
| `from_adaptor` | Sending adaptor/agent |
| `to_scope` | Recipient/scope or local broadcast policy |
| `task_id` | Task reference where applicable |
| `payload` | Message-specific content |
| `provenance` | Source/confidence/version metadata |
| `visibility` | Agent-visible or evaluator-only |
| `schema_version`, `contract_version` | Version block |

## Simulation action/observation (initial)

| Field | Meaning |
|---|---|
| `action_id` | Unique action identifier |
| `tool` or `actuator` | Environment-defined action name |
| `arguments` | Environment-defined action arguments |
| `observation` | Environment-defined observation |
| `provenance` | Source/version metadata |
| `visibility` | Agent-visible or evaluator-only |
