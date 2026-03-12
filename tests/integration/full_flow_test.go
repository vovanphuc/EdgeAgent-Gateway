package integration

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/edgeagent/gateway/internal/adapter"
	"github.com/edgeagent/gateway/internal/config"
	"github.com/edgeagent/gateway/internal/device"
	"github.com/edgeagent/gateway/internal/domain"
	"github.com/edgeagent/gateway/internal/mcp"
	"github.com/edgeagent/gateway/internal/safety"

	_ "github.com/mattn/go-sqlite3"
)

// testGateway wraps a fully wired gateway for integration testing.
type testGateway struct {
	registry   *device.Registry
	adapterMgr *adapter.Manager
	policy     *safety.PolicyEngine
	approval   *safety.ApprovalGate
	audit      *safety.AuditLog
	roles      *safety.RoleChecker
	server     *mcp.Server
	cancel     context.CancelFunc
}

func newTestGateway(t *testing.T) *testGateway {
	t.Helper()

	tmpDir := t.TempDir()
	auditPath := filepath.Join(tmpDir, "audit.db")

	auditLog, err := safety.NewAuditLog(auditPath)
	if err != nil {
		t.Fatalf("failed to create audit log: %v", err)
	}

	roles := safety.NewRoleChecker()

	policyRules := []domain.PolicyRule{
		{ID: "allow-reads", ToolPattern: "sensor.*", Role: "*", Effect: domain.EffectAllow, Priority: 80},
		{ID: "approval-writes", ToolPattern: "relay.*", Role: "operator", Effect: domain.EffectRequireApproval, Priority: 70},
		{ID: "allow-admin", ToolPattern: "*", Role: "admin", Effect: domain.EffectAllow, Priority: 90},
		{ID: "deny-default", ToolPattern: "*", Role: "*", Effect: domain.EffectDeny, Priority: 0},
	}
	policy := safety.NewPolicyEngine(policyRules)
	approval := safety.NewApprovalGate(30 * time.Second)

	registry := device.NewRegistry(func() {})
	adapterMgr := adapter.NewManager("test-gateway", nil)

	server := mcp.NewServer(registry, adapterMgr, policy, approval, auditLog, roles)

	_, cancel := context.WithCancel(context.Background())

	// Register simulated devices
	registry.Register(&domain.Device{
		ID:        "sim-temp-01",
		Name:      "Temperature Sensor",
		AdapterID: "simulator",
		Status:    domain.StatusOnline,
		Capabilities: []domain.Capability{
			{
				Name:        "sensor.read",
				Type:        domain.CapRead,
				RiskLevel:   domain.RiskLow,
				Description: "Read temperature sensor",
			},
		},
		LastSeen: time.Now(),
	})

	registry.Register(&domain.Device{
		ID:        "sim-relay-01",
		Name:      "Test Relay",
		AdapterID: "simulator",
		Status:    domain.StatusOnline,
		Capabilities: []domain.Capability{
			{
				Name:        "relay.set",
				Type:        domain.CapWrite,
				RiskLevel:   domain.RiskHigh,
				Description: "Set relay state",
			},
		},
		LastSeen: time.Now(),
	})

	return &testGateway{
		registry:   registry,
		adapterMgr: adapterMgr,
		policy:     policy,
		approval:   approval,
		audit:      auditLog,
		roles:      roles,
		server:     server,
		cancel:     cancel,
	}
}

func (gw *testGateway) Stop(t *testing.T) {
	t.Helper()
	gw.cancel()
	gw.audit.Close()
}

func TestFullFlow_ListTools(t *testing.T) {
	gw := newTestGateway(t)
	defer gw.Stop(t)

	tools := gw.server.ListTools()
	if len(tools) == 0 {
		t.Fatal("expected at least one tool")
	}

	foundDeviceList := false
	for _, tool := range tools {
		if tool.Name == "device.list" {
			foundDeviceList = true
		}
	}
	if !foundDeviceList {
		t.Error("missing builtin tool 'device.list'")
	}
}

func TestFullFlow_PolicyDeny(t *testing.T) {
	gw := newTestGateway(t)
	defer gw.Stop(t)

	caller := &domain.CallerInfo{
		Identity: "test-viewer",
		Role:     "viewer",
	}

	req := mcp.ToolCallRequest{
		Name:      "relay.set",
		Arguments: json.RawMessage(`{"device_id":"sim-relay-01"}`),
	}

	_, err := gw.server.HandleToolCall(context.Background(), caller, req)
	if err == nil {
		t.Fatal("expected policy denial for viewer calling relay.set")
	}
}

func TestFullFlow_AdminAllowed(t *testing.T) {
	gw := newTestGateway(t)
	defer gw.Stop(t)

	caller := &domain.CallerInfo{
		Identity: "test-admin",
		Role:     "admin",
	}

	req := mcp.ToolCallRequest{
		Name:      "device.list",
		Arguments: json.RawMessage(`{}`),
	}

	result, err := gw.server.HandleToolCall(context.Background(), caller, req)
	if err != nil {
		t.Fatalf("admin should be allowed to call device.list: %v", err)
	}

	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestFullFlow_AuditRecording(t *testing.T) {
	gw := newTestGateway(t)
	defer gw.Stop(t)

	caller := &domain.CallerInfo{
		Identity: "test-admin",
		Role:     "admin",
	}

	req := mcp.ToolCallRequest{
		Name:      "device.list",
		Arguments: json.RawMessage(`{}`),
	}

	gw.server.HandleToolCall(context.Background(), caller, req)

	records, err := gw.audit.Query(safety.QueryOpts{Limit: 10})
	if err != nil {
		t.Fatalf("failed to query audit: %v", err)
	}

	if len(records) == 0 {
		t.Fatal("expected at least one audit record")
	}

	rec := records[0]
	if rec.ToolName != "device.list" {
		t.Errorf("expected tool name 'device.list', got %q", rec.ToolName)
	}
	if rec.Caller.Identity != "test-admin" {
		t.Errorf("expected caller 'test-admin', got %q", rec.Caller.Identity)
	}
}

func TestFullFlow_DeviceRegistration(t *testing.T) {
	gw := newTestGateway(t)
	defer gw.Stop(t)

	devices := gw.registry.List("", "")
	if len(devices) != 2 {
		t.Errorf("expected 2 devices, got %d", len(devices))
	}

	gw.registry.Deregister("sim-temp-01")
	devices = gw.registry.List("", "")
	if len(devices) != 1 {
		t.Errorf("expected 1 device after deregister, got %d", len(devices))
	}
}

func TestFullFlow_SimulatorAdapter(t *testing.T) {
	simBinary := filepath.Join("..", "..", "bin", "edgeagent-simulator")
	if _, err := os.Stat(simBinary); os.IsNotExist(err) {
		t.Skip("simulator binary not found — run 'make build-simulator' first")
	}

	gw := newTestGateway(t)
	defer gw.Stop(t)

	ctx := context.Background()

	adapterCfg := map[string]config.AdapterConfig{
		"simulator": {
			Binary:  simBinary,
			Enabled: true,
		},
	}

	if err := gw.adapterMgr.StartAll(ctx, adapterCfg); err != nil {
		t.Fatalf("failed to start simulator: %v", err)
	}
	defer gw.adapterMgr.StopAll()

	devices, err := gw.adapterMgr.Discover(ctx, "simulator")
	if err != nil {
		t.Fatalf("discover failed: %v", err)
	}

	if len(devices) == 0 {
		t.Fatal("simulator should discover at least one device")
	}
}
