---
title: Resource, Time, and Link Envelope
status: draft
tags: [linkport, contract, resource, time, link]
---

# Resource, Time, and Link Envelope

## Purpose

Production mission systems operate under resource, timing, and connectivity constraints. The contract must let services declare and respect these constraints without prescribing transport or wire format.

## Resource envelope

Service descriptors and endpoint manifests may declare:

- compute budget and priority;
- energy/fuel/battery budget;
- thermal limits;
- storage budget;
- bandwidth/message budget;
- shared resource references and allocation constraints.

The adaptor exposes resource usage/availability telemetry and respects declared budgets. Resource scheduling/allocation algorithms remain outside the contract.

## Timing

- service deadlines and latency budgets;
- freshness/validity window for observations/context;
- monotonic timebase and timestamp provenance;
- long-running operation status, deadlines, cancellation, and completion evidence;
- stale-data signaling and degraded-mode behavior.

The contract does not assume a single global clock; timebase references are explicit.

## Link and connectivity

Transport, routing, discovery, and wire formats are out of scope. The contract may expose:

- link/connectivity state (connected, intermittent, degraded, partitioned, offline);
- contact windows / store-and-forward capability references;
- delay/disruption tolerance and required connectivity class;
- local-only operation and eventual synchronization behavior;
- explicit failure/degraded events when obligations cannot be met.

P2P overlay implementations provide link status/constraints through southbound profiles; the core contract stays transport-agnostic.

## Degraded/offline operation

- Services declare whether they can operate offline or with stale data.
- The adaptor emits degraded/offline events and exposes local-mode state.
- No silent success when a deadline, freshness constraint, or budget cannot be met.
- Fallback/safe behavior is declared per service and mode.

## Contract surface

- Normative schemas: `resource-budget.schema.json`, `link-state.schema.json`, and `timebase.schema.json` with fixtures and semantic validators.
- Ports: `ports.ResourceLinkTimePort` (northbound) and `ports.ResourceLinkTimeProvider` (southbound) expose `ResourceBudgets`, `LinkState`, and `Timebase`.
- Endpoint defaults when no provider is configured: empty budgets, a connected link status snapshot, and an `endpoint-utc` timestamp with `monotonic=false` and no invented freshness/validity values.
- Degraded/partitioned/offline link states are tracked per source with trust degradation and set degraded lifecycle health with a combined reason (for example `link: offline; trust: revoked`) and a `link_state` event emitted on state transitions only. Recovery clears only the recovered source; containment/abort/override degradation is operator-initiated and is never cleared by link/trust recovery. Read-only link/trust polls only update health in `running`/`degraded` states (never activating registered/stopped/stopping/failed endpoints), and `Start`/`Stop` reset operational degradation tracking. No transport or scheduling algorithm is prescribed.
- Duration metadata (`timebase` freshness/validity_window and service timing/deadline/latency/delay fields) follows the schema-declared duration grammar (compounded `ns`/`us`/`µs`/`ms`/`s`/`m`/`h`, non-negative, no leading sign); semantic validation matches that grammar.

## Operational enforcement

- Over-budget resource reports (`usage > budget`) mark endpoint health degraded with a `resource: over_budget: ...` reason and emit a `resource_budget` event with over-budget resource IDs; returning within budget clears the resource degraded source. Invalid budget reports fail closed into degraded health with a `resource: invalid` state and event. Effectful command readiness re-checks live resource budgets and refuses with structured `RESOURCE_BUDGET_EXHAUSTED` before authorization/dispatch (and again before dispatch) while any budget is over; recovery restores command readiness. Budget exhaustion does not block read-only service/poll interfaces or cancellation.
- Command and long-running-operation deadlines must be valid RFC3339 timestamps; an effectful command whose deadline has elapsed is refused with structured `COMMAND_DEADLINE_EXPIRED` before authorization/dispatch and audited. Readiness is re-checked immediately before dispatch so deadline expiry during an external authority call is refused.
- Effectful command readiness checks the live `LinkState` provider on each command (no stale cache): degraded/partitioned/offline link state blocks commands unless the service descriptor is `offline_capable`; intermittent link handling respects `required_connectivity`; provider errors or invalid link states fail closed with no provider dispatch, and incompatible state is structured `LINK_DEGRADED`.
- Read-only resource/link/time polls remain non-activating for registered/stopped lifecycles; `Start`/`Stop` reset operational tracking.

## Requirements

- `LP-REQ-028` — expose resource/link/time metadata and budgets, degraded/offline state, without prescribing transport/wire format.
- `LP-REQ-022` — structured errors/no silent success.
- `LP-REQ-030` — dynamic service/capability change and fallback.
- `LP-REQ-035` — preserve DICE sparse/partial/no-shared-truth properties.

See [Service descriptor](service-descriptor.md), [Production context](../../program/context/production-context.md), and [Requirements](../requirements/requirements.md).
