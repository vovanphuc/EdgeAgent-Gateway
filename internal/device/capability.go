package device

import (
	"github.com/edgeagent/gateway/internal/domain"
)

// CapabilityEntry links a tool name to a specific device and capability.
type CapabilityEntry struct {
	ToolName   string
	DeviceID   string
	Capability domain.Capability
}

// CapabilityIndex maps tool names to device capabilities for fast lookup.
type CapabilityIndex struct {
	entries map[string]*CapabilityEntry
}

// NewCapabilityIndex creates a new empty index.
func NewCapabilityIndex() *CapabilityIndex {
	return &CapabilityIndex{
		entries: make(map[string]*CapabilityEntry),
	}
}

// Rebuild recreates the index from the current device set.
func (ci *CapabilityIndex) Rebuild(devices map[string]*domain.Device) {
	ci.entries = make(map[string]*CapabilityEntry)
	for _, dev := range devices {
		for _, cap := range dev.Capabilities {
			ci.entries[cap.Name] = &CapabilityEntry{
				ToolName:   cap.Name,
				DeviceID:   dev.ID,
				Capability: cap,
			}
		}
	}
}

// Lookup returns the capability entry for a tool name.
func (ci *CapabilityIndex) Lookup(toolName string) *CapabilityEntry {
	return ci.entries[toolName]
}

// AllTools returns all registered tool names.
func (ci *CapabilityIndex) AllTools() []string {
	tools := make([]string, 0, len(ci.entries))
	for name := range ci.entries {
		tools = append(tools, name)
	}
	return tools
}
