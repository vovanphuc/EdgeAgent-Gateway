"use client";
import useSWR from "swr";
import type { ExecutionRecord } from "@/lib/types";
import { fetcher } from "@/lib/api";
import { POLL_AUDIT } from "@/lib/constants";

export function useAudit(limit = 50) {
  return useSWR<ExecutionRecord[]>(
    `/api/audit?limit=${limit}`,
    fetcher,
    { refreshInterval: POLL_AUDIT }
  );
}
