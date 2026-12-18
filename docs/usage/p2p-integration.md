---
title: P2P Integration
status: draft
tags: [linkport, p2p, integration, guide]
---

# P2P Integration

Linkport does not define a P2P wire format, discovery, routing, or overlay protocol (`LP-CON-005`). `adapters/driving/p2p` is a transport- and codec-injected **driving bridge** that connects an external P2P overlay to the public Linkport driving ports.

The bridge carries **coordination** and **inter-agent mediation** frames only. It does not expose service-port calls (`Query`, `Observe`, `Command`, `Operation`, `Cancel`) or southbound inference-runtime calls over P2P.

## Boundary model

```text
P2P overlay / transport
        │  opaque frame bytes + peer attribution (Frame)
        ▼
adapters/driving/p2p Bridge
  - inbound: decode → validate → local ports
  - outbound: local-adaptor-owned queue messages → explicit single peer
        │
        ▼
public driving ports (CoordinationPort, AgentInteractionPort, ...)
        │
        ▼
endpoint core gates / telemetry / audit / providers
```

The bridge owns no coordination algorithm, routing table, peer discovery, or trust/identity decision. Those remain external (`LP-CON-003`, `LP-CON-005`).

## Plug direction and ownership

`ports.CoordinationPort` is a **single local queue** (`SendCoordinationMessage` enqueues; `ReceiveCoordinationMessages` drains). It does not itself encode direction.

- **Inbound coordination:** decode a peer frame → `SendCoordinationMessage` puts it in the local inbox for the local coordination component.
- **Outbound coordination:** `PumpOutbound` drains the queue and forwards **only** messages whose `from_adaptor` equals the configured `LocalAdaptorID`. Messages owned by other adaptors are requeued for local consumption (`P2P_COORDINATION_REQUEUE_ERROR` if requeue fails); requeues emit fresh event IDs and are pending, not delivered. Do not run multiple concurrent drainers against the same coordination queue; Convoy owns the single serialized drainer and admission/transport-side backpressure (Order-0 O0-04).
- **Identity binding (Order-0 O0-05):** the bridge currently does not compare `Frame.PeerID` to payload `from_adaptor`; in v1 PASO must supply authenticated transport peer identity and the bridge boundary must **reject** inbound frames whose payload cannot be bound (including local-adaptor-ID claims) before enqueue. No taint field exists in the contract; a taint marker requires a future contract extension. This is a precondition for enabling PASO.
- **Outbound inter-agent port:** none in v1 (Order-0 O0-14). Inbound `FrameInterAgent` maps to `AgentInteractionPort.MediateInterAgentMessage`, which validates/records/emits telemetry; the bridge must not add an outbound port or assume a wire response.
- **Protocol errors:** bridge decode/validation/transport failures return `*contract.StructuredError` with capability `p2p`; already-structured port errors pass through unchanged (preserving their capability); `Bridge.EncodeError` serializes the error envelope via the injected codec. Malformed frames and evaluator-only visibility fail closed with no enqueue/send.

## Containment, egress, and composition obligations

Linkport endpoint containment is unchanged and covers effectful service commands and live-mode transitions only (Order-0 O0-06). It does not gate `Interact`/`MediateInterAgentMessage`, memory I/O, or coordination enqueue/drain. Convoy/composition must check Quay `Host.EgressAllowed`/`ScopeEgressAllowed` before every outbound send and fail closed; queued-message behavior must be specified (drop-with-audit recommended because the queue is unbounded). Route exclusion around contained peers remains external policy.

## Single-peer scope rule

The bridge exposes **no broadcast or all-peers API**. Outbound `to_scope` must resolve to exactly one peer.

Default resolver: `peer://<id>` where `<id>` is non-empty and contains no whitespace, comma, or wildcard. Empty, group, broadcast, or otherwise unresolvable scopes fail with structured `INVALID_PEER_SCOPE` and the message is requeued, not sent. A custom `PeerResolver` may map another single-peer scheme but must still fail closed on ambiguity.

## Wiring example

```go
bridge, err := p2p.New(p2p.Config{
    Coordination:   ep, // ports.CoordinationPort
    Interaction:    ep, // ports.AgentInteractionPort
    Transport:      overlay, // implements p2p.Transport: Send(ctx, peerID, frame) error; Receive(ctx) (Frame, error)
    Codec:          p2p.JSONCodec{}, // reference only; wire format is yours
    LocalAdaptorID: manifest.AdaptorID,
})
if err != nil {
    return err
}

// Inbound: read one peer frame and route it into local ports.
if err := bridge.ReceiveAndHandle(ctx); err != nil {
    // map structured error back to the overlay using EncodeError.
    _, _ = bridge.EncodeError(err)
}

// Outbound: drain local-adaptor-owned queue messages to explicit peers.
sent, err := bridge.PumpOutbound(ctx)
_ = sent
_ = err
```

`p2p.JSONCodec` uses the contract JSON tags as a reference adapter codec; it is not a normative wire format.

## Related notes

- [Coordination plug](../core/contract/coordination-plug.md)
- [Agent interaction](../core/contract/agent-interaction.md)
- [ADR-0003: Entry Points, Simulation, and Transport Boundaries](../core/decisions/ADR-0003-entry-points-and-transport-boundaries.md)
