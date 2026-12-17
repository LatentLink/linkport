package production_test

import (
	"testing"

	productionprofile "github.com/LatentLink/linkport/conformance/profiles/production"
)

func TestProductionProfileCatalog(t *testing.T) {
	profiles := productionprofile.All()
	if len(profiles) != 6 {
		t.Fatalf("All() returned %d profiles, want 6", len(profiles))
	}
	nameSet := make(map[string]bool, len(profiles))
	for _, profile := range profiles {
		if profile.Name() == "" || profile.Kind() == "" {
			t.Fatalf("profile has empty name/kind: %q/%q", profile.Name(), profile.Kind())
		}
		if profile.Version() != productionprofile.Version {
			t.Fatalf("profile %s version = %q, want %q", profile.Name(), profile.Version(), productionprofile.Version)
		}
		if nameSet[profile.Name()] {
			t.Fatalf("duplicate profile name %q", profile.Name())
		}
		nameSet[profile.Name()] = true
	}
	for _, want := range []string{
		productionprofile.ProfileSafetyEffectful,
		productionprofile.ProfileDegradedOffline,
		productionprofile.ProfileResourceTiming,
		productionprofile.ProfileLiveSimulation,
		productionprofile.ProfileTrustAudit,
		productionprofile.ProfileCrossDomain,
	} {
		if !nameSet[want] {
			t.Fatalf("production profile catalog missing %q", want)
		}
	}
}
