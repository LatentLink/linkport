---
title: Troubleshooting
status: draft
tags: [linkport, usage, troubleshooting, errors]
---

# Troubleshooting

Common failures when wiring or running Linkport, keyed by the structured error code (or CLI exit status). Contract error envelopes include `code`, `category`, `message`, `retryable`, and optional `details`/`capability`.

## Endpoint lifecycle and service setup

| Symptom / code | Cause | Fix |
|---|---|---|
| `NOT_REGISTERED` | Calling interaction, probe, service, or command methods before `Register` (or after `Deregister`) | Call `ep.Register(ctx, manifest)` before other operations |
| `INVALID_LIFECYCLE_STATE` | Calling an operation that requires running/degraded state before `Start`, or after `Stop` | Call `ep.Start(ctx)`; check `Health` if unsure |
| `INVALID_SERVICE_DESCRIPTOR` | Descriptor missing required fields, or effectful descriptor missing effect/authority/semantics/timing metadata | Satisfy `contract.ValidateServiceDescriptor`; see [Service descriptor](../core/contract/service-descriptor.md) |
| `UNSUPPORTED_SERVICE_VERSION` | Descriptor contract version or compatibility range incompatible with endpoint required version | Align `contract_version` and `compatibility` bounds with endpoint `RequiredContractVersion` |
| `UNDECLARED_CAPABILITY` | Probing a capability not declared in the manifest | Declare only truthful manifest capabilities, or fix the probe name |
| `CAPABILITY_PROBE_UNAVAILABLE` | No `CapabilityProber` configured on the endpoint | Wire a `ports.CapabilityProber` (provider adapter or mock) |
| `UNSUPPORTED_OBSERVATION_INTERFACE` | Calling an observation provider interface it was not configured for | Configure `Query`, `Observe`, and/or `Stream` callbacks appropriate to the descriptor |
| `UNSUPPORTED_INTERFACE` | Calling `Query`/`Observe`/`Stream`/`Command` for an interface the descriptor does not declare | Register a descriptor declaring the interface, or call the matching method |

## Commands, authorization, constraints, and modes

| Symptom / code | Cause | Fix |
|---|---|---|
| `AUTHORIZATION_REQUIRED` | Effectful command has empty/missing `authorization_ref` | Pass a valid authorization ID from `RequestAuthorization` or a provisioned lease |
| `AUTHORIZATION_UNAVAILABLE` | Authority unreachable and no matching valid lease | Restore authority access or provision a valid lease; do not bypass the gate |
| `AUTHORIZATION_DENIED` / `AUTHORIZATION_EXPIRED` | External authority explicitly denied/expired the request, or decision validity window failed | Obtain a fresh decision within its validity window; explicit denials never fall back to leases |
| `AUTHORIZATION_INVALID` | Lease exists but does not match subject, service, action class, scope, mode, or required constraints | Provision a lease covering the exact request/service/mode/constraints |
| `AUTHORIZATION_LEASE_NOT_ALLOWED` | Descriptor has `authority.lease_allowed=false` | Use live authority authorization, or change descriptor metadata only if the domain permits leases |
| `CONSTRAINT_DENIED` | External constraint/safety-envelope evaluator denied the request | Inspect evaluator reason/audit `audit_constraint`; adjust request or obtain authority; do not remove the evaluator |
| `CONSTRAINT_CHECK_INCOMPLETE` | Evaluator returned `Allowed=true` but `CheckedRefs` did not cover every descriptor/request constraint ref | Return every checked ref from the evaluator |
| `CONSTRAINT_EVALUATION_ERROR` / `CONSTRAINT_EVALUATION_TIMEOUT` | Constraint evaluator failed or timed out | Fix evaluator availability/latency; the endpoint fails closed with no dispatch |
| `MODE_MISMATCH` | Command/cancel mode differs from current endpoint mode | Read `SessionState` and use its current `Mode`, or transition modes first |
| `EFFECTFUL_NOT_ALLOWED_IN_MODE` | Effectful command attempted in `shadow` mode | Advisory shadow mode does not execute effects; transition to an effectful-capable mode with authorization |
| `EFFECTFUL_BLOCKED` | Endpoint is latched degraded after `Contain`, `Abort`, or `Override` | Cancel in-flight operations if needed, then `Deregister`, `Register`, and `Start`; re-register services and leases (deregistration clears them). `ReleaseContainment` clears reversible containment only and preserves Abort/Override safety latches (`SAFETY_LATCH_ACTIVE`) |
| `INVALID_MODE_TRANSITION` / `UNSUPPORTED_MODE` | `from_mode` does not match current mode; manifest does not support `to_mode`; or command/cancel mode is not declared by the service descriptor | Read session mode, manifest `SupportedModes`, and service descriptor `supported_modes`; supply `authorization_ref` for `live` transitions |
| `COMMAND_DEADLINE_EXPIRED` | Command deadline is not in the future relative to endpoint clock | Use a future RFC 3339 deadline and consistent clock |
| `LINK_DEGRADED` | Link state is degraded/offline and the descriptor is not offline-capable for that state | Restore link or use an offline-capable descriptor/link profile |
| `RESOURCE_BUDGET_EXHAUSTED` | One or more resource budgets have `usage > budget` | Replenish resources or reduce demand; effectful dispatch is refused while over budget |
| `TRUST_UNVERIFIED` | Descriptor requires identity and trust evidence is quarantined/invalid | Provide valid trust/identity evidence or resolve quarantine/revocation |
| `COORDINATION_QUEUE_FULL` / `CONTROL_QUEUE_FULL` | Local plug queue reached `CoordinationQueueLimit`/`ControlQueueLimit` | Drain the queue or raise the configured bound; enqueue was refused |
| `MESSAGE_TOO_LARGE` | Queued/inter-agent message exceeds `MaxMessageBytes` | Reduce payload size or raise the explicit configured limit |
| `CONTROL_ACTUATION_UNAVAILABLE` | Control intervention requires a configured `ControlActuator` | Wire a real actuator or expect explicit fail-closed refusal (no record-only no-op) |
| `SAFETY_LATCH_ACTIVE` | `ReleaseContainment` attempted while an Abort/Override safety latch is latched | Recover via `Deregister` → `Register` → `Start` (latch is not cleared by `ReleaseContainment`) |
| `INTER_AGENT_DELIVERY_UNAVAILABLE` | Backend does not implement optional `ports.InterAgentMessageSink` | Use a backend with inter-agent delivery support or handle explicit refusal |

## P2P bridge

| Symptom / code | Cause | Fix |
|---|---|---|
| `INVALID_PEER_SCOPE` | Outbound `to_scope` was not an explicit single peer (`peer://<id>`), was broadcast/group, or a custom resolver returned an invalid peer | Resolve exactly one peer ID per message; the bridge intentionally has no broadcast primitive |
| `EVALUATOR_ONLY_FRAME` | Peer frame/message had evaluator-only visibility | Never send evaluator-only data over peer frames; keep ground truth on evaluator channels |
| `P2P_EGRESS_GATE_REQUIRED` | `SendOutbound` was called without an egress `allow` gate | Supply a fail-closed gate callback that checks host/scope/route policy; the message was not sent or queued |
| `P2P_COORDINATION_REQUEUE_ERROR` | `PumpOutbound` could not requeue a non-local-owned or failed outbound message for local consumption | Fix coordination port availability; avoid concurrent drainers against one queue |
| `P2P_TRANSPORT_SEND_ERROR` / `P2P_FRAME_ENCODE_ERROR` | Transport send failed or injected codec could not encode an outbound coordination message | Fix overlay/codec availability; with `SendOutbound` the caller decides requeue/drop (no send occurred) |
| `P2P_FRAME_DECODE_ERROR` / `P2P_INVALID_COORDINATION_MESSAGE` | Injected codec could not decode or contract validation failed | Check the overlay frame kind/payload and codec mapping |
| Port errors have their original capability | Already-structured port errors pass through unchanged; bridge-owned errors carry capability `p2p` | Match on the envelope `code` and capability shown in the error |

## Conformance CLI and tests

- Use `go run ./cmd/linkport-conformance --list-profiles` to see valid profile names.
- Exit code `2` means invalid usage/config or report rendering (flag parse, unknown profile, unsupported `--format`, positional args, render failure); exit code `1` means one or more profiles failed or could not run, no reports were produced, or output writing failed.
- Single-profile JSON is one `Report` object; `--profile all` (or multi-profile) JSON is an array of reports.
- Production/domain profiles end contained/degraded; use a fresh subject for each profile or explicitly re-register with your own manifest.
- `generated_at` in CLI reports is a fixed fixture timestamp (`2026-12-17T12:00:00Z`), not wall-clock time. The library runner defaults to the system clock unless you pass `Clock`.

## Related notes

- [Quickstart](quickstart.md)
- [Services and authorization](services-and-authorization.md)
- [Recipes](recipes.md)
- [Conformance CLI](conformance-cli.md)
- [P2P integration](p2p-integration.md)
- [Authority and safety gate](../core/contract/authority-safety.md)
