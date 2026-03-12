package integration

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/edgeagent/gateway/internal/domain"
	"github.com/edgeagent/gateway/internal/mcp"
)

func TestApprovalFlow_RequireApproval(t *testing.T) {
	gw := newTestGateway(t)
	defer gw.Stop(t)

	caller := &domain.CallerInfo{
		Identity: "test-operator",
		Role:     "operator",
	}

	req := mcp.ToolCallRequest{
		Name:      "relay.set",
		Arguments: json.RawMessage(`{"device_id":"sim-relay-01","state":"on"}`),
	}

	_, err := gw.server.HandleToolCall(context.Background(), caller, req)
	if err == nil {
		t.Fatal("expected approval requirement error")
	}
}

func TestApprovalFlow_ListPending(t *testing.T) {
	gw := newTestGateway(t)
	defer gw.Stop(t)

	caller := &domain.CallerInfo{
		Identity: "test-operator",
		Role:     "operator",
	}

	req := mcp.ToolCallRequest{
		Name:      "relay.set",
		Arguments: json.RawMessage(`{"device_id":"sim-relay-01","state":"on"}`),
	}

	gw.server.HandleToolCall(context.Background(), caller, req)

	pending := gw.approval.ListPending()
	if len(pending) == 0 {
		t.Fatal("expected at least one pending approval")
	}

	p := pending[0]
	if p.ToolName != "relay.set" {
		t.Errorf("expected tool 'relay.set', got %q", p.ToolName)
	}
	if p.Caller.Identity != "test-operator" {
		t.Errorf("expected caller 'test-operator', got %q", p.Caller.Identity)
	}
	if p.Status != domain.ApprovalPending {
		t.Errorf("expected status 'pending', got %q", p.Status)
	}
}

func TestApprovalFlow_ApproveRequest(t *testing.T) {
	gw := newTestGateway(t)
	defer gw.Stop(t)

	caller := &domain.CallerInfo{
		Identity: "test-operator",
		Role:     "operator",
	}

	req := mcp.ToolCallRequest{
		Name:      "relay.set",
		Arguments: json.RawMessage(`{"device_id":"sim-relay-01","state":"on"}`),
	}

	gw.server.HandleToolCall(context.Background(), caller, req)

	pending := gw.approval.ListPending()
	if len(pending) == 0 {
		t.Fatal("no pending approvals")
	}

	err := gw.approval.Resolve(pending[0].ID, string(domain.ApprovalApproved), "test-admin", "approved for testing")
	if err != nil {
		t.Fatalf("failed to approve: %v", err)
	}

	resolved, err := gw.approval.Get(pending[0].ID)
	if err != nil {
		t.Fatalf("failed to get approval: %v", err)
	}
	if resolved.Status != domain.ApprovalApproved {
		t.Errorf("expected status 'approved', got %q", resolved.Status)
	}
}

func TestApprovalFlow_RejectRequest(t *testing.T) {
	gw := newTestGateway(t)
	defer gw.Stop(t)

	caller := &domain.CallerInfo{
		Identity: "test-operator",
		Role:     "operator",
	}

	req := mcp.ToolCallRequest{
		Name:      "relay.set",
		Arguments: json.RawMessage(`{"device_id":"sim-relay-01","state":"on"}`),
	}

	gw.server.HandleToolCall(context.Background(), caller, req)

	pending := gw.approval.ListPending()
	if len(pending) == 0 {
		t.Fatal("no pending approvals")
	}

	err := gw.approval.Resolve(pending[0].ID, string(domain.ApprovalRejected), "test-admin", "rejected for testing")
	if err != nil {
		t.Fatalf("failed to reject: %v", err)
	}

	resolved, err := gw.approval.Get(pending[0].ID)
	if err != nil {
		t.Fatalf("failed to get approval: %v", err)
	}
	if resolved.Status != domain.ApprovalRejected {
		t.Errorf("expected status 'rejected', got %q", resolved.Status)
	}
}
