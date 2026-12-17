// Package harnessports defines the conformance hexagon's own ports: the
// subject/test-driver port used to exercise an implementation, report/evidence
// sinks, clock/version inputs, and schema validation hooks. It depends on
// contract only and must not import endpoint internals or adapters.
package harnessports
