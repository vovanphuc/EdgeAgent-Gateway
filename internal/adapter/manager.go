package adapter

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	"github.com/edgeagent/gateway/internal/config"
	"github.com/edgeagent/gateway/internal/domain"
)

// Manager handles adapter subprocess lifecycle and communication.
type Manager struct {
	mu       sync.RWMutex
	adapters map[string]*Process
	gwID     string
	onDevice func(deviceID string, dev *domain.Device, changeType string)
}

// Process represents a running adapter subprocess.
type Process struct {
	Name     string
	Binary   string
	Cmd      *exec.Cmd
	Stdin    io.WriteCloser
	Stdout   *bufio.Reader
	Config   map[string]interface{}
	Health   string
	idSeq    atomic.Int32
	mu       sync.Mutex
	pending  map[int]chan *Response
}

// NewManager creates a new adapter manager.
func NewManager(gatewayID string, onDevice func(string, *domain.Device, string)) *Manager {
	return &Manager{
		adapters: make(map[string]*Process),
		gwID:     gatewayID,
		onDevice: onDevice,
	}
}

// StartAll launches all enabled adapters from config.
func (m *Manager) StartAll(ctx context.Context, adapters map[string]config.AdapterConfig) error {
	for name, cfg := range adapters {
		if !cfg.Enabled {
			slog.Info("adapter disabled, skipping", "adapter", name)
			continue
		}
		if err := m.Start(ctx, name, cfg); err != nil {
			slog.Error("failed to start adapter", "adapter", name, "error", err)
		}
	}
	return nil
}

// Start launches a single adapter subprocess.
func (m *Manager) Start(ctx context.Context, name string, cfg config.AdapterConfig) error {
	slog.Info("starting adapter", "adapter", name, "binary", cfg.Binary)

	cmd := exec.CommandContext(ctx, cfg.Binary)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("adapter %s stdin: %w", name, err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("adapter %s stdout: %w", name, err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("adapter %s start: %w", name, err)
	}

	proc := &Process{
		Name:    name,
		Binary:  cfg.Binary,
		Cmd:     cmd,
		Stdin:   stdin,
		Stdout:  bufio.NewReaderSize(stdout, 1024*1024),
		Config:  cfg.Config,
		Health:  "starting",
		pending: make(map[int]chan *Response),
	}

	m.mu.Lock()
	m.adapters[name] = proc
	m.mu.Unlock()

	// Read notifications in background
	go m.readLoop(proc)

	// Initialize adapter
	initResult, err := m.initialize(proc)
	if err != nil {
		return fmt.Errorf("adapter %s initialize: %w", name, err)
	}

	proc.Health = initResult.Status
	slog.Info("adapter initialized", "adapter", name, "version", initResult.Version, "status", initResult.Status)

	return nil
}

// Discover calls discover on an adapter and returns found devices.
func (m *Manager) Discover(ctx context.Context, adapterName string) ([]DiscoveredDevice, error) {
	m.mu.RLock()
	proc, ok := m.adapters[adapterName]
	m.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("adapter %s: %w", adapterName, domain.ErrAdapterNotFound)
	}

	resp, err := proc.Call("discover", nil)
	if err != nil {
		return nil, fmt.Errorf("adapter %s discover: %w", adapterName, err)
	}

	var result DiscoverResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("adapter %s discover parse: %w", adapterName, err)
	}

	return result.Devices, nil
}

// Execute sends an execute command to the appropriate adapter.
func (m *Manager) Execute(ctx context.Context, adapterName string, params *ExecuteParams) (*ExecuteResult, error) {
	m.mu.RLock()
	proc, ok := m.adapters[adapterName]
	m.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("adapter %s: %w", adapterName, domain.ErrAdapterNotFound)
	}

	resp, err := proc.Call("execute", params)
	if err != nil {
		return nil, err
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("adapter %s execute error %d: %s", adapterName, resp.Error.Code, resp.Error.Message)
	}

	var result ExecuteResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("adapter %s execute parse: %w", adapterName, err)
	}

	return &result, nil
}

// StopAll gracefully stops all adapters.
func (m *Manager) StopAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, proc := range m.adapters {
		slog.Info("stopping adapter", "adapter", name)
		proc.Stdin.Close()
		done := make(chan error, 1)
		go func() { done <- proc.Cmd.Wait() }()

		select {
		case <-done:
		case <-time.After(5 * time.Second):
			slog.Warn("adapter did not stop in time, killing", "adapter", name)
			proc.Cmd.Process.Kill()
		}
	}
}

func (m *Manager) initialize(proc *Process) (*InitializeResult, error) {
	cfgData, _ := json.Marshal(proc.Config)
	params := &InitializeParams{
		GatewayID:     m.gwID,
		AdapterConfig: cfgData,
	}

	resp, err := proc.Call("initialize", params)
	if err != nil {
		return nil, err
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("initialize error %d: %s", resp.Error.Code, resp.Error.Message)
	}

	var result InitializeResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("initialize parse: %w", err)
	}

	return &result, nil
}

func (m *Manager) readLoop(proc *Process) {
	scanner := bufio.NewScanner(proc.Stdout)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()

		// Try as response (has ID)
		var resp Response
		if err := json.Unmarshal(line, &resp); err == nil && resp.ID != nil {
			proc.mu.Lock()
			ch, ok := proc.pending[*resp.ID]
			if ok {
				delete(proc.pending, *resp.ID)
			}
			proc.mu.Unlock()
			if ok {
				ch <- &resp
			}
			continue
		}

		// Try as notification (no ID)
		var notif Notification
		if err := json.Unmarshal(line, &notif); err == nil && notif.Method != "" {
			m.handleNotification(proc, &notif)
		}
	}
}

func (m *Manager) handleNotification(proc *Process, notif *Notification) {
	switch notif.Method {
	case "device_changed":
		var params DeviceChangedParams
		if err := json.Unmarshal(notif.Params, &params); err != nil {
			slog.Error("bad device_changed notification", "adapter", proc.Name, "error", err)
			return
		}
		slog.Info("device changed", "adapter", proc.Name, "device", params.DeviceID, "change", params.ChangeType)
	case "event":
		var params EventParams
		if err := json.Unmarshal(notif.Params, &params); err != nil {
			slog.Error("bad event notification", "adapter", proc.Name, "error", err)
			return
		}
		slog.Debug("adapter event", "adapter", proc.Name, "device", params.DeviceID, "type", params.EventType)
	}
}

// Call sends a JSON-RPC request and waits for the response.
func (p *Process) Call(method string, params interface{}) (*Response, error) {
	id := int(p.idSeq.Add(1))

	req, err := NewRequest(id, method, params)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	ch := make(chan *Response, 1)
	p.mu.Lock()
	p.pending[id] = ch
	p.mu.Unlock()

	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}
	data = append(data, '\n')

	if _, err := p.Stdin.Write(data); err != nil {
		p.mu.Lock()
		delete(p.pending, id)
		p.mu.Unlock()
		return nil, fmt.Errorf("write to adapter: %w", err)
	}

	select {
	case resp := <-ch:
		return resp, nil
	case <-time.After(30 * time.Second):
		p.mu.Lock()
		delete(p.pending, id)
		p.mu.Unlock()
		return nil, fmt.Errorf("adapter %s: request %d timed out", p.Name, id)
	}
}
