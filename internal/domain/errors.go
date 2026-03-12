package domain

import "errors"

var (
	ErrDeviceNotFound     = errors.New("device not found")
	ErrDeviceOffline      = errors.New("device is offline")
	ErrAdapterNotFound    = errors.New("adapter not found")
	ErrAdapterUnhealthy   = errors.New("adapter is unhealthy")
	ErrToolNotFound       = errors.New("tool not found")
	ErrCapabilityMismatch = errors.New("device does not have requested capability")
	ErrPolicyDenied       = errors.New("action denied by policy")
	ErrApprovalRequired   = errors.New("action requires approval")
	ErrApprovalTimeout    = errors.New("approval request timed out")
	ErrApprovalRejected   = errors.New("approval request was rejected")
	ErrAuthInvalid        = errors.New("invalid credentials")
	ErrAuthExpired        = errors.New("credentials expired")
	ErrRoleInsufficient   = errors.New("insufficient role for this action")
	ErrOfflineRestricted  = errors.New("action restricted while offline")
)
