package mcp

// ResourceDefinition is an MCP resource declaration.
type ResourceDefinition struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description"`
	MimeType    string `json:"mimeType"`
}

// BuiltinResources returns the v0.1 resource definitions.
func BuiltinResources() []ResourceDefinition {
	return []ResourceDefinition{
		{
			URI:         "device://inventory",
			Name:        "Device Inventory",
			Description: "Full device list with capabilities",
			MimeType:    "application/json",
		},
		{
			URI:         "device://{id}/telemetry/recent",
			Name:        "Recent Telemetry",
			Description: "Last 5 minutes of telemetry data for a device",
			MimeType:    "application/json",
		},
		{
			URI:         "camera://{id}/latest-frame",
			Name:        "Latest Camera Frame",
			Description: "Last captured frame from a camera device",
			MimeType:    "image/jpeg",
		},
		{
			URI:         "device://{id}/schema",
			Name:        "Device Schema",
			Description: "Device capability schema",
			MimeType:    "application/json",
		},
	}
}
