---
title: Local-Control Plug
status: draft
tags: [linkport, contract, control]
---

# Local-Control Plug

## Purpose

The local-control plug connects coordination expectations and local inference control for one agent.

Source anchors:

- The local adaptor includes local inference control to constrain emergent behavior and keep individual agents coherent and collectively mission-aligned (§07 slide 9; transcript `17:57–18:28`).
- Coordination sets expectations/invariance properties; the controller returns a guarantee contract; coordination is designed around it (§12 slide 14; transcript `31:06–31:46`).
- Local control must support open-weight and closed models, and balance constraint with cognitive agility (§10 slide 12).

## Contract obligations

- Inputs: expectations/invariance properties, control targets, and mission constraints from coordination/control layers.
- Outputs: guarantee contract, coherence/alignment/uncertainty observations, intervention/fallback status.
- Intervention hooks are optional per profile and must declare availability. `intervention` control messages require a configured `endpoint.Options.ControlActuator`; without one `SendControlMessage` refuses `intervention` with structured `CONTROL_ACTUATION_UNAVAILABLE` rather than accepting a record-only no-op. Queues are bounded and per-message bytes capped.
- The contract does not implement the controller; it exposes the plug and state needed by control.

## Open points

- The concrete schema and semantics of the guarantee contract remain open. The current Go plug carries generic `ControlMessage` kinds and payloads (`message_id`, `kind`, `payload`, `provenance`); no typed guarantee-contract schema or validator is implemented yet. **Order-0 O0-07:** in v1, control outcomes and guarantee metadata return to coordination through existing generic `ControlMessage` kinds/payload convention (no Linkport control-result port or schema change); the typed schema remains deferred.
- Open-weight and closed-model control differ in available hooks; the contract must reflect declared capabilities rather than assume deep access.
- Current role/activation steering methods assume simple single-request prompts rather than multi-turn tasks requiring continuous control (§11 slide 13); open/deep hook availability does not imply long-horizon control is solved.
- The control-vs-agility trade-off is evaluated outside this contract.
- Local control supports controlled emergence by keeping role coherence and mission alignment within bounds (`Q11`, §06 slide 8).

## Requirements

- `LP-REQ-007` — local-control plug for expectations/invariance properties, control targets, guarantee contracts, interventions, and fallback requests.
- `LP-REQ-013` — session/role state observable for control and evaluation.
- `LP-REQ-017` — local-control algorithms are not required to reside in the contract.

See [Local Adaptor Contract](local-adaptor-contract.md), [Access profiles](../architecture/access-profiles.md), and [Requirements](../requirements/requirements.md).
