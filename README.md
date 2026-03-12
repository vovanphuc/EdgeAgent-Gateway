# EdgeAgent Gateway

**Secure MCP Runtime for Physical Devices**

EdgeAgent Gateway is an open-source runtime that runs on edge nodes and exposes physical devices (cameras, sensors, relays) as [MCP](https://modelcontextprotocol.io/) tools, resources, and prompts — with built-in policy enforcement, human approval workflows, and immutable audit logging.

```
MCP Client (Claude / agent / app)
        │
   stdio / Streamable HTTP           ← MCP Transport
        │
   EdgeAgent Gateway
   ├─ MCP runtime (tools, resources)  ← Gateway Core
   ├─ Policy + Approval + Audit       ← Safety Plane
   └─ Device registry
        │
   Adapter subprocess (JSON-RPC)      ← Adapter Layer
   ├─ MQTT adapter
   ├─ RTSP adapter
   ├─ GPIO adapter
   └─ (community adapters)
        │
   Physical devices / local services
```

---

## Why EdgeAgent Gateway?

The MCP ecosystem is booming — but it's cloud-focused. IoT platforms exist — but they aren't agent-centric. The gap is the layer connecting **agent → tool → physical device** with safety, policy, and dynamic capability discovery.

| Problem | EdgeAgent Solution |
|---------|--------------------|
| Agents can't talk to hardware | MCP tools map directly to device capabilities |
| No safety for physical actuation | Policy engine + approval gate + audit log |
| Static tool lists | Dynamic `tools/list_changed` on device hotplug |
| Need real hardware to develop | Simulator-first DX — run everything locally |
| Network goes down at the edge | Offline-first — local tools keep working |

---

## Core Differentiators

1. **Safety-first design** — Tool-level permission, read/write separation, approval gate for high-risk actuation, scoped credentials, immutable audit log. These are product features, not just docs.

2. **Dynamic MCP capability** — Hotplug a device → `tools/list_changed` fires automatically. Agents always see what's actually available.

3. **Simulator-first DX** — Everyone can run without real hardware. The simulator is the main dev environment.

4. **Offline-first** — Network lost? Local rules and tools keep working. Remote calls are blocked. Logs buffer and sync when reconnected.

---

## Quick Start

### Prerequisites

- Go 1.22+
- Docker & Docker Compose (for simulator)
- Node.js 20.9+ (for dashboard, optional)

### Build & Run

```bash
# Clone
git clone https://github.com/edgeagent/gateway.git
cd edgeagent-gateway

# Build gateway + CLI + simulator
make build-all

# Run with default config (simulator mode)
./bin/edgeagent --config edgeagent.yaml
```

### With Simulator (No Hardware Needed)

```bash
# Start virtual devices (MQTT broker + fake sensors)
make sim-up

# Run gateway against simulator
make dev

# In another terminal, verify
./bin/edgeagent-cli status
./bin/edgeagent-cli devices list
./bin/edgeagent-cli tools list
```

### With MCP Inspector

```bash
# Run gateway in stdio mode (default)
npx @modelcontextprotocol/inspector ./bin/edgeagent
```

### With Claude Desktop

Add to `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "edgeagent": {
      "command": "/path/to/bin/edgeagent",
      "args": ["--config", "/path/to/edgeagent.yaml"]
    }
  }
}
```

---

## Architecture

### 4-Layer Design

| Layer | Responsibility | Implementation |
|-------|---------------|----------------|
| **MCP Transport** | Protocol handling | stdio (local) + Streamable HTTP (remote) |
| **Gateway Core** | Tool dispatch, device registry, capability indexing | `internal/mcp/`, `internal/device/` |
| **Safety Plane** | Auth, RBAC, policy, approval, audit | `internal/safety/` |
| **Adapter Layer** | Device communication via subprocess | `internal/adapter/`, `adapters/` |

### Data Flow: Tool Call

```
1. MCP client sends tools/call (sensor.read, device=temp-01)
2. MCP Transport receives, parses JSON-RPC
3. Gateway Core resolves tool → device → adapter
4. Safety Plane checks: auth → role → policy → approval (if needed)
5. If allowed: Adapter Manager sends execute to adapter subprocess
6. Adapter reads from physical device, returns result
7. Audit log records: caller, tool, device, params, result, duration
8. Gateway Core formats MCP response, sends back to client
```

### Data Flow: Device Hotplug

```
1. Adapter detects new device (MQTT client connects, GPIO pin available)
2. Adapter sends device_changed notification to core via stdout
3. Device registry updates inventory
4. Capability indexer recalculates available tools
5. MCP runtime fires tools/list_changed notification
6. MCP client receives update, refreshes tool list
```

---

## MCP Primitives

### Tools (v0.1)

| Tool | Description | Risk Level |
|------|-------------|------------|
| `device.list` | List all connected devices with capabilities and status | — |
| `device.status` | Get detailed status of a specific device | — |
| `sensor.read` | Read current value from a sensor (temperature, humidity, etc.) | Low |
| `relay.set` | Set relay state (on/off) — physical actuation | **High** |
| `camera.snapshot` | Capture a frame from a camera device | Medium |
| `mqtt.publish` | Publish a message to an MQTT topic | Medium |
| `events.tail` | Get recent events from devices and adapters | — |
| `workflow.approve` | Approve or reject a pending approval request | — |

### Resources (v0.1)

| URI Pattern | Description | MIME Type |
|-------------|-------------|-----------|
| `device://inventory` | Full device list with capabilities | `application/json` |
| `device://{id}/telemetry/recent` | Last 5 min telemetry | `application/json` |
| `camera://{id}/latest-frame` | Last captured frame | `image/jpeg` |
| `device://{id}/schema` | Device capability schema | `application/json` |

### Prompts (v0.1)

| Prompt | Description |
|--------|-------------|
| `troubleshoot-camera-offline` | Diagnostic runbook for offline camera |
| `safe-shutdown-checklist` | Checklist for safely shutting down gateway or devices |

---

## Safety Plane

Six security principles, all implemented as product features:

| # | Principle | How It Works |
|---|-----------|-------------|
| 1 | **Tool-level permission** | Per-tool, per-device, per-role access control via policy rules |
| 2 | **Read/write separation** | Reads allowed by default; writes require extra policy check |
| 3 | **Approval for high-risk actuation** | Tagged tools (e.g., `relay.set`) require human approval before execution |
| 4 | **Scoped, short-lived credentials** | Gateway issues its own tokens; no raw token passthrough |
| 5 | **Immutable audit log** | Append-only SQLite with SHA-256 hash chain for integrity |
| 6 | **Local-first fail-safe** | Network down: local tools work, remote blocked, logs buffered |

### RBAC Roles

| Role | Read Tools | Write Tools | Admin |
|------|-----------|-------------|-------|
| **viewer** | All | None | No |
| **operator** | All | With policy check / approval | No |
| **admin** | All | All | Yes |

### Policy Rules

Policies are evaluated in priority order (highest first). First match wins:

```yaml
safety:
  policies:
    # Admin can do everything
    - tool_pattern: "*"
      role: "admin"
      effect: "allow"
      priority: 100

    # Operator needs approval for relay control
    - tool_pattern: "relay.set"
      role: "operator"
      effect: "require_approval"
      priority: 80

    # Default deny
    - tool_pattern: "*"
      role: "*"
      effect: "deny"
      priority: 0
```

### Approval Workflow

```
Agent calls relay.set(device="relay-01", state="on")
  → Policy engine returns require_approval
  → Gateway creates ApprovalRequest, notifies operators
  → Agent receives error -32001 with request_id
  → Operator reviews in dashboard/CLI → Approve/Reject
  → If approved: action executes, result returned
  → If rejected or timeout (300s): error returned
  → Everything recorded in audit log
```

---

## Adapters

Adapters are **separate processes** communicating via **stdin/stdout JSON-RPC 2.0**. This provides language-agnostic development, security boundaries, and fault isolation.

### Built-in Adapters

| Adapter | Protocol | Devices |
|---------|----------|---------|
| **MQTT** | MQTT 3.1.1/5.0 | Temperature/humidity sensors, smart plugs |
| **GPIO** | Linux sysfs/gpiod | Raspberry Pi I/O, relays, buttons |
| **RTSP** | RTSP + FFmpeg | IP cameras, USB cameras with RTSP |
| **Simulator** | Virtual | Fake temp sensor, relay, camera (no hardware) |

### Subprocess Protocol

Core → Adapter requests:
- `initialize` — pass config, adapter returns capabilities
- `discover` — scan and return connected devices
- `execute` — perform action on specific device
- `read_resource` — read telemetry, frame, schema
- `health` — health check

Adapter → Core notifications:
- `device_changed` — device online/offline/capability change
- `event` — push sensor reading, alert, error

### Writing a New Adapter

1. Copy `adapters/template-go/` or `adapters/template-python/`
2. Implement the 5 handler methods
3. Update `manifest.json` with your adapter's capabilities
4. Add to `edgeagent.yaml` config
5. Run conformance tests: `go test ./tests/contract/ -adapter-binary ./your-adapter`

See the [Adapter Guide](docs/adapter-guide.md) for full documentation.

---

## Configuration

### edgeagent.yaml

```yaml
gateway:
  id: "gw-warehouse-01"
  name: "Warehouse Gateway"

transport:
  stdio:
    enabled: true
  http:
    enabled: true
    addr: ":8080"

adapters:
  mqtt:
    enabled: true
    binary: ./adapters/mqtt/edgeagent-adapter-mqtt
    config:
      broker: "tcp://localhost:1883"
      topics: ["sensors/#", "devices/#"]

safety:
  auth:
    type: "jwt"
    secret: "${EDGEAGENT_JWT_SECRET}"
  approval:
    timeout: 300

audit:
  path: "./data/audit.db"
  retention_days: 90

logging:
  level: info
  format: json
```

### Environment Variable Overrides

All config can be overridden with `EDGEAGENT_` prefix:

```bash
EDGEAGENT_TRANSPORT_HTTP_ADDR=":9090"
EDGEAGENT_SAFETY_AUTH_SECRET="my-secret"
EDGEAGENT_LOGGING_LEVEL="debug"
```

---

## Project Structure

```
edgeagent-gateway/
├── cmd/
│   ├── gateway/main.go          — Gateway entry point
│   ├── cli/main.go              — CLI tool (cobra)
│   └── simulator/main.go        — Virtual device adapter
├── internal/
│   ├── mcp/                     — MCP server, transports, tool/resource/prompt defs
│   ├── device/                  — Device registry, capability index, health tracking
│   ├── safety/                  — Auth, RBAC, policy engine, approval, audit log
│   ├── adapter/                 — Adapter manager, subprocess protocol, contracts
│   ├── domain/                  — Shared types, error definitions
│   └── config/                  — Config structs, loading, validation
├── adapters/
│   ├── mqtt/                    — MQTT adapter binary
│   ├── gpio/                    — GPIO adapter binary
│   ├── rtsp/                    — RTSP camera adapter binary
│   ├── template-go/             — Template for new Go adapters
│   └── template-python/         — Template for new Python adapters
├── web/dashboard/               — Next.js 16 dashboard (App Router)
├── simulator/                   — Docker Compose + virtual devices
├── tests/                       — Contract, integration, benchmark, MCP compliance
├── deploy/
│   ├── docker/Dockerfile        — Multi-stage build
│   └── systemd/edgeagent.service
├── edgeagent.yaml               — Default configuration
├── Makefile                     — Build, test, lint, dev targets
└── go.mod
```

---

## Development

### Make Targets

```bash
make build           # Build gateway + CLI
make build-all       # Build everything including simulator
make test            # Run unit tests with race detection
make test-all        # Run all test layers
make lint            # golangci-lint
make dev             # Build + run with default config
make sim-up          # Start simulator (Docker Compose)
make sim-down        # Stop simulator
make clean           # Remove build artifacts
```

### Testing Strategy

| Layer | What | When |
|-------|------|------|
| Unit tests | Policy engine, capability indexing, config parsing, hash chain | Every PR |
| Adapter contract tests | Adapter conformance (initialize, discover, execute, health) | Every PR |
| Integration tests | Full flow: MCP client → gateway → simulator → approval → audit | Every PR |
| MCP compliance tests | Validate against MCP spec with MCP Inspector | Every PR |
| Hardware smoke tests | Real Raspberry Pi + sensors | Releases only |
| Benchmarks | Latency, throughput, memory | Weekly + releases |

**Golden Rule**: Every PR must pass CI without real hardware.

### Performance Targets (v0.1)

| Metric | Target |
|--------|--------|
| Tool call latency (p50) | < 50ms |
| Tool call latency (p99) | < 200ms |
| Concurrent tool calls | 100/sec |
| Device discovery time | < 5s for 10 devices |
| Memory usage (idle) | < 50MB |
| Gateway startup time | < 3s |

---

## Deployment

### Docker

```bash
# Build image
docker build -f deploy/docker/Dockerfile -t edgeagent-gateway .

# Run
docker run -p 8080:8080 \
  -e EDGEAGENT_JWT_SECRET=your-secret \
  -v $(pwd)/data:/edgeagent/data \
  edgeagent-gateway
```

### Cross-Compilation

```bash
make build-linux-amd64    # x86_64 servers
make build-linux-arm64    # Raspberry Pi 4/5, Jetson Nano
```

### systemd

```bash
sudo cp bin/edgeagent /usr/local/bin/
sudo cp deploy/systemd/edgeagent.service /etc/systemd/system/
sudo systemctl enable --now edgeagent
```

---

## Dashboard

The web dashboard (Next.js 16 + TypeScript) provides a real-time interface for operators:

- **Device inventory** — Status, capabilities, telemetry charts
- **Approval inbox** — Review and approve/reject high-risk actions
- **Audit log** — Timeline of all tool executions with filters
- **Settings** — Policy management, adapter configuration

```bash
cd web/dashboard
npm install
npm run dev    # http://localhost:3000
```

---

## Tech Stack

| Component | Technology | Rationale |
|-----------|-----------|-----------|
| Edge runtime | **Go 1.22** | MCP SDK Tier 1, small binary, easy cross-compile |
| Dashboard | **Next.js 16** (App Router) | Turbopack, Cache Components, React 19.2 |
| CLI | **Go (cobra)** | Ships with runtime binary |
| Adapters | **Subprocess + stdin/stdout** | Language-agnostic, fault isolation |
| Audit storage | **SQLite** | Append-only, no external DB dependency |
| Config | **YAML** | Human-readable, env var overrides |

---

## Roadmap

| Version | Milestone | Key Features |
|---------|-----------|-------------|
| **v0.1.0-alpha** | MVP | MQTT + GPIO + RTSP adapters, policy engine, approval workflow, audit log, simulator, dashboard |
| **v0.2.0** | Protocol expansion | ONVIF camera support, Modbus adapter, event replay |
| **v0.3.0** | Fleet management | Multi-node coordination, fleet dashboard, remote config push |
| **v1.0.0** | Production-ready | Hardened security, performance-validated, community adapters |

---

## What This Project is NOT

| Anti-pattern | Why |
|-------------|-----|
| Full SCADA dashboard (ThingsBoard-style) | Different product entirely |
| K8s edge orchestration (KubeEdge-style) | Different domain |
| Full middleware ecosystem (EdgeX-style) | 10 years of ecosystem, can't copy |
| "AI auto-control everything" | No approval/policy = accidents |

---

## Contributing

We welcome contributions! See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

Key principles:
1. **Safety first** — If it affects actuation, it needs policy check and audit
2. **MCP-native** — Use MCP primitives as the API surface
3. **Simulator-testable** — If it can't be tested on simulator, redesign it
4. **Contributor-friendly** — Prefer simplicity over cleverness

---

## License

Apache License 2.0 — see [LICENSE](LICENSE).
