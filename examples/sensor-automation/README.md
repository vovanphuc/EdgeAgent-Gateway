# Sensor Automation Example

This example demonstrates how to use EdgeAgent Gateway to read temperature sensors and automatically control a relay based on thresholds.

## Scenario

- **Temperature sensor** publishes readings via MQTT
- **Relay** controls a fan on GPIO pin 17
- **Policy**: operator can read sensors freely, relay actuation requires approval
- **Automation**: when temperature > 28°C, request fan activation

## Setup

```bash
# 1. Start simulator (provides virtual sensor + relay)
cd ../../simulator && docker compose up -d

# 2. Start gateway with this example's config
cd ../.. && ./bin/edgeagent --config examples/sensor-automation/config.yaml
```

## Config

See `config.yaml` for the gateway configuration used in this example.

## MCP Client Usage

Once the gateway is running, connect via MCP and use these tools:

```json
// Read temperature
{"method": "tools/call", "params": {"name": "sensor.read", "arguments": {"device_id": "sim-mqtt-temp-01"}}}

// Check if fan relay is on
{"method": "tools/call", "params": {"name": "gpio.read", "arguments": {"device_id": "gpio-pin-17"}}}

// Request fan activation (requires approval)
{"method": "tools/call", "params": {"name": "relay.set", "arguments": {"device_id": "gpio-pin-17", "state": "on", "reason": "Temperature exceeded 28°C"}}}

// Approve the relay actuation (as admin)
{"method": "tools/call", "params": {"name": "workflow.approve", "arguments": {"request_id": "<id>", "decision": "approve", "reason": "Confirmed high temperature"}}}
```

## Architecture

```
MQTT Broker (mosquitto)
    ↓ sensors/temp-01/data
MQTT Adapter → Gateway → MCP Client (Claude)
                  ↑
GPIO Adapter → relay on pin 17
```
