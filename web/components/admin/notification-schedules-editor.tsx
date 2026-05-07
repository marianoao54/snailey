"use client";

import { useState } from "react";

interface NotificationSchedule {
  hours_before: number;
  custom_message: string;
}

interface Props {
  schedules: NotificationSchedule[];
  onChange: (schedules: NotificationSchedule[]) => void;
}

export default function NotificationSchedulesEditor({ schedules, onChange }: Props) {
  const [error, setError] = useState("");

  const addSchedule = () => {
    if (schedules.length >= 10) {
      setError("Máximo 10 recordatorios por evento");
      return;
    }
    setError("");
    onChange([...schedules, { hours_before: 1, custom_message: "" }]);
  };

  const removeSchedule = (index: number) => {
    onChange(schedules.filter((_, i) => i !== index));
    setError("");
  };

  const updateSchedule = (index: number, field: keyof NotificationSchedule, value: any) => {
    const updated = schedules.map((s, i) =>
      i === index ? { ...s, [field]: value } : s
    );
    setError("");
    onChange(updated);
  };

  const inputClass = "w-full bg-[var(--background)] border border-[var(--border)] rounded-lg p-2.5 text-sm focus:outline-none focus:border-[var(--brand)] focus:ring-1 focus:ring-[var(--brand)] transition-colors";

  return (
    <div className="flex flex-col gap-3">
      <label className="text-sm font-medium text-[var(--text-muted)]">
        Notificaciones programadas
      </label>

      {schedules.map((schedule, index) => (
        <div
          key={index}
          className="bg-black/20 border border-[var(--border)] rounded-lg p-4 flex flex-col gap-3"
        >
          <div className="flex items-center justify-between">
            <span className="text-xs font-semibold text-[var(--text-muted)] uppercase tracking-wider">
              Recordatorio {index + 1}
            </span>
            <button
              type="button"
              onClick={() => removeSchedule(index)}
              className="text-xs text-[var(--danger)] hover:text-red-400 transition-colors"
            >
              ✕ Quitar
            </button>
          </div>

          <div>
            <label className="block text-xs mb-1 text-[var(--text-muted)]">
              Horas antes del evento
            </label>
            <input
              type="number"
              min={1}
              max={8760}
              className={inputClass}
              value={schedule.hours_before}
              onChange={(e) =>
                updateSchedule(index, "hours_before", parseInt(e.target.value) || 1)
              }
            />
          </div>

          <div>
            <label className="block text-xs mb-1 text-[var(--text-muted)]">
              Mensaje personalizado (opcional)
            </label>
            <input
              type="text"
              maxLength={200}
              className={inputClass}
              value={schedule.custom_message}
              onChange={(e) =>
                updateSchedule(index, "custom_message", e.target.value)
              }
              placeholder="Ej: Mañana en {location}: {title}"
            />
            <div className="flex justify-between mt-1">
              <span className="text-[10px] text-[var(--text-muted)]">
                Vacío = mensaje default del sistema
              </span>
              <span className="text-[10px] text-[var(--text-muted)]">
                {schedule.custom_message.length}/200
              </span>
            </div>
          </div>
        </div>
      ))}

      {schedules.length === 0 && (
        <p className="text-xs text-[var(--text-muted)] italic p-3 bg-black/10 rounded-lg">
          Sin recordatorios. El evento se publicará sin notificaciones push.
        </p>
      )}

      <button
        type="button"
        onClick={addSchedule}
        className="text-sm text-[var(--brand)] hover:text-[var(--brand-light)] transition-colors font-medium self-start"
      >
        + Agregar recordatorio
      </button>

      <p className="text-[10px] text-[var(--text-muted)]">
        Placeholders disponibles: <code className="bg-black/30 px-1 rounded">{"{title}"}</code> <code className="bg-black/30 px-1 rounded">{"{location}"}</code>
      </p>

      {error && (
        <p className="text-xs text-[var(--danger)]">{error}</p>
      )}
    </div>
  );
}
