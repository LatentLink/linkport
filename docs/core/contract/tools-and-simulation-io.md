---
title: Tools and Simulation I/O
status: draft
tags: [linkport, contract, simulation, tools]
---

# Tools and Simulation I/O

## Purpose

Agents act inside a simulated environment. Sensors, actuators, tools, and input modalities are defined by the simulation environment, not hard-coded by the adaptor contract (`Q85`, `Q108`, `Q114`; §13 slide 15).

## Contract obligations

- Define abstract sensor/actuator/tool actions whose concrete semantics are supplied by the evaluation environment.
- Support environment-defined observation and action schemas.
- Expose tool/action availability through capability probes and manifests.
- Keep agent-visible state separate from evaluator-only state.
- Return explicit errors when an action/tool is unavailable or unsupported.

## Boundary

The contract defines the interface; the TA3-owned environment owns simulation domain semantics, scenarios, and ground truth (`Q5`, `Q91`). The adaptor must not assume high-fidelity physics or physical platforms (`Q8`, `Q17`, `Q32`).

## Requirements

- `LP-REQ-012` — simulation/tool action interface for abstract sensors, actuators, and tools.
- `LP-REQ-011` — ground-truth separation.

See [Local Adaptor Contract](local-adaptor-contract.md), [Evaluation and simulation](../../program/context/evaluation-and-simulation.md), and [Requirements](../requirements/requirements.md).
