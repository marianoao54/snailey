import { getServerSession } from "next-auth";
import Link from "next/link";
import { redirect } from "next/navigation";
import { Plus } from "lucide-react";
import { authOptions } from "@/lib/auth";
import { CustomersList } from "./_components/customers-list";

async function getCustomers(token: string) {
  const apiUrl = process.env.INTERNAL_API_URL || process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
  const res = await fetch(`${apiUrl}/v1/admin/customers`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!res.ok) return [];
  const data = await res.json();
  return data ?? [];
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

export default async function CustomersPage() {
  const session: any = await getServerSession(authOptions);
  if (!session) redirect("/login");

  const [customers, tiers] = await Promise.all([
    getCustomers(session.accessToken),
    getTiers(session.accessToken),
  ]);

  return (
    <div className="text-white">
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-2xl font-bold">Clientes</h1>
        <Link
          href="/admin/customers/new"
          className="inline-flex items-center gap-2 bg-[var(--brand)] text-black px-4 py-2 rounded-lg font-semibold hover:bg-[var(--brand-light)] transition-colors text-sm"
        >
          <Plus size={16} />
          Crear cliente
        </Link>
      </div>

      <CustomersList initialCustomers={customers} tiers={tiers} />
    </div>
  );
}
