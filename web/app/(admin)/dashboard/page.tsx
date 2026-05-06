import { getServerSession } from "next-auth/next";
import { redirect } from "next/navigation";
import { authOptions } from "@/lib/auth";

export default async function DashboardPage() {
  const session = await getServerSession(authOptions);

  if (!session) {
    redirect("/login");
  }

  return (
    <div className="text-white">
      <h1 className="text-2xl font-bold mb-6">Dashboard</h1>
      <p className="text-[var(--text-muted)] mb-8">Bienvenido al panel administrativo.</p>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div className="p-5 bg-[var(--paper)] rounded-xl border border-[var(--border)]">
          <h2 className="text-sm font-medium text-[var(--text-muted)] mb-1">Total Clientes</h2>
          <p className="text-3xl font-bold text-[var(--brand)]">0</p>
        </div>
        <div className="p-5 bg-[var(--paper)] rounded-xl border border-[var(--border)]">
          <h2 className="text-sm font-medium text-[var(--text-muted)] mb-1">Puntos Emitidos</h2>
          <p className="text-3xl font-bold text-[var(--brand)]">0 <span className="text-base font-normal text-[var(--text-muted)]">pts</span></p>
        </div>
        <div className="p-5 bg-[var(--paper)] rounded-xl border border-[var(--border)]">
          <h2 className="text-sm font-medium text-[var(--text-muted)] mb-1">Eventos Activos</h2>
          <p className="text-3xl font-bold text-[var(--brand)]">0</p>
        </div>
      </div>
    </div>
  );
}
