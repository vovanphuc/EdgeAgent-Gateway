package adapter

// Manifest describes an adapter's identity and capabilities.
type Manifest struct {
	Name               string            `json:"name"`
	Version            string            `json:"version"`
	Description        string            `json:"description"`
	Author             string            `json:"author"`
	License            string            `json:"license"`
	SupportedProtocols []string          `json:"supported_protocols"`
	Capabilities       ManifestCaps      `json:"capabilities"`
	RequiredPermissions []string          `json:"required_permissions"`
	Runtime            ManifestRuntime   `json:"runtime"`
	ConfigSchema       map[string]interface{} `json:"config_schema"`
}

// ManifestCaps describes what MCP primitives an adapter provides.
type ManifestCaps struct {
	Tools     []string `json:"tools"`
	Resources []string `json:"resources"`
	Events    []string `json:"events"`
}

// ManifestRuntime describes how to run the adapter.
type ManifestRuntime struct {
	Binary string            `json:"binary"`
	Args   []string          `json:"args"`
	Env    map[string]string `json:"env"`
}
