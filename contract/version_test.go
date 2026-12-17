package contract

import "testing"

func TestParseVersion(t *testing.T) {
	valid := []struct {
		raw  string
		want Version
	}{
		{"0.1.0", Version{Major: 0, Minor: 1, Patch: 0}},
		{"1.2.3", Version{Major: 1, Minor: 2, Patch: 3}},
		{"10.20.30", Version{Major: 10, Minor: 20, Patch: 30}},
	}
	for _, tc := range valid {
		t.Run(tc.raw, func(t *testing.T) {
			got, err := ParseVersion(tc.raw)
			if err != nil {
				t.Fatalf("ParseVersion(%q) error = %v", tc.raw, err)
			}
			if got != tc.want {
				t.Fatalf("ParseVersion(%q) = %+v, want %+v", tc.raw, got, tc.want)
			}
			if got.String() != tc.raw {
				t.Fatalf("Version.String() = %q, want %q", got.String(), tc.raw)
			}
		})
	}

	invalid := []string{"", "1", "1.2", "1.2.3.4", "1.2.x", "-1.2.3", "1.+2.3", "01.2.3", "1.02.3"}
	for _, raw := range invalid {
		t.Run("invalid_"+raw, func(t *testing.T) {
			if _, err := ParseVersion(raw); err == nil {
				t.Fatalf("ParseVersion(%q) = nil error, want error", raw)
			}
		})
	}
}

func TestCheckVersionCompatibility(t *testing.T) {
	ok := []struct {
		required string
		offered  string
	}{
		{"0.1.0", "0.1.0"},
		{"0.1.0", "0.2.0"},
		{"1.2.3", "1.9.0"},
	}
	for _, tc := range ok {
		t.Run("compatible_"+tc.required+"_"+tc.offered, func(t *testing.T) {
			if err := CheckVersionCompatibility(tc.required, tc.offered); err != nil {
				t.Fatalf("CheckVersionCompatibility(%q, %q) error = %v", tc.required, tc.offered, err)
			}
		})
	}

	bad := []struct {
		required string
		offered  string
	}{
		{"1.0.0", "0.9.9"},
		{"0.2.0", "0.1.0"},
		{"invalid", "0.1.0"},
		{"0.1.0", "invalid"},
	}
	for _, tc := range bad {
		t.Run("incompatible_"+tc.required+"_"+tc.offered, func(t *testing.T) {
			if err := CheckVersionCompatibility(tc.required, tc.offered); err == nil {
				t.Fatalf("CheckVersionCompatibility(%q, %q) = nil error, want error", tc.required, tc.offered)
			}
		})
	}
}

func TestValidateVersionBlock(t *testing.T) {
	if err := ValidateVersionBlock(VersionBlock{SchemaVersion: "1.0.0", ContractVersion: "0.1.0", ManifestVersion: new("1.0.0")}); err != nil {
		t.Fatalf("valid version block rejected: %v", err)
	}
	if err := ValidateVersionBlock(VersionBlock{SchemaVersion: "1.0.0", ContractVersion: "0.1.0"}); err != nil {
		t.Fatalf("version block without optional manifest version rejected: %v", err)
	}
	if err := ValidateVersionBlock(VersionBlock{SchemaVersion: "1.0", ContractVersion: "0.1.0"}); err == nil {
		t.Fatal("invalid schema_version accepted")
	}
	if err := ValidateVersionBlock(VersionBlock{SchemaVersion: "1.0.0", ContractVersion: "0.1.0", ManifestVersion: new("bad")}); err == nil {
		t.Fatal("invalid manifest_version accepted")
	}
}
