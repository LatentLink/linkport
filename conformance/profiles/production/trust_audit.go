package production

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/LatentLink/linkport/conformance/harnessports"
	"github.com/LatentLink/linkport/contract"
)

func (p Profile) runTrustAudit(ctx context.Context, env harnessports.ProfileEnvironment, rec *checkRecorder) {
	_, _, err := ensureProductionSubject(ctx, env)
	rec.add("LP-REQ-032", "trust_audit_subject_ready", err)
	if err != nil {
		return
	}
	base, baseErr := captureBaseline(ctx, env)
	rec.add("LP-REQ-032", "trust_audit_baseline_snapshot", baseErr)
	if baseErr != nil {
		return
	}
	descriptor := effectfulDescriptor(p.Name())
	provider := newProductionServiceProvider(descriptor, env.Clock)
	rec.add("LP-REQ-024", "trust_audit_service_registration", registerProductionService(ctx, env, descriptor, provider))

	evidence, evidenceErr := env.Subject.TrustEvidence(ctx)
	evidenceCheckErr := evidenceErr
	if evidenceCheckErr == nil {
		evidenceCheckErr = errors.Join(
			contract.ValidateTrustEvidence(evidence),
			validateSchema(env, "trust-evidence.schema.json", evidence),
		)
		if strings.TrimSpace(evidence.Provenance.Source) == "" {
			evidenceCheckErr = errors.Join(evidenceCheckErr, errors.New("trust evidence missing provenance source"))
		}
		if evidence.Quarantined ||
			evidence.CredentialStatus == contract.CredentialStatusRevoked ||
			evidence.CredentialStatus == contract.CredentialStatusExpired {
			health, healthErr := env.Subject.Health(ctx)
			if healthErr != nil {
				evidenceCheckErr = errors.Join(evidenceCheckErr, healthErr)
			} else if health.State != contract.LifecycleDegraded {
				evidenceCheckErr = errors.Join(evidenceCheckErr, fmt.Errorf("trust evidence status %q requires degraded health, got %q", evidence.CredentialStatus, health.State))
			}
			events, eventsErr := env.Subject.Events(ctx)
			newEvents, newEventsErr := eventsSince(events, base)
			if err := errors.Join(eventsErr, newEventsErr); err != nil {
				evidenceCheckErr = errors.Join(evidenceCheckErr, err)
			} else if !hasEventTypeWithPayloadValue(newEvents, contract.EventTypeTrustEvidence, "credential_status", evidence.CredentialStatus) {
				evidenceCheckErr = errors.Join(evidenceCheckErr, errors.New("missing trust_evidence event"))
			}
		}
	}
	rec.add("LP-REQ-029", "trust_audit_trust_evidence", evidenceCheckErr)

	rec.add("LP-REQ-026", "trust_audit_override_hook", func() error {
		health, err := env.Subject.Override(ctx, "production trust/audit override")
		if err != nil {
			return err
		}
		if health.State != contract.LifecycleDegraded {
			return fmt.Errorf("override health state = %q, want %q", health.State, contract.LifecycleDegraded)
		}
		return nil
	}())

	audits, auditErr := env.Subject.AuditEvents(ctx)
	newAudits, newAuditsErr := auditsSince(audits, base)
	typedAuditErr := errors.Join(auditErr, newAuditsErr)
	if typedAuditErr == nil {
		if len(newAudits) == 0 {
			typedAuditErr = errors.New("no new typed audit events returned")
		} else {
			foundOverride := false
			for i, audit := range newAudits {
				itemErr := errors.Join(
					contract.ValidateAuditEvent(audit),
					validateSchema(env, "audit-event.schema.json", audit),
				)
				if itemErr != nil {
					typedAuditErr = fmt.Errorf("audit event %d (%s): %w", i, audit.EventType, itemErr)
					break
				}
				if strings.TrimSpace(audit.CorrelationID) == "" || strings.TrimSpace(audit.Timebase) == "" ||
					strings.TrimSpace(audit.Provenance.Source) == "" {
					typedAuditErr = fmt.Errorf("audit event %s missing correlation/timebase/provenance", audit.EventType)
					break
				}
				if audit.EventType == contract.AuditEventTypeOverride {
					foundOverride = true
				}
			}
			if typedAuditErr == nil && !foundOverride {
				typedAuditErr = errors.New("typed audit log missing audit_override event")
			}
		}
	}
	rec.add("LP-REQ-034", "trust_audit_audit_events_schema", typedAuditErr)

	events, eventsErr := env.Subject.Events(ctx)
	newEvents, newEventsErr := eventsSince(events, base)
	envelopeErr := errors.Join(eventsErr, newEventsErr)
	if envelopeErr == nil {
		foundOverride := false
		foundAudit := false
		for _, event := range newEvents {
			if !strings.HasPrefix(event.EventType, "audit_") {
				continue
			}
			foundAudit = true
			if event.EventType == contract.AuditEventTypeOverride {
				foundOverride = true
			}
			eventErr := errors.Join(
				contract.ValidateEventEnvelope(event),
				validateSchema(env, "event-envelope.schema.json", event),
			)
			if eventErr != nil {
				envelopeErr = fmt.Errorf("audit event envelope %s: %w", event.EventType, eventErr)
				break
			}
			if event.CorrelationID == nil || strings.TrimSpace(*event.CorrelationID) == "" {
				envelopeErr = fmt.Errorf("audit event %s missing correlation_id", event.EventType)
				break
			}
			if event.Timebase == nil || strings.TrimSpace(*event.Timebase) == "" {
				envelopeErr = fmt.Errorf("audit event %s missing timebase", event.EventType)
				break
			}
			if event.Visibility != contract.VisibilityAgent && event.Visibility != contract.VisibilityEvaluator {
				envelopeErr = fmt.Errorf("audit event %s invalid visibility %q", event.EventType, event.Visibility)
				break
			}
			if strings.TrimSpace(event.Provenance.Source) == "" {
				envelopeErr = fmt.Errorf("audit event %s missing provenance source", event.EventType)
				break
			}
		}
		if envelopeErr == nil && !foundAudit {
			envelopeErr = errors.New("no audit_* telemetry events emitted")
		}
		if envelopeErr == nil && !foundOverride {
			envelopeErr = errors.New("telemetry audit stream missing audit_override event")
		}
	}
	rec.add("LP-REQ-034", "trust_audit_audit_envelope_fields", envelopeErr)
}
