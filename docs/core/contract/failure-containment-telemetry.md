---
title: Failure, Containment, Telemetry
status: draft
tags: [linkport, contract, resilience, telemetry]
---

# Failure, Containment, Telemetry

## Purpose

The adaptor boundary must expose failure and uncertainty signals, accept containment/fallback commands, and emit structured telemetry for evaluation and audit.

## Failure and containment signals

The adaptor emits:

- failure signals;
- compromise signals;
- rogue signals (`contract.SignalTypeRogue = "rogue"` label-only v1 type per Order-0 O0-03; no distinct routing/containment/policy semantics; `compromise` + `details.condition=rogue` remains an accepted compatibility convention that consumers inspect explicitly; there is no automatic translation);
- uncertainty signals;
- conflicting-information signals associated with its agent.

The adaptor accepts:

- health checks;
- containment/quarantine requests;
- fallback commands;

and reports resulting state. Policy/authority decision semantics and the authorization model remain open/external; contract-level effectful gate obligations are defined in [Authority and safety gate](authority-safety.md) (`LP-REQ-025`, `LP-REQ-026`).

## Telemetry and audit

The structured telemetry/event interface emits events for:

- agent interactions;
- session/role state;
- control actions;
- failures;
- configuration/version provenance;
- evaluation and audit needs.

The event envelope leaves `event_type` open, but Linkport conformance profiles use the following conventional event-type vocabulary: `interaction`, `memory`, `control_message`, `fallback`, `containment`, `failure`, `compromise`, `rogue`, `uncertainty`, `conflict`, `link_state`, `trust_evidence`, and `audit_*` (for example `audit_command`, `audit_mode_transition`, `audit_override`, `audit_containment`, `audit_fallback`). Signal and operational events carry payload identifiers (`signal_id`, `signal_type`, `link_state`, `credential_status`) used to correlate telemetry with the triggering action.

## Ground-truth separation

The telemetry and interaction interfaces distinguish agent-visible data from evaluator-only data. Evaluator ground truth must not be exposed to the agent unless explicitly provided by the environment. This is an engineering guard from the capability-stack boundary, not a direct slide claim; ownership between environment, evaluation harness, and adaptor telemetry should be confirmed.

## Production extension

Production endpoints add:

- link/degraded/offline state reporting and resource/time constraints — see [Resource, time, and link](resource-time-link.md);
- trust/identity/attestation evidence, provenance, audit/replay, and mode separation — see [Trust, audit, and mode](trust-audit-mode.md);
- authorization/safety gate and override/abort hooks — see [Authority and safety gate](authority-safety.md).

These extend the same signals/events; they must preserve agent-visible vs evaluator-only separation (`LP-REQ-011`) and DICE properties (`LP-REQ-035`).

## Optional containment propagation and release (post-M6 H4 extension)

Endpoint containment remains endpoint-local by default for backward compatibility. Two optional, contract-generic extensions pair endpoint containment with backend/runtime containment without adding policy or hosting to Linkport:

- **`ports.ContainmentProvider` (southbound optional):** `ContainContainment`/`ReleaseContainment` callbacks using the existing `contract.ContainmentRequest`. When wired via `endpoint.Options.Containment`, `Endpoint.Contain`, `Abort`, and `Override` invoke `ContainContainment` and `Endpoint.ReleaseContainment` invokes `ReleaseContainment`; propagation failures surface as structured errors and are recorded in containment audit evidence (`propagation`). Empty `Scope` targets the endpoint/agent scope; non-empty scope is provider-validated and must not cross agent boundaries.
- **`ports.FailureContainmentReleasePort` (northbound optional):** `Endpoint.ReleaseContainment(ctx, ContainmentRequest) (LifecycleHealth, error)` clears reversible containment/operator-degraded latches and propagates release southbound without deregistering services/leases; independent fallback degraded state and trust/link degraded sources remain preserved, release failure keeps containment latched, and audit/telemetry distinguish release from containment (`containment_released`, outcome `released`).
- **Bounds/lifespan/observability:** coordination/control queues are bounded (`CoordinationQueueLimit`/`ControlQueueLimit`) with per-message byte limits (`MaxMessageBytes`); endpoint event/audit trimming increments `EventsEvicted()`/`AuditEvicted()` counters; EventSink failures are best-effort after state mutation and counted by `EventSinkFailures()`; inter-agent mediation delivers through optional `ports.InterAgentMessageSink` or explicitly refuses `INTER_AGENT_DELIVERY_UNAVAILABLE`; `Fallback` blocks effectful commands; Abort/Override safety latches require re-registration and are not cleared by `ReleaseContainment` (`SAFETY_LATCH_ACTIVE`).
- **`Endpoint.Interact` remains non-effectful by design:** endpoint containment does not itself block `Interact`; paired deployments wire `ContainmentProvider` so the backend/runtime stops generation (Quay scope containment), while direct endpoint users without a hook retain prior behavior. Callers that need endpoint-level inference blocking must configure a containment provider.

These extensions are optional/backward-compatible and do not change existing profiles by default.

## Limits

The adaptor contract does not itself detect every compromise or rogue agent, nor enforce mission alignment. It provides substrate and instrumentation hooks for the layers that do. Linkport endpoint containment remains effectful-service/live-transition only; no-egress gating is a Convoy/composition obligation using Quay `EgressAllowed`/`ScopeEgressAllowed` (Order-0 O0-06), not a Linkport property. See [Failure and adversary model](../../program/context/failure-and-adversary-model.md).

## Requirements

- `LP-REQ-008` — emit failure, compromise, rogue (label-only), uncertainty, and conflicting-information signals.
- `LP-REQ-009` — accept health, containment, and fallback commands and report resulting state.
- `LP-REQ-010` — structured telemetry/event interface.
- `LP-REQ-011` — distinguish agent-visible data from evaluator-only data.

See [Local Adaptor Contract](local-adaptor-contract.md) and [Requirements](../requirements/requirements.md).
