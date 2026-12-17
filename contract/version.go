package contract

import (
	"cmp"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/LatentLink/linkport/contract/schema"
)

// Version is a parsed major.minor.patch semantic version.
type Version struct {
	Major int
	Minor int
	Patch int
}

// ParseVersion parses a strict major.minor.patch semantic version.
func ParseVersion(raw string) (Version, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("invalid semantic version %q: want MAJOR.MINOR.PATCH", raw)
	}
	var nums [3]int
	for i, part := range parts {
		if !isDigits(part) {
			return Version{}, fmt.Errorf("invalid semantic version %q: component %q is not a non-negative integer", raw, part)
		}
		if len(part) > 1 && part[0] == '0' {
			return Version{}, fmt.Errorf("invalid semantic version %q: leading zero in component %q", raw, part)
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			return Version{}, fmt.Errorf("invalid semantic version %q: component %q: %w", raw, part, err)
		}
		nums[i] = n
	}
	return Version{Major: nums[0], Minor: nums[1], Patch: nums[2]}, nil
}

func isDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// String formats v as major.minor.patch.
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// Compare orders v relative to other.
func (v Version) Compare(other Version) int {
	return cmp.Or(
		cmp.Compare(v.Major, other.Major),
		cmp.Compare(v.Minor, other.Minor),
		cmp.Compare(v.Patch, other.Patch),
	)
}

// CheckVersionCompatibility checks contract or manifest versions during
// negotiation: the offered version must have the same major version and must
// not be older than required.
func CheckVersionCompatibility(required, offered string) error {
	req, err := ParseVersion(required)
	if err != nil {
		return fmt.Errorf("required version: %w", err)
	}
	off, err := ParseVersion(offered)
	if err != nil {
		return fmt.Errorf("offered version: %w", err)
	}
	if off.Major != req.Major {
		return fmt.Errorf("incompatible major version: required %s, offered %s", required, offered)
	}
	if off.Compare(req) < 0 {
		return fmt.Errorf("offered version %s is older than required %s", offered, required)
	}
	return nil
}

// ValidateVersionBlock validates a version block's semantic version fields.
func ValidateVersionBlock(v schema.VersionBlock) error {
	return validateVersionFields(v.SchemaVersion, v.ContractVersion, v.ManifestVersion)
}

func validateVersionFields(schemaVersion, contractVersion string, manifestVersion *string) error {
	var errs []error
	if _, err := ParseVersion(schemaVersion); err != nil {
		errs = append(errs, fmt.Errorf("schema_version: %w", err))
	}
	if _, err := ParseVersion(contractVersion); err != nil {
		errs = append(errs, fmt.Errorf("contract_version: %w", err))
	}
	if manifestVersion != nil {
		if _, err := ParseVersion(*manifestVersion); err != nil {
			errs = append(errs, fmt.Errorf("manifest_version: %w", err))
		}
	}
	return errors.Join(errs...)
}
