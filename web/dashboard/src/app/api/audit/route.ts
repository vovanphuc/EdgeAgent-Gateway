import { gatewayFetch } from "@/lib/api";
import { NextResponse } from "next/server";
import type { ExecutionRecord } from "@/lib/types";
import { type NextRequest } from "next/server";

export async function GET(request: NextRequest) {
  const limit = request.nextUrl.searchParams.get("limit") || "50";
  try {
    const records = await gatewayFetch<ExecutionRecord[]>(
      `/audit?limit=${limit}`
    );
    return NextResponse.json(records);
  } catch {
    return NextResponse.json([], { status: 502 });
  }
}
