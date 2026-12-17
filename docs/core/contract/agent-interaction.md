---
title: Agent Interaction
status: draft
tags: [linkport, contract, interaction]
---

# Agent Interaction

## Purpose

The agent-interaction interface lets the local adaptor communicate with one agent and mediate inter-agent conversation without exposing transport-specific mechanics to callers.

The source framing describes the local adaptor as interfacing locally with one agent, controlling that agent, and mediating conversations between agents (§03 transcript `05:32–06:13`; §07 slide 9).

## Supported operations

- Send input/context to one agent.
- Receive outputs and events.
- Stream or chunk output where the backend supports it.
- Mediate inter-agent messages through the adaptor boundary.
- Return structured errors for capability-unavailable, timeout, malformed input, and degraded conditions.

## Boundaries

- Callers must not need to know the underlying transport or message-passing implementation.
- The adaptor mediates conversation; it does not own the coordination policy that decides what agents should say.
- Interaction must remain attributable to a single agent/adaptor instance.
- Agent-visible data and evaluator-only data remain distinct.

## Requirements

- `LP-REQ-004` — agent-interaction interface with input/output, events, and mediated inter-agent messages, without transport-specific mechanics.
- `LP-REQ-011` — ground-truth separation.
- `LP-REQ-019` — support wrapping an external/TA3-provided agent through its exposed interface.

See [Local Adaptor Contract](local-adaptor-contract.md), [Invariants](invariants.md), and [Requirements](../requirements/requirements.md).
