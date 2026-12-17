---
title: Evaluation and Simulation
status: draft
tags: [linkport, context, evaluation]
---

# Evaluation and Simulation

Linkport supports evaluation but does not own TA3 evaluation. This note captures the evaluation constraints that shape the contract.

## Simulation-only scope

- Evaluation is simulation-only; physical platforms, real-world experiments, hardware acquisition, and GFE compute are out of scope (`Q8`, `Q17`, `Q32`, `Q42`).
- DARPA provides a common simulation environment developed and managed by dedicated TA3 performer(s) (`Q5`); open-source simulator tools are encouraged (`Q91`).
- Evaluation agents are supplied by the TA3/evaluation performer (`Q79`).
- Sensors and actuators are abstract and defined by the simulation environment; input modalities are defined by the TA3 performer (`Q85`, `Q114`); planning and execution in the simulated world are both required (`Q108`).

## Notional program metrics

The following values are explicitly **notional** and may be refined with TA3 use cases (`§14 slide 16`; `Q77`). Time horizons are in inference steps, not clock time (`Q50`).

| Technical area | Metric | Phase 1 (9 months) Decentralization | Phase 2 (15 months) Robustness | Phase 3 (12 months) Scale |
|---|---|---|---|---|
| TA1: peer-to-peer coordination | Number of agents | 500 | 5K | 100K |
| | Number of interaction steps | 5K | 50K | 1M |
| | Number of failures or compromises | 20% benign | 20% Byzantine | 33% |
| | Time to recover to original MSR (where N is the number of agents) | O(N²) | O(N log N) | O(N) |
| TA2: local inference control | Role coherence length in inference steps, with/without adversarial attack | 1K | 1K with adversarial attack | 10K with adversarial attack |
| TA3: test and evaluation | Domains and reasoning scenarios | Physical + Social | Physical + Social, Cyber | Physical + Social, Cyber |

Additional in-scope evaluation concerns include complexity of emergent teaming structures and novelty of adaptation strategies (`§14`).

## Phase and evaluation conditions

- Phase 1 focuses primarily on benign decentralization; Phase 2 is where adversarial robustness is the main focus (`Q26`).
- Agent-count numbers correspond to formal evaluation settings per phase (`Q77`).
- Evaluation must include both structured/workflow tasks and unstructured/evolving tasks (`§05`).
- TA3 evaluation designs scenarios for distributed information gathering and ambiguous/contradictory evidence; elicits collaboration/competition/collusion; runs scalability, adaptability, and resilience experiments (`§13 slide 15`).
- Evaluation evaluates controlled emergence through a structured, metric-driven process based primarily on measurable collective performance (`Q4`).

## Verification vs validation

- **Verification:** does the implementation meet the Linkport contract and requirements? This is Linkport's conformance harness.
- **Validation:** does the implementation help satisfy the mission need in the intended simulation context? This belongs to TA3/use-case evaluation and program experiments.

See [Verification and validation](../../conformance/verification-and-validation.md) and [Failure and adversary model](failure-and-adversary-model.md).
