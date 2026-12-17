package contract

import (
	"strings"
	"testing"
)

func validServiceDescriptor() ServiceDescriptor {
	return ServiceDescriptor{
		SchemaVersion:      DefaultSchemaVersion,
		ContractVersion:    DefaultContractVersion,
		ServiceID:          "platform.action.move",
		EndpointID:         "endpoint-001",
		ServiceClass:       ServiceClassActionEffector,
		DomainProfile:      "generic",
		ServiceVersion:     "1.0.0",
		AccessProfile:      AccessProfileClosedShallow,
		ConformanceProfile: "core",
		Interfaces: []string{
			ServiceInterfaceQuery,
			ServiceInterfaceObserve,
			ServiceInterfaceSubscribe,
			ServiceInterfaceStream,
			ServiceInterfaceEvent,
			ServiceInterfaceCommand,
			ServiceInterfaceLongRunning,
			ServiceInterfaceCancel,
		},
		SupportedModes: []string{ModeSimulation, ModeRehearsal, ModeShadow, ModeLive},
		SchemaRefs: ServiceDescriptorSchemaRefs{
			Input:       new("schema://service/move-input"),
			Output:      new("schema://service/move-output"),
			Observation: new("schema://service/move-observation"),
		},
		Semantics: ServiceDescriptorSemantics{
			PreconditionsRef:      new("schema://precondition/waypoint-valid"),
			PostconditionsRef:     new("schema://postcondition/waypoint-reached"),
			CompletionEvidenceRef: new("schema://evidence/completion"),
		},
		ConstraintsRef: []string{"schema://constraint/geofence"},
		Authority: ServiceDescriptorAuthority{
			AuthorizationRequired: true,
			AuthorizationScope:    new("mission-waypoint"),
			PolicyRef:             new("policy://generic/1"),
			HumanOverride:         new(true),
			LeaseAllowed:          new(true),
		},
		Effect: ServiceDescriptorEffect{
			EffectClass: "motion",
			RiskClass:   "safety_critical",
			Reversible:  true,
			Idempotency: "idempotent_key",
			SideEffects: []string{"motion"},
		},
		Timing: ServiceDescriptorTiming{
			Deadline:  new("30s"),
			Timebase:  new("monotonic"),
			Freshness: new("5s"),
		},
		Resources: ServiceDescriptorResources{
			BudgetRef: new("schema://budget/battery"),
			Cost:      map[string]any{"energy": 1},
		},
		Link: ServiceDescriptorLink{
			RequiredConnectivity: "intermittent",
			OfflineCapable:       true,
			StoreForward:         new(true),
		},
		Failure: ServiceDescriptorFailure{
			FailureModes: []string{"timeout"},
			DegradedMode: new("hold"),
			Fallback:     new("hold_and_report"),
			Abort:        new(true),
		},
		Telemetry: ServiceDescriptorTelemetry{
			Events:     []string{"command", "authorization", "fallback"},
			Visibility: []string{VisibilityAgent, VisibilityEvaluator},
			Provenance: new(true),
			Replay:     new(true),
		},
		Trust: ServiceDescriptorTrust{
			IdentityRequired:   true,
			AttestationRef:     new("attestation://endpoint-001"),
			RevocationHandling: new("quarantine"),
		},
		Limitations:   []string{"No payload release without separate authority"},
		Deprecated:    false,
		Compatibility: ServiceDescriptorCompatibility{MinContractVersion: "0.1.0", MaxContractVersion: new("0.9.0")},
	}
}

func TestValidateServiceDescriptor(t *testing.T) {
	valid := validServiceDescriptor()
	if err := ValidateServiceDescriptor(valid); err != nil {
		t.Fatalf("valid descriptor rejected: %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*ServiceDescriptor)
		want   string
	}{
		{
			name:   "missing service id",
			mutate: func(d *ServiceDescriptor) { d.ServiceID = "" },
			want:   "service_id",
		},
		{
			name:   "unknown service class",
			mutate: func(d *ServiceDescriptor) { d.ServiceClass = "teleport" },
			want:   "service_class",
		},
		{
			name:   "unknown interface",
			mutate: func(d *ServiceDescriptor) { d.Interfaces = []string{"query", "teleport"} },
			want:   "interfaces",
		},
		{
			name:   "effectful without authority",
			mutate: func(d *ServiceDescriptor) { d.Authority.AuthorizationRequired = false },
			want:   "authorization_required",
		},
		{
			name:   "effectful without preconditions",
			mutate: func(d *ServiceDescriptor) { d.Semantics.PreconditionsRef = nil },
			want:   "preconditions_ref",
		},
		{
			name:   "effectful without schema input",
			mutate: func(d *ServiceDescriptor) { d.SchemaRefs.Input = nil },
			want:   "schema_refs.input",
		},
		{
			name:   "deprecated without reason",
			mutate: func(d *ServiceDescriptor) { d.Deprecated = true },
			want:   "deprecation.reason",
		},
		{
			name:   "elevated compatibility minimum",
			mutate: func(d *ServiceDescriptor) { d.Compatibility.MinContractVersion = "9.0.0" },
			want:   "compatibility",
		},
		{
			name:   "cancel without long running",
			mutate: func(d *ServiceDescriptor) { d.Interfaces = []string{ServiceInterfaceCancel} },
			want:   "cancel must also declare long_running",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := valid
			tc.mutate(&d)
			err := ValidateServiceDescriptor(d)
			if err == nil {
				t.Fatal("ValidateServiceDescriptor() = nil error, want error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestServiceDescriptorCompatibilityAgainstEndpointVersion(t *testing.T) {
	descriptor := validServiceDescriptor()
	descriptor.ContractVersion = "0.2.0"
	descriptor.Compatibility = ServiceDescriptorCompatibility{MinContractVersion: "0.2.0", MaxContractVersion: new("0.2.5")}
	if err := ValidateServiceDescriptorShape(descriptor); err != nil {
		t.Fatalf("ValidateServiceDescriptorShape() error = %v", err)
	}
	if err := CheckServiceDescriptorCompatibility(descriptor, "0.2.0"); err != nil {
		t.Fatalf("CheckServiceDescriptorCompatibility(0.2.0) error = %v", err)
	}
	if err := CheckServiceDescriptorCompatibility(descriptor, "0.1.0"); err == nil || !strings.Contains(err.Error(), "compatibility") {
		t.Fatalf("CheckServiceDescriptorCompatibility(0.1.0) error = %v", err)
	}
	oldDescriptor := validServiceDescriptor()
	oldDescriptor.ContractVersion = "0.0.9"
	if err := CheckServiceDescriptorCompatibility(oldDescriptor, "0.1.0"); err == nil || !strings.Contains(err.Error(), "contract_version") {
		t.Fatalf("CheckServiceDescriptorCompatibility older descriptor error = %v", err)
	}
}

func TestDeadlineTimestampValidation(t *testing.T) {
	command := CommandRequest{
		SchemaVersion:   DefaultSchemaVersion,
		ContractVersion: DefaultContractVersion,
		CommandID:       "cmd-001",
		ServiceID:       "platform.action.move",
		Mode:            ModeSimulation,
		CorrelationID:   "corr-001",
		Deadline:        "not-a-timestamp",
		IdempotencyKey:  "idem-001",
	}
	if err := ValidateCommandRequest(command); err == nil || !strings.Contains(err.Error(), "deadline") {
		t.Fatalf("ValidateCommandRequest invalid deadline error = %v", err)
	}
	operation := LongRunningOperation{
		SchemaVersion:   DefaultSchemaVersion,
		ContractVersion: DefaultContractVersion,
		OperationID:     "op-001",
		ServiceID:       "platform.action.move",
		Status:          OperationStatusRunning,
		Deadline:        "not-a-timestamp",
	}
	if err := ValidateLongRunningOperation(operation); err == nil || !strings.Contains(err.Error(), "deadline") {
		t.Fatalf("ValidateLongRunningOperation invalid deadline error = %v", err)
	}
}

func TestValidateServiceInterfaceAndCommandValidators(t *testing.T) {
	request := ServiceInterfaceRequest{
		SchemaVersion:   DefaultSchemaVersion,
		ContractVersion: DefaultContractVersion,
		RequestID:       "req-001",
		ServiceID:       "platform.observation.state",
		Interface:       ServiceInterfaceQuery,
		CorrelationID:   "corr-001",
		Parameters:      map[string]any{"field": "status"},
	}
	if err := ValidateServiceInterfaceRequest(request); err != nil {
		t.Fatalf("valid interface request rejected: %v", err)
	}
	badRequest := request
	badRequest.Interface = ServiceInterfaceCommand
	if err := ValidateServiceInterfaceRequest(badRequest); err == nil {
		t.Fatal("command interface accepted as read-only request")
	}

	result := ServiceInterfaceResult{
		SchemaVersion:   DefaultSchemaVersion,
		ContractVersion: DefaultContractVersion,
		RequestID:       "req-001",
		ServiceID:       "platform.observation.state",
		Interface:       ServiceInterfaceQuery,
		CorrelationID:   "corr-001",
		Status:          OperationStatusSucceeded,
		Payload:         map[string]any{"state": "ok"},
		Visibility:      VisibilityAgent,
		Provenance:      ServiceInterfaceResultProvenance{Source: "mock-service"},
		Timestamp:       "2026-12-17T12:00:00Z",
	}
	if err := ValidateServiceInterfaceResult(result); err != nil {
		t.Fatalf("valid interface result rejected: %v", err)
	}
	badResult := result
	badResult.Status = OperationStatusFailed
	if err := ValidateServiceInterfaceResult(badResult); err == nil {
		t.Fatal("failed interface result without error was accepted")
	}

	command := CommandRequest{
		SchemaVersion:   DefaultSchemaVersion,
		ContractVersion: DefaultContractVersion,
		CommandID:       "cmd-001",
		ServiceID:       "platform.action.move",
		Mode:            ModeSimulation,
		CorrelationID:   "corr-001",
		Deadline:        "2026-12-17T12:05:00Z",
		IdempotencyKey:  "idem-001",
		Arguments:       map[string]any{"direction": "north"},
	}
	if err := ValidateCommandRequest(command); err != nil {
		t.Fatalf("valid command request rejected: %v", err)
	}
	badCommand := command
	badCommand.IdempotencyKey = ""
	if err := ValidateCommandRequest(badCommand); err == nil {
		t.Fatal("command without idempotency key was accepted")
	}

	commandResult := CommandResult{
		SchemaVersion:      DefaultSchemaVersion,
		ContractVersion:    DefaultContractVersion,
		CommandID:          "cmd-001",
		CorrelationID:      "corr-001",
		Status:             OperationStatusSucceeded,
		CompletionEvidence: map[string]any{"waypoint": "reached"},
		Provenance:         CommandResultProvenance{Source: "mock-service"},
		Timestamp:          "2026-12-17T12:00:05Z",
	}
	if err := ValidateCommandResult(commandResult); err != nil {
		t.Fatalf("valid command result rejected: %v", err)
	}
	badCommandResult := commandResult
	badCommandResult.CompletionEvidence = nil
	if err := ValidateCommandResult(badCommandResult); err == nil {
		t.Fatal("succeeded command without completion evidence was accepted")
	}

	cancel := CancelRequest{
		SchemaVersion:   DefaultSchemaVersion,
		ContractVersion: DefaultContractVersion,
		CancelID:        "cancel-001",
		OperationID:     "op-001",
		ServiceID:       "platform.action.move",
		CorrelationID:   "corr-001",
		Reason:          "operator request",
		Mode:            ModeSimulation,
	}
	if err := ValidateCancelRequest(cancel); err != nil {
		t.Fatalf("valid cancel request rejected: %v", err)
	}
	badCancel := cancel
	badCancel.OperationID = ""
	if err := ValidateCancelRequest(badCancel); err == nil {
		t.Fatal("cancel without operation id was accepted")
	}

	operation := LongRunningOperation{
		SchemaVersion:       DefaultSchemaVersion,
		ContractVersion:     DefaultContractVersion,
		OperationID:         "op-001",
		ServiceID:           "platform.action.move",
		Status:              OperationStatusRunning,
		Progress:            new(0.5),
		CancellationAllowed: true,
		Deadline:            "2026-12-17T12:05:00Z",
	}
	if err := ValidateLongRunningOperation(operation); err != nil {
		t.Fatalf("valid long-running operation rejected: %v", err)
	}
	badOperation := operation
	badOperation.Status = OperationStatusSucceeded
	if err := ValidateLongRunningOperation(badOperation); err == nil {
		t.Fatal("terminal operation without terminal result was accepted")
	}
	badOperation = operation
	badOperation.Progress = new(1.5)
	if err := ValidateLongRunningOperation(badOperation); err == nil {
		t.Fatal("out-of-range progress was accepted")
	}
}

func TestServiceFixturesPassSemanticValidation(t *testing.T) {
	var descriptor ServiceDescriptor
	loadJSONFile(t, "../schemas/fixtures/service-descriptor/valid/action-effector.json", &descriptor)
	if err := ValidateServiceDescriptor(descriptor); err != nil {
		t.Fatalf("descriptor fixture invalid: %v", err)
	}
	var request ServiceInterfaceRequest
	loadJSONFile(t, "../schemas/fixtures/service-interface-request/valid/query.json", &request)
	if err := ValidateServiceInterfaceRequest(request); err != nil {
		t.Fatalf("interface request fixture invalid: %v", err)
	}
	var result ServiceInterfaceResult
	loadJSONFile(t, "../schemas/fixtures/service-interface-result/valid/query.json", &result)
	if err := ValidateServiceInterfaceResult(result); err != nil {
		t.Fatalf("interface result fixture invalid: %v", err)
	}
	var command CommandRequest
	loadJSONFile(t, "../schemas/fixtures/command-request/valid/move.json", &command)
	if err := ValidateCommandRequest(command); err != nil {
		t.Fatalf("command request fixture invalid: %v", err)
	}
	var commandResult CommandResult
	loadJSONFile(t, "../schemas/fixtures/command-result/valid/succeeded.json", &commandResult)
	if err := ValidateCommandResult(commandResult); err != nil {
		t.Fatalf("command result fixture invalid: %v", err)
	}
	var cancel CancelRequest
	loadJSONFile(t, "../schemas/fixtures/cancel-request/valid/request.json", &cancel)
	if err := ValidateCancelRequest(cancel); err != nil {
		t.Fatalf("cancel request fixture invalid: %v", err)
	}
	var operation LongRunningOperation
	loadJSONFile(t, "../schemas/fixtures/long-running-operation/valid/running.json", &operation)
	if err := ValidateLongRunningOperation(operation); err != nil {
		t.Fatalf("long-running operation fixture invalid: %v", err)
	}
}
