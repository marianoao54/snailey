import { getServerSession } from "next-auth";
import { NextRequest, NextResponse } from "next/server";
import { authOptions } from "@/lib/auth";

const BACKEND = process.env.INTERNAL_API_URL || process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

// Proxy all customer API calls through Next.js to avoid CORS issues
export async function GET(req: NextRequest) {
  const session: any = await getServerSession(authOptions);
  if (!session) return NextResponse.json({ error: "Unauthorized" }, { status: 401 });

  const { searchParams } = new URL(req.url);
  const id = searchParams.get("id");
  const sub = searchParams.get("sub"); // transactions, checkins, coupons

  let url = `${BACKEND}/v1/admin/customers`;
  if (id && sub) {
    url = `${BACKEND}/v1/admin/customers/${id}/${sub}`;
  } else if (id) {
    url = `${BACKEND}/v1/admin/customers/${id}`;
  } else {
    // list with search/filter
    const search = searchParams.get("search");
    const tierFilter = searchParams.get("tier_id");
    const params = new URLSearchParams();
    if (search) params.set("search", search);
    if (tierFilter) params.set("tier_id", tierFilter);
    url = `${BACKEND}/v1/admin/customers?${params.toString()}`;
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
  const action = searchParams.get("action"); // adjust-points
  const body = await req.json();

  let url = `${BACKEND}/v1/admin/customers`;
  if (id && action === "adjust-points") {
    url = `${BACKEND}/v1/admin/customers/${id}/adjust-points`;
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

export async function PATCH(req: NextRequest) {
  const session: any = await getServerSession(authOptions);
  if (!session) return NextResponse.json({ error: "Unauthorized" }, { status: 401 });

  const { searchParams } = new URL(req.url);
  const id = searchParams.get("id");
  if (!id) return NextResponse.json({ error: "ID required" }, { status: 400 });

  const body = await req.json();
  const res = await fetch(`${BACKEND}/v1/admin/customers/${id}`, {
    method: "PATCH",
    headers: {
      Authorization: `Bearer ${session.accessToken}`,
      "Content-Type": "application/json",
    },
    body: JSON.stringify(body),
  });

  const data = await res.json();
  return NextResponse.json(data, { status: res.status });
}
