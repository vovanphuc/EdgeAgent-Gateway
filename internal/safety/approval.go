package safety

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/edgeagent/gateway/internal/domain"
)

// ApprovalGate manages the approval workflow for high-risk actions.
type ApprovalGate struct {
	mu       sync.RWMutex
	requests map[string]*domain.ApprovalRequest
	timeout  time.Duration
}

// NewApprovalGate creates an approval gate with the given timeout.
func NewApprovalGate(timeout time.Duration) *ApprovalGate {
	return &ApprovalGate{
		requests: make(map[string]*domain.ApprovalRequest),
		timeout:  timeout,
	}
}

// RequestApproval creates a new approval request for a high-risk action.
func (ag *ApprovalGate) RequestApproval(action *domain.Action, deviceName string) (*domain.ApprovalRequest, error) {
	now := time.Now()
	req := &domain.ApprovalRequest{
		ID:         uuid.New().String(),
		ActionID:   action.ID,
		ToolName:   action.ToolName,
		DeviceID:   action.DeviceID,
		DeviceName: deviceName,
		Params:     action.Params,
		Caller:     action.Caller,
		Status:     domain.ApprovalPending,
		CreatedAt:  now,
		TimeoutAt:  now.Add(ag.timeout),
	}

	ag.mu.Lock()
	ag.requests[req.ID] = req
	ag.mu.Unlock()

	slog.Info("approval requested",
		"request_id", req.ID,
		"tool", req.ToolName,
		"device", req.DeviceID,
		"caller", req.Caller.Identity,
	)

	return req, nil
}

// Resolve approves or rejects a pending request.
func (ag *ApprovalGate) Resolve(requestID, decision, approver, reason string) error {
	ag.mu.Lock()
	defer ag.mu.Unlock()

	req, ok := ag.requests[requestID]
	if !ok {
		return fmt.Errorf("approval request %s not found", requestID)
	}
	if req.Status != domain.ApprovalPending {
		return fmt.Errorf("request %s already resolved: %s", requestID, req.Status)
	}

	now := time.Now()
	req.Status = domain.ApprovalStatus(decision)
	req.Approver = approver
	req.Reason = reason
	req.ResolvedAt = &now

	slog.Info("approval resolved",
		"request_id", requestID,
		"decision", decision,
		"approver", approver,
	)

	return nil
}

// Get returns an approval request by ID.
func (ag *ApprovalGate) Get(requestID string) (*domain.ApprovalRequest, error) {
	ag.mu.RLock()
	defer ag.mu.RUnlock()

	req, ok := ag.requests[requestID]
	if !ok {
		return nil, fmt.Errorf("approval request %s not found", requestID)
	}
	return req, nil
}

// ListPending returns all pending approval requests.
func (ag *ApprovalGate) ListPending() []*domain.ApprovalRequest {
	ag.mu.RLock()
	defer ag.mu.RUnlock()

	var pending []*domain.ApprovalRequest
	now := time.Now()
	for _, req := range ag.requests {
		if req.Status == domain.ApprovalPending {
			if now.After(req.TimeoutAt) {
				req.Status = domain.ApprovalTimeout
				continue
			}
			pending = append(pending, req)
		}
	}
	return pending
}
