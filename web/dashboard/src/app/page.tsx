"use client";

import { useDevices } from "@/lib/hooks/use-devices";
import { useApprovals } from "@/lib/hooks/use-approvals";
import { useGatewayStatus } from "@/lib/hooks/use-gateway-status";
import { useAudit } from "@/lib/hooks/use-audit";
import {
  MonitorSmartphone,
  ShieldCheck,
  ScrollText,
  Activity,
} from "lucide-react";

function StatCard({
  title,
  value,
  icon: Icon,
  color,
}: {
  title: string;
  value: string | number;
  icon: React.ElementType;
  color: string;
}) {
  return (
    <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-gray-900">
      <div className="flex items-center justify-between">
        <div>
          <p className="text-sm text-gray-500 dark:text-gray-400">{title}</p>
          <p className="mt-1 text-3xl font-semibold">{value}</p>
        </div>
        <div className={`rounded-lg p-3 ${color}`}>
          <Icon className="h-6 w-6" />
        </div>
      </div>
    </div>
  );
}

export default function DashboardPage() {
  const { data: devices } = useDevices();
  const { data: approvals } = useApprovals();
  const { data: health } = useGatewayStatus();
  const { data: audit } = useAudit(10);

  const onlineCount = devices?.filter((d) => d.status === "online").length ?? 0;
  const totalDevices = devices?.length ?? 0;
  const pendingCount =
    approvals?.filter((a) => a.status === "pending").length ?? 0;

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">Dashboard</h1>

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          title="Devices Online"
          value={`${onlineCount}/${totalDevices}`}
          icon={MonitorSmartphone}
          color="bg-blue-100 text-blue-600 dark:bg-blue-900 dark:text-blue-300"
        />
        <StatCard
          title="Pending Approvals"
          value={pendingCount}
          icon={ShieldCheck}
          color="bg-amber-100 text-amber-600 dark:bg-amber-900 dark:text-amber-300"
        />
        <StatCard
          title="Audit Events (recent)"
          value={audit?.length ?? 0}
          icon={ScrollText}
          color="bg-purple-100 text-purple-600 dark:bg-purple-900 dark:text-purple-300"
        />
        <StatCard
          title="Gateway Status"
          value={health?.status === "healthy" ? "Healthy" : "Unhealthy"}
          icon={Activity}
          color={
            health?.status === "healthy"
              ? "bg-green-100 text-green-600 dark:bg-green-900 dark:text-green-300"
              : "bg-red-100 text-red-600 dark:bg-red-900 dark:text-red-300"
          }
        />
      </div>

      {/* Recent Devices */}
      <div className="rounded-xl border border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
        <div className="border-b border-gray-200 px-6 py-4 dark:border-gray-800">
          <h2 className="font-semibold">Devices</h2>
        </div>
        <div className="divide-y divide-gray-200 dark:divide-gray-800">
          {devices?.slice(0, 5).map((device) => (
            <div
              key={device.id}
              className="flex items-center justify-between px-6 py-3"
            >
              <div>
                <p className="font-medium">{device.name}</p>
                <p className="text-sm text-gray-500 dark:text-gray-400">
                  {device.adapter_type} &middot; {device.capabilities.length}{" "}
                  capabilities
                </p>
              </div>
              <span
                className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ${
                  device.status === "online"
                    ? "bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200"
                    : device.status === "degraded"
                      ? "bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200"
                      : "bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200"
                }`}
              >
                {device.status}
              </span>
            </div>
          )) ?? (
            <p className="px-6 py-4 text-sm text-gray-500">Loading devices...</p>
          )}
        </div>
      </div>

      {/* Recent Audit */}
      <div className="rounded-xl border border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
        <div className="border-b border-gray-200 px-6 py-4 dark:border-gray-800">
          <h2 className="font-semibold">Recent Activity</h2>
        </div>
        <div className="divide-y divide-gray-200 dark:divide-gray-800">
          {audit?.slice(0, 5).map((record) => (
            <div key={record.id} className="px-6 py-3">
              <div className="flex items-center justify-between">
                <p className="font-medium text-sm">{record.tool_name}</p>
                <span
                  className={`text-xs ${record.error ? "text-red-500" : "text-green-500"}`}
                >
                  {record.error ? "Error" : "Success"}
                </span>
              </div>
              <p className="text-xs text-gray-500 dark:text-gray-400">
                {record.device_id} &middot; {record.duration_ms}ms &middot;{" "}
                {record.caller.identity || "anonymous"}
              </p>
            </div>
          )) ?? (
            <p className="px-6 py-4 text-sm text-gray-500">
              Loading activity...
            </p>
          )}
        </div>
      </div>
    </div>
  );
}
