# AGENTS.md — Linkport

## Purpose

Linkport defines a vendor-agnostic boundary between a single heterogeneous agent and an agent collective and specifies a conformance harness to verify implementations against it. It is a **contract, mock/reference, and conformance-harness project**.

Linkport is a LatentLink research project informed by DICE-aligned program requirements. Use “the program” or “DICE-aligned program context” in prose rather than branding Linkport packages after the program.

## Scope boundaries

Linkport is **not**:

- a peer-to-peer coordination protocol or distributed planner;
- a local inference control algorithm or controller implementation;
- an inference engine or model runtime;
- a runtime wrapper/control-plane daemon implementation (it only defines a backend/access profile such a wrapper may satisfy);
- a P2P transport/overlay;
- a simulation environment or TA3 evaluation harness;
- a central orchestrator, broker, auctioneer, or planner;
- a trust, attestation, or governance mechanism;
- a policy/ROE engine, mission-authority system, targeting/engagement decision system, or domain autonomy algorithm;
- a model training or fine-tuning framework.

Do not silently expand Linkport into any of those.

## Source of truth and reading order

1. `README.md`
2. `ROADMAP.md` — canonical milestone sequence, status, and exit gates
3. `docs/Home.md`
4. `docs/core/requirements/requirements.md` — canonical `LP-REQ-*` requirement set (`001`–`022` core; `023`–`035` proposed production extension)
5. `TASKS.md` — active agent task queue (read policies and pick/claim tasks)
6. Relevant `docs/core/architecture/`, `docs/core/contract/`, `docs/conformance/` notes
7. `docs/core/decisions/ADR-0001-ports-and-adapters.md`, `ADR-0002-schema-format-and-codegen.md`, and `ADR-0003-entry-points-and-transport-boundaries.md` — architecture, dependency, schema, and entry-point decisions
8. Production/cross-domain notes: `docs/program/context/production-context.md`, `docs/core/architecture/endpoint-service-model.md`, `docs/core/architecture/service-taxonomy.md`, `docs/core/architecture/domain-profiles.md`, `docs/planning/evolution-path.md`
9. Upstream program source context: <https://github.com/LatentLink/latentlink-dice>

Use the LatentLink source repository for upstream DICE context; do not duplicate the full DICE source repository documentation in Linkport. Production/cross-domain requirements are Linkport proposals, not DICE program requirements or operational certification (`LP-CON-004`).

## Repository map

```text
README.md                   project front door and documentation links
ROADMAP.md                  canonical milestones, status, dependencies, exit gates
TASKS.md                    active agent task queue (tasks.md convention)
AGENTS.md                   repository guidance for coding agents
Taskfile.yml                Task runner: tools, fmt, lint, tests, cover, vuln, workflows, docs, check
.golangci.yml               golangci-lint v2 config (high-signal linters + depguard architecture rules)
.editorconfig / .gitattributes
.github/                    CI, vulnerability scan, gated CodeQL/dependency review/Scorecard, Dependabot, setup-task action
LICENSE                     MIT license
go.mod                      Go module definition (go.sum when dependencies added)
.gitignore                  editor/workspace ignores, .bin/, coverage artifacts
tools/check_links.py        Markdown relative-link/anchor/reference/local-path checker
tools/test_check_links.py   link-checker unit tests (run by `task docs:links`)
tools/check_generated.py    schema/generated-file drift check (`task gen:check`)
tools/check_coverage.py     coverage profile threshold checker (`task cover`)
tools/schemagen/            deterministic schema→Go generator (stdlib only)
tools/archtest/             architecture dependency-rule test (`task archtest`)
docs/
  Home.md                   umbrella documentation portal
  core/                     independent documentation area: contract, architecture, requirements, ADRs, reference bindings
    Home.md
  conformance/              independent documentation area: harness, profiles, validation reports, assurance/evidence
    Home.md
  usage/                    independent documentation area: quickstart, services/authorization, access-profile adapters, recipes, troubleshooting, conformance CLI, simulation demo, P2P integration, custom subjects
    Home.md
  program/                  independent documentation area: DICE/source context, failure/evaluation context, glossary, source map, DICE alignment
    Home.md
  planning/                 independent documentation area: build-out slices, roadmap narrative, evolution path
    Home.md
  assets/images/            shared architecture, contract-conformance, and service-model SVGs
.agents/skills/             installed Go agent skills (use-modern-go, go) with licenses/attribution
contract/                   public domain model/validation; no transport/vendor imports
ports/                      public driving + driven interfaces (imports contract)
endpoint/                   core hexagon: registry, lifecycle, dispatch, gates, audit, failure
adapters/                   driving/ (northbound) and driven/ (southbound) adapters
conformance/                independent conformance harness (separate hexagon; owns conformance/harnessports/)
domainprofiles/             semantic/conformance profile packs (generic, air, land, sea, space, logistics, effects)
testkit/                    test-only mocks/fakes/fixtures; no live models
schemas/                    language-neutral normative JSON Schema 2020-12 data contracts
cmd/                        composition-root binaries (M7: linkport-conformance, linkport-simulation-demo; endpoint deferred per ADR-0003)
```

## Terminology rules

- **Runtime wrapper / control-plane host** — hosts/mediates an engine or agent at runtime. It is not the conformance harness.
- **Conformance harness** — independent test suite and reporting artifact. It tests contract compliance, not mission performance.
- **Northbound contract** — Local Adaptor Contract: what the collective/coordination/control/evaluation can rely on.
- **Southbound profile** — backend/access profile: what the adaptor may request from an agent, runtime wrapper, or engine.
- **Local adaptor** — per-agent boundary with pluggable peer-to-peer coordination and local inference control.
- **Access profiles** — open/deep, closed/shallow, mock/simulated.
- **Endpoint adaptor** — generalization of the local adaptor for multi-service production endpoints; the contract name remains **Local Adaptor Contract**.
- **Service port / service class** — a northbound semantic interface on an endpoint and its taxonomy class (inference, observation, action/effector, coordination, control, safety/authority, resource/link/time, trust/identity, audit, simulation).
- **Service Capability Descriptor** — machine-readable descriptor for one service port.
- **Southbound binding profile** — provider-facing access declaration; no wire format/transport prescribed.
- **Domain profile pack** — semantic/conformance extension for a domain; never a core fork.
- **Mode** — `simulation`, `rehearsal`, `shadow`, or `live`.
- **Effect/risk class** — declared effect/risk metadata for a service/action (with reversibility/idempotency).
- **Authority/safety gate** — contract-level authorization/constraint gate; policy/ROE decisions stay external.
- Linkport uses “adaptor” where the source material uses “adapter”; the terms refer to the same concept.
- Keep these distinctions exact in code, docs, and issues.

## Documentation rules

- `docs/` is organized as modular independent documentation areas (`core/`, `conformance/`, `usage/`, `program/`, `planning/`) with shared `assets/`. Use standard Markdown links that work on GitHub and local Markdown viewers; keep cross-area paths relative to the repository layout.
- Do not commit editor/workspace state; `.gitignore` covers it.
- Keep `LP-REQ-*` IDs stable. When a requirement changes, update `docs/core/requirements/requirements.md`, `traceability.md`, and affected notes.
- Keep requirements canonical in `docs/core/requirements/requirements.md`; other notes should link to IDs rather than duplicate requirement tables.
- Clearly distinguish:
  - source-grounded program constraints;
  - Linkport requirements;
  - proposed architecture/implementation;
  - open questions and BAA-dependent items.
- Do not invent numeric thresholds or turn notional program metrics into fixed requirements. Label proposals.
- Update SVG diagrams and image paths if architecture changes.
- Do not treat Q&A boilerplate as acceptance of a design choice.
- Do not silently resolve unresolved tensions: Q95 vs Q24/Q25, Q37/Q38, trust/authority, BAA-dependent attack models, simulation fidelity, or ground-truth ownership.
- Keep core contract domain-neutral; domain-specific semantics belong in domain profile packs, not core branches (`LP-CON-006`).
- P2P wire formats, transport, routing, and discovery protocol are out of scope; the contract is transport-agnostic (`LP-CON-005`).
- Production/cross-domain requirements are Linkport proposals, not DICE program requirements or operational certification (`LP-CON-004`).
- Effectful actions require effect/risk/reversibility metadata and a valid authorization gate; Linkport does not implement policy/ROE/engagement/targeting decisions (`LP-CON-005`, `LP-REQ-025`, `LP-REQ-026`).
- Keep simulation/rehearsal/shadow/live modes explicit and preserve evaluator ground-truth separation (`LP-REQ-011`, `LP-REQ-027`).

## Ports and adapters dependency rules

Architecture is defined in [ADR-0001](docs/core/decisions/ADR-0001-ports-and-adapters.md), schema rules in [ADR-0002](docs/core/decisions/ADR-0002-schema-format-and-codegen.md), and entry-point/transport/simulation boundaries in [ADR-0003](docs/core/decisions/ADR-0003-entry-points-and-transport-boundaries.md). Enforce these dependency directions:

- **Contract (`contract/`)** imports only the standard library and its own helpers; `contract/schema/` may import one vetted pure-Go JSON Schema validator recorded in ADR-0002. No adapter, transport, RPC, vendor, model-runtime, or domain-profile imports.
- **Ports (`ports/`)** imports `contract/` only; defines public driving/northbound service interfaces and driven/southbound provider interfaces; no implementations/adapters.
- **Core (`endpoint/`)** imports `contract` and `ports` only. It must not import `adapters/`, `conformance/`, `domainprofiles/`, `testkit/`, transports, vendor SDKs, or model runtimes.
- **Driving adapters (`adapters/driving/`)** import `ports`/`contract` plus optional transport libraries; `testdriver` may import `conformance/harnessports/` to implement the conformance subject/driver port; `p2p` uses injected transport/codec interfaces and stays transport-agnostic.
- **Driven adapters (`adapters/driven/`)** import `ports`/`contract` plus vendor/protocol libraries; implement southbound ports. `adapters/driven/mock/` is the shipped reference mock backend.
- **Conformance library (`conformance/`)** imports `contract` (including `contract/schema`), `ports`, `conformance/harnessports`, conformance-local profile/report/runner packages, and contract-only `domainprofiles/` pack packages; never `endpoint/` internals or adapters in production files. `conformance/harnessports/` imports `contract` only. Conformance test files and `cmd/*` may import `testkit`, reference mocks, reference adapters under `adapters/driven/*` and `adapters/driving/{inproc,testdriver}` (depguard and `tools/archtest` enumerate the sanctioned packages), and the reference endpoint for subject-wiring tests (R11: wiring tests live under `conformance/`); `conformance/profiles/domain/` is the primary domain pack consumer.
- **Domain profiles (`domainprofiles/`)** import `contract/` only; no `conformance/`, `endpoint/`, adapter, or vendor imports (avoids cycle).
- **Testkit (`testkit/`)** provides test-only mocks/fakes/fixtures implementing public ports; production `contract/`, `ports/`, and `endpoint/` files must not import it; only tests and `cmd/*` wire it. Strict-package `_test.go` files (contract, contract/schema, ports, endpoint, domainprofiles, testkit, conformance/harnessports) may import `testkit` through scoped depguard `<pkg>-tests` rules; where importing `testkit` would create an import cycle (e.g. contract, contract/schema, ports), tests must use an external `<pkg>_test` package.
- **`cmd/*`** is composition-root only: wiring/configuration, no business logic; imports stdlib and Linkport packages only (no third-party transport/vendor libraries; enforced by archtest/depguard). `cmd/linkport-conformance` is the independent reference conformance CLI; `cmd/linkport-simulation-demo` is a finite deterministic local simulation demo; `cmd/linkport-endpoint` and HTTP/gRPC transport placeholders are deferred per ADR-0003 until a concrete transport/use case is chosen.
- **`schemas/`** is language-neutral JSON Schema 2020-12; no OpenAPI/Protobuf/transport/RPC definitions; Go types under `contract/` are generated/validated from it.
- **`tools/archtest/`** enforces dependency rules via `go list -deps -json ./...` allowlists (implemented in M0.8; `task archtest` and CI run it alongside depguard in `.golangci.yml`).
- Interfaces belong at the public boundary (`ports/`) because multiple implementers and an independent conformance hexagon must agree without importing each other; avoid `pkg/` and deep `internal/` layer trees; prefer domain-named packages.
- Domain-specific semantics belong in domain profile packs, not core branches (`LP-CON-006`). New protocols/vendors belong in adapters.
- Any violation of these dependency rules is an architecture defect unless an ADR explicitly changes the rule.

## Hexagonal build-from-core-outwards guide

Linkport follows ports-and-adapters/hexagonal architecture. Build from the **inside out**; do not start with transports, vendor SDKs, or domain-specific wiring.

1. **Contract first (`contract/`, `schemas/`):** define/validate descriptors, profiles, errors, events, version blocks, and invariants. Keep it pure; no I/O, adapters, transports, vendors, or domain-profile imports.
2. **Core use cases (`endpoint/`):** implement behavior in terms of `contract` types and `ports` interfaces: registration/lifecycle, dispatch, mode/authority gates, resource/time/link checks, failure/fallback, audit/telemetry. No technology choices.
3. **Ports (`ports/`):** define only purposeful conversations needed by the core boundary — driving/northbound service ports (called by external actors) and driven/southbound provider ports (called by the core). Keep interfaces small and expressed in contract terms; avoid speculative interfaces for internal helpers.
4. **In-memory adapters + testkit (`adapters/driven/mock/`, `testkit/`):** implement reference mocks/fakes behind driven ports and test the core without live models or network. `adapters/driven/mock` is shipped reference support; `testkit` is test-only.
5. **Conformance (`conformance/`):** build the separate conformance hexagon against public `ports/` and `conformance/harnessports/`; test through a driving testdriver, not endpoint internals. Include negative/mutant cases.
6. **Driven adapters (`adapters/driven/`):** implement real provider bindings behind driven ports. Adapters own technology/protocol/vendor mapping and map failures into structured contract errors; never leak provider types into core/contract.
7. **Driving adapters + composition roots (`adapters/driving/`, `cmd/`):** add transport/entry adapters last; `cmd/*` wires concrete adapters into the core/harness via explicit constructors. No business logic in `cmd`, no global singletons/service locators.
8. **Walking skeleton:** for a new capability, deliver the thinnest vertical slice end-to-end — contract/schema → core use case → port → in-memory adapter + test → conformance check → composition wiring — then broaden.

### Hexagonal patterns to keep

- **Dependency inversion:** core defines/consumes ports; adapters depend inward; core never imports outward.
- **Driving vs driven:** northbound/primary adapters drive the core; core drives southbound/secondary adapters.
- **Anti-corruption boundary:** adapter DTOs/protocol errors/provider objects never leak into `contract`/`ports`/`endpoint`; map at the adapter boundary.
- **Ports are public boundary surface:** `ports/` is intentionally public because multiple implementers and the independent conformance hexagon must agree without importing each other. Do not treat it as internal.
- **Test doubles are adapters too:** fakes/mocks implement ports; core tests stay fast, deterministic, offline.
- **Separate conformance hexagon:** harness drives implementations through public ports; never reaches into `endpoint/`.
- **Explicit lifecycle/state ownership:** one endpoint instance owns registry/sessions/mode/resource/audit context; no shared global truth.
- **Cancellation/error conventions:** effectful/long-running ports accept `context.Context`; return structured contract errors; honor deadlines/cancellation/idempotency.
- **No port explosion:** avoid interfaces with one implementation and no boundary need; internal logic can use concrete types until a real seam exists. The public `ports/` package is the deliberate exception.
- **No hidden orchestration:** coordination/control algorithms, policy/ROE decisions, P2P wire formats, and domain logic stay outside core.

### Anti-patterns to reject

- Starting with HTTP/gRPC/vendor/model adapters before contract/core behavior exists.
- Core or contract importing `adapters/`, `conformance/`, `domainprofiles/`, `testkit/`, transport, or vendor libraries.
- Domain-specific `if` branches in core instead of a domain profile pack.
- Exposing adapter-specific types or raw vendor errors through public ports.
- Tests that require live models/network for core behavior.
- Bypassing `cmd`/explicit constructors with package globals or hidden wiring.

## Engineering rules

- **Primary language:** Go (`go.mod` module `github.com/LatentLink/linkport`). Use the Go version already pinned in `go.mod`.
- **Normative contract:** language-neutral JSON Schema 2020-12 data schemas first (ADR-0002). Go structs/types are generated/validated from them, not the sole contract; OpenAPI/Protobuf belong to bindings, not `schemas/`. Use `task gen`/`task gen:check`; generated files carry the standard header. The in-repo generator is `tools/schemagen/` (stdlib only); only `contract/schema/` may import the approved validator.
- **Mock homes:** `adapters/driven/mock/` is the shipped reference mock backend/adapter; `testkit/` is test-only fakes/fixtures/assertions. Do not confuse them.
- **Deep hooks:** tensor/activation/logit/KV/steering work stays native (C/C++/Rust or engine-side). Go communicates via adapters, IPC, gRPC, or FFI.
- **Separation:** keep runtime wrapper code and conformance harness code separate. A wrapper API must not become the northbound contract.
- **Vendor neutrality:** do not couple the northbound contract to any specific engine, wrapper, model vendor, or transport.
- **Profiles:** closed/shallow profile must never require deep model access. Unsupported capabilities must fail explicitly.
- **Tests:** provide mock/reference agent and backend. Core conformance tests must run without live models or network access.
- **No central orchestration:** do not bake a central planner/broker/auctioneer into the contract.
- **Ground truth:** never expose evaluator-only data to agent-visible interfaces unless explicitly provided by the environment (`LP-REQ-011`); ownership of ground-truth separation remains unconfirmed.
- **External agents:** support wrapping externally provided/TA3 agents without assuming access to their model, wrapper, or engine.
- **License:** MIT. Preserve copyright/license notices when adapting external MIT code (e.g. Ollama or llama.cpp patterns).

## Go skills and workflow

Installed project-level Go skills (OpenCode discovers `.agents/skills/`):

- `.agents/skills/use-modern-go/` — JetBrains `use-modern-go` (Apache-2.0): version-gated modern Go syntax based on `go.mod`.
- `.agents/skills/go/` — spf13/go-skills `go` (MIT): idiomatic Go engineering, package/interface design, errors, concurrency, testing, layout.
- `.agents/skills/ATTRIBUTION.md` and per-skill `LICENSE` files record upstream sources/licenses.

Use these skills whenever writing, reviewing, refactoring, or debugging Go. Keep the `go` directive floor in `go.mod` authoritative; do not use features newer than the floor or raise it just for convenience.

Installed systems-thinking skills for architecture/system design and audits:

- `.agents/skills/systems-thinking-audit/` — structural audit of single/multi-agent systems (leverage points, feedback loops, emergent behavior, paradigm).
- `.agents/skills/systems-thinking-leverage/` — Meadows leverage hierarchy, feedback loops, archetypes, intervention strategy.
- `.agents/skills/thinking-cynefin/` — Cynefin complexity-domain classification for choosing analysis/experiment approaches.

They support reasoning and review; Linkport requirements, ADRs, conformance tests, and source-grounded evidence remain the authority.

## Roadmap and task workflow

- Read `ROADMAP.md` for milestone order, current position, dependencies, and exit gates.
- Read `TASKS.md` policies and pick/claim a task before implementing; keep task IDs stable.
- Use task metadata: `ID`, `Tags`, `Milestone`, `Details`, `Files`, `Acceptance`, `Verification`, `Blocked by`, `Blocked`.
- Remove completed task blocks from `TASKS.md` after verification; history remains in git.
- Update `ROADMAP.md` status/current position when a milestone state changes; link evidence.
- Update `docs/core/requirements/` and traceability when behavior/requirements change.
- Do not mark a task or milestone complete without passing acceptance/verification.
- Record architecture/boundary decisions in `docs/core/decisions/ADR-*.md`.

Use the **Taskfile** (Task v3.55.0) for local quality checks and CI equivalents; do not add a Makefile.

```bash
task tools        # install pinned Go tools into .bin (golangci-lint v2.16.0, govulncheck v1.11.0, goimports, actionlint)
task versions     # print Go, Task, and pinned tool versions
task fmt          # gofmt + goimports
task fmt:check
task tidy:check
task vet
task lint         # golangci-lint v2 (.golangci.yml)
task lint:smoke   # depguard rule smoke fixtures
task archtest     # architecture dependency-rule test (go list import graph)
task test:race    # go test -race -shuffle=on -count=1 -timeout=5m ./...
task cover        # coverage profile + func report + 75% threshold check
task build
task gen:check    # go generate + generated drift check
task vuln         # govulncheck -test ./...
task workflows    # actionlint
task docs:links   # Markdown link/anchor/reference/path check + checker unit tests
task check        # full local gate (includes archtest)
task run:conformance   # Linkport conformance CLI (CLI_ARGS after --; pass --list-profiles for profiles)
task demo:simulation   # deterministic local simulation demo
task clean        # remove .bin and coverage artifacts
```

Requirements for local work: Go 1.27.5+ (module floor is `go 1.27.5`; required for stdlib fix `GO-2026-7038`), Task v3.55.0. `GOTOOLCHAIN=local` is used for Taskfile tool installs and set workflow-wide in CI so builds and pinned tools use the selected Go toolchain. The CI workflows in `.github/workflows/` run the same quality baseline (format/tidy/gen, vet, archtest, lint, test/race/coverage, build, docs links, workflows) plus govulncheck and gated CodeQL/dependency review/Scorecard (private repositories skip Advanced Security features unless the repository variable `ENABLE_ADVANCED_SECURITY=true` is set). Go runtime modules and GitHub Actions are Dependabot-managed; Taskfile-pinned Go CLI tool versions are intentionally manual. Do not claim a command works until it has been run and passed.

## Test conventions

- Prefer standard `testing` with table-driven tests, subtests, `t.Helper`, `t.Cleanup`, `t.TempDir`.
- Run `go test -race -shuffle=on -count=1 -timeout=5m ./...`; use `t.Parallel()` only for isolated tests.
- Core conformance tests must run **without live models or network**; use `testkit` fakes and `adapters/driven/mock` reference mocks.
- Strict-package tests allowed to import `testkit` (R9): production files may never import `testkit`; tests importing it must avoid import cycles by using `package <pkg>_test` where the package under test is imported by `testkit`.
- Put fixtures/golden files under package `testdata/`; do not expose evaluator ground truth to agent-visible interfaces.
- Fuzz schema/descriptor/parser validation code; add targeted benchmarks for hot paths when they exist.
- Generated files must include the standard `// Code generated ... DO NOT EDIT.` header; `task gen:check` checks generated/schema drift.
- Keep `docs/conformance/evidence.md` updated with verification commands/results for completed tasks.

## Guardrails for agents

- Prefer small, independently testable packages; do not build a monolithic platform.
- Do not place coordination/control algorithms inside the contract package.
- Do not assume a specific inference engine, runtime wrapper, or model family.
- Do not assume closed models expose activations, logits, KV state, or internals.
- Do not assume a shared world model, global truth, or all-to-all communication.
- Do not require live models for basic tests; use mock/reference implementations.
- Do not let adapters/transports/vendor SDKs leak into `contract/`, `ports/`, or `endpoint/`.
- Do not put domain-specific logic in core; use domain profile packs or adapters.
- Do not put policy/ROE/engagement/targeting logic in Linkport; external authority services decide; Linkport enforces contract gates.
- Do not make P2P wire formats/transport/routing part of the core contract.
- Keep docs aligned with the contract; update traceability when requirements change.
- Ask before large architectural changes or changes that cross the contract boundary.

## Related repositories

- DICE source repository and capability stack: <https://github.com/LatentLink/latentlink-dice>
- Organization profile and community health files: <https://github.com/LatentLink/.github>
