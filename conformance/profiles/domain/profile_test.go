package domain_test

import (
	"testing"

	domainprofile "github.com/LatentLink/linkport/conformance/profiles/domain"
	"github.com/LatentLink/linkport/domainprofiles"
	"github.com/LatentLink/linkport/domainprofiles/air"
	"github.com/LatentLink/linkport/domainprofiles/effects"
	"github.com/LatentLink/linkport/domainprofiles/generic"
	"github.com/LatentLink/linkport/domainprofiles/land"
	"github.com/LatentLink/linkport/domainprofiles/logistics"
	"github.com/LatentLink/linkport/domainprofiles/sea"
	"github.com/LatentLink/linkport/domainprofiles/space"
)

func TestDomainProfileNames(t *testing.T) {
	cases := []struct {
		profile domainprofile.Profile
		packID  string
	}{
		{domainprofile.NewGeneric(), generic.ProfileID},
		{domainprofile.NewAir(), air.ProfileID},
		{domainprofile.NewLand(), land.ProfileID},
		{domainprofile.NewSea(), sea.ProfileID},
		{domainprofile.NewSpace(), space.ProfileID},
		{domainprofile.NewLogistics(), logistics.ProfileID},
		{domainprofile.NewEffects(), effects.ProfileID},
	}
	for _, tc := range cases {
		t.Run(tc.packID, func(t *testing.T) {
			if tc.profile.Name() != "domain-"+tc.packID || tc.profile.Pack().ProfileID != tc.packID {
				t.Fatalf("profile = %q / %q, want domain-%s", tc.profile.Name(), tc.profile.Pack().ProfileID, tc.packID)
			}
			custom := domainprofile.New(domainprofiles.Pack{ProfileID: tc.packID})
			if custom.Name() != tc.profile.Name() {
				t.Fatalf("custom profile name = %q, want %q", custom.Name(), tc.profile.Name())
			}
		})
	}
}
