package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/edgeagent/gateway/internal/adapter"
	"github.com/edgeagent/gateway/internal/device"
	"github.com/edgeagent/gateway/internal/domain"
	"github.com/edgeagent/gateway/internal/safety"
)

// Server is the MCP runtime that dispatches tool calls, resources, and prompts.
type Server struct {
	registry *device.Registry
	adapters *adapter.Manager
	policy   *safety.PolicyEngine
	approval *safety.ApprovalGate
	audit    *safety.AuditLog
	roles    *safety.RoleChecker
}

// NewServer creates a new MCP server.
func NewServer(
	registry *device.Registry,
	adapters *adapter.Manager,
	policy *safety.PolicyEngine,
	approval *safety.ApprovalGate,
	audit *safety.AuditLog,
	roles *safety.RoleChecker,
) *Server {
	return &Server{
		registry: registry,
		adapters: adapters,
		policy:   policy,
		approval: approval,
		audit:    audit,
		roles:    roles,
	}
}

// ToolCallRequest represents an incoming MCP tools/call.
type ToolCallRequest struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

// ToolCallResponse is the MCP tools/call response.
type ToolCallResponse struct {
	Content []ContentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

// ContentBlock is an MCP content block (text or image).
type ContentBlock struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	Data     string `json:"data,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
}

// HandleToolCall processes a tool call through the safety plane and adapter layer.
func (s *Server) HandleToolCall(ctx context.Context, caller *domain.CallerInfo, req ToolCallRequest) (*ToolCallResponse, error) {
	start := time.Now()

	// 1. Create action
	action := &domain.Action{
		ID:        uuid.New().String(),
		ToolName:  req.Name,
		Params:    req.Arguments,
		Caller:    *caller,
		Status:    domain.ActionPending,
		CreatedAt: time.Now(),
	}

	// 2. Handle built-in tools (device.list, device.status, events.tail)
	if resp := s.handleBuiltinTool(ctx, action, req); resp != nil {
		duration := time.Since(start).Milliseconds()
		resultJSON, _ := json.Marshal(resp)
		s.audit.Record(action, resultJSON, nil, domain.EffectAllow, "", duration, "")
		return resp, nil
	}

	// 3. Resolve tool → device + capability
	dev, cap, err := s.registry.ResolveToolCall(req.Name)
	if err != nil {
		return nil, err
	}
	action.DeviceID = dev.ID

	// 4. Policy check
	effect, rule, err := s.policy.Evaluate(action)
	if err != nil {
		return nil, fmt.Errorf("policy evaluation: %w", err)
	}

	ruleID := ""
	if rule != nil {
		ruleID = rule.ID
	}

	slog.Info("tool call",
		"tool", req.Name,
		"device", dev.ID,
		"caller", caller.Identity,
		"role", caller.Role,
		"effect", effect,
	)

	switch effect {
	case domain.EffectDeny:
		duration := time.Since(start).Milliseconds()
		s.audit.Record(action, nil, domain.ErrPolicyDenied, domain.EffectDeny, ruleID, duration, "")
		return nil, domain.ErrPolicyDenied

	case domain.EffectRequireApproval:
		approvalReq, err := s.approval.RequestApproval(action, dev.Name)
		if err != nil {
			return nil, fmt.Errorf("request approval: %w", err)
		}
		duration := time.Since(start).Milliseconds()
		s.audit.Record(action, nil, domain.ErrApprovalRequired, domain.EffectRequireApproval, ruleID, duration, approvalReq.ID)
		return nil, fmt.Errorf("approval required — request %s created: %w", approvalReq.ID, domain.ErrApprovalRequired)

	case domain.EffectAllow:
		// Execute via adapter
		execParams := &adapter.ExecuteParams{
			DeviceID:   dev.ID,
			Capability: cap.Name,
			Arguments:  req.Arguments,
		}

		result, execErr := s.adapters.Execute(ctx, dev.AdapterType, execParams)
		duration := time.Since(start).Milliseconds()

		var resultJSON json.RawMessage
		if result != nil {
			resultJSON, _ = json.Marshal(result.Data)
		}

		s.audit.Record(action, resultJSON, execErr, domain.EffectAllow, ruleID, duration, "")

		if execErr != nil {
			return nil, execErr
		}

		return &ToolCallResponse{
			Content: []ContentBlock{{
				Type: "text",
				Text: string(resultJSON),
			}},
		}, nil
	}

	return nil, fmt.Errorf("unexpected policy effect: %s", effect)
}

func (s *Server) handleBuiltinTool(ctx context.Context, action *domain.Action, req ToolCallRequest) *ToolCallResponse {
	switch req.Name {
	case "device.list":
		devices := s.registry.List("", "")
		data, _ := json.Marshal(devices)
		return &ToolCallResponse{
			Content: []ContentBlock{{Type: "text", Text: string(data)}},
		}

	case "device.status":
		var args struct {
			DeviceID string `json:"device_id"`
		}
		json.Unmarshal(req.Arguments, &args)
		action.DeviceID = args.DeviceID

		dev, err := s.registry.Get(args.DeviceID)
		if err != nil {
			return &ToolCallResponse{
				Content: []ContentBlock{{Type: "text", Text: err.Error()}},
				IsError: true,
			}
		}
		data, _ := json.Marshal(dev)
		return &ToolCallResponse{
			Content: []ContentBlock{{Type: "text", Text: string(data)}},
		}

	case "workflow.approve":
		var args struct {
			RequestID string `json:"request_id"`
			Decision  string `json:"decision"`
			Reason    string `json:"reason"`
		}
		json.Unmarshal(req.Arguments, &args)

		err := s.approval.Resolve(args.RequestID, args.Decision, action.Caller.Identity, args.Reason)
		if err != nil {
			return &ToolCallResponse{
				Content: []ContentBlock{{Type: "text", Text: err.Error()}},
				IsError: true,
			}
		}
		return &ToolCallResponse{
			Content: []ContentBlock{{Type: "text", Text: fmt.Sprintf("Request %s %s", args.RequestID, args.Decision)}},
		}

	default:
		return nil
	}
}

// ListTools returns all available MCP tool definitions.
func (s *Server) ListTools() []ToolDefinition {
	builtins := []ToolDefinition{
		{Name: "device.list", Description: "List all connected devices with their capabilities and status"},
		{Name: "device.status", Description: "Get detailed status of a specific device"},
		{Name: "events.tail", Description: "Get recent events from devices and adapters"},
		{Name: "workflow.approve", Description: "Approve or reject a pending approval request"},
	}
	// Dynamic tools from device capabilities will be added here
	return builtins
}

// ToolDefinition is an MCP tool declaration.
type ToolDefinition struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema,omitempty"`
}
