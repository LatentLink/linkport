package testkit

import (
	"context"
	"errors"
	"slices"
	"sync"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// Authority is a test-only fake implementing ports.AuthorityPort.
type Authority struct {
	mu       sync.Mutex
	decision contract.AuthorizationDecision
	has      bool
	err      error
	requests []contract.AuthorizationRequest
}

var _ ports.AuthorityPort = (*Authority)(nil)

// NewAuthority constructs a test-only Authority fake.
func NewAuthority() *Authority {
	return &Authority{}
}

// SetDecision configures the decision returned by Authorize.
func (a *Authority) SetDecision(decision contract.AuthorizationDecision) {
	a.mu.Lock()
	a.decision = decision
	a.has = true
	a.err = nil
	a.mu.Unlock()
}

// SetError configures an error (for example authority unreachable).
func (a *Authority) SetError(err error) {
	a.mu.Lock()
	a.err = err
	a.mu.Unlock()
}

// Requests returns a copy of recorded authorization requests.
func (a *Authority) Requests() []contract.AuthorizationRequest {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.requests)
}

// Authorize returns the configured decision/error or an explicit fake error.
func (a *Authority) Authorize(_ context.Context, request contract.AuthorizationRequest) (contract.AuthorizationDecision, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.requests = append(a.requests, request)
	if a.err != nil {
		return contract.AuthorizationDecision{}, a.err
	}
	if !a.has {
		return contract.AuthorizationDecision{}, errors.New("testkit: no authority decision configured")
	}
	return a.decision, nil
}
