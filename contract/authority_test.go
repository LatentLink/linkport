package contract

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func validAuthorizationRequest() AuthorizationRequest {
	return AuthorizationRequest{
		SchemaVersion:   DefaultSchemaVersion,
		ContractVersion: DefaultContractVersion,
		AuthorizationID: "auth-001",
		Subject:         "agent-001",
		ServiceID:       "platform.action.move",
		ActionClass:     "motion",
		Scope:           "mission-waypoint",
		ConstraintsRef:  []string{"schema://constraint/geofence"},
		Mode:            ModeSimulation,
		PolicyRef:       new("policy://generic/1"),
		CorrelationID:   "corr-001",
	}
}

func validAuthorizationDecision() AuthorizationDecision {
	return AuthorizationDecision{
		SchemaVersion:   DefaultSchemaVersion,
		ContractVersion: DefaultContractVersion,
		AuthorizationID: "auth-001",
		Subject:         "agent-001",
		ServiceID:       "platform.action.move",
		ActionClass:     "motion",
		Scope:           "mission-waypoint",
		ConstraintsRef:  []string{"schema://constraint/geofence"},
		Mode:            ModeSimulation,
		Decision:        AuthorizationDecisionGranted,
		Source:          AuthorizationSourceLiveAuthority,
		PolicyRef:       new("policy://generic/1"),
		Validity: AuthorizationDecisionValidity{
			ValidFrom:  new("2026-12-17T12:00:00Z"),
			ValidUntil: "2026-12-17T13:00:00Z",
		},
		Reason:        new("authorized by policy"),
		CorrelationID: "corr-001",
	}
}

func TestAuthorizationValidation(t *testing.T) {
	if err := ValidateAuthorizationRequest(validAuthorizationRequest()); err != nil {
		t.Fatalf("valid authorization request rejected: %v", err)
	}
	badRequest := validAuthorizationRequest()
	badRequest.Mode = "offline"
	if err := ValidateAuthorizationRequest(badRequest); err == nil {
		t.Fatal("invalid authorization request mode accepted")
	}

	decision := validAuthorizationDecision()
	if err := ValidateAuthorizationDecision(decision); err != nil {
		t.Fatalf("valid authorization decision rejected: %v", err)
	}
	at := time.Date(2026, 12, 17, 12, 30, 0, 0, time.UTC)
	if err := CheckAuthorizationDecisionAt(decision, at); err != nil {
		t.Fatalf("valid granted decision rejected at time: %v", err)
	}

	expired := decision
	expired.Validity.ValidUntil = "2026-12-17T12:10:00Z"
	err := CheckAuthorizationDecisionAt(expired, at)
	if err == nil || !errors.Is(err, ErrAuthorizationExpired) {
		t.Fatalf("expired decision error = %v", err)
	}

	notYetValid := decision
	notYetValid.Validity.ValidFrom = new("2026-12-17T12:45:00Z")
	err = CheckAuthorizationDecisionAt(notYetValid, at)
	if err == nil || !errors.Is(err, ErrAuthorizationNotYetValid) {
		t.Fatalf("not-yet-valid decision error = %v", err)
	}

	denied := decision
	denied.Decision = AuthorizationDecisionDenied
	if err := CheckAuthorizationDecisionAt(denied, at); err == nil || !strings.Contains(err.Error(), "want granted") {
		t.Fatalf("denied decision error = %v", err)
	}

	expiredDecision := decision
	expiredDecision.Decision = AuthorizationDecisionExpired
	if err := CheckAuthorizationDecisionAt(expiredDecision, at); err == nil || !errors.Is(err, ErrAuthorizationExpired) {
		t.Fatalf("expired-decision error = %v", err)
	}

	badLease := decision
	badLease.Source = AuthorizationSourcePreAuthorizedLease
	badLease.Decision = AuthorizationDecisionDenied
	if err := ValidateAuthorizationDecision(badLease); err == nil {
		t.Fatal("non-granted pre-authorized lease accepted")
	}

	badValidity := decision
	badValidity.Validity.ValidFrom = new("2026-12-17T14:00:00Z")
	if err := ValidateAuthorizationDecision(badValidity); err == nil {
		t.Fatal("inverted validity window accepted")
	}
}

func TestModeTransitionValidation(t *testing.T) {
	valid := ModeTransition{
		SchemaVersion:   DefaultSchemaVersion,
		ContractVersion: DefaultContractVersion,
		FromMode:        ModeSimulation,
		ToMode:          ModeRehearsal,
		Reason:          "exercise workflow",
		Timestamp:       "2026-12-17T12:00:00Z",
		CorrelationID:   new("corr-001"),
	}
	if err := ValidateModeTransition(valid); err != nil {
		t.Fatalf("valid mode transition rejected: %v", err)
	}

	live := valid
	live.ToMode = ModeLive
	if err := ValidateModeTransition(live); err == nil || !strings.Contains(err.Error(), "authorization_ref") {
		t.Fatalf("live transition without authorization error = %v", err)
	}
	live.AuthorizationRef = new("auth-001")
	if err := ValidateModeTransition(live); err != nil {
		t.Fatalf("live transition with authorization rejected: %v", err)
	}

	same := valid
	same.ToMode = same.FromMode
	if err := ValidateModeTransition(same); err == nil {
		t.Fatal("same-mode transition accepted")
	}
}
