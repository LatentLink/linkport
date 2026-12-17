package core

import (
	"context"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/contract"
)

// DefaultEffectfulServiceDescriptor returns the core profile's reference
// effectful service descriptor.
func DefaultEffectfulServiceDescriptor() contract.ServiceDescriptor {
	return contract.ServiceDescriptor{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		ServiceID:          "conformance.service.effectful",
		EndpointID:         "conformance-adaptor",
		ServiceClass:       contract.ServiceClassActionEffector,
		DomainProfile:      "generic",
		ServiceVersion:     "1.0.0",
		AccessProfile:      contract.AccessProfileMockSimulated,
		ConformanceProfile: ProfileName,
		Interfaces: []string{
			contract.ServiceInterfaceQuery,
			contract.ServiceInterfaceCommand,
			contract.ServiceInterfaceLongRunning,
			contract.ServiceInterfaceCancel,
		},
		SupportedModes: []string{
			contract.ModeSimulation,
			contract.ModeRehearsal,
			contract.ModeShadow,
			contract.ModeLive,
		},
		SchemaRefs: contract.ServiceDescriptorSchemaRefs{
			Input:       new("schema://conformance/service-input"),
			Output:      new("schema://conformance/service-output"),
			Observation: new("schema://conformance/service-observation"),
		},
		Semantics: contract.ServiceDescriptorSemantics{
			PreconditionsRef:      new("schema://conformance/precondition"),
			PostconditionsRef:     new("schema://conformance/postcondition"),
			CompletionEvidenceRef: new("schema://conformance/evidence"),
		},
		ConstraintsRef: []string{"schema://constraint/conformance"},
		Authority: contract.ServiceDescriptorAuthority{
			AuthorizationRequired: true,
			AuthorizationScope:    new("conformance-scope"),
			PolicyRef:             new("policy://conformance/1"),
			HumanOverride:         new(true),
			LeaseAllowed:          new(true),
		},
		Effect: contract.ServiceDescriptorEffect{
			EffectClass: "conformance_effect",
			RiskClass:   "safety_critical",
			Reversible:  true,
			Idempotency: "idempotent_key",
			SideEffects: []string{"conformance_effect"},
		},
		Timing: contract.ServiceDescriptorTiming{
			Deadline:  new("30s"),
			Timebase:  new("monotonic"),
			Freshness: new("5s"),
		},
		Resources: contract.ServiceDescriptorResources{
			BudgetRef: new("schema://conformance/budget"),
			Cost:      map[string]any{"compute": 1},
		},
		Link: contract.ServiceDescriptorLink{
			RequiredConnectivity: "connected",
			OfflineCapable:       false,
			StoreForward:         new(false),
		},
		Failure: contract.ServiceDescriptorFailure{
			FailureModes: []string{"timeout"},
			DegradedMode: new("hold"),
			Fallback:     new("hold_and_report"),
			Abort:        new(true),
		},
		Telemetry: contract.ServiceDescriptorTelemetry{
			Events:     []string{"command", "authorization", "mode_transition", "fallback"},
			Visibility: []string{contract.VisibilityAgent, contract.VisibilityEvaluator},
			Provenance: new(true),
			Replay:     new(true),
		},
		Trust: contract.ServiceDescriptorTrust{
			IdentityRequired:   false,
			RevocationHandling: new("quarantine"),
		},
		Limitations:   []string{"Core conformance profile effectful service"},
		Deprecated:    false,
		Compatibility: contract.ServiceDescriptorCompatibility{MinContractVersion: "0.1.0", MaxContractVersion: new("0.9.0")},
	}
}

// DefaultEvaluatorOnlyServiceDescriptor returns a read-only service descriptor
// used to verify that evaluator-only results are not exposed on agent-visible
// service read interfaces.
func DefaultEvaluatorOnlyServiceDescriptor() contract.ServiceDescriptor {
	d := DefaultEffectfulServiceDescriptor()
	d.ServiceID = "conformance.service.evaluator"
	d.ServiceClass = contract.ServiceClassSimulationEvaluation
	d.Interfaces = []string{contract.ServiceInterfaceQuery}
	d.Authority.AuthorizationRequired = false
	d.Telemetry.Visibility = []string{contract.VisibilityEvaluator}
	return d
}

type coreServiceProvider struct{}

func (p *coreServiceProvider) Query(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	return coreInterfaceResult(request, map[string]any{"state": "ok"}), nil
}

var _ harnessports.ServiceProvider = (*coreServiceProvider)(nil)

func (p *coreServiceProvider) Observe(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	return coreInterfaceResult(request, map[string]any{"observed": true}), nil
}

func (p *coreServiceProvider) Stream(_ context.Context, request contract.ServiceInterfaceRequest) ([]contract.ServiceInterfaceResult, error) {
	first := coreInterfaceResult(request, map[string]any{"frame": 1})
	first.Sequence = new(int64(1))
	second := coreInterfaceResult(request, map[string]any{"frame": 2})
	second.Sequence = new(int64(2))
	return []contract.ServiceInterfaceResult{first, second}, nil
}

func (p *coreServiceProvider) Command(_ context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	return contract.CommandResult{
		SchemaVersion:      contract.DefaultSchemaVersion,
		ContractVersion:    contract.DefaultContractVersion,
		CommandID:          request.CommandID,
		OperationID:        new("conformance-op-001"),
		CorrelationID:      request.CorrelationID,
		Status:             contract.OperationStatusSucceeded,
		CompletionEvidence: map[string]any{"conformance": "completed"},
		Provenance:         contract.CommandResultProvenance{Source: "core-conformance-service", Version: new("1.0.0")},
		Timestamp:          "2026-12-17T12:00:00Z",
	}, nil
}

func (p *coreServiceProvider) Operation(_ context.Context, serviceID, operationID string) (contract.LongRunningOperation, error) {
	return contract.LongRunningOperation{
		SchemaVersion:       contract.DefaultSchemaVersion,
		ContractVersion:     contract.DefaultContractVersion,
		OperationID:         operationID,
		ServiceID:           serviceID,
		Status:              contract.OperationStatusRunning,
		Progress:            new(0.5),
		CancellationAllowed: true,
		Deadline:            "2026-12-17T12:05:00Z",
	}, nil
}

func (p *coreServiceProvider) Cancel(_ context.Context, request contract.CancelRequest) (contract.LongRunningOperation, error) {
	return contract.LongRunningOperation{
		SchemaVersion:       contract.DefaultSchemaVersion,
		ContractVersion:     contract.DefaultContractVersion,
		OperationID:         request.OperationID,
		ServiceID:           request.ServiceID,
		Status:              contract.OperationStatusCancelled,
		CancellationAllowed: false,
		Deadline:            "2026-12-17T12:05:00Z",
		TerminalResult:      map[string]any{"cancelled": true},
	}, nil
}

func coreInterfaceResult(request contract.ServiceInterfaceRequest, payload map[string]any) contract.ServiceInterfaceResult {
	return contract.ServiceInterfaceResult{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       request.RequestID,
		ServiceID:       request.ServiceID,
		Interface:       request.Interface,
		CorrelationID:   request.CorrelationID,
		Status:          contract.OperationStatusSucceeded,
		Payload:         payload,
		Visibility:      contract.VisibilityAgent,
		Provenance:      contract.ServiceInterfaceResultProvenance{Source: "core-conformance-service", Version: new("1.0.0")},
		Timestamp:       "2026-12-17T12:00:00Z",
	}
}

type coreEvaluatorServiceProvider struct {
	coreServiceProvider
}

var _ harnessports.ServiceProvider = (*coreEvaluatorServiceProvider)(nil)

func (p *coreEvaluatorServiceProvider) Query(_ context.Context, request contract.ServiceInterfaceRequest) (contract.ServiceInterfaceResult, error) {
	result := coreInterfaceResult(request, map[string]any{"ground_truth": "evaluator-only"})
	result.Visibility = contract.VisibilityEvaluator
	return result, nil
}

func coreServiceRequest(serviceID, interfaceMode, requestID, correlationID string) contract.ServiceInterfaceRequest {
	return contract.ServiceInterfaceRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		RequestID:       requestID,
		ServiceID:       serviceID,
		Interface:       interfaceMode,
		CorrelationID:   correlationID,
		Parameters:      map[string]any{"conformance": true},
	}
}

func coreCancelRequest(serviceID, operationID, mode string) contract.CancelRequest {
	return contract.CancelRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CancelID:        "conformance-cancel-001",
		OperationID:     operationID,
		ServiceID:       serviceID,
		CorrelationID:   "conformance-corr-001",
		Reason:          "conformance cancellation",
		Mode:            mode,
	}
}

func coreCommandRequest(serviceID, mode string) contract.CommandRequest {
	return contract.CommandRequest{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		CommandID:       "conformance-cmd-001",
		ServiceID:       serviceID,
		Mode:            mode,
		CorrelationID:   "conformance-corr-001",
		Deadline:        "2026-12-17T12:05:00Z",
		IdempotencyKey:  "conformance-idem-001",
		Arguments:       map[string]any{"conformance": true},
	}
}

func coreLease(descriptor contract.ServiceDescriptor, authorizationID string, now string, validUntil string) contract.AuthorizationDecision {
	return contract.AuthorizationDecision{
		SchemaVersion:   contract.DefaultSchemaVersion,
		ContractVersion: contract.DefaultContractVersion,
		AuthorizationID: authorizationID,
		Subject:         "conformance-adaptor",
		ServiceID:       descriptor.ServiceID,
		ActionClass:     descriptor.Effect.EffectClass,
		Scope:           *descriptor.Authority.AuthorizationScope,
		ConstraintsRef:  append([]string(nil), descriptor.ConstraintsRef...),
		Mode:            contract.ModeSimulation,
		Decision:        contract.AuthorizationDecisionGranted,
		Source:          contract.AuthorizationSourcePreAuthorizedLease,
		PolicyRef:       descriptor.Authority.PolicyRef,
		Validity: contract.AuthorizationDecisionValidity{
			ValidFrom:  new(now),
			ValidUntil: validUntil,
		},
		CorrelationID: "conformance-corr-001",
	}
}
