# Camera Guardrail Example

This example demonstrates using EdgeAgent Gateway to safely expose RTSP cameras to AI agents with proper approval gates for snapshot capture.

## Scenario

- **RTSP camera** streams video at `rtsp://localhost:8554/stream`
- **Policy**: operators can list cameras, but snapshot capture requires approval
- **Guardrail**: every frame capture is logged in the audit trail with caller identity

## Setup

```bash
# 1. Start simulator (provides virtual RTSP camera)
cd ../../simulator && docker compose up -d

# 2. Start gateway with this example's config
cd ../.. && ./bin/edgeagent --config examples/camera-guardrail/config.yaml
```

## Config

See `config.yaml` for the gateway configuration used in this example.

## MCP Client Usage

```json
// List available cameras
{"method": "tools/call", "params": {"name": "device.list", "arguments": {}}}

// Request a camera snapshot (requires approval)
{"method": "tools/call", "params": {"name": "camera.snapshot", "arguments": {"device_id": "cam-front-door", "resolution": "1280x720"}}}

// Approve the snapshot (as admin)
{"method": "tools/call", "params": {"name": "workflow.approve", "arguments": {"request_id": "<id>", "decision": "approve", "reason": "Security check authorized"}}}

// Read latest frame resource
{"method": "resources/read", "params": {"uri": "camera://cam-front-door/latest-frame"}}
```

## Safety Features Demonstrated

1. **Approval gate**: Camera snapshots are classified as `risk_level: medium`, requiring human approval
2. **Audit trail**: Every snapshot attempt is logged with caller identity, timestamp, and approval status
3. **Policy enforcement**: Viewers can list cameras but cannot capture frames
4. **Scoped access**: Each camera is a separate device with independent permissions

## Architecture

```
RTSP Camera (simulator)
    ↓ rtsp://localhost:8554/stream
RTSP Adapter → Gateway → MCP Client (Claude)
                  ↑
           Approval Gate
           (human confirms)
```
