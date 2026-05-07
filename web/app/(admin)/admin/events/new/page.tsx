"use client";

import { useSession } from "next-auth/react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import NotificationSchedulesEditor from "@/components/admin/notification-schedules-editor";

interface NotificationSchedule {
  hours_before: number;
  custom_message: string;
}

export default function NewEventPage() {
  const { data: session }: any = useSession();
  const router = useRouter();

  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [startsAt, setStartsAt] = useState("");
  const [endsAt, setEndsAt] = useState("");
  const [location, setLocation] = useState("");
  const [ticketUrl, setTicketUrl] = useState("");
  const [schedules, setSchedules] = useState<NotificationSchedule[]>([
    { hours_before: 24, custom_message: "" },
    { hours_before: 3, custom_message: "" },
  ]);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setError("");

    // Sort schedules by hours_before DESC before sending
    const sortedSchedules = [...schedules]
      .sort((a, b) => b.hours_before - a.hours_before)
      .map(s => ({
        hours_before: s.hours_before,
        custom_message: s.custom_message || null,
      }));

    const res = await fetch(`${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/v1/admin/events`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${session?.accessToken}`,
      },
      body: JSON.stringify({
        title,
        description,
        starts_at: new Date(startsAt).toISOString(),
        ends_at: endsAt ? new Date(endsAt).toISOString() : undefined,
        location: location || undefined,
        ticket_url: ticketUrl || undefined,
        notification_schedules: sortedSchedules,
      }),
    });

    if (!res.ok) {
      const data = await res.json().catch(() => ({}));
      setError(data?.error?.message || "Error al crear evento");
      setSaving(false);
      return;
    }

    router.push("/admin/events");
    router.refresh();
  };

  const inputClass = "w-full bg-[var(--background)] border border-[var(--border)] rounded-lg p-2.5 text-sm focus:outline-none focus:border-[var(--brand)] focus:ring-1 focus:ring-[var(--brand)] transition-colors";

  return (
    <div className="text-white">
      <h1 className="text-2xl font-bold mb-6">Nuevo Evento</h1>
      <form onSubmit={handleSubmit} className="bg-[var(--paper)] p-6 rounded-xl border border-[var(--border)] max-w-lg flex flex-col gap-4">
        <div>
          <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">Título *</label>
          <input type="text" className={inputClass} value={title} onChange={e => setTitle(e.target.value)} required />
        </div>
        <div>
          <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">Descripción</label>
          <textarea className={inputClass} value={description} onChange={e => setDescription(e.target.value)} />
        </div>
        <div className="grid grid-cols-2 gap-4">
          <div>
            <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">Inicio *</label>
            <input type="datetime-local" className={inputClass} value={startsAt} onChange={e => setStartsAt(e.target.value)} required />
          </div>
          <div>
            <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">Fin (opcional)</label>
            <input type="datetime-local" className={inputClass} value={endsAt} onChange={e => setEndsAt(e.target.value)} />
          </div>
        </div>
        <div>
          <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">Ubicación</label>
          <input type="text" className={inputClass} value={location} onChange={e => setLocation(e.target.value)} placeholder="Snailey Walker (default)" />
        </div>
        <div>
          <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">URL de Tickets (opcional)</label>
          <input type="url" className={inputClass} value={ticketUrl} onChange={e => setTicketUrl(e.target.value)} placeholder="https://..." />
        </div>

        <hr className="border-[var(--border)]" />

        <NotificationSchedulesEditor schedules={schedules} onChange={setSchedules} />

        <p className="text-xs text-[var(--text-muted)]">El evento se creará como borrador. Publicalo desde la lista de eventos.</p>

        {error && <p className="text-sm text-[var(--danger)]">{error}</p>}

        <button
          type="submit"
          disabled={saving}
          className="mt-2 bg-[var(--brand)] text-black font-semibold p-2.5 rounded-lg hover:bg-[var(--brand-light)] transition-colors disabled:opacity-50"
        >
          {saving ? "Guardando..." : "Guardar Evento"}
        </button>
      </form>
    </div>
  );
}
