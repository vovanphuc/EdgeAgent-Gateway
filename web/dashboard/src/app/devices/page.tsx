"use client";

import Link from "next/link";
import { useDevices } from "@/lib/hooks/use-devices";
import { StatusBadge, RiskBadge } from "@/components/common/status-badge";
import { timeAgo } from "@/lib/utils";

export default function DevicesPage() {
  const { data: devices, isLoading } = useDevices();

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">Devices</h1>

      <div className="overflow-hidden rounded-xl border border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
        <table className="min-w-full divide-y divide-gray-200 dark:divide-gray-800">
          <thead className="bg-gray-50 dark:bg-gray-800/50">
            <tr>
              <th className="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                Name
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                Adapter
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                Status
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                Capabilities
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                Last Seen
              </th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-200 dark:divide-gray-800">
            {isLoading ? (
              <tr>
                <td colSpan={5} className="px-6 py-4 text-center text-sm text-gray-500">
                  Loading devices...
                </td>
              </tr>
            ) : devices?.length === 0 ? (
              <tr>
                <td colSpan={5} className="px-6 py-4 text-center text-sm text-gray-500">
                  No devices registered
                </td>
              </tr>
            ) : (
              devices?.map((device) => (
                <tr key={device.id} className="hover:bg-gray-50 dark:hover:bg-gray-800/50">
                  <td className="px-6 py-4">
                    <Link
                      href={`/devices/${device.id}`}
                      className="font-medium text-blue-600 hover:underline dark:text-blue-400"
                    >
                      {device.name}
                    </Link>
                    <p className="text-xs text-gray-400">{device.id}</p>
                  </td>
                  <td className="px-6 py-4 text-sm text-gray-600 dark:text-gray-400">
                    {device.adapter_type}
                  </td>
                  <td className="px-6 py-4">
                    <StatusBadge status={device.status} />
                  </td>
                  <td className="px-6 py-4">
                    <div className="flex flex-wrap gap-1">
                      {device.capabilities.map((cap) => (
                        <RiskBadge key={cap.name} level={cap.risk_level} />
                      ))}
                    </div>
                  </td>
                  <td className="px-6 py-4 text-sm text-gray-500">
                    {timeAgo(device.last_seen)}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
