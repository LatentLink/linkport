# Linkport Validation Report

- **Profile:** validation-production-assurance-scenario
- **Profile version:** 1.0.0
- **Report type:** validation
- **Assurance track:** production-assurance
- **Certification claim:** none
- **Contract version:** 0.1.0
- **Schema version:** 1.0.0
- **Result:** PASS
- **Generated at:** 2026-12-17T12:00:00Z

> Linkport production-assurance validation records local, deterministic scenario observations only. It is not operational certification, domain safety/legal review, or mission validation (`LP-CON-004`).

## Metrics

| Metric | Value | Unit | Description |
|---|---|---|---|
| authorization_refusals | 1 | commands | Unauthorized effectful commands refused with structured errors and zero provider dispatch. |
| authorized_commands | 1 | commands | Lease-authorized effectful commands executed through the production-assurance scenario. |
| mode_transitions | 2 | transitions | Simulation/shadow transitions exercised with effectful refusal in shadow mode (audit evidence checked separately). |
| effectful_commands_blocked | 1 | commands | Effectful commands refused after containment latching. |
| containment_events | 1 | events | Containment hooks producing degraded health and audited containment evidence. |
| cancel_safety_actions | 1 | actions | Cancellation safety actions completed after containment without an authorization reference. |
| audit_events_observed | 10 | events | Validated typed audit events observed during the production-assurance scenario. |
| domain_packs_validated | 7 | packs | In-repo contract-only domain profile packs validated against the core contract version. |

| Requirement | Profile | Check | Result | Detail |
|---|---|---|---|---|
| LP-REQ-032 | validation-production-assurance-scenario | validation_production_subject_ready | PASS |  |
| LP-REQ-023 | validation-production-assurance-scenario | validation_production_service_registration | PASS |  |
| LP-REQ-025 | validation-production-assurance-scenario | validation_production_unauthorized_refusal | PASS |  |
| LP-REQ-025 | validation-production-assurance-scenario | validation_production_lease_provisioning | PASS |  |
| LP-REQ-025 | validation-production-assurance-scenario | validation_production_authorized_command | PASS |  |
| LP-REQ-027 | validation-production-assurance-scenario | validation_production_shadow_transition | PASS |  |
| LP-REQ-027 | validation-production-assurance-scenario | validation_production_shadow_effectful_refused | PASS |  |
| LP-REQ-027 | validation-production-assurance-scenario | validation_production_shadow_return | PASS |  |
| LP-REQ-029 | validation-production-assurance-scenario | validation_production_trust_evidence | PASS |  |
| LP-REQ-028 | validation-production-assurance-scenario | validation_production_link_resource_evidence | PASS |  |
| LP-REQ-026 | validation-production-assurance-scenario | validation_production_containment | PASS |  |
| LP-REQ-026 | validation-production-assurance-scenario | validation_production_containment_blocks_command | PASS |  |
| LP-REQ-027 | validation-production-assurance-scenario | validation_production_cancel_after_containment | PASS |  |
| LP-REQ-034 | validation-production-assurance-scenario | validation_production_audit_evidence | PASS |  |
| LP-REQ-031 | validation-production-assurance-scenario | validation_production_domain_packs | PASS |  |
