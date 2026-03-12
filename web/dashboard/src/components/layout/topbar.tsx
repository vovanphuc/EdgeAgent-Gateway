"use client";

import { useGatewayStatus } from "@/lib/hooks/use-gateway-status";
import { useApprovals } from "@/lib/hooks/use-approvals";
import { formatUptime } from "@/lib/utils";
import { Activity, Bell } from "lucide-react";

export function Topbar() {
  const { data: health } = useGatewayStatus();
  const { data: approvals } = useApprovals();

  const pendingCount = approvals?.filter((a) => a.status === "pending").length ?? 0;

  return (
    <header className="flex h-14 items-center justify-between border-b border-gray-200 bg-white px-6 dark:bg-gray-900 dark:border-gray-800">
      <div className="flex items-center gap-4">
        <div className="flex items-center gap-2">
          <Activity
            className={`h-4 w-4 ${
              health?.status === "healthy"
                ? "text-green-500"
                : "text-red-500"
            }`}
          />
          <span className="text-sm text-gray-600 dark:text-gray-400">
            {health?.status === "healthy" ? "Connected" : "Disconnected"}
          </span>
        </div>

        {health && (
          <span className="text-xs text-gray-400">
            Uptime: {formatUptime(health.uptime_seconds)}
          </span>
        )}
      </div>

      <div className="flex items-center gap-4">
        {pendingCount > 0 && (
          <div className="flex items-center gap-1 rounded-full bg-amber-100 px-2.5 py-0.5 text-xs font-medium text-amber-800 dark:bg-amber-900 dark:text-amber-200">
            <Bell className="h-3 w-3" />
            {pendingCount} pending
          </div>
        )}
      </div>
    </header>
  );
}
