import { gatewayFetch } from "@/lib/api";
import { NextResponse } from "next/server";
import type { ApprovalRequest } from "@/lib/types";

export async function GET() {
  try {
    const approvals = await gatewayFetch<ApprovalRequest[]>("/approvals");
    return NextResponse.json(approvals);
  } catch {
    return NextResponse.json([], { status: 502 });
  }
}
