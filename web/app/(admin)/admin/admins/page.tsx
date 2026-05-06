import { Construction } from "lucide-react";

export default function AdminsPage() {
  return (
    <div className="text-white">
      <h1 className="text-2xl font-bold mb-6">Administradores</h1>
      <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] p-12 text-center">
        <Construction size={48} className="mx-auto text-[var(--brand)] mb-4" />
        <h2 className="text-lg font-semibold mb-2">En construcción</h2>
        <p className="text-[var(--text-muted)] text-sm">Esta pantalla se implementará en la Fase B. Solo visible para superadmin.</p>
      </div>
    </div>
  );
}
