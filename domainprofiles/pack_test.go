package domainprofiles_test

import (
	"strings"
	"testing"

	"github.com/LatentLink/linkport/contract"
	"github.com/LatentLink/linkport/domainprofiles"
	"github.com/LatentLink/linkport/domainprofiles/air"
	"github.com/LatentLink/linkport/domainprofiles/effects"
	"github.com/LatentLink/linkport/domainprofiles/generic"
	"github.com/LatentLink/linkport/domainprofiles/land"
	"github.com/LatentLink/linkport/domainprofiles/logistics"
	"github.com/LatentLink/linkport/domainprofiles/sea"
	"github.com/LatentLink/linkport/domainprofiles/space"
)

func defaultPacks() []domainprofiles.Pack {
	return []domainprofiles.Pack{
		generic.DefaultPack(),
		air.DefaultPack(),
		land.DefaultPack(),
		sea.DefaultPack(),
		space.DefaultPack(),
		logistics.DefaultPack(),
		effects.DefaultPack(),
	}
}

func TestDefaultPacksValidateAndCriteriaPass(t *testing.T) {
	for _, pack := range defaultPacks() {
		t.Run(pack.ProfileID, func(t *testing.T) {
			if err := domainprofiles.ValidatePack(pack); err != nil {
				t.Fatalf("ValidatePack(%s) error = %v", pack.ProfileID, err)
			}
			if _, ok := domainprofiles.FindDescriptor(pack, pack.ServiceDescriptors[0].ServiceID); !ok {
				t.Fatalf("FindDescriptor(%s) failed for %q", pack.ProfileID, pack.ServiceDescriptors[0].ServiceID)
			}
			if _, ok := domainprofiles.FindMockService(pack, pack.ServiceDescriptors[0].ServiceID); !ok {
				t.Fatalf("FindMockService(%s) failed for %q", pack.ProfileID, pack.ServiceDescriptors[0].ServiceID)
			}
			for _, criterion := range pack.ConformanceCriteria {
				if err := criterion.Validate(pack.ServiceDescriptors); err != nil {
					t.Fatalf("criterion %s failed: %v", criterion.ID, err)
				}
			}
		})
	}
}

func TestValidatePackRejectsInvalidMutations(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*domainprofiles.Pack)
		want   string
	}{
		{
			name: "empty profile id",
			mutate: func(p *domainprofiles.Pack) {
				p.ProfileID = ""
			},
			want: "profile_id",
		},
		{
			name: "incompatible core contract",
			mutate: func(p *domainprofiles.Pack) {
				p.CoreContractVersion = "2.0.0"
			},
			want: "core_contract_version",
		},
		{
			name: "descriptor domain mismatch",
			mutate: func(p *domainprofiles.Pack) {
				p.ServiceDescriptors[0].DomainProfile = "other"
			},
			want: "domain_profile",
		},
		{
			name: "duplicate service id",
			mutate: func(p *domainprofiles.Pack) {
				p.ServiceDescriptors = append(p.ServiceDescriptors, p.ServiceDescriptors[0])
			},
			want: "duplicate service_id",
		},
		{
			name: "mock references unknown service",
			mutate: func(p *domainprofiles.Pack) {
				p.MockServices = append(p.MockServices, domainprofiles.MockService{
					ServiceID:  "missing.service",
					ScenarioID: "missing-scenario",
				})
			},
			want: "unknown service_id",
		},
		{
			name: "descriptor references undeclared constraint",
			mutate: func(p *domainprofiles.Pack) {
				p.ServiceDescriptors[0].ConstraintsRef = append(p.ServiceDescriptors[0].ConstraintsRef, "schema://constraint/undeclared")
			},
			want: "undeclared constraint ref",
		},
		{
			name: "criterion missing validator",
			mutate: func(p *domainprofiles.Pack) {
				p.ConformanceCriteria[0].Validate = nil
			},
			want: "validate",
		},
		{
			name: "duplicate constraint id",
			mutate: func(p *domainprofiles.Pack) {
				p.Constraints = append(p.Constraints, p.Constraints[0])
			},
			want: "duplicate constraint id",
		},
		{
			name: "duplicate scenario id",
			mutate: func(p *domainprofiles.Pack) {
				p.MockServices = append(p.MockServices, p.MockServices[0])
			},
			want: "duplicate mock scenario_id",
		},
		{
			name: "duplicate mock service id",
			mutate: func(p *domainprofiles.Pack) {
				p.MockServices[1].ServiceID = p.MockServices[0].ServiceID
			},
			want: "duplicate mock service_id",
		},
		{
			name: "service without mock scenario",
			mutate: func(p *domainprofiles.Pack) {
				p.MockServices = p.MockServices[1:]
			},
			want: "has no mock service scenario",
		},
		{
			name: "empty scenario data",
			mutate: func(p *domainprofiles.Pack) {
				p.MockServices[0] = domainprofiles.MockService{
					ServiceID:  p.MockServices[0].ServiceID,
					ScenarioID: "empty-scenario",
				}
			},
			want: "has no scenario data",
		},
		{
			name: "scenario missing interface data",
			mutate: func(p *domainprofiles.Pack) {
				p.MockServices[0].ObservePayload = nil
			},
			want: "missing observe_payload",
		},
		{
			name: "invalid requirement format",
			mutate: func(p *domainprofiles.Pack) {
				p.ConformanceCriteria[0].Requirement = "REQ-031"
			},
			want: "LP-REQ-NNN",
		},
		{
			name: "empty criterion description",
			mutate: func(p *domainprofiles.Pack) {
				p.ConformanceCriteria[0].Description = ""
			},
			want: "description",
		},
		{
			name: "empty binding assumptions",
			mutate: func(p *domainprofiles.Pack) {
				p.BindingAssumptions = nil
			},
			want: "binding_assumptions",
		},
		{
			name: "blank binding assumption",
			mutate: func(p *domainprofiles.Pack) {
				p.BindingAssumptions = []string{" "}
			},
			want: "binding_assumptions",
		},
		{
			name: "empty traceability",
			mutate: func(p *domainprofiles.Pack) {
				p.Traceability = nil
			},
			want: "traceability",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pack := generic.DefaultPack()
			tc.mutate(&pack)
			err := domainprofiles.ValidatePack(pack)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("ValidatePack() error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestPackDescriptorsKeepCoreContractNeutral(t *testing.T) {
	for _, pack := range defaultPacks() {
		for _, descriptor := range pack.ServiceDescriptors {
			if descriptor.DomainProfile != pack.ProfileID {
				t.Fatalf("descriptor %s domain = %q, pack = %q", descriptor.ServiceID, descriptor.DomainProfile, pack.ProfileID)
			}
			if err := contract.ValidateServiceDescriptor(descriptor); err != nil {
				t.Fatalf("descriptor %s invalid: %v", descriptor.ServiceID, err)
			}
		}
	}
}
