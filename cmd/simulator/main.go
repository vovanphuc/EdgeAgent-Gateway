package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"time"
)

// Simulator runs as an adapter subprocess, providing virtual devices
// for development and testing without real hardware.

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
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
			sendResult(req.ID, map[string]interface{}{
				"name":         "simulator",
				"version":      "0.1.0",
				"capabilities": []string{"discover", "execute", "read_resource"},
				"status":       "ready",
			})

		case "discover":
			sendResult(req.ID, map[string]interface{}{
				"devices": []map[string]interface{}{
					{
						"id":   "sim-temp-01",
						"name": "Simulated Temperature Sensor",
						"capabilities": []map[string]interface{}{
							{
								"name":        "sensor.read",
								"type":        "read",
								"risk_level":  "low",
								"description": "Read simulated temperature",
								"params_schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"unit": map[string]interface{}{
											"type": "string",
											"enum": []string{"celsius", "fahrenheit"},
										},
									},
								},
							},
						},
						"metadata": map[string]string{
							"simulator": "true",
							"model":     "virtual-DHT22",
						},
					},
					{
						"id":   "sim-relay-01",
						"name": "Simulated Relay",
						"capabilities": []map[string]interface{}{
							{
								"name":        "relay.set",
								"type":        "write",
								"risk_level":  "high",
								"description": "Set simulated relay state (on/off)",
								"params_schema": map[string]interface{}{
									"type":     "object",
									"required": []string{"state"},
									"properties": map[string]interface{}{
										"state": map[string]interface{}{
											"type": "string",
											"enum": []string{"on", "off"},
										},
										"reason": map[string]interface{}{
											"type": "string",
										},
									},
								},
							},
						},
						"metadata": map[string]string{
							"simulator": "true",
							"model":     "virtual-relay",
						},
					},
					{
						"id":   "sim-cam-01",
						"name": "Simulated Camera",
						"capabilities": []map[string]interface{}{
							{
								"name":        "camera.snapshot",
								"type":        "read",
								"risk_level":  "medium",
								"description": "Capture simulated camera frame",
								"params_schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"resolution": map[string]interface{}{
											"type": "string",
										},
									},
								},
							},
						},
						"metadata": map[string]string{
							"simulator": "true",
							"model":     "virtual-ipcam",
						},
					},
				},
			})

		case "execute":
			var params struct {
				DeviceID   string          `json:"device_id"`
				Capability string          `json:"capability"`
				Arguments  json.RawMessage `json:"arguments"`
			}
			json.Unmarshal(req.Params, &params)

			switch params.Capability {
			case "sensor.read":
				temp := 20.0 + rand.Float64()*10.0
				sendResult(req.ID, map[string]interface{}{
					"success": true,
					"data": map[string]interface{}{
						"value":     fmt.Sprintf("%.1f", temp),
						"unit":      "celsius",
						"timestamp": time.Now().UTC().Format(time.RFC3339),
					},
				})

			case "relay.set":
				var args struct {
					State string `json:"state"`
				}
				json.Unmarshal(params.Arguments, &args)
				sendResult(req.ID, map[string]interface{}{
					"success": true,
					"data": map[string]interface{}{
						"state":     args.State,
						"timestamp": time.Now().UTC().Format(time.RFC3339),
					},
				})

			case "camera.snapshot":
				sendResult(req.ID, map[string]interface{}{
					"success": true,
					"data": map[string]interface{}{
						"format":     "jpeg",
						"resolution": "640x480",
						"size_bytes": 12345,
						"timestamp":  time.Now().UTC().Format(time.RFC3339),
						"simulated":  true,
					},
				})

			default:
				sendError(req.ID, -32601, fmt.Sprintf("Unknown capability: %s", params.Capability))
			}

		case "read_resource":
			sendResult(req.ID, map[string]interface{}{
				"mime_type": "application/json",
				"data":      map[string]interface{}{"simulated": true},
			})

		case "health":
			sendResult(req.ID, map[string]interface{}{
				"status": "healthy",
				"devices": map[string]string{
					"sim-temp-01":  "online",
					"sim-relay-01": "online",
					"sim-cam-01":   "online",
				},
				"uptime_seconds": 0,
				"last_error":     nil,
			})

		default:
			sendError(req.ID, -32601, fmt.Sprintf("Method not found: %s", req.Method))
		}
	}
}

func sendResult(id *int, result interface{}) {
	resp := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"result":  result,
	}
	data, _ := json.Marshal(resp)
	fmt.Println(string(data))
}

func sendError(id *int, code int, message string) {
	resp := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"error": map[string]interface{}{
			"code":    code,
			"message": message,
		},
	}
	data, _ := json.Marshal(resp)
	fmt.Println(string(data))
}
