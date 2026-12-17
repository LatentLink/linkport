---
title: Usage Documentation
status: active
tags: [linkport, usage, home]
---

# Usage Documentation

Task-oriented guides and examples for using Linkport. Normative contract/requirements live in [Core](../core/Home.md). Part of the [Linkport documentation](../Home.md).

## Guides

- [Quickstart](quickstart.md) — CLI commands, Go endpoint wiring, and conformance runner basics.
- [Services and authorization](services-and-authorization.md) — register read-only/effectful services, run authorized commands, track/cancel operations, and control modes/safety/audit.
- [Access-profile adapters](access-profile-adapters.md) — wire open/deep, closed/shallow, external-agent, and mock profiles truthfully.
- [Recipes](recipes.md) — fresh subjects per profile, offline leases, custom constraint evaluators, simulation providers, and containment recovery.
- [Troubleshooting](troubleshooting.md) — structured error codes, common failure causes, and CLI diagnostics.
- [Conformance CLI](conformance-cli.md) — profiles, JSON/Markdown output, deterministic clock, exit codes.
- [Custom conformance subject](custom-subject.md) — test a custom Go implementation through `testdriver`/`runner`.
- [Local simulation demo](simulation-demo.md) — finite simulation-mode scenario and external simulator boundary.
- [P2P integration](p2p-integration.md) — transport/codec-injected driving bridge semantics and non-goals.

## Choose by task

- **Run reference conformance:** `go run ./cmd/linkport-conformance --profile core` → [Conformance CLI](conformance-cli.md)
- **Run finite local simulation:** `go run ./cmd/linkport-simulation-demo` → [Local simulation demo](simulation-demo.md)
- **Connect a P2P overlay:** [P2P integration](p2p-integration.md)
- **Wire Linkport in Go:** [Quickstart](quickstart.md) → [Services and authorization](services-and-authorization.md)
- **Wrap an engine or vendor agent:** [Access-profile adapters](access-profile-adapters.md)
- **Conform a custom Go subject:** [Custom conformance subject](custom-subject.md)
- **Debug a structured error:** [Troubleshooting](troubleshooting.md)
