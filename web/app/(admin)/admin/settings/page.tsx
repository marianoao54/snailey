"use client";

import { useSession } from "next-auth/react";
import { useState } from "react";

export default function SettingsPage() {
  const { data: session }: any = useSession();
  const [multiplier, setMultiplier] = useState("1");
  const [msg, setMsg] = useState("");

  const handleSave = async () => {
    setMsg("");
    const res = await fetch(`${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/v1/admin/settings`, {
      method: "PATCH",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${session?.accessToken}`,
      },
      body: JSON.stringify({
        key: "points_per_ars",
        value_json: multiplier,
      }),
    });
    if (res.ok) {
      setMsg("Guardado correctamente");
    } else {
      setMsg("Error al guardar");
    }
  };

  const inputClass = "w-full bg-[var(--background)] border border-[var(--border)] rounded-lg p-2.5 text-sm focus:outline-none focus:border-[var(--brand)] focus:ring-1 focus:ring-[var(--brand)] transition-colors";

  return (
    <div className="text-white">
      <h1 className="text-2xl font-bold mb-6">Configuración Global</h1>
      <div className="bg-[var(--paper)] p-6 rounded-xl border border-[var(--border)] max-w-lg flex flex-col gap-4">
        <div>
          <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">Multiplicador de Puntos (ARS = Puntos)</label>
          <input
            type="number"
            className={inputClass}
            value={multiplier}
            onChange={e => setMultiplier(e.target.value)}
          />
        </div>
        <button onClick={handleSave} className="mt-2 bg-[var(--brand)] text-black font-semibold p-2.5 rounded-lg hover:bg-[var(--brand-light)] transition-colors">
          Guardar Configuración
        </button>
        {msg && <p className={`text-sm mt-1 ${msg.startsWith("Error") ? "text-[var(--danger)]" : "text-[var(--success)]"}`}>{msg}</p>}
      </div>
    </div>
  );
}
