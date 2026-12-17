package trust

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/ports"
)

// Config configures a generic trust/identity provider.
type Config struct {
	Evidence func(ctx context.Context) (contract.TrustEvidence, error)
	Now      func() time.Time
	Source   string
	Version  string
}

// Provider adapts a trust-evidence callback to ports.TrustProvider.
type Provider struct {
	evidence func(ctx context.Context) (contract.TrustEvidence, error)
	now      func() time.Time
	source   string
	version  string
	errorSeq atomic.Uint64
}

var _ ports.TrustProvider = (*Provider)(nil)

// New constructs a trust provider. An evidence callback is required.
func New(config Config) (*Provider, error) {
	if config.Evidence == nil {
		return nil, errors.New("trust: evidence callback is required")
	}
	now := config.Now
	if now == nil {
		now = time.Now
	}
	source := config.Source
	if source == "" {
		source = "trust-adapter"
	}
	version := config.Version
	if version == "" {
		version = "1.0.0"
	}
	return &Provider{
		evidence: config.Evidence,
		now:      func() time.Time { return now().UTC() },
		source:   source,
		version:  version,
	}, nil
}

// TrustEvidence returns normalized and validated trust/identity evidence.
func (p *Provider) TrustEvidence(ctx context.Context) (contract.TrustEvidence, error) {
	evidence, err := p.evidence(ctx)
	if err != nil {
		return contract.TrustEvidence{}, p.mapBackendError(err)
	}
	evidence = cloneEvidence(evidence)
	if evidence.SchemaVersion == "" {
		evidence.SchemaVersion = contract.DefaultSchemaVersion
	}
	if evidence.ContractVersion == "" {
		evidence.ContractVersion = contract.DefaultContractVersion
	}
	if evidence.Provenance.Source == "" {
		evidence.Provenance.Source = p.source
	}
	if evidence.Provenance.Version == nil {
		evidence.Provenance.Version = new(p.version)
	}
	if err := contract.ValidateTrustEvidence(evidence); err != nil {
		return contract.TrustEvidence{}, p.newError(contract.ErrorCategoryBackendError, "INVALID_TRUST_EVIDENCE", err.Error(), "trust", false, err)
	}
	return evidence, nil
}

func cloneEvidence(evidence contract.TrustEvidence) contract.TrustEvidence {
	evidence.AttestationRef = clonePtr(evidence.AttestationRef)
	evidence.RevocationRef = clonePtr(evidence.RevocationRef)
	evidence.Provenance.Version = clonePtr(evidence.Provenance.Version)
	evidence.Provenance.ContextRef = clonePtr(evidence.Provenance.ContextRef)
	evidence.Provenance.Confidence = clonePtr(evidence.Provenance.Confidence)
	return evidence
}

func clonePtr[T any](value *T) *T {
	if value == nil {
		return nil
	}
	return new(*value)
}

func (p *Provider) mapBackendError(err error) *contract.StructuredError {
	if structured, ok := errors.AsType[*contract.StructuredError](err); ok && structured != nil {
		return structured
	}
	category := contract.ErrorCategoryBackendError
	retryable := false
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		category = contract.ErrorCategoryTimeout
		retryable = true
	case errors.Is(err, context.Canceled):
		category = contract.ErrorCategoryTimeout
	}
	return p.newError(category, "TRUST_EVIDENCE_ERROR", err.Error(), "trust", retryable, err)
}

func (p *Provider) newError(category, code, message, capability string, retryable bool, cause error) *contract.StructuredError {
	details := map[string]any{}
	if cause != nil {
		details["cause"] = cause.Error()
	}
	envelope := contract.ErrorEnvelope{
		ErrorID:         fmt.Sprintf("trust-err-%d", p.errorSeq.Add(1)),
		Code:            code,
		Category:        category,
		Message:         message,
		Retryable:       retryable,
		Details:         details,
		Timestamp:       p.now().Format(time.RFC3339),
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}
	if capability != "" {
		envelope.Capability = new(capability)
	}
	return contract.NewStructuredError(envelope, cause)
}
