import { getServerSession } from "next-auth";
import { NextRequest, NextResponse } from "next/server";
import { authOptions } from "@/lib/auth";

const BACKEND = process.env.INTERNAL_API_URL || process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

export async function GET(req: NextRequest) {
  const session: any = await getServerSession(authOptions);
  if (!session) return NextResponse.json({ error: "Unauthorized" }, { status: 401 });

  const { searchParams } = new URL(req.url);
  const id = searchParams.get("id");

  let url: string;
  if (id) {
    url = `${BACKEND}/v1/admin/coupons/${id}`;
  } else {
    const params = new URLSearchParams();
    const status = searchParams.get("status");
    const customerId = searchParams.get("customer_id");
    if (status) params.set("status", status);
    if (customerId) params.set("customer_id", customerId);
    url = `${BACKEND}/v1/admin/coupons?${params.toString()}`;
  }

  const res = await fetch(url, {
    headers: { Authorization: `Bearer ${session.accessToken}` },
    cache: "no-store",
  });
  const data = await res.json();
  return NextResponse.json(data ?? [], { status: res.status });
}

export async function POST(req: NextRequest) {
  const session: any = await getServerSession(authOptions);
  if (!session) return NextResponse.json({ error: "Unauthorized" }, { status: 401 });

  const { searchParams } = new URL(req.url);
  const id = searchParams.get("id");
  const action = searchParams.get("action");
  const body = await req.json();

  let url: string;
  if (id && action === "redeem") {
    url = `${BACKEND}/v1/admin/coupons/${id}/redeem`;
  } else if (action === "validate") {
    url = `${BACKEND}/v1/admin/coupons/validate`;
  } else {
    url = `${BACKEND}/v1/admin/coupons`;
  }

  const res = await fetch(url, {
    method: "POST",
    headers: {
      Authorization: `Bearer ${session.accessToken}`,
      "Content-Type": "application/json",
    },
    body: JSON.stringify(body),
  });
  const data = await res.json();
  return NextResponse.json(data, { status: res.status });
}
