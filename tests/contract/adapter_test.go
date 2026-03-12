package contract

import (
	"encoding/json"
	"testing"
	"time"
)

// Adapter Contract Tests
// Validates that any adapter binary conforms to the EdgeAgent adapter protocol.
// Tests run against the built-in simulator adapter by default.

func TestAdapterContract_Initialize(t *testing.T) {
	a := startTestAdapter(t)
	defer a.Stop()

	resp := a.Call(t, "initialize", map[string]interface{}{
		"gateway_id":     "test-gateway",
		"adapter_config": json.RawMessage(`{}`),
	})

	result := resp.Result.(map[string]interface{})

	if _, ok := result["name"]; !ok {
		t.Error("initialize response missing 'name'")
	}
	if _, ok := result["version"]; !ok {
		t.Error("initialize response missing 'version'")
	}
	if _, ok := result["status"]; !ok {
		t.Error("initialize response missing 'status'")
	}
	if status := result["status"].(string); status != "ready" {
		t.Errorf("expected status 'ready', got %q", status)
	}
	if _, ok := result["capabilities"]; !ok {
		t.Error("initialize response missing 'capabilities'")
	}
}

func TestAdapterContract_Discover(t *testing.T) {
	a := startTestAdapter(t)
	defer a.Stop()

	// Must initialize first
	a.Call(t, "initialize", map[string]interface{}{
		"gateway_id":     "test-gateway",
		"adapter_config": json.RawMessage(`{}`),
	})

	resp := a.Call(t, "discover", nil)
	result := resp.Result.(map[string]interface{})

	devices, ok := result["devices"]
	if !ok {
		t.Fatal("discover response missing 'devices'")
	}

	deviceList := devices.([]interface{})
	if len(deviceList) == 0 {
		t.Fatal("discover returned zero devices")
	}

	// Validate first device structure
	dev := deviceList[0].(map[string]interface{})
	if _, ok := dev["id"]; !ok {
		t.Error("device missing 'id'")
	}
	if _, ok := dev["name"]; !ok {
		t.Error("device missing 'name'")
	}
	if _, ok := dev["capabilities"]; !ok {
		t.Error("device missing 'capabilities'")
	}

	// Validate capability structure
	caps := dev["capabilities"].([]interface{})
	if len(caps) > 0 {
		cap := caps[0].(map[string]interface{})
		for _, field := range []string{"name", "type", "risk_level", "description"} {
			if _, ok := cap[field]; !ok {
				t.Errorf("capability missing required field %q", field)
			}
		}
	}
}

func TestAdapterContract_Execute(t *testing.T) {
	a := startTestAdapter(t)
	defer a.Stop()

	a.Call(t, "initialize", map[string]interface{}{
		"gateway_id":     "test-gateway",
		"adapter_config": json.RawMessage(`{}`),
	})

	// Discover to get device IDs
	discoverResp := a.Call(t, "discover", nil)
	result := discoverResp.Result.(map[string]interface{})
	devices := result["devices"].([]interface{})
	if len(devices) == 0 {
		t.Skip("no devices discovered, skipping execute test")
	}

	dev := devices[0].(map[string]interface{})
	deviceID := dev["id"].(string)
	caps := dev["capabilities"].([]interface{})
	if len(caps) == 0 {
		t.Skip("device has no capabilities")
	}
	capName := caps[0].(map[string]interface{})["name"].(string)

	// Execute the first capability
	resp := a.Call(t, "execute", map[string]interface{}{
		"device_id":  deviceID,
		"capability": capName,
		"arguments":  map[string]interface{}{},
	})

	execResult := resp.Result.(map[string]interface{})
	if success, ok := execResult["success"]; !ok {
		t.Error("execute response missing 'success'")
	} else if !success.(bool) {
		t.Error("execute returned success=false")
	}
}

func TestAdapterContract_Health(t *testing.T) {
	a := startTestAdapter(t)
	defer a.Stop()

	a.Call(t, "initialize", map[string]interface{}{
		"gateway_id":     "test-gateway",
		"adapter_config": json.RawMessage(`{}`),
	})

	resp := a.Call(t, "health", nil)
	result := resp.Result.(map[string]interface{})

	if status, ok := result["status"]; !ok {
		t.Error("health response missing 'status'")
	} else if status.(string) != "healthy" {
		t.Errorf("expected status 'healthy', got %q", status)
	}

	if _, ok := result["uptime_seconds"]; !ok {
		t.Error("health response missing 'uptime_seconds'")
	}
}

func TestAdapterContract_UnknownMethod(t *testing.T) {
	a := startTestAdapter(t)
	defer a.Stop()

	resp := a.CallRaw(t, "nonexistent_method", nil)

	if resp.Error == nil {
		t.Fatal("expected error for unknown method, got nil")
	}
	if resp.Error.Code != -32601 {
		t.Errorf("expected error code -32601 (method not found), got %d", resp.Error.Code)
	}
}

func TestAdapterContract_InvalidJSON(t *testing.T) {
	a := startTestAdapter(t)
	defer a.Stop()

	// Send invalid JSON
	a.SendRaw(t, []byte(`{invalid json`))

	// Should get a parse error response
	resp := a.ReadResponse(t, 2*time.Second)
	if resp.Error == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
	if resp.Error.Code != -32700 {
		t.Errorf("expected error code -32700 (parse error), got %d", resp.Error.Code)
	}
}

func TestAdapterContract_ExecuteUnknownCapability(t *testing.T) {
	a := startTestAdapter(t)
	defer a.Stop()

	a.Call(t, "initialize", map[string]interface{}{
		"gateway_id":     "test-gateway",
		"adapter_config": json.RawMessage(`{}`),
	})

	// Discover to get a valid device ID
	discoverResp := a.Call(t, "discover", nil)
	result := discoverResp.Result.(map[string]interface{})
	devices := result["devices"].([]interface{})
	if len(devices) == 0 {
		t.Skip("no devices discovered")
	}

	deviceID := devices[0].(map[string]interface{})["id"].(string)

	resp := a.CallRaw(t, "execute", map[string]interface{}{
		"device_id":  deviceID,
		"capability": "nonexistent.capability",
		"arguments":  map[string]interface{}{},
	})

	if resp.Error == nil {
		t.Fatal("expected error for unknown capability, got nil")
	}
}
