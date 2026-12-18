---
title: Conformance CLI
status: draft
tags: [linkport, conformance, guide]
---

# Conformance CLI

`cmd/linkport-conformance` is a thin composition root over the reference mock endpoint, `conformance/runner`, and `conformance/report`. It runs conformance profiles against the reference subject and prints or writes a report.

It is **not** a network client and does not define a transport for external implementations. To conform an external/networked implementation, provide a subject adapter/transport that implements `conformance/harnessports.Subject` or use `adapters/driving/testdriver` around a Go implementation (see [Conformance harness](../conformance/conformance-harness.md)).

## Usage

```bash
# Taskfile shortcut (pass flags after --)
task run:conformance -- --profile core

# List available profile names
go run ./cmd/linkport-conformance --list-profiles

# Run the default core profile
go run ./cmd/linkport-conformance --profile core

# Run one production or domain profile
go run ./cmd/linkport-conformance --profile production-safety-effectful
go run ./cmd/linkport-conformance --profile domain-generic

# Run every profile with a fresh reference subject per profile
go run ./cmd/linkport-conformance --profile all

# JSON output to a file
go run ./cmd/linkport-conformance --profile core --format json --out report.json
```

Flags:

| Flag | Default | Meaning |
|---|---|---|
| `--profile` | `core` | Profile CLI name or `all` |
| `--format` | `markdown` | `markdown` or `json` |
| `--out` | empty | Optional output file path; stdout when empty |
| `--list-profiles` | `false` | List profile names and exit |

Profiles:

- `core` — mock/simulated core profile
- `core-open-deep`, `core-closed-shallow` — access-profile paths; their reports use profile names `open_deep` and `closed_shallow`
- `production-safety-effectful`, `production-degraded-offline`, `production-resource-timing`, `production-live-simulation`, `production-trust-audit`, `production-cross-domain`
- `domain-generic`, `domain-air`, `domain-land`, `domain-sea`, `domain-space`, `domain-logistics`, `domain-effects`
- `all` — runs every profile above

## Behavior and scope

- A **fresh reference endpoint/backend subject** is created for each selected profile. Production and domain profiles end contained/degraded after their containment check, so they cannot share a subject safely.
- The reference subject wires the mock backend, resource/link/time and trust providers, and a permissive reference constraint/safety-envelope evaluator, so production safety checks exercise checked constraint audits.
- The CLI uses a deterministic fixed clock (`2026-12-17T12:00:00Z`); `generated_at` is a reproducibility fixture, not wall-clock time.
- Single-profile JSON is one `Report` object; `all`/multi-profile JSON is an array of reports. Reports preserve `report_type: verification` and `certification_claim: none`.
- Production/domain profile runs include the shared `LP-REQ-035` DICE-aligned property checks.
- Exit codes: `0` all selected profiles passed; `1` one or more profiles failed or could not run; `2` invalid usage/config.
- The CLI does not claim external/network conformance or operational certification (`LP-CON-004`). Use `conformance/runner` + `testdriver` in Go or a subject adapter/transport to test another implementation.
