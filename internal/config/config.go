package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the root configuration for EdgeAgent Gateway.
type Config struct {
	Gateway   GatewayConfig   `yaml:"gateway" mapstructure:"gateway"`
	Transport TransportConfig `yaml:"transport" mapstructure:"transport"`
	Adapters  map[string]AdapterConfig `yaml:"adapters" mapstructure:"adapters"`
	Safety    SafetyConfig    `yaml:"safety" mapstructure:"safety"`
	Audit     AuditConfig     `yaml:"audit" mapstructure:"audit"`
	Logging   LoggingConfig   `yaml:"logging" mapstructure:"logging"`
}

type GatewayConfig struct {
	ID   string `yaml:"id" mapstructure:"id"`
	Name string `yaml:"name" mapstructure:"name"`
}

type TransportConfig struct {
	Stdio StdioConfig `yaml:"stdio" mapstructure:"stdio"`
	HTTP  HTTPConfig  `yaml:"http" mapstructure:"http"`
}

type StdioConfig struct {
	Enabled bool `yaml:"enabled" mapstructure:"enabled"`
}

type HTTPConfig struct {
	Enabled bool      `yaml:"enabled" mapstructure:"enabled"`
	Addr    string    `yaml:"addr" mapstructure:"addr"`
	TLS     TLSConfig `yaml:"tls" mapstructure:"tls"`
}

type TLSConfig struct {
	Enabled bool   `yaml:"enabled" mapstructure:"enabled"`
	Cert    string `yaml:"cert" mapstructure:"cert"`
	Key     string `yaml:"key" mapstructure:"key"`
}

type AdapterConfig struct {
	Enabled bool                   `yaml:"enabled" mapstructure:"enabled"`
	Binary  string                 `yaml:"binary" mapstructure:"binary"`
	Config  map[string]interface{} `yaml:"config" mapstructure:"config"`
}

type SafetyConfig struct {
	Auth     AuthConfig     `yaml:"auth" mapstructure:"auth"`
	Roles    []RoleConfig   `yaml:"roles" mapstructure:"roles"`
	Default  string         `yaml:"default_role" mapstructure:"default_role"`
	Policies []PolicyConfig `yaml:"policies" mapstructure:"policies"`
	Approval ApprovalConfig `yaml:"approval" mapstructure:"approval"`
}

type AuthConfig struct {
	Type            string `yaml:"type" mapstructure:"type"`
	Secret          string `yaml:"secret" mapstructure:"secret"`
	Issuer          string `yaml:"issuer" mapstructure:"issuer"`
	TokenExpiry     string `yaml:"token_expiry" mapstructure:"token_expiry"`
	StdioDefaultRole string `yaml:"stdio_default_role" mapstructure:"stdio_default_role"`
}

type RoleConfig struct {
	Name  string `yaml:"name" mapstructure:"name"`
	Level int    `yaml:"level" mapstructure:"level"`
}

type PolicyConfig struct {
	ToolPattern   string `yaml:"tool_pattern" mapstructure:"tool_pattern"`
	DevicePattern string `yaml:"device_pattern" mapstructure:"device_pattern"`
	Role          string `yaml:"role" mapstructure:"role"`
	Effect        string `yaml:"effect" mapstructure:"effect"`
	Priority      int    `yaml:"priority" mapstructure:"priority"`
	Description   string `yaml:"description" mapstructure:"description"`
}

type ApprovalConfig struct {
	Timeout int              `yaml:"timeout" mapstructure:"timeout"`
	Notify  []NotifierConfig `yaml:"notify" mapstructure:"notify"`
}

type NotifierConfig struct {
	Type string `yaml:"type" mapstructure:"type"`
	URL  string `yaml:"url" mapstructure:"url"`
}

type AuditConfig struct {
	Path          string `yaml:"path" mapstructure:"path"`
	RetentionDays int    `yaml:"retention_days" mapstructure:"retention_days"`
}

type LoggingConfig struct {
	Level  string `yaml:"level" mapstructure:"level"`
	Format string `yaml:"format" mapstructure:"format"`
}

// Defaults returns a Config populated with sensible defaults.
func Defaults() *Config {
	return &Config{
		Gateway: GatewayConfig{
			ID:   "gw-local-01",
			Name: "Local Gateway",
		},
		Transport: TransportConfig{
			Stdio: StdioConfig{Enabled: true},
			HTTP: HTTPConfig{
				Enabled: true,
				Addr:    ":8080",
			},
		},
		Adapters: map[string]AdapterConfig{},
		Safety: SafetyConfig{
			Auth: AuthConfig{
				Type:            "jwt",
				Issuer:          "edgeagent",
				TokenExpiry:     "1h",
				StdioDefaultRole: "admin",
			},
			Default: "viewer",
		},
		Audit: AuditConfig{
			Path:          "./data/audit.db",
			RetentionDays: 90,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
		},
	}
}

// ApprovalTimeout returns the approval timeout as a Duration.
func (c *Config) ApprovalTimeout() time.Duration {
	if c.Safety.Approval.Timeout <= 0 {
		return 5 * time.Minute
	}
	return time.Duration(c.Safety.Approval.Timeout) * time.Second
}

// ResolveEnvVars replaces ${VAR} patterns with environment variable values.
func (c *Config) ResolveEnvVars() {
	c.Safety.Auth.Secret = resolveEnv(c.Safety.Auth.Secret)
}

func resolveEnv(s string) string {
	if strings.HasPrefix(s, "${") && strings.HasSuffix(s, "}") {
		key := s[2 : len(s)-1]
		if val, ok := os.LookupEnv(key); ok {
			return val
		}
	}
	return s
}

// Load reads a YAML config file and merges it with defaults.
// If the file does not exist, defaults are returned without error.
func Load(path string) (*Config, error) {
	cfg := Defaults()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}

	cfg.ResolveEnvVars()

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return cfg, nil
}

// Validate checks required config fields.
func (c *Config) Validate() error {
	if c.Gateway.ID == "" {
		return fmt.Errorf("gateway.id is required")
	}
	if c.Transport.HTTP.Enabled && c.Transport.HTTP.Addr == "" {
		return fmt.Errorf("transport.http.addr is required when HTTP is enabled")
	}
	return nil
}
