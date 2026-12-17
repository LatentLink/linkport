package contract

import (
	"strings"
	"testing"
)

func TestValidateLifecycleHealth(t *testing.T) {
	valid := LifecycleHealth{
		State:           LifecycleRunning,
		Since:           "2026-12-17T12:00:00Z",
		Health:          LifecycleHealthHealth{Status: HealthOK, Reference: new("health://agent-001")},
		SchemaVersion:   "1.0.0",
		ContractVersion: "0.1.0",
	}
	if err := ValidateLifecycleHealth(valid); err != nil {
		t.Fatalf("valid lifecycle rejected: %v", err)
	}

	degraded := valid
	degraded.State = LifecycleDegraded
	degraded.Health.Status = HealthDegraded
	degraded.Reason = new("backend unavailable")
	if err := ValidateLifecycleHealth(degraded); err != nil {
		t.Fatalf("valid degraded lifecycle rejected: %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*LifecycleHealth)
		want   string
	}{
		{
			name:   "degraded without reason",
			mutate: func(l *LifecycleHealth) { l.State = LifecycleDegraded; l.Health.Status = HealthDegraded },
			want:   "reason is required",
		},
		{
			name:   "failed without reason",
			mutate: func(l *LifecycleHealth) { l.State = LifecycleFailed; l.Health.Status = HealthUnhealthy },
			want:   "reason is required",
		},
		{
			name:   "invalid state",
			mutate: func(l *LifecycleHealth) { l.State = "booting" },
			want:   "state",
		},
		{
			name:   "invalid health status",
			mutate: func(l *LifecycleHealth) { l.Health.Status = "great" },
			want:   "health.status",
		},
		{
			name:   "invalid timestamp",
			mutate: func(l *LifecycleHealth) { l.Since = "yesterday" },
			want:   "since",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := valid
			tc.mutate(&l)
			err := ValidateLifecycleHealth(l)
			if err == nil {
				t.Fatal("ValidateLifecycleHealth() = nil error, want error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestValidateErrorEnvelope(t *testing.T) {
	valid := ErrorEnvelope{
		ErrorID:         "err-001",
		Code:            "CAPABILITY_UNAVAILABLE",
		Category:        ErrorCategoryCapabilityUnavailable,
		Message:         "requested capability is unavailable",
		Capability:      new("context_memory"),
		Retryable:       false,
		Details:         map[string]any{"capability": "context_memory"},
		Timestamp:       "2026-12-17T12:00:00Z",
		SchemaVersion:   "1.0.0",
		ContractVersion: "0.1.0",
	}
	if err := ValidateErrorEnvelope(valid); err != nil {
		t.Fatalf("valid error envelope rejected: %v", err)
	}

	custom := valid
	custom.Category = "custom_declared_category"
	if err := ValidateErrorEnvelope(custom); err != nil {
		t.Fatalf("custom declared error category rejected: %v", err)
	}

	for _, constant := range []string{
		ErrorCategoryCapabilityUnavailable,
		ErrorCategoryNotSupported,
		ErrorCategoryTimeout,
		ErrorCategoryMalformedInput,
		ErrorCategoryDegraded,
		ErrorCategoryBackendError,
		ErrorCategoryAuthorizationUnknown,
	} {
		if constant == "" {
			t.Fatal("documented error category constant is empty")
		}
	}

	tests := []struct {
		name   string
		mutate func(*ErrorEnvelope)
		want   string
	}{
		{
			name:   "missing code",
			mutate: func(e *ErrorEnvelope) { e.Code = "" },
			want:   "code",
		},
		{
			name:   "missing category",
			mutate: func(e *ErrorEnvelope) { e.Category = "" },
			want:   "category",
		},
		{
			name:   "missing message",
			mutate: func(e *ErrorEnvelope) { e.Message = "" },
			want:   "message",
		},
		{
			name:   "bad timestamp",
			mutate: func(e *ErrorEnvelope) { e.Timestamp = "yesterday" },
			want:   "timestamp",
		},
		{
			name:   "bad contract version",
			mutate: func(e *ErrorEnvelope) { e.ContractVersion = "bad" },
			want:   "contract_version",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := valid
			tc.mutate(&e)
			err := ValidateErrorEnvelope(e)
			if err == nil {
				t.Fatal("ValidateErrorEnvelope() = nil error, want error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestValidateEventEnvelope(t *testing.T) {
	valid := EventEnvelope{
		EventID:         "evt-001",
		Timestamp:       "2026-12-17T12:00:00Z",
		EventType:       "interaction",
		AgentID:         "agent-001",
		AdaptorID:       "adaptor-001",
		Mode:            ModeSimulation,
		Severity:        "info",
		Visibility:      VisibilityEvaluator,
		Payload:         map[string]any{"step": 1},
		Provenance:      EventEnvelopeProvenance{Source: "mock-adaptor", Confidence: new(0.9)},
		SchemaVersion:   "1.0.0",
		ContractVersion: "0.1.0",
	}
	if err := ValidateEventEnvelope(valid); err != nil {
		t.Fatalf("valid event envelope rejected: %v", err)
	}

	invalidVisibility := valid
	invalidVisibility.Visibility = "public"
	if err := ValidateEventEnvelope(invalidVisibility); err == nil || !strings.Contains(err.Error(), "visibility") {
		t.Fatalf("invalid visibility error = %v, want visibility error", err)
	}

	invalidConfidence := valid
	invalidConfidence.Provenance.Confidence = new(1.5)
	if err := ValidateEventEnvelope(invalidConfidence); err == nil || !strings.Contains(err.Error(), "confidence") {
		t.Fatalf("invalid confidence error = %v, want confidence error", err)
	}
}

func TestValidateSessionState(t *testing.T) {
	valid := SessionState{
		SessionID:       "sess-001",
		EndpointID:      "endpoint-001",
		AgentID:         "agent-001",
		Mode:            ModeRehearsal,
		RoleStateRef:    "role://agent-001/v1",
		ContextRef:      "ctx://agent-001/v1",
		MemoryRef:       "mem://agent-001/v1",
		StartedAt:       "2026-12-17T12:00:00Z",
		UpdatedAt:       "2026-12-17T12:05:00Z",
		Visibility:      VisibilityAgent,
		Provenance:      SessionStateProvenance{Source: "mock-adaptor"},
		SchemaVersion:   "1.0.0",
		ContractVersion: "0.1.0",
	}
	if err := ValidateSessionState(valid); err != nil {
		t.Fatalf("valid session state rejected: %v", err)
	}

	updatedBeforeStarted := valid
	updatedBeforeStarted.UpdatedAt = "2026-12-17T11:55:00Z"
	if err := ValidateSessionState(updatedBeforeStarted); err == nil || !strings.Contains(err.Error(), "updated_at") {
		t.Fatalf("updated_at ordering error = %v, want updated_at error", err)
	}

	invalidVisibility := valid
	invalidVisibility.Visibility = "public"
	if err := ValidateSessionState(invalidVisibility); err == nil || !strings.Contains(err.Error(), "visibility") {
		t.Fatalf("invalid visibility error = %v, want visibility error", err)
	}
}

func TestValidateCoordinationMessage(t *testing.T) {
	valid := CoordinationMessage{
		MessageID:       "msg-001",
		MessageType:     "task",
		FromAdaptor:     "adaptor-001",
		ToScope:         "peer:adaptor-002",
		TaskID:          new("task-042"),
		Payload:         map[string]any{"description": "survey sector"},
		Provenance:      CoordinationMessageProvenance{Source: "coordination-plug"},
		Visibility:      VisibilityAgent,
		SchemaVersion:   "1.0.0",
		ContractVersion: "0.1.0",
	}
	if err := ValidateCoordinationMessage(valid); err != nil {
		t.Fatalf("valid coordination message rejected: %v", err)
	}

	emptyType := valid
	emptyType.MessageType = ""
	if err := ValidateCoordinationMessage(emptyType); err == nil || !strings.Contains(err.Error(), "message_type") {
		t.Fatalf("empty message_type error = %v, want message_type error", err)
	}

	invalidVisibility := valid
	invalidVisibility.Visibility = "public"
	if err := ValidateCoordinationMessage(invalidVisibility); err == nil || !strings.Contains(err.Error(), "visibility") {
		t.Fatalf("invalid visibility error = %v, want visibility error", err)
	}
}

func TestValidateSimulationIO(t *testing.T) {
	valid := SimulationIO{
		ActionID:        "act-001",
		Tool:            new("move"),
		Arguments:       map[string]any{"direction": "north"},
		Observation:     map[string]any{"position": []int{1, 2}},
		Provenance:      SimulationIOProvenance{Source: "sim-env"},
		Visibility:      VisibilityAgent,
		SchemaVersion:   "1.0.0",
		ContractVersion: "0.1.0",
	}
	if err := ValidateSimulationIO(valid); err != nil {
		t.Fatalf("valid simulation I/O rejected: %v", err)
	}

	missingTarget := valid
	missingTarget.Tool = nil
	if err := ValidateSimulationIO(missingTarget); err == nil || !strings.Contains(err.Error(), "tool or actuator") {
		t.Fatalf("missing tool/actuator error = %v, want tool or actuator error", err)
	}

	invalidVisibility := valid
	invalidVisibility.Visibility = "public"
	if err := ValidateSimulationIO(invalidVisibility); err == nil || !strings.Contains(err.Error(), "visibility") {
		t.Fatalf("invalid visibility error = %v, want visibility error", err)
	}
}
