---
title: Recipes
status: draft
tags: [linkport, usage, recipes, examples]
---

# Recipes

Short, task-focused patterns for common Linkport integrations. The complete runnable examples live in [Quickstart](quickstart.md), [Services and authorization](services-and-authorization.md), and [Access-profile adapters](access-profile-adapters.md).

## Run production/domain profiles with fresh subjects

Production and domain profiles run the shared containment check and end the subject contained/degraded. Repeated runs must use a fresh endpoint/backend subject, or explicitly re-register with the caller's own manifest. For an already-registered subject the harness never swaps in its own manifest; if the subject is unregistered, the harness registers its reference manifest.

```go
profiles := []harnessports.Profile{
    production.NewSafetyEffectful(),
    production.NewDegradedOffline(),
    production.NewResourceTiming(),
    production.NewLiveSimulation(),
    production.NewTrustAudit(),
    production.NewCrossDomain(),
    domain.NewGeneric(),
    domain.NewAir(),
}
for _, profile := range profiles {
    ep, err := buildReferenceEndpoint(ctx) // fresh mock/endpoint subject per profile
    if err != nil {
        log.Fatal(err)
    }
    r, err := runner.New(runner.Config{
        Subject: testdriver.NewFromAll(ep),
        Profile: profile,
    })
    if err != nil {
        log.Fatal(err)
    }
    report, err := r.Run(ctx)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(report.Profile, report.Passed)
}
```

The CLI (`cmd/linkport-conformance`) already does this fresh-subject-per-profile loop; see [Conformance CLI](conformance-cli.md).

## Provision a fail-closed pre-authorized lease

When an external authority is unreachable (or `endpoint.Options.Authority` is unset), effectful commands fail closed unless a valid pre-authorized lease matches the request. Explicit authority denials never fall back to a lease, and a reachable authority decision is used instead of consulting a lease. The service descriptor must allow leases (`authority.lease_allowed=true`).

```go
// Given a registered ep and effectful descriptor (for example
// platform.generic.action) in simulation mode:
lease := contract.AuthorizationDecision{
    SchemaVersion:   actionDescriptor.SchemaVersion,
    ContractVersion: actionDescriptor.ContractVersion,
    AuthorizationID: "lease-001",
    Subject:         manifest.AdaptorID,
    ServiceID:       actionDescriptor.ServiceID,
    ActionClass:     actionDescriptor.Effect.EffectClass,
    Scope:           *actionDescriptor.Authority.AuthorizationScope,
    ConstraintsRef:  actionDescriptor.ConstraintsRef,
    Mode:            contract.ModeSimulation,
    Decision:        contract.AuthorizationDecisionGranted,
    Source:          contract.AuthorizationSourcePreAuthorizedLease,
    PolicyRef:       actionDescriptor.Authority.PolicyRef,
    CorrelationID:   "corr-lease-001",
    Validity: contract.AuthorizationDecisionValidity{
        ValidFrom:  new("2026-12-17T12:00:00Z"),
        ValidUntil: "2026-12-17T13:00:00Z",
    },
    Reason: new("pre-authorized for comms-denied window"),
}
if err := ep.ProvisionAuthorizationLease(ctx, lease); err != nil {
    log.Fatal(err)
}

// The command names the lease's authorization_id; request constraints may
// augment but never replace descriptor constraints.
command.AuthorizationRef = new(lease.AuthorizationID)
result, err := ep.Command(ctx, command)
```

`LeaseAllowed` is enforced at provisioning (when the service is already registered), at `RequestAuthorization`, and at command dispatch. An expired, out-of-scope, subject-mismatched, wrong-mode, or under-constrained lease is refused.

## Add a custom constraint/safety-envelope evaluator

Implement `ports.ConstraintEvaluator` or wrap an external decider with `adapters/driven/policy.NewConstraint`. Return `Allowed: true` only after checking every requested reference and report all checked refs in `CheckedRefs`.

```go
constraints, err := policy.NewConstraint(policy.ConstraintConfig{
    Decider: policy.ConstraintDeciderFunc(func(_ context.Context, req ports.ConstraintRequest) (ports.ConstraintDecision, error) {
        // Call the external safety-envelope/geofence/policy evaluator here.
        // Policy/ROE decisions stay outside Linkport.
        return ports.ConstraintDecision{
            Allowed:     true,
            CheckedRefs: append([]string(nil), req.ConstraintsRef...),
            Reason:      "all constraints satisfied",
            Provenance:  contract.Provenance{Source: "external-envelope-checker"},
        }, nil
    }),
})
```

Pass it as `endpoint.Options.Constraints`. Denial, error/timeout, or incomplete `CheckedRefs` coverage refuses the command before provider dispatch and emits `audit_constraint` evidence.

## Wire an environment-defined simulation provider

Register sensors/tools/actuators on `simulation.Environment`, pass it as `endpoint.Options.SimulationProvider`, and declare the same names in the manifest's `SimulationIO` lists.

```go
sim := simulation.New(simulation.Config{Now: now, Source: "mission-sim"})
if err := sim.RegisterSensor("battery", func(context.Context) (map[string]any, error) {
    return map[string]any{"level": 0.93}, nil
}); err != nil {
    log.Fatal(err)
}
if err := sim.RegisterActuator("move", func(_ context.Context, action contract.SimulationIO) (map[string]any, error) {
    return map[string]any{"moved": true, "delta": action.Arguments["delta"]}, nil
}); err != nil {
    log.Fatal(err)
}
manifest.SimulationIO = contract.CapabilityManifestSimulationIO{
    Sensors:   []string{"battery"},
    Actuators: []string{"move"},
}
```

See [Local simulation demo](simulation-demo.md) for the complete deterministic scenario and ground-truth separation check.

## Recover after containment, abort, or override

`Contain`, `Abort`, and `Override` move health to `degraded` and latch effectful commands blocked. Cancellation remains available so an operator can stop in-flight operations. `Start` alone does not clear the latch: the endpoint is still registered, and `Register` on a registered endpoint fails with `ALREADY_REGISTERED`. To resume effectful commands, call `Deregister`, then `Register` with a valid manifest and `Start` again. Deregistration clears leases, cached authorization state, and registered service ports, so register services again after recovery.

```go
if err := ep.Deregister(ctx); err != nil {
    log.Fatal(err)
}
if _, err := ep.Register(ctx, manifest); err != nil {
    log.Fatal(err)
}
if _, err := ep.Start(ctx); err != nil {
    log.Fatal(err)
}
// Re-register service descriptors/providers and provision any needed leases.
```

## Related notes

- [Services and authorization](services-and-authorization.md)
- [Access-profile adapters](access-profile-adapters.md)
- [Troubleshooting](troubleshooting.md)
- [Conformance CLI](conformance-cli.md)
