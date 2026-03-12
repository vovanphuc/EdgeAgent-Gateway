// TypeScript types mirroring Go domain models

export type DeviceStatus = "online" | "offline" | "degraded";
export type CapabilityType = "read" | "write";
export type RiskLevel = "low" | "medium" | "high";
export type ApprovalStatus = "pending" | "approved" | "rejected" | "timeout";
export type Effect = "allow" | "deny" | "require_approval";

export interface Device {
  id: string;
  name: string;
  adapter_type: string;
  adapter_id: string;
  capabilities: Capability[];
  status: DeviceStatus;
  last_seen: string;
  metadata?: Record<string, string>;
}

export interface Capability {
  name: string;
  type: CapabilityType;
  risk_level: RiskLevel;
  description: string;
  params_schema?: Record<string, unknown>;
}

export interface CallerInfo {
  identity: string;
  role: string;
  source: string;
}

export interface ApprovalRequest {
  id: string;
  action_id: string;
  tool_name: string;
  device_id: string;
  device_name: string;
  params: Record<string, unknown>;
  caller: CallerInfo;
  context: string;
  status: ApprovalStatus;
  approver: string;
  reason: string;
  created_at: string;
  resolved_at: string | null;
  timeout_at: string;
}

export interface ExecutionRecord {
  id: string;
  action_id: string;
  tool_name: string;
  device_id: string;
  params: Record<string, unknown>;
  result: Record<string, unknown>;
  error: string;
  duration_ms: number;
  caller: CallerInfo;
  approval_id: string;
  policy_rule_id: string;
  policy_effect: string;
  audit_hash: string;
  created_at: string;
}

export interface GatewayHealth {
  status: string;
  uptime_seconds: number;
  device_count: number;
  adapter_count: number;
}

export interface TelemetryPoint {
  timestamp: string;
  metric: string;
  value: number;
  unit: string;
}

export interface ToolDefinition {
  name: string;
  description: string;
  inputSchema?: Record<string, unknown>;
}
