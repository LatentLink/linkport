package core_test

import (
	"strings"
	"testing"

	"github.com/LatentLink/linkport/conformance/profiles/core"
	"github.com/LatentLink/linkport/contract"
)

func TestAccessProfileFixtures(t *testing.T) {
	for _, accessProfile := range []string{
		contract.AccessProfileOpenDeep,
		contract.AccessProfileClosedShallow,
		contract.AccessProfileMockSimulated,
	} {
		t.Run(accessProfile, func(t *testing.T) {
			profile, err := core.NewAccessProfile(accessProfile)
			if err != nil {
				t.Fatalf("NewAccessProfile() error = %v", err)
			}
			if profile.AccessProfile() != accessProfile || profile.Name() != accessProfile {
				t.Fatalf("profile = %q/%q, want %q", profile.Name(), profile.AccessProfile(), accessProfile)
			}
			manifest := core.DefaultManifestForAccess(accessProfile)
			if manifest.AccessProfile != accessProfile {
				t.Fatalf("manifest access profile = %q", manifest.AccessProfile)
			}
			if err := contract.ValidateManifest(manifest); err != nil {
				t.Fatalf("manifest fixture invalid: %v", err)
			}
			declaration := core.DefaultProfileDeclarationForAccess(accessProfile)
			if err := core.ValidateAccessProfileDeclaration(accessProfile, declaration); err != nil {
				t.Fatalf("profile declaration invalid: %v", err)
			}
		})
	}
	if _, err := core.NewAccessProfile("unknown"); err == nil {
		t.Fatal("NewAccessProfile(unknown) returned nil error")
	}
}

func TestClosedShallowRejectsDeepAccessDeclaration(t *testing.T) {
	declaration := core.DefaultProfileDeclarationForAccess(contract.AccessProfileClosedShallow)
	declaration.RequiredAccess = append(declaration.RequiredAccess, "logits")
	err := core.ValidateAccessProfileDeclaration(contract.AccessProfileClosedShallow, declaration)
	if err == nil || !strings.Contains(err.Error(), "must not require deep model access") {
		t.Fatalf("closed_shallow deep required access error = %v", err)
	}

	declaration = core.DefaultProfileDeclarationForAccess(contract.AccessProfileClosedShallow)
	declaration.OptionalFeatures = append(declaration.OptionalFeatures, "kv_cache")
	err = core.ValidateAccessProfileDeclaration(contract.AccessProfileClosedShallow, declaration)
	if err == nil || !strings.Contains(err.Error(), "must not declare deep model access") {
		t.Fatalf("closed_shallow deep optional access error = %v", err)
	}

	wrongKind := core.DefaultProfileDeclarationForAccess(contract.AccessProfileOpenDeep)
	if err := core.ValidateAccessProfileDeclaration(contract.AccessProfileClosedShallow, wrongKind); err == nil {
		t.Fatal("mismatched profile kind was accepted")
	}
}
