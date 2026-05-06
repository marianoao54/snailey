import { getServerSession } from "next-auth";
import { redirect } from "next/navigation";
import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { authOptions } from "@/lib/auth";
import { CustomerProfile } from "./_components/customer-profile";

async function getCustomer(token: string, id: string) {
  const apiUrl = process.env.INTERNAL_API_URL || process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
  const res = await fetch(`${apiUrl}/v1/admin/customers/${id}`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!res.ok) return null;
  return res.json();
}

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

export default async function CustomerDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const session: any = await getServerSession(authOptions);
  if (!session) redirect("/login");

  const { id } = await params;
  const [customer, tiers] = await Promise.all([
    getCustomer(session.accessToken, id),
    getTiers(session.accessToken),
  ]);

  if (!customer) {
    return (
      <div className="text-white">
        <Link href="/admin/customers" className="inline-flex items-center gap-1.5 text-sm text-[var(--text-muted)] hover:text-[var(--foreground)] transition-colors mb-6">
          <ArrowLeft size={16} /> Volver a Clientes
        </Link>
        <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] p-12 text-center">
          <h2 className="text-lg font-semibold mb-2">Cliente no encontrado</h2>
          <p className="text-[var(--text-muted)] text-sm">El cliente solicitado no existe o fue eliminado.</p>
        </div>
      </div>
    );
  }

  return (
    <div className="text-white">
      <Link href="/admin/customers" className="inline-flex items-center gap-1.5 text-sm text-[var(--text-muted)] hover:text-[var(--foreground)] transition-colors mb-6">
        <ArrowLeft size={16} /> Volver a Clientes
      </Link>
      <CustomerProfile customer={customer} tiers={tiers} />
    </div>
  );
}
