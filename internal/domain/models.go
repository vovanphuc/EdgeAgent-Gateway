package domain

import (
	"encoding/json"
	"time"
)

// DeviceStatus represents the operational state of a device.
type DeviceStatus string

const (
	StatusOnline   DeviceStatus = "online"
	StatusOffline  DeviceStatus = "offline"
	StatusDegraded DeviceStatus = "degraded"
)

// CapabilityType indicates whether a capability is read-only or write.
type CapabilityType string

const (
	CapRead  CapabilityType = "read"
	CapWrite CapabilityType = "write"
)

// RiskLevel indicates the risk associated with a capability.
type RiskLevel string

const (
	RiskLow    RiskLevel = "low"
	RiskMedium RiskLevel = "medium"
	RiskHigh   RiskLevel = "high"
)

// ActionStatus tracks the lifecycle of a tool call action.
type ActionStatus string

const (
	ActionPending  ActionStatus = "pending"
	ActionApproved ActionStatus = "approved"
	ActionRejected ActionStatus = "rejected"
	ActionExecuted ActionStatus = "executed"
	ActionFailed   ActionStatus = "failed"
)

// ApprovalStatus tracks the lifecycle of an approval request.
type ApprovalStatus string

const (
	ApprovalPending  ApprovalStatus = "pending"
	ApprovalApproved ApprovalStatus = "approved"
	ApprovalRejected ApprovalStatus = "rejected"
	ApprovalTimeout  ApprovalStatus = "timeout"
)

// Effect is the result of a policy evaluation.
type Effect string

const (
	EffectAllow           Effect = "allow"
	EffectDeny            Effect = "deny"
	EffectRequireApproval Effect = "require_approval"
)

// Device represents a physical or virtual device managed by the gateway.
type Device struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	AdapterType  string            `json:"adapter_type"`
	AdapterID    string            `json:"adapter_id"`
	Capabilities []Capability      `json:"capabilities"`
	Status       DeviceStatus      `json:"status"`
	LastSeen     time.Time         `json:"last_seen"`
	Metadata     map[string]string `json:"metadata"`
	CreatedAt    time.Time         `json:"created_at"`
}

// Capability describes a single action a device can perform.
type Capability struct {
	Name         string          `json:"name"`
	Type         CapabilityType  `json:"type"`
	RiskLevel    RiskLevel       `json:"risk_level"`
	ParamsSchema json.RawMessage `json:"params_schema"`
	Description  string          `json:"description"`
}

// CallerInfo identifies who made a tool call.
type CallerInfo struct {
	Identity string `json:"identity"`
	Role     string `json:"role"`
	Source   string `json:"source"`
}

// Action represents a tool call request flowing through the safety plane.
type Action struct {
	ID        string          `json:"id"`
	ToolName  string          `json:"tool_name"`
	DeviceID  string          `json:"device_id"`
	Params    json.RawMessage `json:"params"`
	Caller    CallerInfo      `json:"caller"`
	Status    ActionStatus    `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
}

// ApprovalRequest represents a pending human approval for a high-risk action.
type ApprovalRequest struct {
	ID         string          `json:"id"`
	ActionID   string          `json:"action_id"`
	ToolName   string          `json:"tool_name"`
	DeviceID   string          `json:"device_id"`
	DeviceName string          `json:"device_name"`
	Params     json.RawMessage `json:"params"`
	Caller     CallerInfo      `json:"caller"`
	Context    string          `json:"context"`
	Status     ApprovalStatus  `json:"status"`
	Approver   string          `json:"approver"`
	Reason     string          `json:"reason"`
	CreatedAt  time.Time       `json:"created_at"`
	ResolvedAt *time.Time      `json:"resolved_at"`
	TimeoutAt  time.Time       `json:"timeout_at"`
}

// ExecutionRecord is an immutable audit entry for every tool call.
type ExecutionRecord struct {
	ID           string          `json:"id"`
	ActionID     string          `json:"action_id"`
	ToolName     string          `json:"tool_name"`
	DeviceID     string          `json:"device_id"`
	Params       json.RawMessage `json:"params"`
	Result       json.RawMessage `json:"result"`
	Error        string          `json:"error"`
	DurationMs   int64           `json:"duration_ms"`
	Caller       CallerInfo      `json:"caller"`
	ApprovalID   string          `json:"approval_id"`
	PolicyRuleID string          `json:"policy_rule_id"`
	PolicyEffect string          `json:"policy_effect"`
	AuditHash    string          `json:"audit_hash"`
	CreatedAt    time.Time       `json:"created_at"`
}

// PolicyRule defines an access control rule evaluated by the policy engine.
type PolicyRule struct {
	ID            string `json:"id" yaml:"id"`
	ToolPattern   string `json:"tool_pattern" yaml:"tool_pattern"`
	DevicePattern string `json:"device_pattern" yaml:"device_pattern"`
	Role          string `json:"role" yaml:"role"`
	Effect        Effect `json:"effect" yaml:"effect"`
	Priority      int    `json:"priority" yaml:"priority"`
	Description   string `json:"description" yaml:"description"`
}
