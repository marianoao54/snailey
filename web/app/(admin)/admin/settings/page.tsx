"use client";

import { useSession } from "next-auth/react";
import { useEffect, useState } from "react";

interface SettingValue {
  key: string;
  value_json: any;
}

const TEMPLATE_KEYS = [
  { key: "template_event_far", label: "📅 Eventos lejanos (más de 24 horas antes)", placeholders: "{title} {location} {date} {time}" },
  { key: "template_event_near", label: "📅 Eventos próximos (3 a 24 horas antes)", placeholders: "{title} {location} {date} {time}" },
  { key: "template_event_imminent", label: "⏰ Eventos inminentes (1 a 3 horas antes)", placeholders: "{title} {location} {date} {time}" },
  { key: "template_event_starting", label: "🚀 Eventos empezando (menos de 1 hora)", placeholders: "{title} {location} {date} {time}" },
  { key: "template_birthday_coupon", label: "🎂 Mensaje de cumpleaños", placeholders: "{first_name} {coupon_value} {validity_days}" },
];

export default function SettingsPage() {
  const { data: session }: any = useSession();
  const [multiplier, setMultiplier] = useState("1");
  const [templates, setTemplates] = useState<Record<string, string>>({});
  const [birthdayDays, setBirthdayDays] = useState("15");
  const [birthdayCouponValue, setBirthdayCouponValue] = useState("5000");
  const [msg, setMsg] = useState("");
  const [msgType, setMsgType] = useState<"success" | "error">("success");
  const [saving, setSaving] = useState(false);
  const [loaded, setLoaded] = useState(false);

  const apiUrl = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

  // Load all settings on mount
  useEffect(() => {
    if (!session?.accessToken) return;
    fetch(`${apiUrl}/v1/admin/settings`, {
      headers: { Authorization: `Bearer ${session.accessToken}` },
    })
      .then((r) => r.json())
      .then((settings: SettingValue[]) => {
        if (!Array.isArray(settings)) return;

        const tplMap: Record<string, string> = {};
        for (const s of settings) {
          if (s.key === "points_per_ars") {
            setMultiplier(String(s.value_json));
          } else if (s.key === "birthday_coupon_validity_days") {
            setBirthdayDays(String(s.value_json));
          } else if (s.key === "birthday_coupon_value") {
            setBirthdayCouponValue(String(s.value_json));
          } else if (s.key.startsWith("template_")) {
            // value_json comes as JSONB — for strings it's already parsed by JSON.parse
            // typeof will be "string" if the JSON was a plain string value
            const val = s.value_json;
            tplMap[s.key] = typeof val === "string" ? val : String(val);
          }
        }
        setTemplates(tplMap);
        setLoaded(true);
      })
      .catch(() => {});
  }, [session?.accessToken]);

  const saveSetting = async (key: string, value: string) => {
    return fetch(`${apiUrl}/v1/admin/settings`, {
      method: "PATCH",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${session?.accessToken}`,
      },
      body: JSON.stringify({ key, value_json: value }),
    });
  };

  const handleSaveAll = async () => {
    setSaving(true);
    setMsg("");

    const ops: Promise<Response>[] = [];

    // Points multiplier
    ops.push(saveSetting("points_per_ars", multiplier));

    // Templates
    for (const [key, val] of Object.entries(templates)) {
      ops.push(saveSetting(key, JSON.stringify(val)));
    }

    // Birthday config
    ops.push(saveSetting("birthday_coupon_validity_days", birthdayDays));
    ops.push(saveSetting("birthday_coupon_value", birthdayCouponValue));

    const results = await Promise.all(ops);
    const failed = results.filter((r) => !r.ok);

    if (failed.length > 0) {
      // Try to get error message from first failure
      const errData = await failed[0].json().catch(() => ({}));
      setMsg(errData?.error?.message || `Error al guardar (${failed.length} fallo/s)`);
      setMsgType("error");
    } else {
      setMsg("Configuración guardada correctamente");
      setMsgType("success");
    }

    setSaving(false);
    setTimeout(() => setMsg(""), 5000);
  };

  const inputClass =
    "w-full bg-[var(--background)] border border-[var(--border)] rounded-lg p-2.5 text-sm focus:outline-none focus:border-[var(--brand)] focus:ring-1 focus:ring-[var(--brand)] transition-colors";

  return (
    <div className="text-white max-w-2xl">
      <h1 className="text-2xl font-bold mb-6">Configuración Global</h1>

      {/* Points multiplier */}
      <div className="bg-[var(--paper)] p-6 rounded-xl border border-[var(--border)] flex flex-col gap-4 mb-6">
        <h2 className="text-lg font-semibold">Puntos</h2>
        <div>
          <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">
            Multiplicador de Puntos (ARS = Puntos)
          </label>
          <input
            type="number"
            className={inputClass}
            value={multiplier}
            onChange={(e) => setMultiplier(e.target.value)}
          />
        </div>
      </div>

      {/* Notification templates */}
      <div className="bg-[var(--paper)] p-6 rounded-xl border border-[var(--border)] flex flex-col gap-5 mb-6">
        <div>
          <h2 className="text-lg font-semibold">Plantillas de notificaciones</h2>
          <p className="text-xs text-[var(--text-muted)] mt-1">
            Los cambios se aplican a notificaciones futuras (no a las ya programadas o enviadas).
          </p>
        </div>

        {TEMPLATE_KEYS.map(({ key, label, placeholders }) => (
          <div key={key}>
            <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">
              {label}
            </label>
            <textarea
              className={inputClass + " resize-none"}
              rows={key === "template_birthday_coupon" ? 3 : 2}
              maxLength={200}
              value={templates[key] ?? ""}
              onChange={(e) =>
                setTemplates((prev) => ({ ...prev, [key]: e.target.value }))
              }
              placeholder="Sin plantilla definida"
            />
            <div className="flex justify-between mt-1">
              <span className="text-[10px] text-[var(--text-muted)]">
                Placeholders: <code className="bg-black/30 px-1 rounded">{placeholders}</code>
              </span>
              <span className="text-[10px] text-[var(--text-muted)]">
                {(templates[key] ?? "").length}/200
              </span>
            </div>
          </div>
        ))}
      </div>

      {/* Birthday config */}
      <div className="bg-[var(--paper)] p-6 rounded-xl border border-[var(--border)] flex flex-col gap-4 mb-6">
        <h2 className="text-lg font-semibold">🎂 Cupón de cumpleaños</h2>
        <div className="grid grid-cols-2 gap-4">
          <div>
            <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">
              Días de validez
            </label>
            <input
              type="number"
              className={inputClass}
              min={1}
              max={365}
              value={birthdayDays}
              onChange={(e) => setBirthdayDays(e.target.value)}
            />
          </div>
          <div>
            <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">
              Valor del cupón ($)
            </label>
            <input
              type="number"
              className={inputClass}
              min={1}
              max={1000000}
              value={birthdayCouponValue}
              onChange={(e) => setBirthdayCouponValue(e.target.value)}
            />
          </div>
        </div>
      </div>

      {/* Save button */}
      <button
        onClick={handleSaveAll}
        disabled={saving || !loaded}
        className="w-full bg-[var(--brand)] text-black font-semibold p-3 rounded-lg hover:bg-[var(--brand-light)] transition-colors disabled:opacity-50"
      >
        {saving ? "Guardando..." : "Guardar Configuración"}
      </button>

      {msg && (
        <p className={`text-sm mt-3 ${msgType === "error" ? "text-[var(--danger)]" : "text-[var(--success)]"}`}>
          {msg}
        </p>
      )}
    </div>
  );
}
