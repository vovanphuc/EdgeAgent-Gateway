package safety

import (
	"github.com/edgeagent/gateway/internal/domain"
)

// RoleChecker manages role definitions and permission checks.
type RoleChecker struct {
	roles map[string]*RoleDefinition
}

// RoleDefinition describes a role's privileges.
type RoleDefinition struct {
	Name        string
	Level       int
	Description string
}

// NewRoleChecker creates a role checker with default roles.
func NewRoleChecker() *RoleChecker {
	return &RoleChecker{
		roles: map[string]*RoleDefinition{
			"viewer": {
				Name:        "viewer",
				Level:       0,
				Description: "Read-only access to devices and telemetry",
			},
			"operator": {
				Name:        "operator",
				Level:       1,
				Description: "Read + write with approval for high-risk actions",
			},
			"admin": {
				Name:        "admin",
				Level:       2,
				Description: "Full access including policy and auth management",
			},
		},
	}
}

// HasPermission checks whether a role has the required permission level.
func (rc *RoleChecker) HasPermission(role string, requiredLevel int) bool {
	r, ok := rc.roles[role]
	if !ok {
		return false
	}
	return r.Level >= requiredLevel
}

// GetRole returns the definition for a role.
func (rc *RoleChecker) GetRole(name string) (*RoleDefinition, error) {
	r, ok := rc.roles[name]
	if !ok {
		return nil, domain.ErrRoleInsufficient
	}
	return r, nil
}

// RoleLevel returns the numeric level for a role name.
func (rc *RoleChecker) RoleLevel(name string) int {
	r, ok := rc.roles[name]
	if !ok {
		return -1
	}
	return r.Level
}
