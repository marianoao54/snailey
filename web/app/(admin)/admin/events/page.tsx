import { getServerSession } from "next-auth";
import Link from "next/link";
import { redirect } from "next/navigation";
import { authOptions } from "@/lib/auth";

async function getEvents(token: string) {
  const apiUrl = process.env.INTERNAL_API_URL || process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
  const res = await fetch(`${apiUrl}/v1/admin/events`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!res.ok) return [];
  const data = await res.json();
  return data ?? [];
}

export default async function EventsPage() {
  const session: any = await getServerSession(authOptions);
  if (!session) redirect("/login");

  const events = await getEvents(session.accessToken);

  return (
    <div className="text-white">
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-2xl font-bold">Eventos</h1>
        <Link href="/admin/events/new" className="bg-[var(--brand)] text-black px-4 py-2 rounded-lg font-semibold hover:bg-[var(--brand-light)] transition-colors text-sm">
          + Crear Evento
        </Link>
      </div>

      <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] overflow-hidden">
        <table className="w-full text-left">
          <thead className="bg-black/30 text-[var(--text-muted)]">
            <tr>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Fecha</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Título</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Ubicación</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Estado</th>
            </tr>
          </thead>
          <tbody>
            {events.map((e: any) => (
              <tr key={e.id} className="border-t border-[var(--border)] hover:bg-[var(--paper-hover)] transition-colors">
                <td className="p-4 text-sm">{new Date(e.starts_at).toLocaleString()}</td>
                <td className="p-4 font-medium">{e.title}</td>
                <td className="p-4 text-sm text-[var(--text-muted)]">{e.location || 'Snailey Walker'}</td>
                <td className="p-4">
                  {e.is_published ? (
                    <span className="text-xs px-2 py-1 rounded-full bg-emerald-500/20 text-emerald-400 font-medium">Publicado</span>
                  ) : (
                    <span className="text-xs px-2 py-1 rounded-full bg-amber-500/20 text-amber-400 font-medium">Borrador</span>
                  )}
                </td>
              </tr>
            ))}
            {events.length === 0 && (
              <tr><td colSpan={4} className="p-8 text-center text-[var(--text-muted)]">No hay eventos creados.</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
