"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";

interface Props {
  eventId: string;
  isPublished: boolean;
  token: string;
}

export default function PublishButton({ eventId, isPublished, token }: Props) {
  const router = useRouter();
  const [loading, setLoading] = useState(false);
  const [toast, setToast] = useState("");

  const apiUrl = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

  const handlePublish = async () => {
    setLoading(true);
    setToast("");
    const res = await fetch(`${apiUrl}/v1/admin/events/${eventId}/publish`, {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
    });
    if (res.ok) {
      const data = await res.json();
      const n = data.notifications_scheduled ?? 0;
      setToast(`Publicado. ${n} recordatorio${n !== 1 ? "s" : ""} programado${n !== 1 ? "s" : ""}.`);
      router.refresh();
    } else {
      const data = await res.json().catch(() => ({}));
      setToast(data?.error?.message || "Error al publicar");
    }
    setLoading(false);
    setTimeout(() => setToast(""), 4000);
  };

  const handleUnpublish = async () => {
    if (!confirm("¿Seguro? Esto cancelará las notificaciones pendientes.")) return;
    setLoading(true);
    setToast("");
    const res = await fetch(`${apiUrl}/v1/admin/events/${eventId}/unpublish`, {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
    });
    if (res.ok) {
      setToast("Evento despublicado.");
      router.refresh();
    } else {
      const data = await res.json().catch(() => ({}));
      setToast(data?.error?.message || "Error al despublicar");
    }
    setLoading(false);
    setTimeout(() => setToast(""), 4000);
  };

  return (
    <div className="flex items-center gap-2">
      {isPublished ? (
        <>
          <span className="text-xs px-2 py-1 rounded-full bg-emerald-500/20 text-emerald-400 font-medium">
            Publicado
          </span>
          <button
            onClick={handleUnpublish}
            disabled={loading}
            className="text-xs px-2 py-1 rounded-lg border border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--danger)] hover:border-[var(--danger)] transition-colors disabled:opacity-50"
          >
            {loading ? "..." : "Despublicar"}
          </button>
        </>
      ) : (
        <button
          onClick={handlePublish}
          disabled={loading}
          className="text-xs px-3 py-1.5 rounded-lg bg-blue-600 text-white font-medium hover:bg-blue-500 transition-colors disabled:opacity-50"
        >
          {loading ? "Publicando..." : "Publicar"}
        </button>
      )}
      {toast && (
        <span className={`text-xs ${toast.startsWith("Error") ? "text-[var(--danger)]" : "text-emerald-400"}`}>
          {toast}
        </span>
      )}
    </div>
  );
}
