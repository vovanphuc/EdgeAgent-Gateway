package adapter

import (
	"encoding/json"
)

// JSON-RPC 2.0 types for the adapter subprocess protocol.

// Request is a JSON-RPC 2.0 request from core to adapter.
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// Response is a JSON-RPC 2.0 response from adapter to core.
type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// RPCError is a JSON-RPC 2.0 error object.
type RPCError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// Notification is a JSON-RPC 2.0 notification from adapter to core (no ID).
type Notification struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// InitializeParams is sent to the adapter on startup.
type InitializeParams struct {
	GatewayID     string          `json:"gateway_id"`
	AdapterConfig json.RawMessage `json:"adapter_config"`
}

// InitializeResult is the adapter's response to initialize.
type InitializeResult struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Capabilities []string `json:"capabilities"`
	Status       string   `json:"status"`
}

// DiscoverResult contains discovered devices.
type DiscoverResult struct {
	Devices []DiscoveredDevice `json:"devices"`
}

// DiscoveredDevice is a device reported by an adapter during discovery.
type DiscoveredDevice struct {
	ID           string                 `json:"id"`
	Name         string                 `json:"name"`
	Capabilities []DiscoveredCapability `json:"capabilities"`
	Metadata     map[string]string      `json:"metadata"`
}

// DiscoveredCapability is a capability reported by an adapter.
type DiscoveredCapability struct {
	Name         string          `json:"name"`
	Type         string          `json:"type"`
	RiskLevel    string          `json:"risk_level"`
	ParamsSchema json.RawMessage `json:"params_schema"`
	Description  string          `json:"description"`
}

// ExecuteParams is sent to the adapter to execute a capability.
type ExecuteParams struct {
	DeviceID   string          `json:"device_id"`
	Capability string          `json:"capability"`
	Arguments  json.RawMessage `json:"arguments"`
}

// ExecuteResult is the adapter's response to an execute call.
type ExecuteResult struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
}

// HealthResult is the adapter's health check response.
type HealthResult struct {
	Status        string            `json:"status"`
	Devices       map[string]string `json:"devices"`
	UptimeSeconds int64             `json:"uptime_seconds"`
	LastError     *string           `json:"last_error"`
}

// DeviceChangedParams is sent by the adapter when a device changes.
type DeviceChangedParams struct {
	DeviceID   string           `json:"device_id"`
	ChangeType string           `json:"change_type"` // online, offline, capability_changed
	Device     *DiscoveredDevice `json:"device,omitempty"`
}

// EventParams is sent by the adapter for push events.
type EventParams struct {
	DeviceID  string          `json:"device_id"`
	EventType string          `json:"event_type"` // reading, alert, error, status_change
	Data      json.RawMessage `json:"data"`
	Timestamp string          `json:"timestamp"`
}

// Standard JSON-RPC error codes.
const (
	ErrCodeParseError       = -32700
	ErrCodeInvalidRequest   = -32600
	ErrCodeMethodNotFound   = -32601
	ErrCodeInvalidParams    = -32602
	ErrCodeDeviceNotRespond = -32000
	ErrCodeConnectionFailed = -32001
	ErrCodePermissionDenied = -32002
	ErrCodeResourceNotAvail = -32003
)

// NewRequest creates a JSON-RPC 2.0 request.
func NewRequest(id int, method string, params interface{}) (*Request, error) {
	var raw json.RawMessage
	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		raw = data
	}
	return &Request{
		JSONRPC: "2.0",
		ID:      &id,
		Method:  method,
		Params:  raw,
	}, nil
}
