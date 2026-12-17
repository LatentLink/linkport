package domainprofiles

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/LatentLink/linkport/contract"
)

var requirementPattern = regexp.MustCompile(`^LP-REQ-[0-9]{3}$`)

// Pack is a domain profile pack: semantic descriptors, opaque constraints,
// mock service scenarios, domain conformance criteria, and protocol-neutral
// binding assumptions (LP-REQ-031).
type Pack struct {
	ProfileID           string
	Version             string
	CoreContractVersion string
	ServiceDescriptors  []contract.ServiceDescriptor
	Constraints         []Constraint
	MockServices        []MockService
	ConformanceCriteria []Criterion
	BindingAssumptions  []string
	Traceability        []string
}

// Constraint is an opaque domain constraint reference. Linkport carries the
// reference; policy/safety-envelope decisions remain external.
type Constraint struct {
	ID          string
	Ref         string
	Description string
}

// MockService describes a deterministic mock scenario for a domain service.
type MockService struct {
	ServiceID               string
	ScenarioID              string
	Arguments               map[string]any
	QueryPayload            map[string]any
	ObservePayload          map[string]any
	StreamFrames            []map[string]any
	CommandEvidence         map[string]any
	OperationTerminalResult map[string]any
}

// Criterion is a domain conformance criterion evaluated against the pack's
// service descriptors.
type Criterion struct {
	ID          string
	Requirement string
	Description string
	Validate    func([]contract.ServiceDescriptor) error
}

// ValidatePack validates pack metadata, contract compatibility, descriptors,
// constraints, mock scenarios, conformance criteria, and traceability.
func ValidatePack(pack Pack) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	switch {
	case strings.TrimSpace(pack.ProfileID) == "":
		appendErr(errors.New("profile_id must not be empty"))
	case strings.TrimSpace(pack.ProfileID) != pack.ProfileID:
		appendErr(errors.New("profile_id must not have leading or trailing whitespace"))
	}
	if _, err := contract.ParseVersion(pack.Version); err != nil {
		appendErr(fmt.Errorf("version: %w", err))
	}
	if _, err := contract.ParseVersion(pack.CoreContractVersion); err != nil {
		appendErr(fmt.Errorf("core_contract_version: %w", err))
	} else if err := contract.CheckVersionCompatibility(pack.CoreContractVersion, contract.DefaultContractVersion); err != nil {
		appendErr(fmt.Errorf("core_contract_version compatibility: %w", err))
	}

	serviceIDs := make(map[string]struct{}, len(pack.ServiceDescriptors))
	descriptorsByID := make(map[string]contract.ServiceDescriptor, len(pack.ServiceDescriptors))
	if len(pack.ServiceDescriptors) == 0 {
		appendErr(errors.New("service_descriptors must contain at least one descriptor"))
	}
	for i, descriptor := range pack.ServiceDescriptors {
		if err := contract.ValidateServiceDescriptor(descriptor); err != nil {
			appendErr(fmt.Errorf("service_descriptors[%d] (%s): %w", i, descriptor.ServiceID, err))
		}
		if descriptor.DomainProfile != pack.ProfileID {
			appendErr(fmt.Errorf("service_descriptors[%d] (%s) domain_profile %q does not match pack %q", i, descriptor.ServiceID, descriptor.DomainProfile, pack.ProfileID))
		}
		if _, exists := serviceIDs[descriptor.ServiceID]; exists {
			appendErr(fmt.Errorf("duplicate service_id %q", descriptor.ServiceID))
			continue
		}
		serviceIDs[descriptor.ServiceID] = struct{}{}
		descriptorsByID[descriptor.ServiceID] = descriptor
	}

	constraintIDs := make(map[string]struct{}, len(pack.Constraints))
	constraintRefs := make(map[string]struct{}, len(pack.Constraints))
	if len(pack.Constraints) == 0 {
		appendErr(errors.New("constraints must contain at least one constraint"))
	}
	for i, constraint := range pack.Constraints {
		if strings.TrimSpace(constraint.ID) == "" {
			appendErr(fmt.Errorf("constraints[%d].id must not be empty", i))
		}
		if strings.TrimSpace(constraint.Ref) == "" {
			appendErr(fmt.Errorf("constraints[%d].ref must not be empty", i))
		}
		if strings.TrimSpace(constraint.Description) == "" {
			appendErr(fmt.Errorf("constraints[%d].description must not be empty", i))
		}
		if _, exists := constraintIDs[constraint.ID]; exists {
			appendErr(fmt.Errorf("duplicate constraint id %q", constraint.ID))
		}
		constraintIDs[constraint.ID] = struct{}{}
		if _, exists := constraintRefs[constraint.Ref]; exists {
			appendErr(fmt.Errorf("duplicate constraint ref %q", constraint.Ref))
		}
		constraintRefs[constraint.Ref] = struct{}{}
	}

	for _, descriptor := range pack.ServiceDescriptors {
		for _, ref := range descriptor.ConstraintsRef {
			if _, exists := constraintRefs[ref]; !exists {
				appendErr(fmt.Errorf("service_id %q references undeclared constraint ref %q", descriptor.ServiceID, ref))
			}
		}
	}

	mockServiceIDs := make(map[string]struct{}, len(pack.MockServices))
	scenarioIDs := make(map[string]struct{}, len(pack.MockServices))
	if len(pack.MockServices) == 0 {
		appendErr(errors.New("mock_services must contain at least one mock service"))
	}
	for i, mock := range pack.MockServices {
		if strings.TrimSpace(mock.ScenarioID) == "" {
			appendErr(fmt.Errorf("mock_services[%d].scenario_id must not be empty", i))
		}
		if _, exists := scenarioIDs[mock.ScenarioID]; exists {
			appendErr(fmt.Errorf("duplicate mock scenario_id %q", mock.ScenarioID))
		}
		scenarioIDs[mock.ScenarioID] = struct{}{}
		if _, exists := mockServiceIDs[mock.ServiceID]; exists {
			appendErr(fmt.Errorf("duplicate mock service_id %q", mock.ServiceID))
		}
		descriptor, knownService := descriptorsByID[mock.ServiceID]
		if !knownService {
			appendErr(fmt.Errorf("mock_services[%d] references unknown service_id %q", i, mock.ServiceID))
		}
		if len(mock.Arguments) == 0 && len(mock.QueryPayload) == 0 && len(mock.ObservePayload) == 0 &&
			len(mock.StreamFrames) == 0 && len(mock.CommandEvidence) == 0 && len(mock.OperationTerminalResult) == 0 {
			appendErr(fmt.Errorf("mock_services[%d] (%s) has no scenario data", i, mock.ServiceID))
		}
		if knownService {
			appendErr(validateMockScenarioData(i, mock, descriptor))
		}
		mockServiceIDs[mock.ServiceID] = struct{}{}
	}
	for _, serviceID := range slices.Sorted(maps.Keys(serviceIDs)) {
		if _, exists := mockServiceIDs[serviceID]; !exists {
			appendErr(fmt.Errorf("service_id %q has no mock service scenario", serviceID))
		}
	}

	criterionIDs := make(map[string]struct{}, len(pack.ConformanceCriteria))
	if len(pack.ConformanceCriteria) == 0 {
		appendErr(errors.New("conformance_criteria must contain at least one criterion"))
	}
	for i, criterion := range pack.ConformanceCriteria {
		if strings.TrimSpace(criterion.ID) == "" {
			appendErr(fmt.Errorf("conformance_criteria[%d].id must not be empty", i))
		}
		if strings.TrimSpace(criterion.Requirement) == "" {
			appendErr(fmt.Errorf("conformance_criteria[%d].requirement must not be empty", i))
		} else if !requirementPattern.MatchString(criterion.Requirement) {
			appendErr(fmt.Errorf("conformance_criteria[%d].requirement %q must match LP-REQ-NNN", i, criterion.Requirement))
		}
		if strings.TrimSpace(criterion.Description) == "" {
			appendErr(fmt.Errorf("conformance_criteria[%d].description must not be empty", i))
		}
		if criterion.Validate == nil {
			appendErr(fmt.Errorf("conformance_criteria[%d].validate must not be nil", i))
		}
		if _, exists := criterionIDs[criterion.ID]; exists {
			appendErr(fmt.Errorf("duplicate conformance criterion id %q", criterion.ID))
		}
		criterionIDs[criterion.ID] = struct{}{}
	}

	appendErr(validateStringList("binding_assumptions", pack.BindingAssumptions, true))
	appendErr(validateStringList("traceability", pack.Traceability, true))
	return errors.Join(errs...)
}

// FindDescriptor returns the service descriptor matching serviceID.
func FindDescriptor(pack Pack, serviceID string) (contract.ServiceDescriptor, bool) {
	for _, descriptor := range pack.ServiceDescriptors {
		if descriptor.ServiceID == serviceID {
			return descriptor, true
		}
	}
	return contract.ServiceDescriptor{}, false
}

// FindMockService returns the mock scenario matching serviceID.
func FindMockService(pack Pack, serviceID string) (MockService, bool) {
	for _, mock := range pack.MockServices {
		if mock.ServiceID == serviceID {
			return mock, true
		}
	}
	return MockService{}, false
}

func validateMockScenarioData(index int, mock MockService, descriptor contract.ServiceDescriptor) error {
	var errs []error
	if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceQuery) && len(mock.QueryPayload) == 0 {
		errs = append(errs, fmt.Errorf("mock_services[%d] (%s) missing query_payload for declared query interface", index, mock.ServiceID))
	}
	if (contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceObserve) ||
		contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceSubscribe)) && len(mock.ObservePayload) == 0 {
		errs = append(errs, fmt.Errorf("mock_services[%d] (%s) missing observe_payload for declared observe/subscribe interface", index, mock.ServiceID))
	}
	if (contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceStream) ||
		contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceEvent)) && len(mock.StreamFrames) == 0 {
		errs = append(errs, fmt.Errorf("mock_services[%d] (%s) missing stream_frames for declared stream/event interface", index, mock.ServiceID))
	}
	if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceCommand) && len(mock.CommandEvidence) == 0 {
		errs = append(errs, fmt.Errorf("mock_services[%d] (%s) missing command_evidence for declared command interface", index, mock.ServiceID))
	}
	if contract.ServiceDescriptorSupportsInterface(descriptor, contract.ServiceInterfaceCancel) && len(mock.OperationTerminalResult) == 0 {
		errs = append(errs, fmt.Errorf("mock_services[%d] (%s) missing operation_terminal_result for declared cancel interface", index, mock.ServiceID))
	}
	return errors.Join(errs...)
}

func validateStringList(field string, values []string, requireNonEmpty bool) error {
	if requireNonEmpty && len(values) == 0 {
		return fmt.Errorf("%s must contain at least one value", field)
	}
	var errs []error
	seen := make(map[string]struct{}, len(values))
	for i, value := range values {
		if strings.TrimSpace(value) == "" {
			errs = append(errs, fmt.Errorf("%s[%d] must not be empty", field, i))
			continue
		}
		if _, exists := seen[value]; exists {
			errs = append(errs, fmt.Errorf("%s contains duplicate value %q", field, value))
			continue
		}
		seen[value] = struct{}{}
	}
	return errors.Join(errs...)
}
