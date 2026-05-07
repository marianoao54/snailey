"use client";

import { useEffect, useState, useCallback } from "react";
import { useSession } from "next-auth/react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import CustomerCombobox from "@/components/admin/customer-combobox";

interface CouponRow {
  id: string;
  customer_id: string;
  reward_type: string;
  qr_token: string;
  status: string;
  expires_at: string;
  created_at: string;
  updated_at: string;
  customer_first_name: string;
  customer_last_name: string | null;
  customer_phone: string;
}

const STATUS_BADGES: Record<string, { label: string; className: string }> = {
  active: { label: "Pendiente", className: "bg-amber-500/20 text-amber-400" },
  redeemed: { label: "Canjeado", className: "bg-emerald-500/20 text-emerald-400" },
  expired: { label: "Expirado", className: "bg-red-500/20 text-red-400" },
};

const TYPE_BADGES: Record<string, { label: string; className: string }> = {
  birthday: { label: "Cumpleaños", className: "bg-pink-500/20 text-pink-400" },
  manual: { label: "Manual", className: "bg-blue-500/20 text-blue-400" },
  tier_promo: { label: "Promo Tier", className: "bg-purple-500/20 text-purple-400" },
};

export default function CouponsPage() {
  const { data: session }: any = useSession();
  const router = useRouter();
  const [coupons, setCoupons] = useState<CouponRow[]>([]);
  const [loading, setLoading] = useState(true);
  const [statusFilter, setStatusFilter] = useState("");
  const [customerFilter, setCustomerFilter] = useState("");

  const fetchCoupons = useCallback(async () => {
    setLoading(true);
    const params = new URLSearchParams();
    if (statusFilter) params.set("status", statusFilter);
    if (customerFilter) params.set("customer_id", customerFilter);
    try {
      const res = await fetch(`/api/coupons?${params.toString()}`);
      if (res.ok) {
        const data = await res.json();
        setCoupons(data ?? []);
      }
    } catch {}
    setLoading(false);
  }, [statusFilter, customerFilter]);

  useEffect(() => {
    fetchCoupons();
  }, [fetchCoupons]);

  const displayName = (c: CouponRow) => {
    return [c.customer_first_name, c.customer_last_name].filter(Boolean).join(" ") || "Sin nombre";
  };

  const statusBadge = (status: string) => {
    const badge = STATUS_BADGES[status] || { label: status, className: "bg-gray-500/20 text-gray-400" };
    return <span className={`text-xs px-2 py-1 rounded-full font-medium ${badge.className}`}>{badge.label}</span>;
  };

  const typeBadge = (type: string) => {
    const badge = TYPE_BADGES[type] || { label: type, className: "bg-gray-500/20 text-gray-400" };
    return <span className={`text-xs px-2 py-1 rounded-full font-medium ${badge.className}`}>{badge.label}</span>;
  };

  return (
    <div className="text-white">
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-2xl font-bold">Cupones</h1>
      </div>

      {/* Filters */}
      <div className="flex flex-wrap gap-4 mb-4">
        <div className="w-48">
          <label className="block text-xs text-[var(--text-muted)] mb-1 font-medium">Estado</label>
          <select
            className="w-full bg-[var(--background)] border border-[var(--border)] rounded-lg p-2 text-sm focus:outline-none focus:border-[var(--brand)]"
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
          >
            <option value="">Todos</option>
            <option value="active">Pendientes</option>
            <option value="redeemed">Canjeados</option>
            <option value="expired">Expirados</option>
          </select>
        </div>
        <div className="w-72">
          <label className="block text-xs text-[var(--text-muted)] mb-1 font-medium">Cliente</label>
          <CustomerCombobox
            onSelect={(id) => setCustomerFilter(id)}
            selectedId={customerFilter}
          />
        </div>
      </div>

      <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] overflow-hidden">
        <table className="w-full text-left">
          <thead className="bg-black/30 text-[var(--text-muted)]">
            <tr>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Cliente</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Tipo</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Estado</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Emitido</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Vence</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr>
                <td colSpan={5} className="p-8 text-center text-[var(--text-muted)]">
                  <div className="animate-spin h-6 w-6 border-t-2 border-[var(--brand)] rounded-full mx-auto" />
                </td>
              </tr>
            ) : coupons.length === 0 ? (
              <tr>
                <td colSpan={5} className="p-8 text-center text-[var(--text-muted)]">
                  No hay cupones que coincidan con los filtros.
                </td>
              </tr>
            ) : (
              coupons.map((c) => (
                <tr
                  key={c.id}
                  className="border-t border-[var(--border)] hover:bg-[var(--paper-hover)] transition-colors cursor-pointer"
                  onClick={() => router.push(`/admin/coupons/${c.id}`)}
                >
                  <td className="p-4">
                    <div className="font-medium text-sm group-hover:text-[var(--brand)]">{displayName(c)}</div>
                    <div className="text-xs text-[var(--text-muted)]">{c.customer_phone}</div>
                  </td>
                  <td className="p-4">{typeBadge(c.reward_type)}</td>
                  <td className="p-4">{statusBadge(c.status)}</td>
                  <td className="p-4 text-sm text-[var(--text-muted)]">
                    {new Date(c.created_at).toLocaleDateString()}
                  </td>
                  <td className="p-4 text-sm text-[var(--text-muted)]">
                    {new Date(c.expires_at).toLocaleDateString()}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
