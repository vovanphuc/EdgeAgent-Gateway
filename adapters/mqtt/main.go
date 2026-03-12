package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// MQTT Adapter for EdgeAgent Gateway
// Connects to an MQTT broker and exposes subscribed topics as device capabilities.

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type adapterState struct {
	mu         sync.RWMutex
	broker     string
	topics     []string
	clientID   string
	startTime  time.Time
	lastValues map[string]map[string]interface{} // deviceID -> last reading
}

var state = &adapterState{
	lastValues: make(map[string]map[string]interface{}),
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
		Broker   string   `json:"broker"`
		Topics   []string `json:"topics"`
		ClientID string   `json:"client_id"`
		Username string   `json:"username"`
		Password string   `json:"password"`
	}
	json.Unmarshal(params.AdapterConfig, &config)

	state.broker = config.Broker
	state.topics = config.Topics
	state.clientID = config.ClientID
	state.startTime = time.Now()

	if state.broker == "" {
		state.broker = "tcp://localhost:1883"
	}
	if state.clientID == "" {
		state.clientID = "edgeagent-mqtt"
	}

	// In production: connect to MQTT broker here
	// client := mqtt.NewClient(opts)
	// token := client.Connect()

	sendResult(req.ID, map[string]interface{}{
		"name":         "mqtt",
		"version":      "0.1.0",
		"capabilities": []string{"subscribe", "publish", "discover"},
		"status":       "ready",
	})
}

func handleDiscover(req request) {
	devices := []map[string]interface{}{
		{
			"id":   "mqtt-sensor-temp-01",
			"name": "MQTT Temperature Sensor #1",
			"capabilities": []map[string]interface{}{
				{
					"name":       "sensor.read",
					"type":       "read",
					"risk_level": "low",
					"description": "Read temperature from MQTT sensor",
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
				"mqtt_topic": "sensors/temp-01/data",
				"model":      "DHT22",
				"broker":     state.broker,
			},
		},
		{
			"id":   "mqtt-sensor-humid-01",
			"name": "MQTT Humidity Sensor #1",
			"capabilities": []map[string]interface{}{
				{
					"name":       "sensor.read",
					"type":       "read",
					"risk_level": "low",
					"description": "Read humidity from MQTT sensor",
					"params_schema": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"metric": map[string]interface{}{
								"type": "string",
								"enum": []string{"humidity"},
							},
						},
					},
				},
			},
			"metadata": map[string]string{
				"mqtt_topic": "sensors/humid-01/data",
				"model":      "DHT22",
				"broker":     state.broker,
			},
		},
	}

	// Add publish capability as a virtual device
	devices = append(devices, map[string]interface{}{
		"id":   "mqtt-publisher",
		"name": "MQTT Publisher",
		"capabilities": []map[string]interface{}{
			{
				"name":       "mqtt.publish",
				"type":       "write",
				"risk_level": "medium",
				"description": "Publish message to MQTT topic",
				"params_schema": map[string]interface{}{
					"type":     "object",
					"required": []string{"topic", "payload"},
					"properties": map[string]interface{}{
						"topic":   map[string]interface{}{"type": "string"},
						"payload": map[string]interface{}{"type": "string"},
						"qos":     map[string]interface{}{"type": "integer", "enum": []int{0, 1, 2}},
					},
				},
			},
		},
		"metadata": map[string]string{
			"broker": state.broker,
		},
	})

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
	case "sensor.read":
		// In production: read from MQTT retained message or last received value
		var args struct {
			Unit string `json:"unit"`
		}
		json.Unmarshal(params.Arguments, &args)

		unit := "celsius"
		if args.Unit != "" {
			unit = args.Unit
		}

		var value float64
		if strings.Contains(params.DeviceID, "temp") {
			value = 22.5 // In production: read from broker
			if unit == "fahrenheit" {
				value = value*9/5 + 32
			}
		} else if strings.Contains(params.DeviceID, "humid") {
			value = 65.3
			unit = "%"
		}

		sendResult(req.ID, map[string]interface{}{
			"success": true,
			"data": map[string]interface{}{
				"value":     value,
				"unit":      unit,
				"device_id": params.DeviceID,
				"timestamp": time.Now().UTC().Format(time.RFC3339),
			},
		})

	case "mqtt.publish":
		var args struct {
			Topic   string `json:"topic"`
			Payload string `json:"payload"`
			QoS     int    `json:"qos"`
		}
		json.Unmarshal(params.Arguments, &args)

		// In production: client.Publish(args.Topic, byte(args.QoS), false, args.Payload)

		// Validate topic against allowed patterns
		allowed := false
		for _, pattern := range state.topics {
			if topicMatches(pattern, args.Topic) {
				allowed = true
				break
			}
		}
		if !allowed && len(state.topics) > 0 {
			sendError(req.ID, -32002, fmt.Sprintf("Topic %q not in allowed whitelist", args.Topic))
			return
		}

		sendResult(req.ID, map[string]interface{}{
			"success": true,
			"data": map[string]interface{}{
				"topic":     args.Topic,
				"qos":       args.QoS,
				"timestamp": time.Now().UTC().Format(time.RFC3339),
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
	case "telemetry/recent":
		// Return last 5 minutes of readings
		sendResult(req.ID, map[string]interface{}{
			"mime_type": "application/json",
			"data": []map[string]interface{}{
				{"value": 22.1, "unit": "celsius", "timestamp": time.Now().Add(-4 * time.Minute).UTC().Format(time.RFC3339)},
				{"value": 22.3, "unit": "celsius", "timestamp": time.Now().Add(-3 * time.Minute).UTC().Format(time.RFC3339)},
				{"value": 22.5, "unit": "celsius", "timestamp": time.Now().Add(-2 * time.Minute).UTC().Format(time.RFC3339)},
				{"value": 22.4, "unit": "celsius", "timestamp": time.Now().Add(-1 * time.Minute).UTC().Format(time.RFC3339)},
				{"value": 22.6, "unit": "celsius", "timestamp": time.Now().UTC().Format(time.RFC3339)},
			},
		})
	default:
		sendError(req.ID, -32003, fmt.Sprintf("Resource type not available: %s", params.ResourceType))
	}
}

func handleHealth(req request) {
	uptime := int64(time.Since(state.startTime).Seconds())
	sendResult(req.ID, map[string]interface{}{
		"status": "healthy",
		"devices": map[string]string{
			"mqtt-sensor-temp-01":  "online",
			"mqtt-sensor-humid-01": "online",
			"mqtt-publisher":       "online",
		},
		"uptime_seconds": uptime,
		"last_error":     nil,
	})
}

func topicMatches(pattern, topic string) bool {
	if pattern == "#" {
		return true
	}
	patternParts := strings.Split(pattern, "/")
	topicParts := strings.Split(topic, "/")

	for i, p := range patternParts {
		if p == "#" {
			return true
		}
		if i >= len(topicParts) {
			return false
		}
		if p == "+" {
			continue
		}
		if p != topicParts[i] {
			return false
		}
	}
	return len(patternParts) == len(topicParts)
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
