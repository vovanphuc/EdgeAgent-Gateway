"use client";

import { useDevice } from "@/lib/hooks/use-devices";
import { StatusBadge, RiskBadge } from "@/components/common/status-badge";
import { timeAgo, formatDuration } from "@/lib/utils";
import { useParams } from "next/navigation";
import Link from "next/link";
import { ArrowLeft } from "lucide-react";

export default function DeviceDetailPage() {
  const params = useParams<{ id: string }>();
  const { data: device, isLoading, error } = useDevice(params.id);

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-20">
        <p className="text-gray-500">Loading device...</p>
      </div>
    );
  }

  if (error || !device) {
    return (
      <div className="space-y-4">
        <Link href="/devices" className="inline-flex items-center gap-1 text-sm text-blue-600 hover:underline">
          <ArrowLeft className="h-4 w-4" /> Back to devices
        </Link>
        <p className="text-red-500">Device not found</p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-4">
        <Link href="/devices" className="inline-flex items-center gap-1 text-sm text-blue-600 hover:underline">
          <ArrowLeft className="h-4 w-4" /> Back
        </Link>
        <h1 className="text-2xl font-bold">{device.name}</h1>
        <StatusBadge status={device.status} />
      </div>

      {/* Device Info */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <InfoCard label="Device ID" value={device.id} />
        <InfoCard label="Adapter Type" value={device.adapter_type} />
        <InfoCard label="Adapter ID" value={device.adapter_id} />
        <InfoCard label="Status" value={device.status} />
        <InfoCard label="Last Seen" value={timeAgo(device.last_seen)} />
        <InfoCard
          label="Capabilities"
          value={`${device.capabilities.length} registered`}
        />
      </div>

      {/* Capabilities */}
      <div className="rounded-xl border border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
        <div className="border-b border-gray-200 px-6 py-4 dark:border-gray-800">
          <h2 className="font-semibold">Capabilities</h2>
        </div>
        <div className="divide-y divide-gray-200 dark:divide-gray-800">
          {device.capabilities.map((cap) => (
            <div key={cap.name} className="flex items-center justify-between px-6 py-3">
              <div>
                <p className="font-medium">{cap.name}</p>
                <p className="text-sm text-gray-500 dark:text-gray-400">
                  {cap.description}
                </p>
              </div>
              <div className="flex items-center gap-2">
                <span className="text-xs text-gray-500">{cap.type}</span>
                <RiskBadge level={cap.risk_level} />
              </div>
            </div>
          ))}
          {device.capabilities.length === 0 && (
            <p className="px-6 py-4 text-sm text-gray-500">
              No capabilities registered
            </p>
          )}
        </div>
      </div>

      {/* Metadata */}
      {device.metadata && Object.keys(device.metadata).length > 0 && (
        <div className="rounded-xl border border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
          <div className="border-b border-gray-200 px-6 py-4 dark:border-gray-800">
            <h2 className="font-semibold">Metadata</h2>
          </div>
          <div className="divide-y divide-gray-200 dark:divide-gray-800">
            {Object.entries(device.metadata).map(([key, value]) => (
              <div key={key} className="flex justify-between px-6 py-2">
                <span className="text-sm font-medium text-gray-600 dark:text-gray-400">
                  {key}
                </span>
                <span className="text-sm">{value}</span>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

function InfoCard({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-gray-900">
      <p className="text-xs text-gray-500 dark:text-gray-400">{label}</p>
      <p className="mt-1 font-medium">{value}</p>
    </div>
  );
}
