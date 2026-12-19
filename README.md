# Linkport

**Vendor-agnostic local adaptor contract, ports, endpoint, and conformance harness.**

Linkport is the contract boundary and in-process endpoint layer that Convoy composes for each agent over Quay runtimes and external LatentLink components. It defines the portable contract, provider ports, per-agent endpoint, P2P driving bridge, and an independent conformance harness.

Conformance reports verify contract compliance only — they are not DICE program simulation validation or operational certification (`LP-CON-004`).

## Packages

| Package | Role |
|---|---|
| [`contract/`](contract/) | Versioned contract types, operations, schemas, and validation |
| [`ports/`](ports/) | In-process provider and driving port interfaces used by Quay and external products |
| [`endpoint/`](endpoint/) | Local endpoint implementation: gates, mediation, state, telemetry/audit, failure/containment |
| [`adapters/driving/p2p/`](adapters/driving/p2p/) | Transport-agnostic bridge for injected P2P codec/transport/peer resolver |
| [`conformance/`](conformance/) | Independent contract conformance harness, profiles, domain packs, and reports |
| [`cmd/linkport-conformance/`](cmd/linkport-conformance/) | Reference conformance CLI |
| [`cmd/linkport-simulation-demo/`](cmd/linkport-simulation-demo/) | Deterministic local simulation-mode demo |

## Use with Convoy

Convoy imports `github.com/LatentLink/linkport/contract`, `ports`, and `endpoint` and constructs one endpoint and binding per agent. 2026-12-19 non-PASO audit remediation is complete; residual follow-up tasks (control auth/failure-signal typing, quarantine contract path, perf/fuzz) are queued in TASKS. Quay and external products integrate through public contract/port interfaces; Linkport core imports no external product or vendor transport code.

```bash
go test -race ./...
task check
```

## Documentation

Start at the [documentation vault](docs/Home.md) — core contract/architecture/requirements, conformance, usage, program context, and planning.

Canonical Status: [ROADMAP.md](ROADMAP.md) · [TASKS.md](TASKS.md) · [SECURITY.md](SECURITY.md)

## License

[MIT](LICENSE) © LatentLink
