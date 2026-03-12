package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaults(t *testing.T) {
	cfg := Defaults()

	if cfg.Gateway.ID != "gw-local-01" {
		t.Errorf("expected default gateway ID 'gw-local-01', got %q", cfg.Gateway.ID)
	}
	if !cfg.Transport.Stdio.Enabled {
		t.Error("stdio should be enabled by default")
	}
	if !cfg.Transport.HTTP.Enabled {
		t.Error("HTTP should be enabled by default")
	}
	if cfg.Transport.HTTP.Addr != ":8080" {
		t.Errorf("expected default HTTP addr ':8080', got %q", cfg.Transport.HTTP.Addr)
	}
	if cfg.Audit.Path != "./data/audit.db" {
		t.Errorf("expected default audit path './data/audit.db', got %q", cfg.Audit.Path)
	}
}

func TestLoad_FileNotFound(t *testing.T) {
	cfg, err := Load("/nonexistent/path/config.yaml")
	if err != nil {
		t.Fatalf("Load should not error on missing file: %v", err)
	}
	if cfg.Gateway.ID != "gw-local-01" {
		t.Error("expected defaults when file not found")
	}
}

func TestLoad_ValidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.yaml")

	yamlContent := `
gateway:
  id: "test-gw-42"
  name: "Test Gateway"
transport:
  http:
    enabled: true
    addr: ":9090"
  stdio:
    enabled: false
logging:
  level: debug
  format: text
`
	if err := os.WriteFile(path, []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.Gateway.ID != "test-gw-42" {
		t.Errorf("expected gateway ID 'test-gw-42', got %q", cfg.Gateway.ID)
	}
	if cfg.Gateway.Name != "Test Gateway" {
		t.Errorf("expected gateway name 'Test Gateway', got %q", cfg.Gateway.Name)
	}
	if cfg.Transport.HTTP.Addr != ":9090" {
		t.Errorf("expected HTTP addr ':9090', got %q", cfg.Transport.HTTP.Addr)
	}
	if cfg.Transport.Stdio.Enabled {
		t.Error("stdio should be disabled in test config")
	}
	if cfg.Logging.Level != "debug" {
		t.Errorf("expected logging level 'debug', got %q", cfg.Logging.Level)
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")

	if err := os.WriteFile(path, []byte(`{{{invalid`), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestLoad_WithPolicies(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "policies.yaml")

	yamlContent := `
gateway:
  id: "policy-test"
safety:
  policies:
    - tool_pattern: "sensor.*"
      role: "viewer"
      effect: "allow"
      priority: 80
    - tool_pattern: "*"
      role: "*"
      effect: "deny"
      priority: 0
`
	if err := os.WriteFile(path, []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if len(cfg.Safety.Policies) != 2 {
		t.Fatalf("expected 2 policies, got %d", len(cfg.Safety.Policies))
	}
	if cfg.Safety.Policies[0].ToolPattern != "sensor.*" {
		t.Errorf("expected first policy tool_pattern 'sensor.*', got %q", cfg.Safety.Policies[0].ToolPattern)
	}
	if cfg.Safety.Policies[1].Effect != "deny" {
		t.Errorf("expected second policy effect 'deny', got %q", cfg.Safety.Policies[1].Effect)
	}
}

func TestLoad_WithAdapters(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "adapters.yaml")

	yamlContent := `
gateway:
  id: "adapter-test"
adapters:
  mqtt:
    enabled: true
    binary: "./adapters/mqtt/edgeagent-adapter-mqtt"
    config:
      broker: "tcp://localhost:1883"
  gpio:
    enabled: false
    binary: "./adapters/gpio/edgeagent-adapter-gpio"
`
	if err := os.WriteFile(path, []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if len(cfg.Adapters) != 2 {
		t.Fatalf("expected 2 adapters, got %d", len(cfg.Adapters))
	}
	mqtt, ok := cfg.Adapters["mqtt"]
	if !ok {
		t.Fatal("expected mqtt adapter in config")
	}
	if !mqtt.Enabled {
		t.Error("mqtt adapter should be enabled")
	}
	if mqtt.Binary != "./adapters/mqtt/edgeagent-adapter-mqtt" {
		t.Errorf("unexpected mqtt binary: %q", mqtt.Binary)
	}
}

func TestResolveEnvVars(t *testing.T) {
	os.Setenv("TEST_SECRET_VALUE", "my-jwt-secret")
	defer os.Unsetenv("TEST_SECRET_VALUE")

	cfg := Defaults()
	cfg.Safety.Auth.Secret = "${TEST_SECRET_VALUE}"
	cfg.ResolveEnvVars()

	if cfg.Safety.Auth.Secret != "my-jwt-secret" {
		t.Errorf("expected resolved secret 'my-jwt-secret', got %q", cfg.Safety.Auth.Secret)
	}
}

func TestValidate(t *testing.T) {
	cfg := Defaults()
	if err := cfg.Validate(); err != nil {
		t.Errorf("defaults should validate: %v", err)
	}

	cfg.Gateway.ID = ""
	if err := cfg.Validate(); err == nil {
		t.Error("expected error when gateway.id is empty")
	}
}

func TestApprovalTimeout(t *testing.T) {
	cfg := Defaults()

	// Default (0) should return 5 minutes
	if cfg.ApprovalTimeout().Minutes() != 5 {
		t.Errorf("expected 5 minute default, got %v", cfg.ApprovalTimeout())
	}

	cfg.Safety.Approval.Timeout = 300
	if cfg.ApprovalTimeout().Seconds() != 300 {
		t.Errorf("expected 300 seconds, got %v", cfg.ApprovalTimeout().Seconds())
	}
}
