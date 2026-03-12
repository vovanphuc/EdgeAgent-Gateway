package mcp_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/edgeagent/gateway/internal/device"
	"github.com/edgeagent/gateway/internal/domain"
	"github.com/edgeagent/gateway/internal/mcp"
	"github.com/edgeagent/gateway/internal/safety"

	_ "github.com/mattn/go-sqlite3"
)

func newComplianceServer(t *testing.T) *mcp.Server {
	t.Helper()

	tmpDir := t.TempDir()
	auditLog, err := safety.NewAuditLog(filepath.Join(tmpDir, "audit.db"))
	if err != nil {
		t.Fatalf("failed to create audit log: %v", err)
	}
	t.Cleanup(func() { auditLog.Close() })

	roles := safety.NewRoleChecker()
	rules := []domain.PolicyRule{
		{ID: "allow-all", ToolPattern: "*", Role: "*", Effect: domain.EffectAllow, Priority: 100},
	}
	policy := safety.NewPolicyEngine(rules)
	approval := safety.NewApprovalGate(30 * time.Second)

	registry := device.NewRegistry(func() {})
	registry.Register(&domain.Device{
		ID:          "mcp-test-device",
		Name:        "MCP Compliance Test Device",
		AdapterID:   "test",
		AdapterType: "test",
		Status:      domain.StatusOnline,
		Capabilities: []domain.Capability{
			{
				Name:         "sensor.read",
				Type:         domain.CapRead,
				RiskLevel:    domain.RiskLow,
				Description:  "Read sensor data",
				ParamsSchema: json.RawMessage(`{"type":"object","properties":{"unit":{"type":"string"}}}`),
			},
		},
		LastSeen: time.Now(),
	})

	return mcp.NewServer(registry, nil, policy, approval, auditLog, roles)
}

func TestMCPCompliance_ToolsList(t *testing.T) {
	server := newComplianceServer(t)

	tools := server.ListTools()

	if len(tools) == 0 {
		t.Fatal("tools/list must return at least one tool")
	}

	for _, tool := range tools {
		if tool.Name == "" {
			t.Error("tool missing required 'name' field")
		}
		if tool.Description == "" {
			t.Errorf("tool %q missing required 'description' field", tool.Name)
		}
	}
}

func TestMCPCompliance_ToolsListSerializable(t *testing.T) {
	server := newComplianceServer(t)

	tools := server.ListTools()

	// All tools must be JSON-serializable per MCP spec
	for _, tool := range tools {
		data, err := json.Marshal(tool)
		if err != nil {
			t.Errorf("tool %q not JSON-serializable: %v", tool.Name, err)
		}
		if len(data) == 0 {
			t.Errorf("tool %q serialized to empty JSON", tool.Name)
		}
	}
}

func TestMCPCompliance_ResourcesList(t *testing.T) {
	resources := mcp.BuiltinResources()

	if len(resources) == 0 {
		t.Fatal("resources/list must return at least one resource")
	}

	for _, res := range resources {
		if res.URI == "" {
			t.Error("resource missing 'uri'")
		}
		if res.Name == "" {
			t.Error("resource missing 'name'")
		}
		if res.MimeType == "" {
			t.Error("resource missing 'mimeType'")
		}
	}
}

func TestMCPCompliance_ResourcesSerializable(t *testing.T) {
	resources := mcp.BuiltinResources()

	for _, res := range resources {
		data, err := json.Marshal(res)
		if err != nil {
			t.Errorf("resource %q not JSON-serializable: %v", res.Name, err)
		}
		if len(data) == 0 {
			t.Errorf("resource %q serialized to empty JSON", res.Name)
		}
	}
}

func TestMCPCompliance_PromptsList(t *testing.T) {
	prompts := mcp.BuiltinPrompts()

	if len(prompts) == 0 {
		t.Fatal("prompts/list must return at least one prompt")
	}

	for _, p := range prompts {
		if p.Name == "" {
			t.Error("prompt missing 'name'")
		}
		if p.Description == "" {
			t.Error("prompt missing 'description'")
		}
	}
}

func TestMCPCompliance_ToolCallResponse(t *testing.T) {
	server := newComplianceServer(t)

	caller := &domain.CallerInfo{Identity: "mcp-test", Role: "admin"}

	req := mcp.ToolCallRequest{
		Name:      "device.list",
		Arguments: json.RawMessage(`{}`),
	}

	result, err := server.HandleToolCall(context.Background(), caller, req)
	if err != nil {
		t.Fatalf("tool call failed: %v", err)
	}

	// Result must be JSON-serializable (MCP requirement)
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("tool result not JSON-serializable: %v", err)
	}
	if len(data) == 0 {
		t.Error("tool result serialized to empty JSON")
	}
}

func TestMCPCompliance_ToolCallError(t *testing.T) {
	server := newComplianceServer(t)

	caller := &domain.CallerInfo{Identity: "mcp-test", Role: "admin"}

	req := mcp.ToolCallRequest{
		Name:      "nonexistent.tool",
		Arguments: json.RawMessage(`{}`),
	}

	_, err := server.HandleToolCall(context.Background(), caller, req)

	// MCP spec: errors should be returned, not panics
	if err == nil {
		t.Error("calling nonexistent tool should return error")
	}
}

func TestMCPCompliance_JSONRPCFormat(t *testing.T) {
	server := newComplianceServer(t)
	tools := server.ListTools()

	// Wrap in JSON-RPC 2.0 response format
	resp := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"result": map[string]interface{}{
			"tools": tools,
		},
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal JSON-RPC response: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("failed to parse JSON-RPC response: %v", err)
	}

	if parsed["jsonrpc"] != "2.0" {
		t.Error("JSON-RPC version must be '2.0'")
	}
}

func TestMCPCompliance_BuiltinToolSchemas(t *testing.T) {
	schemas := mcp.BuiltinToolSchemas()

	if len(schemas) == 0 {
		t.Fatal("expected built-in tool schemas")
	}

	requiredTools := []string{"device.list", "device.status", "workflow.approve"}
	for _, name := range requiredTools {
		schema, ok := schemas[name]
		if !ok {
			t.Errorf("missing schema for required tool %q", name)
			continue
		}

		// Must be valid JSON
		var parsed map[string]interface{}
		if err := json.Unmarshal(schema, &parsed); err != nil {
			t.Errorf("tool %q schema is invalid JSON: %v", name, err)
		}

		// Must have type=object
		if parsed["type"] != "object" {
			t.Errorf("tool %q schema type must be 'object'", name)
		}
	}
}
