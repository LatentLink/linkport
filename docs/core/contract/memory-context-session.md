---
title: Memory, Context, Session, Role
status: draft
tags: [linkport, contract, memory, session]
---

# Memory, Context, Session, Role

## Purpose

The contract exposes per-agent memory, context, session, and role state so local control can observe coherence and evaluation can measure long-horizon behavior.

Source anchors:

- Underlying models are fixed; agents can learn via memory controlled by the adaptor (`Q95`).
- Memory/context design and context engineering are candidate local-control levers (§10 slide 12).
- Shared plan/context is exchanged between agents and coexists with partial observability and no shared truth (§03 slide 5; §07 slide 9).
- Role coherence is measured over inference steps (§10 slide 12; §14 slide 16; `Q50`).

## Contract obligations

- Per-agent isolation of memory/context.
- Adaptor-controlled read/write/update/invalidate/version operations permitted by the contract.
- Provenance and version metadata attached to context used in agent interactions.
- Session and role state observable for control and evaluation.
- Snapshot/rollback only where the implementation declares support.
- Distinguish agent-visible state from evaluator-only state.

## Unresolved tension

`Q95` treats underlying models as fixed with adaptor-controlled memory, while `Q24`/`Q25` fine-tuning/adaptation questions received generic answers. The contract should declare optional adaptation capabilities without assuming fine-tuning. See [Open questions and tensions](../requirements/open-questions-and-tensions.md).

## Requirements

- `LP-REQ-005` — adaptor-controlled per-agent memory/context operations with provenance/version metadata.
- `LP-REQ-011` — ground-truth separation.
- `LP-REQ-013` — persistent per-agent session/role state across inference steps, observable for control and evaluation.

See [Local Adaptor Contract](local-adaptor-contract.md) and [Requirements](../requirements/requirements.md).
