import { gatewayFetch } from "@/lib/api";
import { NextResponse } from "next/server";
import type { GatewayHealth } from "@/lib/types";

export async function GET() {
  try {
    const health = await gatewayFetch<GatewayHealth>("/health");
    return NextResponse.json(health);
  } catch {
    return NextResponse.json(
      { status: "unhealthy", uptime_seconds: 0, device_count: 0, adapter_count: 0 },
      { status: 502 }
    );
  }
}
