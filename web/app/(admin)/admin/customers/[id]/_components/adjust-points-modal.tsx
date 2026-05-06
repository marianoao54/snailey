"use client";

import { useState } from "react";
import { useSession } from "next-auth/react";
import { X, Loader2 } from "lucide-react";

export function AdjustPointsModal({ customerId, currentPoints, onClose, onSuccess }: {
  customerId: string; currentPoints: number; onClose: () => void; onSuccess: (updated: any) => void;
}) {
  const { data: session } = useSession();
  const token = (session as any)?.accessToken;
  const [delta, setDelta] = useState("");
  const [reason, setReason] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const d = parseInt(delta);
    if (isNaN(d) || d === 0) { setError("Ingresá un número distinto de 0"); return; }
    if (d < -1000000 || d > 1000000) { setError("El valor debe estar entre -1.000.000 y +1.000.000"); return; }
    if (!reason.trim()) { setError("La razón es obligatoria"); return; }
    if (!token) return;

    setSubmitting(true);
    try {
      const res = await fetch(`/api/customers?id=${customerId}&action=adjust-points`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ delta: d, reason: reason.trim() }),
      });
      if (!res.ok) throw new Error();
      onSuccess(await res.json());
    } catch { setError("Error al ajustar puntos"); }
    finally { setSubmitting(false); }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60" onClick={onClose}>
      <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] p-6 w-full max-w-md mx-4 shadow-2xl" onClick={(e) => e.stopPropagation()}>
        <div className="flex justify-between items-center mb-4">
          <h3 className="text-lg font-bold">Ajustar Puntos</h3>
          <button onClick={onClose} className="p-1 rounded hover:bg-[var(--paper-hover)] transition-colors"><X size={18} /></button>
        </div>
        <p className="text-sm text-[var(--text-muted)] mb-4">Saldo actual: <span className="font-bold text-[var(--brand)]">{currentPoints.toLocaleString("es-AR")} pts</span></p>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-medium mb-1.5">Cantidad (positivo o negativo)</label>
            <input type="number" value={delta} onChange={(e) => { setDelta(e.target.value); setError(""); }}
              placeholder="Ej: 1000 o -500"
              className="w-full px-3 py-2.5 bg-[var(--background)] border border-[var(--border)] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[var(--brand)]/30 focus:border-[var(--brand)]" />
          </div>
          <div>
            <label className="block text-sm font-medium mb-1.5">Razón <span className="text-[var(--danger)]">*</span></label>
            <textarea value={reason} onChange={(e) => { setReason(e.target.value); setError(""); }}
              placeholder="Motivo del ajuste..."
              className="w-full px-3 py-2.5 bg-[var(--background)] border border-[var(--border)] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[var(--brand)]/30 focus:border-[var(--brand)] resize-none h-20" />
          </div>
          {error && <p className="text-xs text-[var(--danger)]">{error}</p>}
          <div className="flex gap-3 pt-2">
            <button type="submit" disabled={submitting}
              className="flex-1 inline-flex items-center justify-center gap-2 bg-[var(--brand)] text-black px-4 py-2.5 rounded-lg font-semibold text-sm hover:bg-[var(--brand-light)] transition-colors disabled:opacity-50">
              {submitting ? <Loader2 size={14} className="animate-spin" /> : null} Confirmar
            </button>
            <button type="button" onClick={onClose} className="px-4 py-2.5 rounded-lg text-sm border border-[var(--border)] text-[var(--text-muted)] hover:bg-[var(--paper-hover)] transition-colors">Cancelar</button>
          </div>
        </form>
      </div>
    </div>
  );
}
