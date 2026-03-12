"use client";
import useSWR from "swr";
import type { GatewayHealth } from "@/lib/types";
import { fetcher } from "@/lib/api";
import { POLL_HEALTH } from "@/lib/constants";

export function useGatewayStatus() {
  return useSWR<GatewayHealth>("/api/health", fetcher, {
    refreshInterval: POLL_HEALTH,
  });
}
