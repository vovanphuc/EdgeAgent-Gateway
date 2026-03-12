"use client";

import { useGatewayStatus } from "@/lib/hooks/use-gateway-status";
import { formatUptime } from "@/lib/utils";

export default function SettingsPage() {
  const { data: health } = useGatewayStatus();

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">Settings</h1>

      {/* Gateway Info */}
      <div className="rounded-xl border border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
        <div className="border-b border-gray-200 px-6 py-4 dark:border-gray-800">
          <h2 className="font-semibold">Gateway Information</h2>
        </div>
        <div className="divide-y divide-gray-200 dark:divide-gray-800">
          <SettingRow label="Status" value={health?.status ?? "unknown"} />
          <SettingRow
            label="Uptime"
            value={health ? formatUptime(health.uptime_seconds) : "—"}
          />
          <SettingRow
            label="Connected Devices"
            value={String(health?.device_count ?? 0)}
          />
          <SettingRow
            label="Active Adapters"
            value={String(health?.adapter_count ?? 0)}
          />
          <SettingRow label="Version" value="v0.1.0" />
        </div>
      </div>

      {/* Configuration Note */}
      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-gray-900">
        <h2 className="font-semibold">Configuration</h2>
        <p className="mt-2 text-sm text-gray-500 dark:text-gray-400">
          Gateway configuration is managed via the{" "}
          <code className="rounded bg-gray-100 px-1 py-0.5 text-xs dark:bg-gray-800">
            edgeagent.yaml
          </code>{" "}
          file. Edit the configuration file and restart the gateway to apply
          changes. Policy rules, adapter settings, and security configuration
          are all defined in this file.
        </p>
        <p className="mt-2 text-sm text-gray-500 dark:text-gray-400">
          Environment variables with the{" "}
          <code className="rounded bg-gray-100 px-1 py-0.5 text-xs dark:bg-gray-800">
            EDGEAGENT_
          </code>{" "}
          prefix can override configuration values.
        </p>
      </div>
    </div>
  );
}

function SettingRow({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-center justify-between px-6 py-3">
      <span className="text-sm text-gray-600 dark:text-gray-400">{label}</span>
      <span className="text-sm font-medium">{value}</span>
    </div>
  );
}
