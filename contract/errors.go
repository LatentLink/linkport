package contract

import (
	"errors"
	"fmt"

	"github.com/LatentLink/linkport/contract/schema"
)

// StructuredError carries a structured contract error envelope as a Go error.
type StructuredError struct {
	Envelope ErrorEnvelope
	cause    error
}

// NewStructuredError wraps a structured error envelope and optional cause.
func NewStructuredError(envelope ErrorEnvelope, cause error) *StructuredError {
	return &StructuredError{Envelope: envelope, cause: cause}
}

// Error implements error.
func (e *StructuredError) Error() string {
	if e == nil {
		return "contract error"
	}
	if e.Envelope.Message == "" {
		return fmt.Sprintf("%s (%s)", e.Envelope.Category, e.Envelope.Code)
	}
	return fmt.Sprintf("%s (%s): %s", e.Envelope.Category, e.Envelope.Code, e.Envelope.Message)
}

// Unwrap returns the underlying cause, if any.
func (e *StructuredError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// ValidateErrorEnvelope validates structured-error semantics beyond JSON
// Schema (LP-REQ-022, INV-07). Documented category constants are provided
// above; other non-empty declared categories remain permitted.
func ValidateErrorEnvelope(e schema.ErrorEnvelope) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	appendErr(validateRequired("error_id", e.ErrorID))
	appendErr(validateRequired("code", e.Code))
	appendErr(validateRequired("category", e.Category))
	appendErr(validateRequired("message", e.Message))
	appendErr(validateOptional("capability", e.Capability))
	appendErr(validateTimestamp("timestamp", e.Timestamp))
	appendErr(validateVersionFields(e.SchemaVersion, e.ContractVersion, e.ManifestVersion))
	return errors.Join(errs...)
}
