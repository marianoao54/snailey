import { getServerSession } from "next-auth";
import Link from "next/link";
import { redirect } from "next/navigation";
import { authOptions } from "@/lib/auth";

async function getTransactions(token: string) {
  const apiUrl = process.env.INTERNAL_API_URL || process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
  const res = await fetch(`${apiUrl}/v1/admin/transactions`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!res.ok) return [];
  const data = await res.json();
  return data ?? [];
}

export default async function TransactionsPage() {
  const session: any = await getServerSession(authOptions);
  if (!session) redirect("/login");

  const txs = await getTransactions(session.accessToken);

  return (
    <div className="text-white">
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-2xl font-bold">Transacciones</h1>
        <Link href="/admin/transactions/new" className="bg-[var(--brand)] text-black px-4 py-2 rounded-lg font-semibold hover:bg-[var(--brand-light)] transition-colors text-sm">
          + Cargar Consumo Manual
        </Link>
      </div>

      <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] overflow-hidden">
        <table className="w-full text-left">
          <thead className="bg-black/30 text-[var(--text-muted)]">
            <tr>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Fecha</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Cliente (ID)</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">ARS</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Puntos Ganados</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Origen</th>
            </tr>
          </thead>
          <tbody>
            {txs.map((t: any) => (
              <tr key={t.id} className="border-t border-[var(--border)] hover:bg-[var(--paper-hover)] transition-colors">
                <td className="p-4 text-sm">{new Date(t.created_at).toLocaleString()}</td>
                <td className="p-4 text-xs font-mono text-[var(--text-muted)]">{t.customer_id}</td>
                <td className="p-4 text-sm">${(t.amount_cents / 100).toFixed(2)}</td>
                <td className="p-4 text-sm text-[var(--success)]">+{t.points_earned}</td>
                <td className="p-4 text-sm">{t.source}</td>
              </tr>
            ))}
            {txs.length === 0 && (
              <tr><td colSpan={5} className="p-8 text-center text-[var(--text-muted)]">No hay transacciones registradas.</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
