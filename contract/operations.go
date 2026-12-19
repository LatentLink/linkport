package contract

// Failure signal types emitted by a local adaptor (LP-REQ-008).
const (
	SignalTypeFailure     = "failure"
	SignalTypeCompromise  = "compromise"
	SignalTypeRogue       = "rogue" // label-only v1 type; no distinct routing/containment/policy semantics
	SignalTypeUncertainty = "uncertainty"
	SignalTypeConflict    = "conflict"
)

// Provenance attaches source/version/context metadata to core operations.
type Provenance struct {
	Source     string   `json:"source"`
	Version    string   `json:"version,omitempty"`
	ContextRef string   `json:"context_ref,omitempty"`
	Confidence *float64 `json:"confidence,omitempty"`
}

// InteractionRequest carries input and context to one agent (LP-REQ-004).
type InteractionRequest struct {
	SessionID   string     `json:"session_id,omitempty"`
	Input       string     `json:"input"`
	ContextRefs []string   `json:"context_refs,omitempty"`
	Provenance  Provenance `json:"provenance,omitzero"`
}

// InteractionResult carries output from one agent (LP-REQ-004).
type InteractionResult struct {
	Output     string     `json:"output"`
	Provenance Provenance `json:"provenance,omitzero"`
}

// InterAgentMessage represents a mediated message between agents (LP-REQ-004).
type InterAgentMessage struct {
	MessageID   string     `json:"message_id"`
	FromAgentID string     `json:"from_agent_id"`
	ToAgentID   string     `json:"to_agent_id"`
	Content     string     `json:"content"`
	Provenance  Provenance `json:"provenance,omitzero"`
}

// MemoryEntry is a per-agent memory/context value with provenance metadata
// (LP-REQ-005).
type MemoryEntry struct {
	Key        string     `json:"key"`
	Value      string     `json:"value"`
	Version    string     `json:"version,omitempty"`
	Provenance Provenance `json:"provenance,omitzero"`
}

// ControlMessage carries local-control expectations, targets, interventions,
// or fallback requests through the local-control plug (LP-REQ-007).
type ControlMessage struct {
	MessageID  string         `json:"message_id"`
	Kind       string         `json:"kind"`
	Payload    map[string]any `json:"payload,omitempty"`
	Provenance Provenance     `json:"provenance,omitzero"`
}

// FailureSignal reports failure, compromise, rogue (label-only), uncertainty,
// or conflicting information associated with an agent (LP-REQ-008).
type FailureSignal struct {
	SignalID   string         `json:"signal_id"`
	SignalType string         `json:"signal_type"`
	Message    string         `json:"message"`
	Details    map[string]any `json:"details,omitempty"`
	Provenance Provenance     `json:"provenance,omitzero"`
}

// ContainmentRequest asks the adaptor to contain/quarantine an agent
// (LP-REQ-009).
type ContainmentRequest struct {
	RequestID  string     `json:"request_id"`
	Reason     string     `json:"reason"`
	Scope      string     `json:"scope,omitempty"`
	Provenance Provenance `json:"provenance,omitzero"`
}

// FallbackRequest asks the adaptor to engage fallback behavior (LP-REQ-009).
type FallbackRequest struct {
	RequestID  string     `json:"request_id"`
	Reason     string     `json:"reason"`
	Fallback   string     `json:"fallback,omitempty"`
	Provenance Provenance `json:"provenance,omitzero"`
}
