package contract

import (
	"strings"
	"testing"
)

func TestValidateManifestSemantics(t *testing.T) {
	if err := ValidateManifest(validManifest()); err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*CapabilityManifest)
		want   string
	}{
		{
			name:   "missing adaptor id",
			mutate: func(m *CapabilityManifest) { m.AdaptorID = "" },
			want:   "adaptor_id",
		},
		{
			name:   "invalid access profile",
			mutate: func(m *CapabilityManifest) { m.AccessProfile = "unrestricted" },
			want:   "access_profile",
		},
		{
			name: "duplicate capability name",
			mutate: func(m *CapabilityManifest) {
				m.Capabilities = append(m.Capabilities, m.Capabilities[0])
			},
			want: "duplicate name",
		},
		{
			name:   "invalid hook kind",
			mutate: func(m *CapabilityManifest) { m.Capabilities[0].HookKind = "telepathy" },
			want:   "hook_kind",
		},
		{
			name: "duplicate tool name",
			mutate: func(m *CapabilityManifest) {
				m.Tools = append(m.Tools, m.Tools[0])
			},
			want: "duplicate name",
		},
		{
			name:   "empty modalities",
			mutate: func(m *CapabilityManifest) { m.Modalities = nil },
			want:   "modalities",
		},
		{
			name:   "invalid version field",
			mutate: func(m *CapabilityManifest) { m.ContractVersion = "0.1" },
			want:   "contract_version",
		},
		{
			name:   "invalid supported mode",
			mutate: func(m *CapabilityManifest) { m.SupportedModes = []string{"live", "offline"} },
			want:   "supported_modes",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := validManifest()
			tc.mutate(&m)
			err := ValidateManifest(m)
			if err == nil {
				t.Fatal("ValidateManifest() = nil error, want error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestValidateProfileDeclarationSemantics(t *testing.T) {
	openDeep := ProfileDeclaration{
		ProfileID:        "open-deep-v1",
		Kind:             AccessProfileOpenDeep,
		RequiredAccess:   []string{"logits", "hidden_states"},
		OptionalFeatures: []string{"kv_cache"},
		Unsupported:      []string{"training"},
		SchemaVersion:    "1.0.0",
		ContractVersion:  "0.1.0",
	}
	if err := ValidateProfileDeclaration(openDeep); err != nil {
		t.Fatalf("valid open/deep profile rejected: %v", err)
	}

	closed := ProfileDeclaration{
		ProfileID:        "closed-shallow-v1",
		Kind:             AccessProfileClosedShallow,
		RequiredAccess:   []string{"agent_api"},
		OptionalFeatures: []string{"framework_memory"},
		Unsupported:      []string{"logits"},
		SchemaVersion:    "1.0.0",
		ContractVersion:  "0.1.0",
	}
	if err := ValidateProfileDeclaration(closed); err != nil {
		t.Fatalf("valid closed/shallow profile rejected: %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*ProfileDeclaration)
		want   string
	}{
		{
			name:   "closed shallow requires deep internals",
			mutate: func(p *ProfileDeclaration) { p.RequiredAccess = []string{"logits"} },
			want:   "must not require deep model access",
		},
		{
			name:   "closed shallow optional deep internals",
			mutate: func(p *ProfileDeclaration) { p.OptionalFeatures = []string{"kv_cache"} },
			want:   "must not declare deep model access",
		},
		{
			name:   "unknown kind",
			mutate: func(p *ProfileDeclaration) { p.Kind = "full_access" },
			want:   "kind",
		},
		{
			name:   "required and optional overlap",
			mutate: func(p *ProfileDeclaration) { p.OptionalFeatures = []string{"agent_api"} },
			want:   "both required_access and optional_features",
		},
		{
			name:   "required and unsupported overlap",
			mutate: func(p *ProfileDeclaration) { p.Unsupported = []string{"agent_api"} },
			want:   "both required_access and unsupported",
		},
		{
			name:   "invalid manifest version",
			mutate: func(p *ProfileDeclaration) { p.ManifestVersion = new("bad") },
			want:   "manifest_version",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := closed
			tc.mutate(&p)
			err := ValidateProfileDeclaration(p)
			if err == nil {
				t.Fatal("ValidateProfileDeclaration() = nil error, want error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestValidateCapabilityProbeResultSemantics(t *testing.T) {
	if err := ValidateCapabilityProbeResult(validProbe(true)); err != nil {
		t.Fatalf("valid available probe rejected: %v", err)
	}
	if err := ValidateCapabilityProbeResult(validProbe(false)); err != nil {
		t.Fatalf("valid unavailable probe rejected: %v", err)
	}

	unavailableNoReason := validProbe(false)
	unavailableNoReason.Reason = nil
	if err := ValidateCapabilityProbeResult(unavailableNoReason); err == nil || !strings.Contains(err.Error(), "reason") {
		t.Fatalf("unavailable probe without reason error = %v, want reason error", err)
	}

	badTimestamp := validProbe(true)
	badTimestamp.CheckedAt = "yesterday"
	if err := ValidateCapabilityProbeResult(badTimestamp); err == nil || !strings.Contains(err.Error(), "checked_at") {
		t.Fatalf("bad timestamp error = %v, want checked_at error", err)
	}
}

func TestCompareCapabilityProbe(t *testing.T) {
	manifest := validManifest()
	if err := CompareCapabilityProbe(manifest, validProbe(true)); err != nil {
		t.Fatalf("matching probe rejected: %v", err)
	}

	mismatch := validProbe(false)
	if err := CompareCapabilityProbe(manifest, mismatch); err == nil || !strings.Contains(err.Error(), "mismatch") {
		t.Fatalf("mismatched probe error = %v, want mismatch error", err)
	}

	undeclared := validProbe(true)
	undeclared.Capability = "steering"
	if err := CompareCapabilityProbe(manifest, undeclared); err == nil || !strings.Contains(err.Error(), "undeclared") {
		t.Fatalf("undeclared probe error = %v, want undeclared error", err)
	}
}

func TestCompareCapabilityProbes(t *testing.T) {
	manifest := validManifest()
	manifest.Capabilities = append(manifest.Capabilities, CapabilityManifestCapability{
		Name:      "agent_interaction",
		HookKind:  "interaction",
		Available: true,
	})
	probes := []CapabilityProbeResult{
		validProbe(true),
		{
			Capability:      "agent_interaction",
			Available:       true,
			CheckedAt:       "2026-12-17T12:00:00Z",
			Environment:     "mock-runner",
			SchemaVersion:   "1.0.0",
			ContractVersion: "0.1.0",
		},
	}
	if err := CompareCapabilityProbes(manifest, probes); err != nil {
		t.Fatalf("matching probe set rejected: %v", err)
	}

	if err := CompareCapabilityProbes(manifest, probes[:1]); err == nil || !strings.Contains(err.Error(), "missing probe") {
		t.Fatalf("missing probe error = %v, want missing probe error", err)
	}
	if err := CompareCapabilityProbes(manifest, append(probes, probes[0])); err == nil || !strings.Contains(err.Error(), "duplicate probe") {
		t.Fatalf("duplicate probe error = %v, want duplicate probe error", err)
	}
}
