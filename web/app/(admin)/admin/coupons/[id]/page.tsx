"use client";

import { useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import { useSession } from "next-auth/react";
import Link from "next/link";
import { toast } from "sonner";

interface Coupon {
  id: string;
  customer_id: string;
  reward_type: string;
  qr_token: string;
  status: string;
  expires_at: string;
  created_at: string;
  updated_at: string;
}

export default function CouponDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { data: session }: any = useSession();
  const router = useRouter();
  const [coupon, setCoupon] = useState<Coupon | null>(null);
  const [loading, setLoading] = useState(true);
  const [redeeming, setRedeeming] = useState(false);
  const [showConfirm, setShowConfirm] = useState(false);

  useEffect(() => {
    async function load() {
      try {
        const res = await fetch(`/api/coupons?id=${id}`);
        if (res.ok) {
          setCoupon(await res.json());
        }
      } catch {}
      setLoading(false);
    }
    load();
  }, [id]);

  const handleRedeem = async () => {
    setRedeeming(true);
    try {
      const res = await fetch(`/api/coupons?id=${id}&action=redeem`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({}),
      });
      if (res.ok) {
        toast.success("Cupón canjeado manualmente");
        // Reload coupon data
        const r2 = await fetch(`/api/coupons?id=${id}`);
        if (r2.ok) setCoupon(await r2.json());
      } else {
        const data = await res.json().catch(() => ({}));
        toast.error(data?.error?.message || "Error al canjear cupón");
      }
    } catch {
      toast.error("Error de red");
    }
    setRedeeming(false);
    setShowConfirm(false);
  };

  const isActive = coupon?.status === "active" && new Date(coupon.expires_at) > new Date();
  const isExpired = coupon ? new Date(coupon.expires_at) <= new Date() && coupon.status === "active" : false;

  const statusLabel = (c: Coupon) => {
    if (c.status === "redeemed") return { text: "Canjeado", class: "bg-emerald-500/20 text-emerald-400" };
    if (isExpired) return { text: "Expirado", class: "bg-red-500/20 text-red-400" };
    return { text: "Pendiente", class: "bg-amber-500/20 text-amber-400" };
  };

  const typeLabel = (type: string) => {
    const map: Record<string, string> = { birthday: "Cumpleaños", manual: "Manual", tier_promo: "Promo Tier" };
    return map[type] || type;
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center p-12">
        <div className="animate-spin h-8 w-8 border-t-2 border-[var(--brand)] rounded-full" />
      </div>
    );
  }

  if (!coupon) {
    return (
      <div className="text-white text-center p-12">
        <p className="text-[var(--text-muted)]">Cupón no encontrado.</p>
        <Link href="/admin/coupons" className="text-[var(--brand)] mt-2 inline-block">← Volver a cupones</Link>
      </div>
    );
  }

  const status = statusLabel(coupon);

  return (
    <div className="text-white">
      <Link href="/admin/coupons" className="text-sm text-[var(--text-muted)] hover:text-[var(--brand)] transition-colors mb-4 inline-block">
        ← Volver a cupones
      </Link>

      <h1 className="text-2xl font-bold mb-6">Detalle del Cupón</h1>

      <div className="max-w-xl space-y-6">
        {/* Info card */}
        <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] p-6 space-y-4">
          <div className="flex items-center justify-between">
            <span className={`text-sm px-3 py-1 rounded-full font-medium ${status.class}`}>{status.text}</span>
            <span className="text-xs text-[var(--text-muted)] font-mono">{coupon.id.slice(0, 8)}...</span>
          </div>

          <div className="grid grid-cols-2 gap-4 text-sm">
            <div>
              <span className="text-[var(--text-muted)] block text-xs mb-0.5">Tipo</span>
              <span className="font-medium">{typeLabel(coupon.reward_type)}</span>
            </div>
            <div>
              <span className="text-[var(--text-muted)] block text-xs mb-0.5">Cliente</span>
              <Link
                href={`/admin/customers/${coupon.customer_id}`}
                className="font-medium text-[var(--brand)] hover:underline"
              >
                Ver perfil →
              </Link>
            </div>
            <div>
              <span className="text-[var(--text-muted)] block text-xs mb-0.5">Emitido</span>
              <span>{new Date(coupon.created_at).toLocaleString()}</span>
            </div>
            <div>
              <span className="text-[var(--text-muted)] block text-xs mb-0.5">Vence</span>
              <span>{new Date(coupon.expires_at).toLocaleString()}</span>
            </div>
            <div>
              <span className="text-[var(--text-muted)] block text-xs mb-0.5">Canjeado</span>
              <span>{coupon.status === "redeemed" ? new Date(coupon.updated_at).toLocaleString() : "—"}</span>
            </div>
          </div>
        </div>

        {/* QR Card */}
        <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] p-6 flex flex-col items-center">
          <p className="text-xs text-[var(--text-muted)] mb-3">Código QR del cupón</p>
          <div className="bg-white p-4 rounded-lg">
            <img
              src={`https://api.qrserver.com/v1/create-qr-code/?size=200x200&data=${encodeURIComponent(coupon.qr_token)}`}
              alt="QR Code"
              className="w-[200px] h-[200px]"
            />
          </div>
          <p className="text-xs text-[var(--text-muted)] mt-3 font-mono break-all text-center">{coupon.qr_token}</p>
        </div>

        {/* Manual redeem */}
        {isActive && !showConfirm && (
          <button
            onClick={() => setShowConfirm(true)}
            className="w-full bg-amber-500/20 text-amber-400 border border-amber-500/30 rounded-xl p-3 font-medium hover:bg-amber-500/30 transition-colors text-sm"
          >
            Marcar como canjeado manualmente
          </button>
        )}

        {showConfirm && (
          <div className="bg-amber-500/10 border border-amber-500/30 rounded-xl p-4 space-y-3">
            <p className="text-sm text-amber-200">¿Confirmar canje manual? Usá esto solo si el scanner QR no funciona.</p>
            <div className="flex gap-2">
              <button
                onClick={handleRedeem}
                disabled={redeeming}
                className="flex-1 bg-amber-500 text-black font-semibold py-2 rounded-lg hover:bg-amber-400 transition-colors disabled:opacity-50 text-sm"
              >
                {redeeming ? "Canjeando..." : "Confirmar Canje"}
              </button>
              <button
                onClick={() => setShowConfirm(false)}
                className="flex-1 bg-[var(--paper)] text-[var(--text-muted)] py-2 rounded-lg hover:bg-[var(--paper-hover)] transition-colors text-sm"
              >
                Cancelar
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
