package contract

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

func validateRequired(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s must not be empty", field)
	}
	return nil
}

func validateOptional(field string, value *string) error {
	if value != nil && strings.TrimSpace(*value) == "" {
		return fmt.Errorf("%s must not be empty when present", field)
	}
	return nil
}

func validateEnum(field, value string, allowed map[string]struct{}) error {
	if _, ok := allowed[value]; !ok {
		return fmt.Errorf("%s %q is not valid", field, value)
	}
	return nil
}

func validateTimestamp(field, value string) error {
	if _, err := time.Parse(time.RFC3339, value); err != nil {
		return fmt.Errorf("%s %q is not a valid RFC 3339 timestamp: %w", field, value, err)
	}
	return nil
}

var durationPattern = regexp.MustCompile(`^([0-9]+([.][0-9]+)?(ns|us|µs|ms|s|m|h))+$`)

func validateDuration(field, value string) error {
	if !durationPattern.MatchString(value) {
		return fmt.Errorf("%s %q must match the declared duration grammar", field, value)
	}
	if _, err := time.ParseDuration(value); err != nil {
		return fmt.Errorf("%s %q is not a valid duration: %w", field, value, err)
	}
	return nil
}

func validateStringList(field string, values []string, requireNonEmpty bool) error {
	if requireNonEmpty && len(values) == 0 {
		return fmt.Errorf("%s must contain at least one value", field)
	}
	var errs []error
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			errs = append(errs, fmt.Errorf("%s must not contain empty values", field))
			continue
		}
		if _, ok := seen[value]; ok {
			errs = append(errs, fmt.Errorf("%s contains duplicate value %q", field, value))
			continue
		}
		seen[value] = struct{}{}
	}
	return errors.Join(errs...)
}

func validateProvenance(source string, version, contextRef *string, confidence *float64) error {
	var errs []error
	if err := validateRequired("provenance.source", source); err != nil {
		errs = append(errs, err)
	}
	if err := validateOptional("provenance.version", version); err != nil {
		errs = append(errs, err)
	}
	if err := validateOptional("provenance.context_ref", contextRef); err != nil {
		errs = append(errs, err)
	}
	if confidence != nil && (*confidence < 0 || *confidence > 1) {
		errs = append(errs, fmt.Errorf("provenance.confidence %v must be between 0 and 1", *confidence))
	}
	return errors.Join(errs...)
}
