// Customers API client — follows events/transactions inline pattern but centralized
// because customers has 9 API functions

const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

function getApiUrl() {
  // Server-side: use INTERNAL_API_URL for Docker networking
  if (typeof window === "undefined") {
    return process.env.INTERNAL_API_URL || process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
  }
  return API_URL;
}

// Go sql.NullString / sql.NullTime comes as {"String":"...", "Valid": true}
// This helper extracts the value or returns null
export function unwrap(field: any): string | null {
  if (!field) return null;
  if (typeof field === "string") return field || null;
  if (field.Valid) return field.String || field.Time || null;
  return null;
}

export function unwrapUUID(field: any): string | null {
  if (!field) return null;
  if (typeof field === "string") return field;
  if (field.Valid) return field.UUID || null;
  return null;
}

function headers(token: string) {
  return {
    Authorization: `Bearer ${token}`,
    "Content-Type": "application/json",
  };
}

// --- LIST ---
export async function getCustomers(
  token: string,
  search = "",
  tierFilter = ""
) {
  const url = getApiUrl();
  const params = new URLSearchParams();
  if (search) params.set("search", search);
  if (tierFilter) params.set("tier_id", tierFilter);
  const res = await fetch(`${url}/v1/admin/customers?${params.toString()}`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!res.ok) throw new Error("Failed to fetch customers");
  const data = await res.json();
  return data ?? [];
}

// --- GET ---
export async function getCustomer(token: string, id: string) {
  const url = getApiUrl();
  const res = await fetch(`${url}/v1/admin/customers/${id}`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!res.ok) throw new Error("Customer not found");
  return res.json();
}

// --- CREATE ---
export async function createCustomer(
  token: string,
  payload: {
    phone: string;
    first_name: string;
    last_name?: string;
    email?: string;
    birthday?: string;
  }
) {
  const url = getApiUrl();
  const res = await fetch(`${url}/v1/admin/customers`, {
    method: "POST",
    headers: headers(token),
    body: JSON.stringify(payload),
  });
  if (res.status === 409) {
    throw new Error("DUPLICATE_PHONE");
  }
  if (!res.ok) throw new Error("Failed to create customer");
  return res.json();
}

// --- UPDATE ---
export async function updateCustomer(
  token: string,
  id: string,
  payload: {
    first_name?: string;
    last_name?: string;
    email?: string;
    birthday?: string;
  }
) {
  const url = getApiUrl();
  const res = await fetch(`${url}/v1/admin/customers/${id}`, {
    method: "PATCH",
    headers: headers(token),
    body: JSON.stringify(payload),
  });
  if (!res.ok) throw new Error("Failed to update customer");
  return res.json();
}

// --- ADJUST POINTS ---
export async function adjustPoints(
  token: string,
  id: string,
  delta: number,
  reason: string
) {
  const url = getApiUrl();
  const res = await fetch(`${url}/v1/admin/customers/${id}/adjust-points`, {
    method: "POST",
    headers: headers(token),
    body: JSON.stringify({ delta, reason }),
  });
  if (!res.ok) throw new Error("Failed to adjust points");
  return res.json();
}

// --- RELATIONAL ---
export async function getCustomerTransactions(token: string, id: string) {
  const url = getApiUrl();
  const res = await fetch(`${url}/v1/admin/customers/${id}/transactions`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!res.ok) return [];
  const data = await res.json();
  return data ?? [];
}

export async function getCustomerCheckins(token: string, id: string) {
  const url = getApiUrl();
  const res = await fetch(`${url}/v1/admin/customers/${id}/checkins`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!res.ok) return [];
  const data = await res.json();
  return data ?? [];
}

export async function getCustomerCoupons(token: string, id: string) {
  const url = getApiUrl();
  const res = await fetch(`${url}/v1/admin/customers/${id}/coupons`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!res.ok) return [];
  const data = await res.json();
  return data ?? [];
}

export async function issueManualCoupon(
  token: string,
  customerId: string,
  rewardType: string,
  daysValid: number
) {
  const url = getApiUrl();
  const res = await fetch(`${url}/v1/admin/coupons`, {
    method: "POST",
    headers: headers(token),
    body: JSON.stringify({
      customer_id: customerId,
      reward_type: rewardType,
      days_valid: daysValid,
    }),
  });
  if (!res.ok) throw new Error("Failed to issue coupon");
  return res.json();
}
