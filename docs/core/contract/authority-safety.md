---
title: Authority and Safety Gate
status: draft
tags: [linkport, contract, authority, safety]
---

# Authority and Safety Gate

## Boundary

Linkport does **not** implement mission authority, rules of engagement (ROE), targeting/engagement decisions, or a policy engine. Those belong to external mission/policy/authority services.

The contract must nevertheless represent authorization requirements, constraint references, safety envelopes, and override/abort hooks, and must **refuse effectful actions without a valid gate**.

## Contract obligations

- Every effectful service/action declares:
  - `authorization_required` and `authorization_scope`;
  - opaque `policy_ref` / ROE/constraint references;
  - `effect_class`/`risk_class`, `reversibility`, and `idempotency`;
  - preconditions, postconditions, and constraints;
  - safety envelope / operating bounds references;
  - human override/abort hooks where the domain requires them.
- The adaptor accepts authorization/constraint decisions from designated external authority/policy services and records the decision reference with the action.
- The adaptor exposes health/containment/fallback/abort hooks and reports resulting state (`LP-REQ-009`).
- An effectful action with missing, expired, invalid, or out-of-scope authorization fails explicitly and is **not** silently executed.
- The protocol carries constraint/authority references; it does not implement the decision logic.
- Targeting/engagement capabilities are modeled as authorization-gated effectful actions; Linkport does not implement targeting logic or engagement decisions.

## Degraded/offline authorization

External authority/policy services may be unreachable (e.g., comms-denied submarine, satellite contact window). In that case:

- The default is **fail closed**: effectful actions are refused with a structured error.
- A pre-authorized **lease** may be honored only for its bound subject, service, action class, scope, mode, and constraints within its validity window; expired, out-of-scope, subject-mismatched, or wrong-reference leases are refused. A request naming an explicit `authorization_ref` is never satisfied by a different lease.
- Explicit authority denials (a denied/expired decision or a structured `authorization_denied`/`authorization_expired`/`authorization_required` error) never fall back to a lease; only unreachable/transport authority failures (for example `authorization_unknown`, non-authorization, or unstructured transport/backend errors) may use a valid lease.
- Request-supplied `constraints_ref` values augment, never replace, the descriptor's declared constraints for authorization and lease matching. A descriptor with `authority.lease_allowed=false` cannot be authorized by a lease at provisioning, `RequestAuthorization`, or command dispatch.
- The adaptor records whether the decision came from a live authority response or a valid pre-authorized lease and audits the outcome.
- It never silently executes an effectful action on unreachable/stale authority, and it re-validates lifecycle, mode, service registration, and safety-hook state immediately before effectful dispatch. The provider call itself occurs after the endpoint lock is released; providers remain responsible for idempotency/retry behavior.
- Deregistration clears registered services, leases, and cached authorization state; service deregistration, substitution, or re-registration also clears leases bound to that service. Re-registration starts from a clean gate.
- `Contain`, `Abort`, and `Override` degrade health and latch effectful **commands** blocked until the endpoint is re-registered. `ReleaseContainment` clears reversible containment only and preserves Abort/Override safety latches (`SAFETY_LATCH_ACTIVE`). Cancellation remains available after abort/override/containment so an operator can stop in-flight operations; it is governed by lifecycle, mode, and audit checks rather than a policy/authority decision. Standard service read ports are agent-visible and refuse evaluator-only results.

## Modes and gates

- `simulation` / `rehearsal` may exercise effectful semantics against simulated providers without live effects.
- `shadow` may evaluate advisory behavior without effectful execution.
- `live` requires explicit mode authorization and policy/authority gating for effectful services.
- Mode transitions that enable live effectful behavior require explicit authorization and audit records.

## Operational hardening

- **Constraint/safety-envelope hook execution:** an endpoint can be configured with a `ports.ConstraintEvaluator` southbound hook. For effectful commands it runs after authorization and before pre-dispatch re-validation, receives cloned descriptor/request constraint references and command/action context (`command_id`, `authorization_id`, action class, scope, mode, policy ref, arguments), and records `audit_constraint` evidence (outcome `allowed`, `denied`, `incomplete`, `error`, or `delegated`) including evaluator provenance when supplied. `checked_refs` records only references the evaluator actually reported as checked (empty on evaluator error and not fabricated from requested refs); when `Allowed=true`, `CheckedRefs` must cover every requested constraint. Denial refuses with `CONSTRAINT_DENIED`, incomplete coverage with `CONSTRAINT_CHECK_INCOMPLETE`, and unstructured evaluator failure/timeout maps to `CONSTRAINT_EVALUATION_ERROR`/`CONSTRAINT_EVALUATION_TIMEOUT`, all with no provider dispatch; explicit structured errors returned by an external evaluator pass through unchanged. When no evaluator is configured, outcome `delegated` records that no evaluator inspected the references and enforcement relies on the external authorization decision (pre-authorized lease matching enforces the descriptor/request constraint superset; live-authority decisions remain external authority decisions). Linkport still does not decide policy, ROE, safety-envelope, or engagement logic. Mode transitions use the mode authorization/lease gate rather than the command constraint evaluator because no service descriptor constraint set applies to the endpoint-level transition itself. Typed-nil southbound port options are rejected by `endpoint.New` so misconfiguration cannot silently disable a check.
- **Cancel authorization decision:** cancellation remains a safety action and does not require an `authorization_ref` (no schema or port change). It stays available after `Contain`, `Abort`, or `Override` so an operator can stop an in-flight operation without an authority round trip, and remains governed by lifecycle, mode, service-registration, cancellation-support, and `audit_cancel` checks.
- **Mode transition enforcement:** invalid-from, unsupported-mode, inactive-lifecycle, effectful-latch, malformed, and live-authorization refusals emit `audit_mode_transition` refusal evidence with correlation IDs and codes. A live transition re-checks active lifecycle, the containment/abort/override latch, current mode, and authorization validity after the external authority call; live transitions are refused while the effectful-blocked latch is set. Expired authority decisions map to `AUTHORIZATION_EXPIRED`.
- **Authority/lease fail-closed behavior:** unreachable authority without a valid lease refuses with `AUTHORIZATION_UNAVAILABLE` and no dispatch; a valid pre-authorized lease is honored only within its bound subject/service/action/scope/mode/constraints and validity window; explicit denials/expirations/requirements never fall back to a lease.

## Audit

Every authorization request/decision, constraint check, override/abort, and effectful action produces structured audit evidence with correlation IDs, timestamp/timebase, classification/visibility, and provenance. See [Trust, audit, and mode](trust-audit-mode.md).

## Requirements

- `LP-REQ-025` — effectful actions declare effect/risk/reversibility/constraints/authorization; ungated actions are refused.
- `LP-REQ-026` — adaptor exposes authority/constraint/safety/override/abort hooks and accepts external decisions without implementing policy/ROE.
- `LP-REQ-027` — mode separation and live-mode authorization/ground-truth isolation.
- `LP-REQ-029` — trust/identity/provenance/audit events.
- `LP-REQ-034` — audit/replay evidence for commands, authorizations, fallbacks, and mode transitions.

## Limits

Production use requires domain safety, legal, and operational assurance outside Linkport. Linkport conformance is not operational certification.
