"use client";

import { useState } from "react";
import { useSession } from "next-auth/react";
import { formatDistanceToNow, format } from "date-fns";
import { es } from "date-fns/locale";
import { toast } from "sonner";
import { Save, Loader2, Plus, Award, CreditCard, MapPin, Gift } from "lucide-react";
import { unwrap, unwrapUUID } from "@/lib/api/customers";
import { AdjustPointsModal } from "./adjust-points-modal";

interface CustomerProfileProps {
  customer: any;
  tiers: any[];
}

function TabButton({ active, onClick, icon: Icon, label }: any) {
  return (
    <button onClick={onClick} className={`inline-flex items-center gap-2 px-4 py-2.5 text-sm font-medium border-b-2 transition-colors ${active ? "border-[var(--brand)] text-[var(--brand)]" : "border-transparent text-[var(--text-muted)] hover:text-[var(--foreground)]"}`}>
      <Icon size={16} />{label}
    </button>
  );
}

export function CustomerProfile({ customer: initial, tiers }: CustomerProfileProps) {
  const { data: session } = useSession();
  const token = (session as any)?.accessToken;
  const [tab, setTab] = useState("datos");
  const [customer, setCustomer] = useState(initial);
  const [form, setForm] = useState({
    first_name: initial.first_name || "",
    last_name: unwrap(initial.last_name) || "",
    email: unwrap(initial.email) || "",
    birthday: unwrap(initial.birthday)?.split("T")[0] || "",
  });
  const [dirty, setDirty] = useState(false);
  const [saving, setSaving] = useState(false);
  const [showAdjust, setShowAdjust] = useState(false);
  const [transactions, setTransactions] = useState<any[] | null>(null);
  const [checkins, setCheckins] = useState<any[] | null>(null);
  const [coupons, setCoupons] = useState<any[] | null>(null);
  const [tabLoading, setTabLoading] = useState(false);

  const hdrs = { "Content-Type": "application/json" };

  const tierName = (() => {
    const id = unwrapUUID(customer.tier_id);
    if (!id) return null;
    return tiers.find((t: any) => t.id === id)?.name || null;
  })();

  const updateField = (field: string, value: string) => {
    setForm((f) => ({ ...f, [field]: value }));
    setDirty(true);
  };

  const handleSave = async () => {
    if (!token) return;
    setSaving(true);
    try {
      const res = await fetch(`/api/customers?id=${customer.id}`, {
        method: "PATCH", headers: hdrs,
        body: JSON.stringify({ first_name: form.first_name, last_name: form.last_name, email: form.email, birthday: form.birthday || undefined }),
      });
      if (!res.ok) throw new Error();
      const updated = await res.json();
      setCustomer(updated);
      setDirty(false);
      toast.success("Cambios guardados");
    } catch { toast.error("Error al guardar"); }
    finally { setSaving(false); }
  };

  const loadTab = async (t: string) => {
    setTab(t);
    if (!token) return;
    if (t === "transactions" && !transactions) {
      setTabLoading(true);
      try {
        const res = await fetch(`/api/customers?id=${customer.id}&sub=transactions`);
        setTransactions((await res.json()) ?? []);
      } catch { setTransactions([]); }
      setTabLoading(false);
    }
    if (t === "checkins" && !checkins) {
      setTabLoading(true);
      try {
        const res = await fetch(`/api/customers?id=${customer.id}&sub=checkins`);
        setCheckins((await res.json()) ?? []);
      } catch { setCheckins([]); }
      setTabLoading(false);
    }
    if (t === "coupons" && !coupons) {
      setTabLoading(true);
      try {
        const res = await fetch(`/api/customers?id=${customer.id}&sub=coupons`);
        setCoupons((await res.json()) ?? []);
      } catch { setCoupons([]); }
      setTabLoading(false);
    }
  };

  const handlePointsAdjusted = (updated: any) => {
    setCustomer(updated);
    setShowAdjust(false);
    toast.success("Puntos ajustados correctamente");
  };

  const handleIssueCoupon = async () => {
    if (!token) return;
    try {
      const res = await fetch(`/api/coupons`, {
        method: "POST", headers: hdrs,
        body: JSON.stringify({ customer_id: customer.id, reward_type: "manual", days_valid: 30 }),
      });
      if (!res.ok) throw new Error();
      toast.success("Cupón emitido exitosamente");
      setCoupons(null);
      loadTab("coupons");
    } catch { toast.error("Error al emitir cupón"); }
  };

  const fmtDate = (d: string) => { try { return format(new Date(d), "dd/MM/yyyy HH:mm", { locale: es }); } catch { return d; } };
  const fmtMoney = (cents: number) => `$${(cents / 100).toLocaleString("es-AR", { minimumFractionDigits: 2 })}`;

  return (
    <div>
      {/* Header */}
      <div className="flex items-center gap-4 mb-6">
        <div className="w-14 h-14 rounded-full bg-[var(--brand)]/20 flex items-center justify-center flex-shrink-0">
          <span className="text-lg font-bold text-[var(--brand)]">
            {customer.first_name?.[0]?.toUpperCase()}{unwrap(customer.last_name)?.[0]?.toUpperCase() || ""}
          </span>
        </div>
        <div>
          <h1 className="text-2xl font-bold">{customer.first_name} {unwrap(customer.last_name) || ""}</h1>
          <div className="flex items-center gap-2 mt-1">
            <span className="text-sm text-[var(--text-muted)]">{customer.phone}</span>
            {tierName && <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-[var(--brand)]/15 text-[var(--brand)]">{tierName}</span>}
          </div>
        </div>
      </div>

      {/* Tabs */}
      <div className="border-b border-[var(--border)] mb-6 flex gap-0 overflow-x-auto">
        <TabButton active={tab === "datos"} onClick={() => setTab("datos")} icon={Award} label="Datos" />
        <TabButton active={tab === "transactions"} onClick={() => loadTab("transactions")} icon={CreditCard} label="Transacciones" />
        <TabButton active={tab === "checkins"} onClick={() => loadTab("checkins")} icon={MapPin} label="Check-ins" />
        <TabButton active={tab === "coupons"} onClick={() => loadTab("coupons")} icon={Gift} label="Cupones" />
      </div>

      {/* Tab: Datos */}
      {tab === "datos" && (
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] p-6 space-y-4">
            <h3 className="font-semibold text-sm uppercase tracking-wider text-[var(--text-muted)] mb-3">Datos personales</h3>
            {[
              { label: "Nombre", field: "first_name", required: true },
              { label: "Apellido", field: "last_name" },
              { label: "Email", field: "email", type: "email" },
              { label: "Fecha de nacimiento", field: "birthday", type: "date" },
            ].map(({ label, field, type, required }) => (
              <div key={field}>
                <label className="block text-xs text-[var(--text-muted)] mb-1">{label}{required && " *"}</label>
                <input type={type || "text"} value={(form as any)[field]} onChange={(e) => updateField(field, e.target.value)}
                  className="w-full px-3 py-2 bg-[var(--background)] border border-[var(--border)] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[var(--brand)]/30 focus:border-[var(--brand)] transition-all" />
              </div>
            ))}
            <div>
              <label className="block text-xs text-[var(--text-muted)] mb-1">Teléfono (no editable)</label>
              <input type="text" value={customer.phone} readOnly className="w-full px-3 py-2 bg-[var(--background)]/50 border border-[var(--border)] rounded-lg text-sm text-[var(--text-muted)] cursor-not-allowed" />
            </div>
            <button onClick={handleSave} disabled={!dirty || saving}
              className="inline-flex items-center gap-2 bg-[var(--brand)] text-black px-5 py-2 rounded-lg font-semibold text-sm hover:bg-[var(--brand-light)] transition-colors disabled:opacity-40 mt-2">
              {saving ? <Loader2 size={14} className="animate-spin" /> : <Save size={14} />} Guardar cambios
            </button>
          </div>

          <div className="space-y-6">
            <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] p-6">
              <h3 className="font-semibold text-sm uppercase tracking-wider text-[var(--text-muted)] mb-4">Estadísticas</h3>
              <div className="grid grid-cols-2 gap-4">
                {[
                  { label: "Puntos actuales", value: customer.current_points?.toLocaleString("es-AR"), accent: true },
                  { label: "Puntos lifetime", value: customer.lifetime_points?.toLocaleString("es-AR") },
                  { label: "Visitas totales", value: customer.visit_count },
                  { label: "Última visita", value: unwrap(customer.last_visit_at) ? formatDistanceToNow(new Date(unwrap(customer.last_visit_at)!), { addSuffix: true, locale: es }) : "—" },
                  { label: "Cliente desde", value: fmtDate(customer.created_at) },
                ].map(({ label, value, accent }) => (
                  <div key={label} className="py-2">
                    <p className="text-xs text-[var(--text-muted)]">{label}</p>
                    <p className={`text-lg font-bold ${accent ? "text-[var(--brand)]" : ""}`}>{value}</p>
                  </div>
                ))}
              </div>
            </div>
            <button onClick={() => setShowAdjust(true)}
              className="w-full inline-flex items-center justify-center gap-2 px-5 py-2.5 rounded-lg font-semibold text-sm border-2 border-[var(--brand)] text-[var(--brand)] hover:bg-[var(--brand)]/10 transition-colors">
              <Award size={16} /> Ajustar puntos manualmente
            </button>
          </div>
        </div>
      )}

      {/* Tab: Transactions */}
      {tab === "transactions" && (
        <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] overflow-hidden">
          {tabLoading ? <div className="p-8 text-center"><Loader2 size={24} className="animate-spin text-[var(--brand)] mx-auto" /></div> :
           transactions && transactions.length > 0 ? (
            <table className="w-full text-left">
              <thead className="bg-black/30 text-[var(--text-muted)]"><tr>
                <th className="p-4 text-xs font-semibold uppercase tracking-wider">Fecha</th>
                <th className="p-4 text-xs font-semibold uppercase tracking-wider">Monto</th>
                <th className="p-4 text-xs font-semibold uppercase tracking-wider">Puntos</th>
                <th className="p-4 text-xs font-semibold uppercase tracking-wider">Origen</th>
                <th className="p-4 text-xs font-semibold uppercase tracking-wider hidden md:table-cell">Notas</th>
              </tr></thead>
              <tbody>{transactions.map((t: any) => (
                <tr key={t.id} className="border-t border-[var(--border)] hover:bg-[var(--paper-hover)] transition-colors">
                  <td className="p-4 text-sm">{fmtDate(t.created_at)}</td>
                  <td className="p-4 text-sm font-medium">{fmtMoney(t.amount_cents)}</td>
                  <td className="p-4 text-sm text-[var(--success)]">+{t.points_earned}</td>
                  <td className="p-4"><span className="px-2 py-0.5 rounded text-xs font-medium bg-[var(--brand)]/15 text-[var(--brand)]">{t.source}</span></td>
                  <td className="p-4 text-sm text-[var(--text-muted)] hidden md:table-cell">{unwrap(t.notes) || "—"}</td>
                </tr>
              ))}</tbody>
            </table>
          ) : <div className="p-12 text-center"><CreditCard size={40} className="mx-auto text-[var(--text-muted)] mb-3 opacity-50" /><p className="text-[var(--text-muted)] text-sm">Este cliente aún no tiene transacciones registradas</p></div>}
        </div>
      )}

      {/* Tab: Checkins */}
      {tab === "checkins" && (
        <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] overflow-hidden">
          {tabLoading ? <div className="p-8 text-center"><Loader2 size={24} className="animate-spin text-[var(--brand)] mx-auto" /></div> :
           checkins && checkins.length > 0 ? (
            <table className="w-full text-left">
              <thead className="bg-black/30 text-[var(--text-muted)]"><tr>
                <th className="p-4 text-xs font-semibold uppercase tracking-wider">Fecha y hora</th>
                <th className="p-4 text-xs font-semibold uppercase tracking-wider">Mesa</th>
                <th className="p-4 text-xs font-semibold uppercase tracking-wider">Hace cuánto</th>
              </tr></thead>
              <tbody>{checkins.map((c: any) => (
                <tr key={c.id} className="border-t border-[var(--border)] hover:bg-[var(--paper-hover)] transition-colors">
                  <td className="p-4 text-sm">{fmtDate(c.created_at)}</td>
                  <td className="p-4 font-medium">{c.table_name || "—"}</td>
                  <td className="p-4 text-sm text-[var(--text-muted)]">{formatDistanceToNow(new Date(c.created_at), { addSuffix: true, locale: es })}</td>
                </tr>
              ))}</tbody>
            </table>
          ) : <div className="p-12 text-center"><MapPin size={40} className="mx-auto text-[var(--text-muted)] mb-3 opacity-50" /><p className="text-[var(--text-muted)] text-sm">Este cliente aún no hizo check-in en ninguna mesa</p></div>}
        </div>
      )}

      {/* Tab: Coupons */}
      {tab === "coupons" && (
        <div>
          <div className="flex justify-end mb-4">
            <button onClick={handleIssueCoupon}
              className="inline-flex items-center gap-2 bg-[var(--brand)] text-black px-4 py-2 rounded-lg font-semibold text-sm hover:bg-[var(--brand-light)] transition-colors">
              <Plus size={16} /> Emitir cupón manual
            </button>
          </div>
          <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] overflow-hidden">
            {tabLoading ? <div className="p-8 text-center"><Loader2 size={24} className="animate-spin text-[var(--brand)] mx-auto" /></div> :
             coupons && coupons.length > 0 ? (
              <table className="w-full text-left">
                <thead className="bg-black/30 text-[var(--text-muted)]"><tr>
                  <th className="p-4 text-xs font-semibold uppercase tracking-wider">Tipo</th>
                  <th className="p-4 text-xs font-semibold uppercase tracking-wider">Estado</th>
                  <th className="p-4 text-xs font-semibold uppercase tracking-wider">Creado</th>
                  <th className="p-4 text-xs font-semibold uppercase tracking-wider">Vence</th>
                </tr></thead>
                <tbody>{coupons.map((c: any) => {
                  const statusColors: Record<string, string> = { active: "bg-green-500/15 text-green-400", redeemed: "bg-blue-500/15 text-blue-400", expired: "bg-red-500/15 text-red-400" };
                  const statusLabels: Record<string, string> = { active: "Activo", redeemed: "Redimido", expired: "Vencido" };
                  return (
                    <tr key={c.id} className="border-t border-[var(--border)] hover:bg-[var(--paper-hover)] transition-colors">
                      <td className="p-4"><span className="px-2 py-0.5 rounded text-xs font-medium bg-[var(--brand)]/15 text-[var(--brand)]">{c.reward_type}</span></td>
                      <td className="p-4"><span className={`px-2 py-0.5 rounded text-xs font-medium ${statusColors[c.status] || ""}`}>{statusLabels[c.status] || c.status}</span></td>
                      <td className="p-4 text-sm">{fmtDate(c.created_at)}</td>
                      <td className="p-4 text-sm text-[var(--text-muted)]">{fmtDate(c.expires_at)}</td>
                    </tr>
                  );
                })}</tbody>
              </table>
            ) : <div className="p-12 text-center"><Gift size={40} className="mx-auto text-[var(--text-muted)] mb-3 opacity-50" /><p className="text-[var(--text-muted)] text-sm">Este cliente no tiene cupones</p></div>}
          </div>
        </div>
      )}

      {showAdjust && <AdjustPointsModal customerId={customer.id} currentPoints={customer.current_points} onClose={() => setShowAdjust(false)} onSuccess={handlePointsAdjusted} />}
    </div>
  );
}
