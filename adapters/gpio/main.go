package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// GPIO Adapter for EdgeAgent Gateway
// Exposes GPIO pins as read/write devices (relay control, button input).
// Uses file-based interface for compatibility with Linux sysfs and simulators.

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type pinState struct {
	mu        sync.RWMutex
	pins      []int
	chip      string
	gpioDir   string
	values    map[int]string // pin -> "0" or "1"
	startTime time.Time
}

var state = &pinState{
	values: make(map[int]string),
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		var req request
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			sendError(nil, -32700, "Parse error")
			continue
		}

		switch req.Method {
		case "initialize":
			handleInitialize(req)
		case "discover":
			handleDiscover(req)
		case "execute":
			handleExecute(req)
		case "read_resource":
			handleReadResource(req)
		case "health":
			handleHealth(req)
		default:
			sendError(req.ID, -32601, fmt.Sprintf("Method not found: %s", req.Method))
		}
	}
}

func handleInitialize(req request) {
	var params struct {
		GatewayID     string          `json:"gateway_id"`
		AdapterConfig json.RawMessage `json:"adapter_config"`
	}
	json.Unmarshal(req.Params, &params)

	var config struct {
		Pins    []int  `json:"pins"`
		Chip    string `json:"chip"`
		GPIODir string `json:"gpio_dir"`
	}
	json.Unmarshal(params.AdapterConfig, &config)

	state.pins = config.Pins
	state.chip = config.Chip
	state.gpioDir = config.GPIODir
	state.startTime = time.Now()

	if state.chip == "" {
		state.chip = "gpiochip0"
	}
	if state.gpioDir == "" {
		state.gpioDir = "/sys/class/gpio"
	}

	// Initialize pin states
	for _, pin := range state.pins {
		state.values[pin] = "0"
	}

	sendResult(req.ID, map[string]interface{}{
		"name":         "gpio",
		"version":      "0.1.0",
		"capabilities": []string{"discover", "execute"},
		"status":       "ready",
	})
}

func handleDiscover(req request) {
	var devices []map[string]interface{}

	for _, pin := range state.pins {
		devices = append(devices, map[string]interface{}{
			"id":   fmt.Sprintf("gpio-pin-%d", pin),
			"name": fmt.Sprintf("GPIO Pin %d", pin),
			"capabilities": []map[string]interface{}{
				{
					"name":       "gpio.read",
					"type":       "read",
					"risk_level": "low",
					"description": fmt.Sprintf("Read GPIO pin %d state (0 or 1)", pin),
					"params_schema": map[string]interface{}{
						"type":       "object",
						"properties": map[string]interface{}{},
					},
				},
				{
					"name":       "relay.set",
					"type":       "write",
					"risk_level": "high",
					"description": fmt.Sprintf("Set GPIO pin %d state (on/off) — physical actuation", pin),
					"params_schema": map[string]interface{}{
						"type":     "object",
						"required": []string{"state"},
						"properties": map[string]interface{}{
							"state": map[string]interface{}{
								"type": "string",
								"enum": []string{"on", "off"},
							},
							"reason": map[string]interface{}{
								"type":        "string",
								"description": "Reason for actuation (recorded in audit)",
							},
						},
					},
				},
			},
			"metadata": map[string]string{
				"pin":       fmt.Sprintf("%d", pin),
				"chip":      state.chip,
				"direction": "out",
			},
		})
	}

	sendResult(req.ID, map[string]interface{}{"devices": devices})
}

func handleExecute(req request) {
	var params struct {
		DeviceID   string          `json:"device_id"`
		Capability string          `json:"capability"`
		Arguments  json.RawMessage `json:"arguments"`
	}
	json.Unmarshal(req.Params, &params)

	// Extract pin number from device ID
	var pin int
	fmt.Sscanf(params.DeviceID, "gpio-pin-%d", &pin)

	state.mu.RLock()
	_, exists := state.values[pin]
	state.mu.RUnlock()

	if !exists {
		sendError(req.ID, -32000, fmt.Sprintf("Pin %d not configured", pin))
		return
	}

	switch params.Capability {
	case "gpio.read":
		state.mu.RLock()
		value := state.values[pin]
		state.mu.RUnlock()

		sendResult(req.ID, map[string]interface{}{
			"success": true,
			"data": map[string]interface{}{
				"pin":       pin,
				"value":     value,
				"timestamp": time.Now().UTC().Format(time.RFC3339),
			},
		})

	case "relay.set":
		var args struct {
			State  string `json:"state"`
			Reason string `json:"reason"`
		}
		json.Unmarshal(params.Arguments, &args)

		value := "0"
		if args.State == "on" {
			value = "1"
		}

		state.mu.Lock()
		state.values[pin] = value
		state.mu.Unlock()

		// In production: write to /sys/class/gpio/gpio{pin}/value
		// or use gpiod library

		sendResult(req.ID, map[string]interface{}{
			"success": true,
			"data": map[string]interface{}{
				"pin":       pin,
				"state":     args.State,
				"value":     value,
				"reason":    args.Reason,
				"timestamp": time.Now().UTC().Format(time.RFC3339),
			},
		})

	default:
		sendError(req.ID, -32601, fmt.Sprintf("Unknown capability: %s", params.Capability))
	}
}

func handleReadResource(req request) {
	state.mu.RLock()
	defer state.mu.RUnlock()

	pinStates := make(map[string]string)
	for pin, val := range state.values {
		pinStates[fmt.Sprintf("pin-%d", pin)] = val
	}

	sendResult(req.ID, map[string]interface{}{
		"mime_type": "application/json",
		"data":      pinStates,
	})
}

func handleHealth(req request) {
	state.mu.RLock()
	defer state.mu.RUnlock()

	deviceStatus := make(map[string]string)
	for _, pin := range state.pins {
		deviceStatus[fmt.Sprintf("gpio-pin-%d", pin)] = "online"
	}

	sendResult(req.ID, map[string]interface{}{
		"status":         "healthy",
		"devices":        deviceStatus,
		"uptime_seconds": int64(time.Since(state.startTime).Seconds()),
		"last_error":     nil,
	})
}

func sendResult(id *int, result interface{}) {
	resp := map[string]interface{}{"jsonrpc": "2.0", "id": id, "result": result}
	data, _ := json.Marshal(resp)
	fmt.Println(string(data))
}

func sendError(id *int, code int, message string) {
	resp := map[string]interface{}{
		"jsonrpc": "2.0", "id": id,
		"error": map[string]interface{}{"code": code, "message": message},
	}
	data, _ := json.Marshal(resp)
	fmt.Println(string(data))
}
