package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/edgeagent/gateway/internal/adapter"
	"github.com/edgeagent/gateway/internal/config"
	"github.com/edgeagent/gateway/internal/device"
	"github.com/edgeagent/gateway/internal/domain"
	"github.com/edgeagent/gateway/internal/mcp"
	"github.com/edgeagent/gateway/internal/safety"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Parse flags
	configPath := flag.String("config", "edgeagent.yaml", "Path to configuration file")
	flag.Parse()

	// 1. Load config from file (falls back to defaults if file missing)
	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("failed to load config", "path", *configPath, "error", err)
		os.Exit(1)
	}

	// Setup structured logging
	setupLogging(cfg.Logging)
	slog.Info("starting EdgeAgent Gateway", "id", cfg.Gateway.ID, "name", cfg.Gateway.Name, "config", *configPath)

	// 2. Initialize audit log
	os.MkdirAll(filepath.Dir(cfg.Audit.Path), 0755)
	auditLog, err := safety.NewAuditLog(cfg.Audit.Path)
	if err != nil {
		slog.Error("failed to initialize audit log", "error", err)
		os.Exit(1)
	}
	defer auditLog.Close()

	// 3. Initialize safety plane
	roles := safety.NewRoleChecker()

	var policyRules []domain.PolicyRule
	for i, p := range cfg.Safety.Policies {
		policyRules = append(policyRules, domain.PolicyRule{
			ID:            string(rune('A' + i)),
			ToolPattern:   p.ToolPattern,
			DevicePattern: p.DevicePattern,
			Role:          p.Role,
			Effect:        domain.Effect(p.Effect),
			Priority:      p.Priority,
			Description:   p.Description,
		})
	}
	policy := safety.NewPolicyEngine(policyRules)
	approvalGate := safety.NewApprovalGate(cfg.ApprovalTimeout())

	// 4. Initialize device registry
	registry := device.NewRegistry(func() {
		slog.Info("device list changed — tools/list_changed notification")
	})

	// 5. Initialize adapter manager
	adapterMgr := adapter.NewManager(cfg.Gateway.ID, nil)

	// 6. Initialize MCP server
	mcpServer := mcp.NewServer(registry, adapterMgr, policy, approvalGate, auditLog, roles)

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// 7. Start adapter manager
	if err := adapterMgr.StartAll(ctx, cfg.Adapters); err != nil {
		slog.Error("failed to start adapters", "error", err)
	}

	// 8. Start transports
	if cfg.Transport.HTTP.Enabled {
		auth := safety.NewJWTProvider(cfg.Safety.Auth.Secret, cfg.Safety.Auth.Issuer, 0)
		httpTransport := mcp.NewHTTPTransport(mcpServer, auth, cfg.Transport.HTTP.Addr)
		go func() {
			if err := httpTransport.Serve(ctx); err != nil {
				slog.Error("HTTP transport error", "error", err)
			}
		}()
	}

	if cfg.Transport.Stdio.Enabled {
		stdioTransport := mcp.NewStdioTransport(mcpServer, os.Stdin, os.Stdout, cfg.Safety.Auth.StdioDefaultRole)
		go func() {
			if err := stdioTransport.Serve(ctx); err != nil {
				slog.Error("stdio transport error", "error", err)
			}
		}()
	}

	slog.Info("EdgeAgent Gateway ready",
		"devices", registry.DeviceCount(),
		"http", cfg.Transport.HTTP.Addr,
	)

	// 9. Wait for shutdown signal
	<-sigCh
	slog.Info("shutdown signal received")

	// 10. Graceful shutdown
	cancel()
	adapterMgr.StopAll()
	slog.Info("EdgeAgent Gateway stopped")
}

func setupLogging(cfg config.LoggingConfig) {
	var level slog.Level
	switch cfg.Level {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: level}

	var handler slog.Handler
	if cfg.Format == "json" {
		handler = slog.NewJSONHandler(os.Stderr, opts)
	} else {
		handler = slog.NewTextHandler(os.Stderr, opts)
	}

	slog.SetDefault(slog.New(handler))
}
