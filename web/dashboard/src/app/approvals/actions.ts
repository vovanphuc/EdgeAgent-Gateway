"use server";

import { gatewayFetch } from "@/lib/api";

export async function approveRequest(id: string, reason: string) {
  await gatewayFetch(`/approvals/${id}/resolve`, {
    method: "POST",
    body: JSON.stringify({
      decision: "approved",
      approver: "dashboard-user",
      reason,
    }),
  });
}

export async function rejectRequest(id: string, reason: string) {
  await gatewayFetch(`/approvals/${id}/resolve`, {
    method: "POST",
    body: JSON.stringify({
      decision: "rejected",
      approver: "dashboard-user",
      reason,
    }),
  });
}
