package benchmark

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/edgeagent/gateway/internal/device"
	"github.com/edgeagent/gateway/internal/domain"
	"github.com/edgeagent/gateway/internal/mcp"
	"github.com/edgeagent/gateway/internal/safety"

	_ "github.com/mattn/go-sqlite3"
)

func newBenchGateway(b *testing.B) (*mcp.Server, func()) {
	b.Helper()

	tmpDir := b.TempDir()
	auditPath := filepath.Join(tmpDir, "bench-audit.db")

	auditLog, err := safety.NewAuditLog(auditPath)
	if err != nil {
		b.Fatalf("failed to create audit log: %v", err)
	}

	roles := safety.NewRoleChecker()
	rules := []domain.PolicyRule{
		{ID: "allow-all", ToolPattern: "*", Role: "*", Effect: domain.EffectAllow, Priority: 100},
	}
	policy := safety.NewPolicyEngine(rules)
	approval := safety.NewApprovalGate(30 * time.Second)

	registry := device.NewRegistry(func() {})
	registry.Register(&domain.Device{
		ID:          "bench-device",
		Name:        "Benchmark Device",
		AdapterID:   "benchmark",
		AdapterType: "benchmark",
		Status:      domain.StatusOnline,
		Capabilities: []domain.Capability{
			{Name: "sensor.read", Type: domain.CapRead, RiskLevel: domain.RiskLow},
		},
		LastSeen: time.Now(),
	})

	server := mcp.NewServer(registry, nil, policy, approval, auditLog, roles)

	cleanup := func() {
		auditLog.Close()
	}

	return server, cleanup
}

func BenchmarkToolCallLatency_BuiltinTool(b *testing.B) {
	server, cleanup := newBenchGateway(b)
	defer cleanup()

	caller := &domain.CallerInfo{Identity: "bench-user", Role: "admin"}
	req := mcp.ToolCallRequest{
		Name:      "device.list",
		Arguments: json.RawMessage(`{}`),
	}
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		server.HandleToolCall(ctx, caller, req)
	}
}

func BenchmarkToolCallLatency_PolicyEvaluation(b *testing.B) {
	rules := []domain.PolicyRule{
		{ID: "r1", ToolPattern: "sensor.*", Role: "viewer", Effect: domain.EffectAllow, Priority: 80},
		{ID: "r2", ToolPattern: "relay.*", Role: "operator", Effect: domain.EffectRequireApproval, Priority: 70},
		{ID: "r3", ToolPattern: "camera.*", Role: "operator", Effect: domain.EffectAllow, Priority: 60},
		{ID: "r4", ToolPattern: "*", Role: "admin", Effect: domain.EffectAllow, Priority: 90},
		{ID: "r5", ToolPattern: "*", Role: "*", Effect: domain.EffectDeny, Priority: 0},
	}
	policy := safety.NewPolicyEngine(rules)

	action := &domain.Action{
		ToolName: "sensor.read",
		DeviceID: "temp-01",
		Caller:   domain.CallerInfo{Identity: "user", Role: "viewer"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		policy.Evaluate(action)
	}
}

func BenchmarkDeviceRegistry_Lookup(b *testing.B) {
	registry := device.NewRegistry(func() {})

	for i := 0; i < 100; i++ {
		registry.Register(&domain.Device{
			ID:          fmt.Sprintf("device-%d", i),
			Name:        fmt.Sprintf("Bench Device %d", i),
			AdapterID:   "benchmark",
			AdapterType: "benchmark",
			Status:      domain.StatusOnline,
			Capabilities: []domain.Capability{
				{Name: "sensor.read", Type: domain.CapRead, RiskLevel: domain.RiskLow},
			},
			LastSeen: time.Now(),
		})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		registry.List("", "")
	}
}

func BenchmarkAuditLog_Record(b *testing.B) {
	tmpDir := b.TempDir()
	auditPath := filepath.Join(tmpDir, "bench-audit.db")

	auditLog, err := safety.NewAuditLog(auditPath)
	if err != nil {
		b.Fatalf("failed to create audit log: %v", err)
	}
	defer auditLog.Close()

	action := &domain.Action{
		ID:       "bench-action",
		ToolName: "sensor.read",
		DeviceID: "temp-01",
		Caller:   domain.CallerInfo{Identity: "bench-user", Role: "operator"},
		Params:   json.RawMessage(`{}`),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		auditLog.Record(action, json.RawMessage(`{"value":23.5}`), nil, domain.EffectAllow, "", 5, "")
	}
}
