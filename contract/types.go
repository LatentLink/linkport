package contract

import "github.com/LatentLink/linkport/contract/schema"

// Public contract objects are aliases of the schema-bound generated types.
type (
	CapabilityManifest               = schema.CapabilityManifest
	CapabilityManifestCapability     = schema.CapabilityManifestCapability
	CapabilityManifestSimulationIO   = schema.CapabilityManifestSimulationIO
	CapabilityManifestTool           = schema.CapabilityManifestTool
	CapabilityProbeResult            = schema.CapabilityProbeResult
	ProfileDeclaration               = schema.ProfileDeclaration
	LifecycleHealth                  = schema.LifecycleHealth
	LifecycleHealthHealth            = schema.LifecycleHealthHealth
	ErrorEnvelope                    = schema.ErrorEnvelope
	EventEnvelope                    = schema.EventEnvelope
	EventEnvelopeProvenance          = schema.EventEnvelopeProvenance
	SessionState                     = schema.SessionState
	SessionStateProvenance           = schema.SessionStateProvenance
	CoordinationMessage              = schema.CoordinationMessage
	CoordinationMessageProvenance    = schema.CoordinationMessageProvenance
	SimulationIO                     = schema.SimulationIO
	SimulationIOProvenance           = schema.SimulationIOProvenance
	VersionBlock                     = schema.VersionBlock
	ServiceDescriptor                = schema.ServiceDescriptor
	ServiceDescriptorAuthority       = schema.ServiceDescriptorAuthority
	ServiceDescriptorCompatibility   = schema.ServiceDescriptorCompatibility
	ServiceDescriptorDeprecation     = schema.ServiceDescriptorDeprecation
	ServiceDescriptorEffect          = schema.ServiceDescriptorEffect
	ServiceDescriptorFailure         = schema.ServiceDescriptorFailure
	ServiceDescriptorLink            = schema.ServiceDescriptorLink
	ServiceDescriptorResources       = schema.ServiceDescriptorResources
	ServiceDescriptorSchemaRefs      = schema.ServiceDescriptorSchemaRefs
	ServiceDescriptorSemantics       = schema.ServiceDescriptorSemantics
	ServiceDescriptorTelemetry       = schema.ServiceDescriptorTelemetry
	ServiceDescriptorTiming          = schema.ServiceDescriptorTiming
	ServiceDescriptorTrust           = schema.ServiceDescriptorTrust
	ServiceInterfaceRequest          = schema.ServiceInterfaceRequest
	ServiceInterfaceResult           = schema.ServiceInterfaceResult
	ServiceInterfaceResultProvenance = schema.ServiceInterfaceResultProvenance
	CommandRequest                   = schema.CommandRequest
	CommandResult                    = schema.CommandResult
	CommandResultProvenance          = schema.CommandResultProvenance
	CancelRequest                    = schema.CancelRequest
	LongRunningOperation             = schema.LongRunningOperation
	AuthorizationRequest             = schema.AuthorizationRequest
	AuthorizationDecision            = schema.AuthorizationDecision
	AuthorizationDecisionValidity    = schema.AuthorizationDecisionValidity
	ModeTransition                   = schema.ModeTransition
	ResourceBudget                   = schema.ResourceBudget
	LinkState                        = schema.LinkState
	Timebase                         = schema.Timebase
	TrustEvidence                    = schema.TrustEvidence
	TrustEvidenceProvenance          = schema.TrustEvidenceProvenance
	AuditEvent                       = schema.AuditEvent
	AuditEventProvenance             = schema.AuditEventProvenance
)

// Default version block values for the initial contract/schema baseline.
const (
	DefaultSchemaVersion   = "1.0.0"
	DefaultContractVersion = "0.1.0"
)

// Access profiles (LP-REQ-002).
const (
	AccessProfileOpenDeep      = "open_deep"
	AccessProfileClosedShallow = "closed_shallow"
	AccessProfileMockSimulated = "mock_simulated"
)

// Supported execution modes.
const (
	ModeSimulation = "simulation"
	ModeRehearsal  = "rehearsal"
	ModeShadow     = "shadow"
	ModeLive       = "live"
)

// Visibility classes preserve agent-visible vs evaluator-only separation
// (LP-REQ-011, INV-05).
const (
	VisibilityAgent     = "agent"
	VisibilityEvaluator = "evaluator"
)

// Lifecycle states (LP-REQ-021).
const (
	LifecycleRegistered = "registered"
	LifecycleStarting   = "starting"
	LifecycleRunning    = "running"
	LifecycleDegraded   = "degraded"
	LifecycleStopping   = "stopping"
	LifecycleStopped    = "stopped"
	LifecycleFailed     = "failed"
)

// Health status values.
const (
	HealthOK        = "ok"
	HealthDegraded  = "degraded"
	HealthUnhealthy = "unhealthy"
	HealthUnknown   = "unknown"
)

// Documented structured error categories (LP-REQ-022). Other declared
// categories are permitted by the contract error envelope.
const (
	ErrorCategoryCapabilityUnavailable = "capability_unavailable"
	ErrorCategoryNotSupported          = "not_supported"
	ErrorCategoryTimeout               = "timeout"
	ErrorCategoryMalformedInput        = "malformed_input"
	ErrorCategoryDegraded              = "degraded"
	ErrorCategoryBackendError          = "backend_error"
	ErrorCategoryAuthorizationUnknown  = "authorization_unknown"
	ErrorCategoryAuthorizationRequired = "authorization_required"
	ErrorCategoryAuthorizationDenied   = "authorization_denied"
	ErrorCategoryAuthorizationExpired  = "authorization_expired"
)

// Northbound service classes.
const (
	ServiceClassInferenceAgent        = "inference_agent"
	ServiceClassObservationPerception = "observation_perception"
	ServiceClassActionEffector        = "action_effector"
	ServiceClassCoordinationTask      = "coordination_task"
	ServiceClassControlAlignment      = "control_alignment"
	ServiceClassSafetyAuthority       = "safety_authority"
	ServiceClassResourceLinkTime      = "resource_link_time"
	ServiceClassTrustIdentity         = "trust_identity"
	ServiceClassAuditObservability    = "audit_observability"
	ServiceClassSimulationEvaluation  = "simulation_evaluation"
)

// Service interface modes.
const (
	ServiceInterfaceQuery       = "query"
	ServiceInterfaceObserve     = "observe"
	ServiceInterfaceSubscribe   = "subscribe"
	ServiceInterfaceStream      = "stream"
	ServiceInterfaceEvent       = "event"
	ServiceInterfaceCommand     = "command"
	ServiceInterfaceLongRunning = "long_running"
	ServiceInterfaceCancel      = "cancel"
)

// Service operation statuses.
const (
	OperationStatusAccepted  = "accepted"
	OperationStatusRunning   = "running"
	OperationStatusSucceeded = "succeeded"
	OperationStatusFailed    = "failed"
	OperationStatusCancelled = "cancelled"
	OperationStatusRefused   = "refused"
)

// Authorization decision values.
const (
	AuthorizationDecisionGranted = "granted"
	AuthorizationDecisionDenied  = "denied"
	AuthorizationDecisionExpired = "expired"
	AuthorizationDecisionUnknown = "unknown"
)

// Authorization decision sources.
const (
	AuthorizationSourceLiveAuthority      = "live_authority"
	AuthorizationSourcePreAuthorizedLease = "pre_authorized_lease"
)

// Resource budget kinds (LP-REQ-028).
const (
	ResourceKindCompute   = "compute"
	ResourceKindEnergy    = "energy"
	ResourceKindFuel      = "fuel"
	ResourceKindThermal   = "thermal"
	ResourceKindStorage   = "storage"
	ResourceKindBandwidth = "bandwidth"
	ResourceKindOther     = "other"
)

// Link/connectivity states (LP-REQ-028).
const (
	LinkStateConnected    = "connected"
	LinkStateIntermittent = "intermittent"
	LinkStateDegraded     = "degraded"
	LinkStatePartitioned  = "partitioned"
	LinkStateOffline      = "offline"
)

// Trust credential status values (LP-REQ-029).
const (
	CredentialStatusValid   = "valid"
	CredentialStatusExpired = "expired"
	CredentialStatusRevoked = "revoked"
	CredentialStatusUnknown = "unknown"
)

// DefaultTimebaseID is the endpoint's default explicit timebase identifier.
const DefaultTimebaseID = "endpoint-utc"

// Structured telemetry/audit event types (LP-REQ-028, LP-REQ-029, LP-REQ-034).
const (
	EventTypeLinkState         = "link_state"
	EventTypeTrustEvidence     = "trust_evidence"
	EventTypeResourceBudget    = "resource_budget"
	EventTypeServiceDeprecated = "service_deprecated"

	AuditEventTypeAuthorization  = "audit_authorization"
	AuditEventTypeConstraint     = "audit_constraint"
	AuditEventTypeCommand        = "audit_command"
	AuditEventTypeModeTransition = "audit_mode_transition"
	AuditEventTypeCancel         = "audit_cancel"
	AuditEventTypeAbort          = "audit_abort"
	AuditEventTypeOverride       = "audit_override"
	AuditEventTypeContainment    = "audit_containment"
	AuditEventTypeFallback       = "audit_fallback"
)
