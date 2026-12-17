package production

import (
	"context"
	"errors"
	"fmt"

	"github.com/LatentLink/linkport/conformance/harnessports"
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

func allDomainPacks() []domainprofiles.Pack {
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

func (p Profile) runCrossDomain(ctx context.Context, env harnessports.ProfileEnvironment, rec *checkRecorder) {
	if _, _, err := ensureProductionSubject(ctx, env); err != nil {
		rec.add("LP-REQ-032", "cross_domain_subject_ready", err)
		return
	}
	rec.add("LP-REQ-032", "cross_domain_subject_ready", nil)

	packs := allDomainPacks()
	serviceIDs := make(map[string]string)
	compatibilityErr := error(nil)
	for _, pack := range packs {
		packErr := domainprofiles.ValidatePack(pack)
		if packErr != nil {
			compatibilityErr = errors.Join(compatibilityErr, fmt.Errorf("pack %s: %w", pack.ProfileID, packErr))
		}
		if err := contract.CheckVersionCompatibility(pack.CoreContractVersion, contract.DefaultContractVersion); err != nil {
			compatibilityErr = errors.Join(compatibilityErr, fmt.Errorf("pack %s core version: %w", pack.ProfileID, err))
		}
		for _, descriptor := range pack.ServiceDescriptors {
			if existing, ok := serviceIDs[descriptor.ServiceID]; ok {
				compatibilityErr = errors.Join(compatibilityErr, fmt.Errorf("service_id %q defined in both %q and %q", descriptor.ServiceID, existing, pack.ProfileID))
			}
			serviceIDs[descriptor.ServiceID] = pack.ProfileID
			if err := contract.ValidateServiceDescriptor(descriptor); err != nil {
				compatibilityErr = errors.Join(compatibilityErr, fmt.Errorf("%s/%s: %w", pack.ProfileID, descriptor.ServiceID, err))
			}
		}
	}
	rec.add("LP-REQ-031", "cross_domain_packs_compatible", compatibilityErr)

	multiErr := error(nil)
	queryDescriptors := []struct {
		pack      domainprofiles.Pack
		serviceID string
	}{
		{air.DefaultPack(), "air.uav.telemetry"},
		{land.DefaultPack(), "land.robot.telemetry"},
		{sea.DefaultPack(), "sea.vessel.sonar"},
	}
	for i, item := range queryDescriptors {
		descriptor, ok := domainprofiles.FindDescriptor(item.pack, item.serviceID)
		if !ok {
			multiErr = errors.Join(multiErr, fmt.Errorf("descriptor %q missing from %s pack", item.serviceID, item.pack.ProfileID))
			continue
		}
		provider := newProductionServiceProvider(descriptor, env.Clock)
		if err := registerProductionService(ctx, env, descriptor, provider); err != nil {
			multiErr = errors.Join(multiErr, fmt.Errorf("register %s: %w", descriptor.ServiceID, err))
			continue
		}
		if _, err := env.Subject.NegotiateServiceVersion(ctx, descriptor.ServiceID, descriptor.ServiceVersion); err != nil {
			multiErr = errors.Join(multiErr, fmt.Errorf("negotiate %s: %w", descriptor.ServiceID, err))
		}
		request := interfaceRequest(descriptor, contract.ServiceInterfaceQuery, fmt.Sprintf("cross-%d", i))
		result, err := env.Subject.Query(ctx, request)
		if err != nil {
			multiErr = errors.Join(multiErr, fmt.Errorf("query %s: %w", descriptor.ServiceID, err))
			continue
		}
		resultErr := errors.Join(
			contract.ValidateServiceInterfaceResult(result),
			validateSchema(env, "service-interface-result.schema.json", result),
		)
		if resultErr == nil && result.Visibility != contract.VisibilityAgent {
			resultErr = fmt.Errorf("query result visibility = %q, want %q", result.Visibility, contract.VisibilityAgent)
		}
		if resultErr == nil && provider.QueryCalls() != 1 {
			resultErr = fmt.Errorf("query provider calls = %d, want 1", provider.QueryCalls())
		}
		multiErr = errors.Join(multiErr, resultErr)
	}
	rec.add("LP-REQ-030", "cross_domain_multi_pack_services", multiErr)

	base, ok := domainprofiles.FindDescriptor(air.DefaultPack(), "air.uav.telemetry")
	if !ok {
		rec.add("LP-REQ-033", "cross_domain_service_substitution", errors.New("air telemetry descriptor missing for substitution test"))
		return
	}
	rec.add("LP-REQ-033", "cross_domain_service_substitution", runServiceSubstitution(ctx, env, base))
}

func runServiceSubstitution(ctx context.Context, env harnessports.ProfileEnvironment, base contract.ServiceDescriptor) error {
	firstProvider := newProductionServiceProvider(base, env.Clock)
	if err := registerProductionService(ctx, env, base, firstProvider); err != nil {
		return err
	}
	firstRequest := interfaceRequest(base, contract.ServiceInterfaceQuery, "cross-substitution-before")
	firstResult, err := env.Subject.Query(ctx, firstRequest)
	if err != nil {
		return err
	}
	if err := contract.ValidateServiceInterfaceResult(firstResult); err != nil {
		return err
	}
	if firstProvider.QueryCalls() != 1 {
		return fmt.Errorf("original provider calls = %d, want 1", firstProvider.QueryCalls())
	}
	replacement := base
	replacement.ServiceVersion = "2.0.0"
	replacementProvider := newProductionServiceProvider(replacement, env.Clock)
	if err := registerProductionService(ctx, env, replacement, replacementProvider); err != nil {
		return err
	}
	version, err := env.Subject.NegotiateServiceVersion(ctx, replacement.ServiceID, "2.0.0")
	if err != nil {
		return err
	}
	if version != "2.0.0" {
		return fmt.Errorf("negotiated version = %q, want 2.0.0", version)
	}
	registered, err := env.Subject.Service(ctx, replacement.ServiceID)
	if err != nil {
		return err
	}
	if registered.ServiceVersion != "2.0.0" {
		return fmt.Errorf("service descriptor version = %q, want 2.0.0", registered.ServiceVersion)
	}
	request := interfaceRequest(replacement, contract.ServiceInterfaceQuery, "cross-substitution")
	result, err := env.Subject.Query(ctx, request)
	if err != nil {
		return err
	}
	if err := contract.ValidateServiceInterfaceResult(result); err != nil {
		return err
	}
	if replacementProvider.QueryCalls() != 1 {
		return fmt.Errorf("replacement provider calls = %d, want 1", replacementProvider.QueryCalls())
	}
	if firstProvider.QueryCalls() != 1 {
		return fmt.Errorf("original provider received calls after substitution: %d", firstProvider.QueryCalls())
	}
	return nil
}
