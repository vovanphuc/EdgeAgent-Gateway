package device

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/edgeagent/gateway/internal/domain"
)

// Registry manages the inventory of discovered devices.
type Registry struct {
	mu      sync.RWMutex
	devices map[string]*domain.Device
	index   *CapabilityIndex
	onChange func() // called when device list changes (fires tools/list_changed)
}

// NewRegistry creates a new device registry.
func NewRegistry(onChange func()) *Registry {
	return &Registry{
		devices:  make(map[string]*domain.Device),
		index:    NewCapabilityIndex(),
		onChange: onChange,
	}
}

// Register adds or updates a device in the registry.
func (r *Registry) Register(device *domain.Device) {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, isUpdate := r.devices[device.ID]
	r.devices[device.ID] = device
	r.index.Rebuild(r.devices)

	if isUpdate {
		slog.Info("device updated", "id", device.ID, "name", device.Name, "prev_status", existing.Status, "new_status", device.Status)
	} else {
		slog.Info("device registered", "id", device.ID, "name", device.Name, "adapter", device.AdapterType)
	}

	if r.onChange != nil {
		r.onChange()
	}
}

// Deregister removes a device from the registry.
func (r *Registry) Deregister(deviceID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.devices[deviceID]; !ok {
		return
	}

	delete(r.devices, deviceID)
	r.index.Rebuild(r.devices)

	slog.Info("device deregistered", "id", deviceID)

	if r.onChange != nil {
		r.onChange()
	}
}

// UpdateStatus changes the status of a device.
func (r *Registry) UpdateStatus(deviceID string, status domain.DeviceStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	dev, ok := r.devices[deviceID]
	if !ok {
		return domain.ErrDeviceNotFound
	}

	prev := dev.Status
	dev.Status = status
	dev.LastSeen = time.Now()

	slog.Info("device status changed", "id", deviceID, "from", prev, "to", status)

	if r.onChange != nil {
		r.onChange()
	}
	return nil
}

// Get returns a device by ID.
func (r *Registry) Get(deviceID string) (*domain.Device, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	dev, ok := r.devices[deviceID]
	if !ok {
		return nil, domain.ErrDeviceNotFound
	}
	return dev, nil
}

// List returns all devices, optionally filtered.
func (r *Registry) List(adapterType string, status domain.DeviceStatus) []*domain.Device {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.Device
	for _, dev := range r.devices {
		if adapterType != "" && dev.AdapterType != adapterType {
			continue
		}
		if status != "" && dev.Status != status {
			continue
		}
		result = append(result, dev)
	}
	return result
}

// ResolveToolCall finds the device and capability for a tool call.
func (r *Registry) ResolveToolCall(toolName string) (*domain.Device, *domain.Capability, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entry := r.index.Lookup(toolName)
	if entry == nil {
		return nil, nil, fmt.Errorf("tool %s: %w", toolName, domain.ErrToolNotFound)
	}

	dev, ok := r.devices[entry.DeviceID]
	if !ok {
		return nil, nil, domain.ErrDeviceNotFound
	}

	if dev.Status == domain.StatusOffline {
		return nil, nil, fmt.Errorf("device %s: %w", dev.ID, domain.ErrDeviceOffline)
	}

	return dev, &entry.Capability, nil
}

// DeviceCount returns the number of registered devices.
func (r *Registry) DeviceCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.devices)
}
