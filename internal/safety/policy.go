package safety

import (
	"path/filepath"
	"sort"

	"github.com/edgeagent/gateway/internal/domain"
)

// PolicyEngine evaluates access control rules for tool calls.
type PolicyEngine struct {
	rules []domain.PolicyRule
}

// NewPolicyEngine creates a policy engine with the given rules, sorted by priority (highest first).
func NewPolicyEngine(rules []domain.PolicyRule) *PolicyEngine {
	sorted := make([]domain.PolicyRule, len(rules))
	copy(sorted, rules)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Priority > sorted[j].Priority
	})
	return &PolicyEngine{rules: sorted}
}

// Evaluate checks the action against policy rules and returns the effect.
// First matching rule wins (rules are sorted by priority, highest first).
func (pe *PolicyEngine) Evaluate(action *domain.Action) (domain.Effect, *domain.PolicyRule, error) {
	for i := range pe.rules {
		rule := &pe.rules[i]
		if matchesGlob(rule.ToolPattern, action.ToolName) &&
			matchesGlob(rule.DevicePattern, action.DeviceID) &&
			matchesRole(rule.Role, action.Caller.Role) {
			return rule.Effect, rule, nil
		}
	}
	// Default: deny
	return domain.EffectDeny, nil, nil
}

// matchesGlob checks if a value matches a glob pattern.
// Empty pattern is treated as wildcard (matches everything).
func matchesGlob(pattern, value string) bool {
	if pattern == "" || pattern == "*" {
		return true
	}
	matched, err := filepath.Match(pattern, value)
	if err != nil {
		return false
	}
	return matched
}

// matchesRole checks if a rule role matches the caller's role.
func matchesRole(ruleRole, callerRole string) bool {
	if ruleRole == "*" {
		return true
	}
	return ruleRole == callerRole
}
