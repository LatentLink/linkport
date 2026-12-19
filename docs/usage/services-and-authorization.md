---
title: Services and Authorization
status: draft
tags: [linkport, usage, services, authorization, guide]
---

# Services and Authorization

This guide shows the service-port and authority-gate half of the public API: registering a read-only observation provider, running an authorized effectful command, tracking/cancelling a long-running operation, and reading mode, safety, resource/link/time, trust, and audit state. It uses the contract-only `generic` domain pack and the shipped reference bindings, so it runs offline without live models or network access.

For the underlying requirements and failure semantics, see [Service descriptor](../core/contract/service-descriptor.md), [Endpoint and service model](../core/architecture/endpoint-service-model.md), and [Authority and safety gate](../core/contract/authority-safety.md).

## Complete example

The following program uses the reference mocks and runs offline. It registers `platform.generic.observe` behind `adapters/driven/observation` and `platform.generic.action` behind `adapters/driven/action`, wires an external authority decider and constraint evaluator through `adapters/driven/policy`, and exercises query, stream, command, long-running operation, cancel, mode transition, containment, failure signal, and state/audit reads.

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/LatentLink/linkport/adapters/driven/action"
    "github.com/LatentLink/linkport/adapters/driven/mock"
    "github.com/LatentLink/linkport/adapters/driven/observation"
    policybinding "github.com/LatentLink/linkport/adapters/driven/policy"
    "github.com/LatentLink/linkport/contract"
    "github.com/LatentLink/linkport/domainprofiles"
    "github.com/LatentLink/linkport/domainprofiles/generic"
    "github.com/LatentLink/linkport/endpoint"
    "github.com/LatentLink/linkport/ports"
)

func main() {
    ctx := context.Background()
    now := func() time.Time {
        return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
    }

    backend := mock.New(mock.Config{Now: now})

    // External policy/authority decision. Linkport validates and enforces the
    // decision but does not decide policy, ROE, or engagement rules itself.
    authority, err := policybinding.New(policybinding.Config{
        Decider: policybinding.DeciderFunc(func(_ context.Context, req contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
            return contract.AuthorizationDecision{
                SchemaVersion:   req.SchemaVersion,
                ContractVersion: req.ContractVersion,
                AuthorizationID: req.AuthorizationID,
                Subject:         req.Subject,
                ServiceID:       req.ServiceID,
                ActionClass:     req.ActionClass,
                Scope:           req.Scope,
                ConstraintsRef:  req.ConstraintsRef,
                Mode:            req.Mode,
                Decision:        contract.AuthorizationDecisionGranted,
                Source:          contract.AuthorizationSourceLiveAuthority,
                PolicyRef:       req.PolicyRef,
                CorrelationID:   req.CorrelationID,
                Validity: contract.AuthorizationDecisionValidity{
                    ValidFrom:  new("2026-12-17T12:00:00Z"),
                    ValidUntil: "2026-12-17T13:00:00Z",
                },
                Reason: new("approved for example"),
            }, nil
        }),
        Now: now,
    })
    if err != nil {
        log.Fatal(err)
    }

    // External constraint/safety-envelope evaluator. It must confirm every
    // requested constraint reference; missing coverage fails closed.
    constraints, err := policybinding.NewConstraint(policybinding.ConstraintConfig{
        Decider: policybinding.ConstraintDeciderFunc(func(_ context.Context, req ports.ConstraintRequest) (ports.ConstraintDecision, error) {
            return ports.ConstraintDecision{
                Allowed:     true,
                CheckedRefs: append([]string(nil), req.ConstraintsRef...),
                Reason:      "within example envelope",
                Provenance:  contract.Provenance{Source: "example-constraint-evaluator"},
            }, nil
        }),
        Now: now,
    })
    if err != nil {
        log.Fatal(err)
    }

    ep, err := endpoint.New(endpoint.Options{
        Now:                now,
        AgentBackend:       backend,
        CapabilityProber:   backend,
        MemoryStore:        backend,
        SimulationProvider: backend,
        EventSink:          backend,
        Authority:          authority,
        Constraints:        constraints,
        ResourceLinkTime:   backend,
        Trust:              backend,
    })
    if err != nil {
        log.Fatal(err)
    }
    manifest := mock.DefaultManifest(contract.AccessProfileMockSimulated)
    if _, err := ep.Register(ctx, manifest); err != nil {
        log.Fatal(err)
    }
    if _, err := ep.Start(ctx); err != nil {
        log.Fatal(err)
    }

    pack := generic.DefaultPack()

    // Read-only observation service: query and ordered stream.
    observeDescriptor, ok := domainprofiles.FindDescriptor(pack, "platform.generic.observe")
    if !ok {
        log.Fatal("generic observe descriptor missing")
    }
    observer, err := observation.New(observation.Config{
        Query: func(context.Context, contract.ServiceInterfaceRequest) (map[string]any, error) {
            return map[string]any{"state": "nominal"}, nil
        },
        Stream: func(context.Context, contract.ServiceInterfaceRequest) ([]map[string]any, error) {
            return []map[string]any{{"frame": 1}, {"frame": 2}}, nil
        },
        Now: now,
    })
    if err != nil {
        log.Fatal(err)
    }
    if _, err := ep.RegisterService(ctx, observeDescriptor, observer); err != nil {
        log.Fatal(err)
    }
    queryResult, err := ep.Query(ctx, contract.ServiceInterfaceRequest{
        SchemaVersion:   contract.DefaultSchemaVersion,
        ContractVersion: contract.DefaultContractVersion,
        RequestID:       "query-001",
        ServiceID:       observeDescriptor.ServiceID,
        Interface:       contract.ServiceInterfaceQuery,
        CorrelationID:   "corr-query-001",
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("query:", queryResult.Payload)
    frames, err := ep.Stream(ctx, contract.ServiceInterfaceRequest{
        SchemaVersion:   contract.DefaultSchemaVersion,
        ContractVersion: contract.DefaultContractVersion,
        RequestID:       "stream-001",
        ServiceID:       observeDescriptor.ServiceID,
        Interface:       contract.ServiceInterfaceStream,
        CorrelationID:   "corr-stream-001",
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("stream frames:", len(frames))

    // Effectful action service: authorization + constraints run before dispatch.
    actionDescriptor, ok := domainprofiles.FindDescriptor(pack, "platform.generic.action")
    if !ok {
        log.Fatal("generic action descriptor missing")
    }
    executor, err := action.New(action.Config{
        Executor: action.ExecutorFunc(func(_ context.Context, req contract.CommandRequest) (action.Outcome, error) {
            if req.Arguments["long"] == true {
                return action.Outcome{OperationID: "op-001"}, nil
            }
            return action.Outcome{CompletionEvidence: map[string]any{"moved": true}}, nil
        }),
        Now: now,
    })
    if err != nil {
        log.Fatal(err)
    }
    if _, err := ep.RegisterService(ctx, actionDescriptor, executor); err != nil {
        log.Fatal(err)
    }

    authRequest := contract.AuthorizationRequest{
        SchemaVersion:   actionDescriptor.SchemaVersion,
        ContractVersion: actionDescriptor.ContractVersion,
        AuthorizationID: "auth-001",
        Subject:         manifest.AdaptorID,
        ServiceID:       actionDescriptor.ServiceID,
        ActionClass:     actionDescriptor.Effect.EffectClass,
        Scope:           *actionDescriptor.Authority.AuthorizationScope,
        ConstraintsRef:  actionDescriptor.ConstraintsRef,
        Mode:            contract.ModeSimulation,
        PolicyRef:       actionDescriptor.Authority.PolicyRef,
        CorrelationID:   "corr-action-001",
    }
    decision, err := ep.RequestAuthorization(ctx, authRequest)
    if err != nil {
        log.Fatal(err)
    }
    command := contract.CommandRequest{
        SchemaVersion:     actionDescriptor.SchemaVersion,
        ContractVersion:   actionDescriptor.ContractVersion,
        CommandID:         "cmd-001",
        ServiceID:         actionDescriptor.ServiceID,
        Mode:              contract.ModeSimulation,
        CorrelationID:     "corr-action-001",
        Deadline:          now().Add(2 * time.Minute).Format(time.RFC3339),
        IdempotencyKey:    "cmd-001-idempotency-key",
        Arguments:         map[string]any{"target": "waypoint-1"},
        AuthorizationRef:  new(decision.AuthorizationID),
        PreconditionsRef:  actionDescriptor.Semantics.PreconditionsRef,
        PostconditionsRef: actionDescriptor.Semantics.PostconditionsRef,
    }
    result, err := ep.Command(ctx, command)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("command:", result.Status, result.CompletionEvidence)

    // Long-running command, operation lookup, and cancellation.
    longCommand := command
    longCommand.CommandID = "cmd-002"
    longCommand.CorrelationID = "corr-action-002"
    longCommand.IdempotencyKey = "cmd-002-idempotency-key"
    longCommand.Arguments = map[string]any{"target": "waypoint-2", "long": true}
    authRequest.AuthorizationID = "auth-002"
    authRequest.CorrelationID = "corr-action-002"
    decision, err = ep.RequestAuthorization(ctx, authRequest)
    if err != nil {
        log.Fatal(err)
    }
    longCommand.AuthorizationRef = new(decision.AuthorizationID)
    accepted, err := ep.Command(ctx, longCommand)
    if err != nil {
        log.Fatal(err)
    }
    operationID := *accepted.OperationID
    operation, err := ep.Operation(ctx, actionDescriptor.ServiceID, operationID)
    if err != nil {
        log.Fatal(err)
    }
    cancelled, err := ep.Cancel(ctx, contract.CancelRequest{
        SchemaVersion:   contract.DefaultSchemaVersion,
        ContractVersion: contract.DefaultContractVersion,
        CancelID:        "cancel-001",
        OperationID:     operationID,
        ServiceID:       actionDescriptor.ServiceID,
        CorrelationID:   "corr-cancel-001",
        Reason:          "operator stop",
        Mode:            contract.ModeSimulation,
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("operation:", operation.Status, "cancel:", cancelled.Status)

    // Mode transition, containment, failure signaling, and state/audit reads.
    transition, err := ep.TransitionMode(ctx, contract.ModeTransition{
        SchemaVersion:   contract.DefaultSchemaVersion,
        ContractVersion: contract.DefaultContractVersion,
        FromMode:        contract.ModeSimulation,
        ToMode:          contract.ModeRehearsal,
        Reason:          "rehearsal drill",
        Timestamp:       now().Format(time.RFC3339),
        CorrelationID:   new("corr-mode-001"),
    })
    if err != nil {
        log.Fatal(err)
    }
    health, err := ep.Contain(ctx, contract.ContainmentRequest{
        RequestID:  "contain-001",
        Reason:     "operator drill",
        Provenance: contract.Provenance{Source: "example"},
    })
    if err != nil {
        log.Fatal(err)
    }
    if err := ep.EmitFailureSignal(ctx, contract.FailureSignal{
        SignalID:   "signal-001",
        SignalType: contract.SignalTypeUncertainty,
        Message:    "example uncertainty",
        Provenance: contract.Provenance{Source: "example"},
    }); err != nil {
        log.Fatal(err)
    }
    budgets, err := ep.ResourceBudgets(ctx)
    if err != nil {
        log.Fatal(err)
    }
    linkState, err := ep.LinkState(ctx)
    if err != nil {
        log.Fatal(err)
    }
    timebase, err := ep.Timebase(ctx)
    if err != nil {
        log.Fatal(err)
    }
    trust, err := ep.TrustEvidence(ctx)
    if err != nil {
        log.Fatal(err)
    }
    audits, err := ep.AuditEvents(ctx)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("mode:", transition.ToMode, "health:", health.State,
        "budgets:", len(budgets), "link:", linkState.LinkState,
        "timebase:", timebase.TimebaseID, "trust:", trust.CredentialStatus,
        "audits:", len(audits))
}
```

Expected output on the reference mocks:

```text
query: map[state:nominal]
stream frames: 2
command: succeeded map[moved:true]
operation: accepted cancel: cancelled
mode: rehearsal health: degraded budgets: 1 link: connected timebase: endpoint-utc trust: valid audits: 11
```

## Key behaviors to preserve

- **Read-only services** declare `query`/`observe`/`subscribe`/`stream`/`event` and are exposed through `Query`, `Observe`, and `Stream`. `subscribe` routes through `Observe`; `event` routes through `Stream`. Results are agent-visible; evaluator-only results are refused.
- **Effectful services** declare `command`/`long_running`/`cancel` plus full effect, authority, semantics, constraint, timing, resource, link, failure, telemetry, and trust metadata. `RegisterService` validates the descriptor and compatibility before accepting it.
- **Commands require `authorization_ref`**, must match the current endpoint mode, and pass readiness checks (deadline, resource budget, link state, trust identity when required), external authorization, external constraint coverage, and pre-dispatch re-validation before the provider sees the call.
- **Pre-authorized leases** are provided with `ProvisionAuthorizationLease` using a decision whose `source` is `pre_authorized_lease`, `decision` is `granted`, and `validity` covers the execution time. The lease must match the request's subject, service, action class, scope, mode, and constraints, and the service descriptor must allow `authority.lease_allowed=true`. Explicit authority denials never fall back to a lease.
- **Cancellation** has no `authorization_ref` requirement and remains available after `Contain`, `Abort`, or `Override`; lifecycle, mode, registration, cancellation support, and audit checks still apply.
- **Contain, Abort, and Override** move health to `degraded` and latch effectful commands blocked. Recovery requires `Deregister` → `Register` → `Start` (`Start` alone does not clear the latch); deregistration also clears leases and registered service ports, so re-register services and leases as needed. `ReleaseContainment` clears reversible containment only and preserves Abort/Override safety latches (refused with `SAFETY_LATCH_ACTIVE` while latched). `Override` and `Abort` are operator safety hooks; policy/ROE decisions remain external.
- **Audit and telemetry** record authorization decisions/refusals, constraint checks, commands, cancellation, mode transitions, failure signals, containment/fallback, and safety hooks. Read them with `AuditEvents` and `Events`.

## Related notes

- [Quickstart](quickstart.md)
- [Access-profile adapters](access-profile-adapters.md)
- [Recipes](recipes.md)
- [Troubleshooting](troubleshooting.md)
- [Authority and safety gate](../core/contract/authority-safety.md)
- [Service descriptor](../core/contract/service-descriptor.md)
- [Failure, containment, telemetry](../core/contract/failure-containment-telemetry.md)
