# Linkport

<p align="center">
  <img src="assets/images/linkport-banner.svg" alt="Linkport" width="100%">
</p>

<p align="center"><strong>A vendor-agnostic Local Adaptor Contract and conformance harness for heterogeneous agent collectives.</strong></p>

Linkport is a LatentLink research project informed by DARPA DICE-aligned program requirements. It defines the boundary between one agent or endpoint and a collective, plus an independent conformance harness that verifies implementations against it.

Conformance reports are **contract verification only**; they are not DICE program simulation validation or operational certification (`LP-CON-004`).

## Why it exists

Heterogeneous open-weight and closed agents must operate as one collective over long horizons, under contested or degraded conditions, while remaining observable and under control. Without a common boundary, every coordination, control, evaluation, and audit component must know every agent's model, runtime wrapper, and vendor API.

Linkport makes that boundary explicit, testable, and replaceable. Typical uses include multi-domain collectives, comms-degraded/offline operations, human-in-the-loop effectful actions, multi-vendor fleets, and simulation-first integration.

## How the pieces fit

![Linkport layered architecture](docs/assets/images/linkport-architecture.svg)

- **Local Adaptor Contract** — vendor-neutral northbound boundary: registration/lifecycle, access manifests and probes, interaction, memory/context/session/role, tools/simulation I/O, coordination and local-control plugs, authority/safety gates, resource/time/link, failure/containment/telemetry, and trust/audit/mode.
- **Runtime wrapper pairing** — Linkport does not implement a wrapper; an implementation can host an engine or agent behind the contract. The wrapper owns lifecycle, sessions, scheduling, isolation, probes, and telemetry, and can wrap vendor or TA3-provided agents without assuming access to their internals.
- **Open/deep inference hooks** — open-weight or patched engines can declare and probe logits, activations, KV/context, or steering hooks. Closed/shallow agents remain first-class through standard agentic APIs.
- **Conformance harness** — independent tests and reporting that verify contract compliance, capability-probe honesty, failure/containment behavior, ground-truth separation, backend replacement, and production gates.
- **P2P integration** — `adapters/driving/p2p` bridges injected transport/codec frames to coordination and inter-agent mediation ports. It does not carry service-port or inference calls over P2P.

For production and cross-domain endpoints, the adaptor generalizes to **one endpoint with many service ports**: inference, observation, action/effector, coordination, control, safety/authority, resource/link/time, trust/identity, audit, and simulation/evaluation. Reference domain packs cover generic, air, land, sea, space, logistics, and effects workflows; effects workflows model authorization-gated requests only.

## Quick start

Requirements: Go 1.27.5+ (module floor `go 1.27.5`; fixes stdlib `GO-2026-7038`) and [Task](https://taskfile.dev) v3.55.0.

```bash
# Run reference conformance and the local simulation demo
task run:conformance -- --profile core
task run:conformance -- --profile all
task demo:simulation

# Direct invocation
go run ./cmd/linkport-conformance --profile core
go run ./cmd/linkport-conformance --profile all
go run ./cmd/linkport-simulation-demo

# Run checks
go test -race ./...
task check
task cover
task vuln
```

See [Conformance CLI](docs/usage/conformance-cli.md), [Quickstart](docs/usage/quickstart.md), and [Local simulation demo](docs/usage/simulation-demo.md) for flags, examples, and expected output.

## What Linkport is not

Linkport is not a peer-to-peer protocol or distributed planner, a local-control controller, an inference engine or runtime wrapper daemon, a transport/overlay, a simulation environment or TA3 evaluation harness, a central orchestrator or broker, a trust/attestation or governance mechanism, a policy/ROE/targeting system, a domain autonomy algorithm, or a model training framework.

## Documentation

Documentation is organized into independent areas under [`docs/`](docs/Home.md):

- [Core](docs/core/Home.md) — contract, architecture, schemas, requirements, ADRs, reference bindings.
- [Conformance](docs/conformance/Home.md) — harness, profiles, validation reports, evidence.
- [Usage](docs/usage/Home.md) — quickstart, services/authorization, access-profile adapters, recipes, troubleshooting, CLI, simulation, P2P.
- [Program](docs/program/Home.md) — DICE context, failure/evaluation constraints, glossary, source map, alignment.
- [Planning](docs/planning/Home.md) — milestone narrative, build-out slices, evolution path.

Upstream program context: <https://github.com/LatentLink/latentlink-dice>.

## Contributing

Linkport is a LatentLink research project. Contributions, critiques, validation experiments, and interoperability proposals are welcome via repository issues and pull requests. Read [`AGENTS.md`](AGENTS.md) for repository rules, [`SECURITY.md`](SECURITY.md) for vulnerability reporting, and [`TASKS.md`](TASKS.md)/[`ROADMAP.md`](ROADMAP.md) for active work and canonical milestones. Organization health files live in the [LatentLink `.github` repository](https://github.com/LatentLink/.github).

## License

[MIT](LICENSE) © LatentLink
