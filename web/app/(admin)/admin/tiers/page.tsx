import { getServerSession } from "next-auth";
import Link from "next/link";
import { redirect } from "next/navigation";
import { authOptions } from "@/lib/auth";

async function getTiers(token: string) {
  const apiUrl = process.env.INTERNAL_API_URL || process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
  const res = await fetch(`${apiUrl}/v1/admin/tiers`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!res.ok) return [];
  const data = await res.json();
  return data ?? [];
}

export default async function TiersPage() {
  const session: any = await getServerSession(authOptions);
  if (!session) redirect("/login");

  const tiers = await getTiers(session.accessToken);

  return (
    <div className="text-white">
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-2xl font-bold">Niveles (Tiers)</h1>
        <Link href="/admin/tiers/new" className="bg-[var(--brand)] text-black px-4 py-2 rounded-lg font-semibold hover:bg-[var(--brand-light)] transition-colors text-sm">
          + Nuevo Nivel
        </Link>
      </div>

      <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] overflow-hidden">
        <table className="w-full text-left">
          <thead className="bg-black/30 text-[var(--text-muted)]">
            <tr>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Orden</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Nombre</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Puntos Req.</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Acciones</th>
            </tr>
          </thead>
          <tbody>
            {tiers.map((t: any) => (
              <tr key={t.id} className="border-t border-[var(--border)] hover:bg-[var(--paper-hover)] transition-colors">
                <td className="p-4 text-sm">{t.sort_order}</td>
                <td className="p-4 font-medium">{t.name}</td>
                <td className="p-4 text-sm">{t.points_required}</td>
                <td className="p-4">
                  <Link href={`/admin/tiers/${t.id}`} className="text-[var(--brand)] hover:text-[var(--brand-light)] transition-colors text-sm">
                    Editar
                  </Link>
                </td>
              </tr>
            ))}
            {tiers.length === 0 && (
              <tr><td colSpan={4} className="p-8 text-center text-[var(--text-muted)]">No hay niveles configurados.</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
