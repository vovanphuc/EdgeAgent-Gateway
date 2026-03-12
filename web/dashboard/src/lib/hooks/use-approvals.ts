"use client";
import useSWR from "swr";
import type { ApprovalRequest } from "@/lib/types";
import { fetcher } from "@/lib/api";
import { POLL_APPROVALS } from "@/lib/constants";

export function useApprovals() {
  return useSWR<ApprovalRequest[]>("/api/approvals", fetcher, {
    refreshInterval: POLL_APPROVALS,
    revalidateOnFocus: true,
  });
}
