import { STATUS_COLORS, RISK_COLORS } from "@/lib/constants";
import type { DeviceStatus, RiskLevel } from "@/lib/types";

export function StatusBadge({ status }: { status: DeviceStatus }) {
  return (
    <span
      className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ${
        STATUS_COLORS[status] || "bg-gray-100 text-gray-800"
      }`}
    >
      {status}
    </span>
  );
}

export function RiskBadge({ level }: { level: RiskLevel }) {
  return (
    <span
      className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ${
        RISK_COLORS[level] || "bg-gray-100 text-gray-800"
      }`}
    >
      {level}
    </span>
  );
}
