// Package endpoint is the core Linkport endpoint hexagon. It implements the
// northbound interior-port interface groups and dispatches through southbound
// driven ports using contract types only; it imports no adapters, transports,
// vendors, domain profiles, or conformance code.
//
// One Endpoint instance owns its registration, lifecycle, session, mode, and
// telemetry context; there is no global or shared endpoint state.
package endpoint
