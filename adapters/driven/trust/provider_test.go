package trust_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/LatentLink/linkport/adapters/driven/trust"
	"github.com/LatentLink/linkport/contract"
)

func fixedNow() time.Time {
	return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
}

func TestNewRequiresEvidenceCallback(t *testing.T) {
	if _, err := trust.New(trust.Config{}); err == nil {
		t.Fatal("New() without evidence callback returned nil error")
	}
}

func TestTrustEvidenceNormalizesAndClones(t *testing.T) {
	ctx := context.Background()
	evidence := contract.TrustEvidence{
		EvidenceID:       "trust://generic/1",
		IdentityRef:      "identity://generic",
		CredentialStatus: contract.CredentialStatusValid,
		Provenance:       contract.TrustEvidenceProvenance{Confidence: new(0.9)},
	}
	provider, err := trust.New(trust.Config{
		Evidence: func(context.Context) (contract.TrustEvidence, error) { return evidence, nil },
		Now:      fixedNow,
		Source:   "generic-trust",
		Version:  "2.0.0",
	})
	if err != nil {
		t.Fatalf("trust.New() error = %v", err)
	}
	got, err := provider.TrustEvidence(ctx)
	if err != nil {
		t.Fatalf("TrustEvidence() error = %v", err)
	}
	if err := contract.ValidateTrustEvidence(got); err != nil {
		t.Fatalf("TrustEvidence() invalid: %v", err)
	}
	if got.Provenance.Source != "generic-trust" || got.Provenance.Version == nil || *got.Provenance.Version != "2.0.0" {
		t.Fatalf("TrustEvidence() provenance = %+v", got.Provenance)
	}
	if evidence.Provenance.Source != "" || evidence.SchemaVersion != "" {
		t.Fatalf("provider mutated callback evidence: %+v", evidence)
	}
}

func TestTrustEvidenceErrors(t *testing.T) {
	ctx := context.Background()
	provider, err := trust.New(trust.Config{
		Evidence: func(context.Context) (contract.TrustEvidence, error) {
			return contract.TrustEvidence{}, context.DeadlineExceeded
		},
		Now: fixedNow,
	})
	if err != nil {
		t.Fatalf("trust.New() error = %v", err)
	}
	_, err = provider.TrustEvidence(ctx)
	structured, ok := errors.AsType[*contract.StructuredError](err)
	if !ok || structured.Envelope.Category != contract.ErrorCategoryTimeout || !structured.Envelope.Retryable {
		t.Fatalf("TrustEvidence() timeout error = %v", err)
	}

	invalidProvider, err := trust.New(trust.Config{
		Evidence: func(context.Context) (contract.TrustEvidence, error) {
			return contract.TrustEvidence{CredentialStatus: contract.CredentialStatusUnknown}, nil
		},
		Now: fixedNow,
	})
	if err != nil {
		t.Fatalf("trust.New() error = %v", err)
	}
	_, err = invalidProvider.TrustEvidence(ctx)
	structured, ok = errors.AsType[*contract.StructuredError](err)
	if !ok || structured.Envelope.Category != contract.ErrorCategoryBackendError {
		t.Fatalf("TrustEvidence() invalid error = %v", err)
	}

	explicit := contract.NewStructuredError(contract.ErrorEnvelope{
		ErrorID:         "trust-err",
		Code:            "TRUST_UNAVAILABLE",
		Category:        contract.ErrorCategoryBackendError,
		Message:         "external trust service unavailable",
		Timestamp:       "2026-12-17T12:00:00Z",
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
	}, nil)
	explicitProvider, err := trust.New(trust.Config{
		Evidence: func(context.Context) (contract.TrustEvidence, error) {
			return contract.TrustEvidence{}, explicit
		},
		Now: fixedNow,
	})
	if err != nil {
		t.Fatalf("trust.New() error = %v", err)
	}
	_, err = explicitProvider.TrustEvidence(ctx)
	if structured, ok := errors.AsType[*contract.StructuredError](err); !ok || structured == nil || structured.Envelope.Message != explicit.Envelope.Message {
		t.Fatalf("explicit structured error changed: %v", err)
	}

	typedNilProvider, err := trust.New(trust.Config{
		Evidence: func(context.Context) (contract.TrustEvidence, error) {
			var typedNil *contract.StructuredError
			return contract.TrustEvidence{}, typedNil
		},
		Now: fixedNow,
	})
	if err != nil {
		t.Fatalf("trust.New() error = %v", err)
	}
	_, err = typedNilProvider.TrustEvidence(ctx)
	structured, ok = errors.AsType[*contract.StructuredError](err)
	if !ok || structured == nil || structured.Envelope.Code != "TRUST_EVIDENCE_ERROR" {
		t.Fatalf("typed-nil TrustEvidence() error = %v", err)
	}
}
