"use client";

import { useSession } from "next-auth/react";
import { useRouter } from "next/navigation";
import { useState } from "react";

export default function NewTransactionPage() {
  const { data: session }: any = useSession();
  const router = useRouter();

  const [customerId, setCustomerId] = useState("");
  const [amount, setAmount] = useState("");
  const [notes, setNotes] = useState("");

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    await fetch(`${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/v1/admin/transactions`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${session?.accessToken}`,
      },
      body: JSON.stringify({
        customer_id: customerId,
        amount_cents: Number(amount) * 100,
        source: "manual",
        reference_external_id: "",
        notes: notes,
      }),
    });
    router.push("/admin/transactions");
    router.refresh();
  };

  const inputClass = "w-full bg-[var(--background)] border border-[var(--border)] rounded-lg p-2.5 text-sm focus:outline-none focus:border-[var(--brand)] focus:ring-1 focus:ring-[var(--brand)] transition-colors";

  return (
    <div className="text-white">
      <h1 className="text-2xl font-bold mb-6">Cargar Consumo Manual</h1>
      <form onSubmit={handleSubmit} className="bg-[var(--paper)] p-6 rounded-xl border border-[var(--border)] max-w-lg flex flex-col gap-4">
        <div>
          <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">ID del Cliente (UUID)</label>
          <input type="text" className={`${inputClass} text-xs font-mono`} value={customerId} onChange={e => setCustomerId(e.target.value)} required />
        </div>
        <div>
          <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">Monto de Consumo (ARS)</label>
          <input type="number" step="0.01" className={inputClass} value={amount} onChange={e => setAmount(e.target.value)} required />
        </div>
        <div>
          <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">Notas / Motivo</label>
          <textarea className={inputClass} value={notes} onChange={e => setNotes(e.target.value)} />
        </div>
        <button type="submit" className="mt-2 bg-[var(--brand)] text-black font-semibold p-2.5 rounded-lg hover:bg-[var(--brand-light)] transition-colors">Registrar y Calcular Puntos</button>
      </form>
    </div>
  );
}
