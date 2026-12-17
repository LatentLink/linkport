// Package testkit provides test-only in-memory fakes, fixtures, and test
// helpers implementing public ports. Core production paths must not import
// it; tests and composition roots may wire it. Core tests must run without
// live models or network access.
package testkit
