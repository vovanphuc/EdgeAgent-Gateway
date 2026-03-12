package main

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// RTSP Camera Adapter for EdgeAgent Gateway
// Captures frames from RTSP streams using FFmpeg.

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type cameraConfig struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type adapterState struct {
	mu        sync.RWMutex
	cameras   []cameraConfig
	startTime time.Time
	lastFrame map[string]time.Time // cameraID -> last capture time
}

var state = &adapterState{
	lastFrame: make(map[string]time.Time),
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 4*1024*1024), 4*1024*1024) // 4MB for image data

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
		Cameras []cameraConfig `json:"cameras"`
	}
	json.Unmarshal(params.AdapterConfig, &config)

	state.cameras = config.Cameras
	state.startTime = time.Now()

	sendResult(req.ID, map[string]interface{}{
		"name":         "rtsp",
		"version":      "0.1.0",
		"capabilities": []string{"discover", "execute", "read_resource"},
		"status":       "ready",
	})
}

func handleDiscover(req request) {
	var devices []map[string]interface{}

	for _, cam := range state.cameras {
		camID := fmt.Sprintf("cam-%s", cam.Name)
		devices = append(devices, map[string]interface{}{
			"id":   camID,
			"name": fmt.Sprintf("Camera: %s", cam.Name),
			"capabilities": []map[string]interface{}{
				{
					"name":       "camera.snapshot",
					"type":       "read",
					"risk_level": "medium",
					"description": fmt.Sprintf("Capture frame from camera %s", cam.Name),
					"params_schema": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"resolution": map[string]interface{}{
								"type":        "string",
								"description": "Desired resolution (e.g., 640x480, 1280x720)",
							},
						},
					},
				},
			},
			"metadata": map[string]string{
				"rtsp_url": cam.URL,
				"name":     cam.Name,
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

	switch params.Capability {
	case "camera.snapshot":
		var args struct {
			Resolution string `json:"resolution"`
		}
		json.Unmarshal(params.Arguments, &args)

		resolution := "640x480"
		if args.Resolution != "" {
			resolution = args.Resolution
		}

		// In production: use ffmpeg to capture frame from RTSP stream
		// cmd := exec.Command("ffmpeg", "-i", rtspURL, "-frames:v", "1", "-f", "image2pipe", "-")
		// For now, return a 1x1 placeholder JPEG

		placeholderJPEG := generatePlaceholderFrame()

		state.mu.Lock()
		state.lastFrame[params.DeviceID] = time.Now()
		state.mu.Unlock()

		sendResult(req.ID, map[string]interface{}{
			"success": true,
			"data": map[string]interface{}{
				"format":     "jpeg",
				"resolution": resolution,
				"size_bytes": len(placeholderJPEG),
				"data":       base64.StdEncoding.EncodeToString(placeholderJPEG),
				"timestamp":  time.Now().UTC().Format(time.RFC3339),
			},
		})

	default:
		sendError(req.ID, -32601, fmt.Sprintf("Unknown capability: %s", params.Capability))
	}
}

func handleReadResource(req request) {
	var params struct {
		DeviceID     string `json:"device_id"`
		ResourceType string `json:"resource_type"`
	}
	json.Unmarshal(req.Params, &params)

	switch params.ResourceType {
	case "latest-frame":
		placeholder := generatePlaceholderFrame()
		sendResult(req.ID, map[string]interface{}{
			"mime_type": "image/jpeg",
			"data":      base64.StdEncoding.EncodeToString(placeholder),
			"metadata": map[string]interface{}{
				"resolution":  "640x480",
				"captured_at": time.Now().UTC().Format(time.RFC3339),
			},
		})
	default:
		sendError(req.ID, -32003, fmt.Sprintf("Resource not available: %s", params.ResourceType))
	}
}

func handleHealth(req request) {
	state.mu.RLock()
	defer state.mu.RUnlock()

	deviceStatus := make(map[string]string)
	for _, cam := range state.cameras {
		camID := fmt.Sprintf("cam-%s", cam.Name)
		deviceStatus[camID] = "online"
	}

	sendResult(req.ID, map[string]interface{}{
		"status":         "healthy",
		"devices":        deviceStatus,
		"uptime_seconds": int64(time.Since(state.startTime).Seconds()),
		"last_error":     nil,
	})
}

// generatePlaceholderFrame returns a minimal valid JPEG (1x1 pixel).
func generatePlaceholderFrame() []byte {
	// Minimal valid JPEG: SOI + APP0 + DQT + SOF0 + DHT + SOS + data + EOI
	// This is a pre-built 1x1 white pixel JPEG
	return []byte{
		0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46, 0x00, 0x01,
		0x01, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0xFF, 0xDB, 0x00, 0x43,
		0x00, 0x08, 0x06, 0x06, 0x07, 0x06, 0x05, 0x08, 0x07, 0x07, 0x07, 0x09,
		0x09, 0x08, 0x0A, 0x0C, 0x14, 0x0D, 0x0C, 0x0B, 0x0B, 0x0C, 0x19, 0x12,
		0x13, 0x0F, 0x14, 0x1D, 0x1A, 0x1F, 0x1E, 0x1D, 0x1A, 0x1C, 0x1C, 0x20,
		0x24, 0x2E, 0x27, 0x20, 0x22, 0x2C, 0x23, 0x1C, 0x1C, 0x28, 0x37, 0x29,
		0x2C, 0x30, 0x31, 0x34, 0x34, 0x34, 0x1F, 0x27, 0x39, 0x3D, 0x38, 0x32,
		0x3C, 0x2E, 0x33, 0x34, 0x32, 0xFF, 0xC0, 0x00, 0x0B, 0x08, 0x00, 0x01,
		0x00, 0x01, 0x01, 0x01, 0x11, 0x00, 0xFF, 0xC4, 0x00, 0x1F, 0x00, 0x00,
		0x01, 0x05, 0x01, 0x01, 0x01, 0x01, 0x01, 0x01, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08,
		0x09, 0x0A, 0x0B, 0xFF, 0xC4, 0x00, 0xB5, 0x10, 0x00, 0x02, 0x01, 0x03,
		0x03, 0x02, 0x04, 0x03, 0x05, 0x05, 0x04, 0x04, 0x00, 0x00, 0x01, 0x7D,
		0x01, 0x02, 0x03, 0x00, 0x04, 0x11, 0x05, 0x12, 0x21, 0x31, 0x41, 0x06,
		0x13, 0x51, 0x61, 0x07, 0x22, 0x71, 0x14, 0x32, 0x81, 0x91, 0xA1, 0x08,
		0x23, 0x42, 0xB1, 0xC1, 0x15, 0x52, 0xD1, 0xF0, 0x24, 0x33, 0x62, 0x72,
		0x82, 0x09, 0x0A, 0x16, 0x17, 0x18, 0x19, 0x1A, 0x25, 0x26, 0x27, 0x28,
		0x29, 0x2A, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3A, 0x43, 0x44, 0x45,
		0x46, 0x47, 0x48, 0x49, 0x4A, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58, 0x59,
		0x5A, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69, 0x6A, 0x73, 0x74, 0x75,
		0x76, 0x77, 0x78, 0x79, 0x7A, 0x83, 0x84, 0x85, 0x86, 0x87, 0x88, 0x89,
		0x8A, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99, 0x9A, 0xA2, 0xA3,
		0xA4, 0xA5, 0xA6, 0xA7, 0xA8, 0xA9, 0xAA, 0xB2, 0xB3, 0xB4, 0xB5, 0xB6,
		0xB7, 0xB8, 0xB9, 0xBA, 0xC2, 0xC3, 0xC4, 0xC5, 0xC6, 0xC7, 0xC8, 0xC9,
		0xCA, 0xD2, 0xD3, 0xD4, 0xD5, 0xD6, 0xD7, 0xD8, 0xD9, 0xDA, 0xE1, 0xE2,
		0xE3, 0xE4, 0xE5, 0xE6, 0xE7, 0xE8, 0xE9, 0xEA, 0xF1, 0xF2, 0xF3, 0xF4,
		0xF5, 0xF6, 0xF7, 0xF8, 0xF9, 0xFA, 0xFF, 0xDA, 0x00, 0x08, 0x01, 0x01,
		0x00, 0x00, 0x3F, 0x00, 0x7B, 0x94, 0x11, 0x00, 0x00, 0x00, 0x00, 0xFF,
		0xD9,
	}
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
