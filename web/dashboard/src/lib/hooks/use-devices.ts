"use client";
import useSWR from "swr";
import type { Device } from "@/lib/types";
import { fetcher } from "@/lib/api";
import { POLL_DEVICES } from "@/lib/constants";

export function useDevices() {
  return useSWR<Device[]>("/api/devices", fetcher, {
    refreshInterval: POLL_DEVICES,
    revalidateOnFocus: true,
  });
}

export function useDevice(id: string) {
  return useSWR<Device>(`/api/devices/${id}`, fetcher, {
    refreshInterval: POLL_DEVICES,
  });
}
