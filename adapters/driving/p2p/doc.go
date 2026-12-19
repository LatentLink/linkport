// Package p2p provides a transport- and codec-injected driving bridge between
// a P2P overlay and the public Linkport driving ports. It exposes the
// queue-draining PumpOutbound reference helper and the per-message egress-gated
// SendOutbound helper. It does not define a wire protocol, peer discovery,
// routing, or a broadcast primitive. See docs/usage/p2p-integration.md for the
// wiring model.
package p2p
