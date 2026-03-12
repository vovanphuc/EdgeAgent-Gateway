package mcp

import (
	"encoding/json"
)

// BuiltinToolSchemas returns the JSON Schema definitions for built-in tools.
func BuiltinToolSchemas() map[string]json.RawMessage {
	return map[string]json.RawMessage{
		"device.list": json.RawMessage(`{
			"type": "object",
			"properties": {
				"adapter_type": {"type": "string", "enum": ["mqtt", "gpio", "rtsp"]},
				"status": {"type": "string", "enum": ["online", "offline", "degraded"]}
			}
		}`),
		"device.status": json.RawMessage(`{
			"type": "object",
			"properties": {
				"device_id": {"type": "string", "description": "Device ID to query"}
			},
			"required": ["device_id"]
		}`),
		"sensor.read": json.RawMessage(`{
			"type": "object",
			"properties": {
				"device_id": {"type": "string"},
				"metric": {"type": "string"}
			},
			"required": ["device_id"]
		}`),
		"relay.set": json.RawMessage(`{
			"type": "object",
			"properties": {
				"device_id": {"type": "string"},
				"state": {"type": "string", "enum": ["on", "off"]},
				"reason": {"type": "string"}
			},
			"required": ["device_id", "state"]
		}`),
		"camera.snapshot": json.RawMessage(`{
			"type": "object",
			"properties": {
				"device_id": {"type": "string"},
				"resolution": {"type": "string"}
			},
			"required": ["device_id"]
		}`),
		"mqtt.publish": json.RawMessage(`{
			"type": "object",
			"properties": {
				"topic": {"type": "string"},
				"payload": {"type": "string"},
				"qos": {"type": "integer", "enum": [0, 1, 2]}
			},
			"required": ["topic", "payload"]
		}`),
		"events.tail": json.RawMessage(`{
			"type": "object",
			"properties": {
				"device_id": {"type": "string"},
				"limit": {"type": "integer"},
				"since": {"type": "string", "format": "date-time"}
			}
		}`),
		"workflow.approve": json.RawMessage(`{
			"type": "object",
			"properties": {
				"request_id": {"type": "string"},
				"decision": {"type": "string", "enum": ["approve", "reject"]},
				"reason": {"type": "string"}
			},
			"required": ["request_id", "decision"]
		}`),
	}
}
