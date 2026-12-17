# Commands

Composition-root binaries stay thin: flag parsing, wiring, and exit codes only; no contract or endpoint business logic.

- `cmd/linkport-conformance/` — independent reference conformance CLI (implemented; see [Conformance CLI guide](../docs/usage/conformance-cli.md)).
- `cmd/linkport-simulation-demo/` — finite deterministic local simulation-mode demo over `simulation.Environment` and the reference mock (implemented; see [Local simulation demo guide](../docs/usage/simulation-demo.md)); not a daemon or TA3 simulator.

Per [ADR-0003](../docs/core/decisions/ADR-0003-entry-points-and-transport-boundaries.md):

- `cmd/linkport-endpoint/` is deferred and its empty placeholder was removed; it may be added later only when a driving transport or local interaction use case is selected.
- `adapters/driving/http/` and `adapters/driving/grpc/` placeholders were removed until a concrete transport is chosen.
- P2P integration belongs in a transport/codec-injected driving adapter (`adapters/driving/p2p`, M7.4), not in core.

See [ROADMAP.md](../ROADMAP.md) and [TASKS.md](../TASKS.md).
