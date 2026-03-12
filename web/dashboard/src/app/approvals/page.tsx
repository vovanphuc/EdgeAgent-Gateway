"use client";

import { useApprovals } from "@/lib/hooks/use-approvals";
import { timeAgo } from "@/lib/utils";
import { useState } from "react";
import { approveRequest, rejectRequest } from "./actions";
import { mutate } from "swr";

export default function ApprovalsPage() {
  const { data: approvals, isLoading } = useApprovals();
  const pending = approvals?.filter((a) => a.status === "pending") ?? [];
  const resolved = approvals?.filter((a) => a.status !== "pending") ?? [];

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">Approvals</h1>

      {/* Pending */}
      <div className="rounded-xl border border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
        <div className="border-b border-gray-200 px-6 py-4 dark:border-gray-800">
          <h2 className="font-semibold">
            Pending{" "}
            {pending.length > 0 && (
              <span className="ml-1 inline-flex items-center rounded-full bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-800 dark:bg-amber-900 dark:text-amber-200">
                {pending.length}
              </span>
            )}
          </h2>
        </div>
        <div className="divide-y divide-gray-200 dark:divide-gray-800">
          {isLoading ? (
            <p className="px-6 py-4 text-sm text-gray-500">Loading...</p>
          ) : pending.length === 0 ? (
            <p className="px-6 py-4 text-sm text-gray-500">No pending approvals</p>
          ) : (
            pending.map((req) => (
              <ApprovalCard key={req.id} request={req} />
            ))
          )}
        </div>
      </div>

      {/* History */}
      <div className="rounded-xl border border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
        <div className="border-b border-gray-200 px-6 py-4 dark:border-gray-800">
          <h2 className="font-semibold">History</h2>
        </div>
        <div className="divide-y divide-gray-200 dark:divide-gray-800">
          {resolved.length === 0 ? (
            <p className="px-6 py-4 text-sm text-gray-500">No history</p>
          ) : (
            resolved.map((req) => (
              <div key={req.id} className="px-6 py-3">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="font-medium text-sm">{req.tool_name}</p>
                    <p className="text-xs text-gray-500">
                      {req.device_name} &middot; {req.caller.identity || "anonymous"}
                    </p>
                  </div>
                  <div className="text-right">
                    <span
                      className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium ${
                        req.status === "approved"
                          ? "bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200"
                          : req.status === "rejected"
                            ? "bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200"
                            : "bg-gray-100 text-gray-800 dark:bg-gray-800 dark:text-gray-200"
                      }`}
                    >
                      {req.status}
                    </span>
                    <p className="mt-1 text-xs text-gray-400">
                      {req.resolved_at ? timeAgo(req.resolved_at) : ""}
                    </p>
                  </div>
                </div>
              </div>
            ))
          )}
        </div>
      </div>
    </div>
  );
}

function ApprovalCard({
  request,
}: {
  request: {
    id: string;
    tool_name: string;
    device_id: string;
    device_name: string;
    params: Record<string, unknown>;
    caller: { identity: string; role: string };
    context: string;
    created_at: string;
    timeout_at: string;
  };
}) {
  const [reason, setReason] = useState("");
  const [loading, setLoading] = useState(false);

  async function handleAction(action: "approve" | "reject") {
    setLoading(true);
    try {
      if (action === "approve") {
        await approveRequest(request.id, reason);
      } else {
        await rejectRequest(request.id, reason);
      }
      mutate("/api/approvals");
    } catch (err) {
      console.error("Action failed:", err);
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="px-6 py-4 space-y-3">
      <div className="flex items-start justify-between">
        <div>
          <p className="font-medium">{request.tool_name}</p>
          <p className="text-sm text-gray-500 dark:text-gray-400">
            Device: {request.device_name} ({request.device_id})
          </p>
          <p className="text-sm text-gray-500 dark:text-gray-400">
            Caller: {request.caller.identity || "anonymous"} ({request.caller.role})
          </p>
          {request.context && (
            <p className="mt-1 text-sm text-gray-600 dark:text-gray-300">
              {request.context}
            </p>
          )}
        </div>
        <div className="text-right text-xs text-gray-400">
          <p>{timeAgo(request.created_at)}</p>
          <p>Timeout: {timeAgo(request.timeout_at)}</p>
        </div>
      </div>

      {Object.keys(request.params).length > 0 && (
        <pre className="rounded bg-gray-50 p-2 text-xs dark:bg-gray-800">
          {JSON.stringify(request.params, null, 2)}
        </pre>
      )}

      <div className="flex items-center gap-2">
        <input
          type="text"
          value={reason}
          onChange={(e) => setReason(e.target.value)}
          placeholder="Reason (optional)"
          className="flex-1 rounded border border-gray-300 px-3 py-1.5 text-sm dark:border-gray-700 dark:bg-gray-800"
        />
        <button
          onClick={() => handleAction("approve")}
          disabled={loading}
          className="rounded bg-green-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-green-700 disabled:opacity-50"
        >
          Approve
        </button>
        <button
          onClick={() => handleAction("reject")}
          disabled={loading}
          className="rounded bg-red-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-red-700 disabled:opacity-50"
        >
          Reject
        </button>
      </div>
    </div>
  );
}
