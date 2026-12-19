---
title: Coordination Plug
status: draft
tags: [linkport, contract, coordination]
---

# Coordination Plug

## Purpose

The coordination plug is where peer-to-peer coordination components exchange task, capability, shared-plan/context, and evidence messages for one agent.

Source anchors:

- Peer-to-peer coordination is one of the two components of the local adaptor (§07 slide 9; transcript `16:33–18:28`).
- Coordination responsibilities include distributed task planning and robust fusion of information under partial observability and conflicting information (transcript `17:04–17:55`).
- Coordination operates with only peer-to-peer interaction; no centralized planner is assumed (§08 slide 10).
- Capability-state discovery/fusion without central task assignment is in scope (`Q31`); coordinated subtasking/self-selected subteams is in scope (`Q98`).

## Contract obligations

- Provide inputs/outputs for task, capability, shared plan/context, evidence, and coordination messages for one agent.
- Keep the coordination algorithm outside the contract; the adaptor exposes the plug and mediates messages.
- Preserve provenance/conflict metadata on evidence and context (see §09 basis-of-confidence evidence on consensus robustness to false information).
- Bound coordination/control queues (`CoordinationQueueLimit`/`ControlQueueLimit`) and individual message size (`MaxMessageBytes`); refuse over-limit enqueues with structured errors (`COORDINATION_QUEUE_FULL`/`CONTROL_QUEUE_FULL`/`MESSAGE_TOO_LARGE`).
- Deliver inbound inter-agent mediation through an optional `ports.InterAgentMessageSink` or explicitly refuse `INTER_AGENT_DELIVERY_UNAVAILABLE`; never report silent success.
- Do not require a centralized broker, planner, or auctioneer inside the adaptor (`LP-CON-001`). The program's only-peer-to-peer interaction requirement also applies to the coordination component plugged in behind the plug (§08 slide 10); Q37/Q38 remain boilerplate-only/open.

## Requirements

- `LP-REQ-006` — coordination plug for task, capability, shared-plan/context, and evidence messages.
- `LP-REQ-017` — coordination algorithms are not required to reside in the contract.
- `LP-REQ-018` — independence from transport/vendor.

See [Local Adaptor Contract](local-adaptor-contract.md), [Program context](../../program/context/program-context.md), and [Requirements](../requirements/requirements.md).
