---
title: Trust, Audit, and Mode
status: draft
tags: [linkport, contract, trust, audit, modes]
---

# Trust, Audit, and Mode

## Identity and trust inputs

The contract exposes trust-related evidence and signals without implementing cryptography, attestation protocols, or security infrastructure:

- endpoint/service identity references;
- attestation evidence references;
- credential/key status (`valid`, `expired`, `revoked`, `unknown`);
- revocation/quarantine signals;
- provenance/confidence metadata for observations, context, and actions.

Trust and containment policy decisions belong to external security/resilience layers (`06`).

## Provenance and audit

Every important interaction emits structured audit events:

- observations and context provenance;
- commands/effectful actions and correlation IDs;
- authorization requests/decisions and constraint checks;
- interventions, fallbacks, aborts, and containment commands;
- mode transitions;
- configuration/service/contract versions.

Audit events include timebase/timestamp, classification/visibility, actor/endpoint/service identity, correlation/operation ID, and outcome. Audit evidence supports replay and assurance while preserving evaluator ground-truth separation.

## Mode separation

| Mode | Meaning | Ground truth / live effect rule |
|---|---|---|
| **Simulation** | Evaluation scenario environment | Evaluator ground truth may exist behind evaluator-only interfaces; never exposed to agent-visible interfaces unless explicit environment provision |
| **Rehearsal** | Simulated/shadow exercise of real workflows | Ground truth separation applies; live effects disabled |
| **Shadow** | Observe/evaluate live context without effectful execution | No effectful commands; advisory only |
| **Live** | Operational execution | Effectful actions require authorization gate; evaluator ground truth must not be accessible; mode transition audited |

- Mode is explicit in manifests/sessions/commands; the endpoint default mode is **simulation** (Order-0 O0-16).
- Transition to `live` or enabling effectful behavior requires explicit authorization and is audited. `certification_claim: none`: verification is contract/runtime verification only, not DICE simulation validation or operational certification (`LP-CON-004`).
- v1 is one agent/binding per endpoint (Order-0 O0-22); `TrustEvidence` has no scope/time fields in v1, and endpoint containment/quarantine state is not fed into `TrustEvidence` or peers (O0-08/O0-20).
- Simulation/evaluation artifacts must not leak into live agent-visible interfaces.
- Standard northbound service read ports are agent-visible; results declaring `visibility: evaluator` are refused on those ports. Evaluator-only access requires a separate, explicitly modeled interface.

## Contract surface

- Normative schemas: `trust-evidence.schema.json` and `audit-event.schema.json`; the event envelope carries optional `service_id`, `correlation_id`, `operation_id`, and `timebase` fields.
- Ports: `ports.TrustIdentityPort`/`ports.TrustProvider` expose trust/identity evidence references and credential/revocation/quarantine status; `ports.AuditPort` exposes the typed audit/replay event log. Cryptographic and attestation implementations remain external.
- Endpoint behavior: when no trust provider is configured, the endpoint reports `credential_status: unknown` with endpoint identity references from provenance and makes no attestation claim. Revoked, expired, or quarantined trust evidence (including invalid evidence that cannot satisfy the schema/validators) sets degraded lifecycle health with a `trust: <state>` reason and emits a `trust_evidence` event; degraded sources aggregate with link degradation and never clear operator-initiated containment/abort/override state. Every `audit_*` telemetry event includes correlation ID, timebase, visibility, and provenance, and the endpoint records a matching typed `AuditEvent` with actor/endpoint/service/correlation/operation/mode/outcome/evidence for commands, authorizations, constraint checks, mode transitions, cancellation, abort/override, containment, and fallback. Audit types are declared as contract constants (`AuditEventType*`, `EventTypeLinkState`, `EventTypeTrustEvidence`), and containment/fallback audit records are captured before telemetry dispatch so sink failure does not lose the replay log; actor identity comes from request provenance where provided. Audit/event timebase resolution lazily queries the configured provider before the first audit record and falls back to `endpoint-utc` only if no provider timebase is available.

## Retention, identity, and versioning behavior

- Endpoint telemetry and typed `AuditEvent` retention is bounded (`Options.RetentionLimit`, default `1024`; oldest entries evicted while sequence IDs remain monotonic) and retained audit events survive deregistration/re-registration for replay evidence.
- Trust evidence with `trust.identity_required=true` on an effectful service descriptor is enforced before command authorization/dispatch: unknown/expired/revoked/quarantined evidence refuses with structured `TRUST_UNVERIFIED` and no provider dispatch; audit refusal is recorded.
- Typed-nil structured errors from trust/audit providers map to structured backend errors instead of nil error envelopes.
- Deprecated service registration emits a `service_deprecated` warning telemetry event with reason/replacement metadata.
- Generic action/audit reference bindings retain bounded in-memory operations/events (`MaxOperations`/`MaxEvents`, default `1024`).

## Constraint and mode-transition evidence

- Constraint/safety-envelope checks emit typed and telemetry `audit_constraint` evidence with requested constraints, evaluator-present flag, evaluator provenance when supplied, only actually checked references, outcome, and refusal code/error; denials, incomplete checks, and evaluator failures fail closed with no dispatch.
- Every mode-transition refusal (`MALFORMED_INPUT`, `INVALID_MODE_TRANSITION`, `UNSUPPORTED_MODE`, inactive lifecycle, `EFFECTFUL_BLOCKED`, and live-authorization refusal/expiry) records `audit_mode_transition` refusal evidence with correlation ID and code; successful live transitions include authorization source evidence; post-authorization live-transition expiry is rechecked before commit.
- Cancellation remains a safety action without `authorization_ref` and emits `audit_cancel` evidence; resource-budget and link/trust/deadline command refusals are audited with their structured codes.

## Requirements

- `LP-REQ-027` — mode separation, live-mode authorization, ground-truth isolation.
- `LP-REQ-029` — trust/identity/attestation evidence, provenance, revocation/quarantine signals, audit events.
- `LP-REQ-034` — structured audit/replay evidence for actions, authorizations, fallbacks, mode transitions.
- `LP-REQ-011` — agent-visible vs evaluator-only separation.

See [Authority and safety gate](authority-safety.md), [Failure, containment, telemetry](failure-containment-telemetry.md), and [Requirements](../requirements/requirements.md).
