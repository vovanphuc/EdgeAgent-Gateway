import { gatewayFetch } from "@/lib/api";
import { NextResponse } from "next/server";
import type { Device } from "@/lib/types";

export async function GET() {
  try {
    const devices = await gatewayFetch<Device[]>("/devices");
    return NextResponse.json(devices);
  } catch {
    return NextResponse.json([], { status: 502 });
  }
}
