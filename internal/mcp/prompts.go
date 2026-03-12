package mcp

// PromptDefinition is an MCP prompt declaration.
type PromptDefinition struct {
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Arguments   []PromptArgument `json:"arguments,omitempty"`
}

// PromptArgument is a parameter for a prompt.
type PromptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

// BuiltinPrompts returns the v0.1 prompt definitions.
func BuiltinPrompts() []PromptDefinition {
	return []PromptDefinition{
		{
			Name:        "troubleshoot-camera-offline",
			Description: "Diagnostic runbook for when a camera device goes offline",
			Arguments: []PromptArgument{
				{Name: "device_id", Description: "Camera device ID to troubleshoot", Required: true},
			},
		},
		{
			Name:        "safe-shutdown-checklist",
			Description: "Checklist for safely shutting down gateway or specific devices",
			Arguments: []PromptArgument{
				{Name: "scope", Description: "'all' for full gateway shutdown, or a device_id for single device", Required: true},
			},
		},
	}
}
