"use client";

import { useEffect, useState, useCallback } from "react";
import { useSession } from "next-auth/react";
import Link from "next/link";
import { Search, Filter, Users, Plus, Eye, Loader2 } from "lucide-react";
import { formatDistanceToNow } from "date-fns";
import { es } from "date-fns/locale";
import { toast } from "sonner";
import { unwrap, unwrapUUID } from "@/lib/api/customers";

interface Customer {
  id: string;
  phone: string;
  email: any;
  first_name: string;
  last_name: any;
  birthday: any;
  current_points: number;
  lifetime_points: number;
  visit_count: number;
  last_visit_at: any;
  created_at: string;
  tier_id: any;
}

interface Tier {
  id: string;
  name: string;
  slug: string;
}

export function CustomersList({
  initialCustomers,
  tiers,
}: {
  initialCustomers: Customer[];
  tiers: Tier[];
}) {
  const { data: session } = useSession();
  const [customers, setCustomers] = useState<Customer[]>(initialCustomers);
  const [search, setSearch] = useState("");
  const [tierFilter, setTierFilter] = useState("");
  const [loading, setLoading] = useState(false);
  const [debounceTimer, setDebounceTimer] = useState<NodeJS.Timeout | null>(null);

  const token = (session as any)?.accessToken;

  const fetchCustomers = useCallback(
    async (searchVal: string, tierVal: string) => {
      if (!token) return;
      setLoading(true);
      try {
        const params = new URLSearchParams();
        if (searchVal) params.set("search", searchVal);
        if (tierVal) params.set("tier_id", tierVal);
        const res = await fetch(
          `/api/customers?${params.toString()}`,
          { cache: "no-store" }
        );
        if (!res.ok) throw new Error("Fetch failed");
        const data = await res.json();
        setCustomers(data ?? []);
      } catch {
        toast.error("Error al cargar clientes");
      } finally {
        setLoading(false);
      }
    },
    [token]
  );

  const handleSearchChange = (val: string) => {
    setSearch(val);
    if (debounceTimer) clearTimeout(debounceTimer);
    const timer = setTimeout(() => fetchCustomers(val, tierFilter), 300);
    setDebounceTimer(timer);
  };

  const handleTierChange = (val: string) => {
    setTierFilter(val);
    fetchCustomers(search, val);
  };

  useEffect(() => {
    return () => {
      if (debounceTimer) clearTimeout(debounceTimer);
    };
  }, [debounceTimer]);

  const getTierName = (tierId: any) => {
    const id = unwrapUUID(tierId);
    if (!id) return null;
    const tier = tiers.find((t) => t.id === id);
    return tier?.name || null;
  };

  const formatLastVisit = (lastVisit: any) => {
    const val = unwrap(lastVisit);
    if (!val) return "—";
    try {
      return formatDistanceToNow(new Date(val), {
        addSuffix: true,
        locale: es,
      });
    } catch {
      return "—";
    }
  };

  return (
    <div>
      {/* Search + Filter bar */}
      <div className="flex flex-col sm:flex-row gap-3 mb-6">
        <div className="relative flex-1">
          <Search
            size={16}
            className="absolute left-3 top-1/2 -translate-y-1/2 text-[var(--text-muted)]"
          />
          <input
            type="text"
            value={search}
            onChange={(e) => handleSearchChange(e.target.value)}
            placeholder="Buscar por nombre, teléfono o email..."
            className="w-full pl-9 pr-4 py-2.5 bg-[var(--paper)] border border-[var(--border)] rounded-lg text-sm
              text-[var(--foreground)] placeholder-[var(--text-muted)]
              focus:outline-none focus:ring-2 focus:ring-[var(--brand)]/30 focus:border-[var(--brand)] transition-all"
          />
        </div>
        <div className="relative">
          <Filter
            size={16}
            className="absolute left-3 top-1/2 -translate-y-1/2 text-[var(--text-muted)]"
          />
          <select
            value={tierFilter}
            onChange={(e) => handleTierChange(e.target.value)}
            className="pl-9 pr-8 py-2.5 bg-[var(--paper)] border border-[var(--border)] rounded-lg text-sm
              text-[var(--foreground)] appearance-none cursor-pointer
              focus:outline-none focus:ring-2 focus:ring-[var(--brand)]/30 focus:border-[var(--brand)] transition-all"
          >
            <option value="">Todos los niveles</option>
            {tiers.map((t) => (
              <option key={t.id} value={t.id}>
                {t.name}
              </option>
            ))}
            <option value="none">Sin nivel</option>
          </select>
        </div>
      </div>

      {/* Loading */}
      {loading && (
        <div className="flex justify-center py-12">
          <Loader2 size={24} className="animate-spin text-[var(--brand)]" />
        </div>
      )}

      {/* Table */}
      {!loading && customers.length > 0 && (
        <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full text-left">
              <thead className="bg-black/30 text-[var(--text-muted)]">
                <tr>
                  <th className="p-4 text-xs font-semibold uppercase tracking-wider">
                    Nombre
                  </th>
                  <th className="p-4 text-xs font-semibold uppercase tracking-wider">
                    Teléfono
                  </th>
                  <th className="p-4 text-xs font-semibold uppercase tracking-wider hidden md:table-cell">
                    Email
                  </th>
                  <th className="p-4 text-xs font-semibold uppercase tracking-wider hidden lg:table-cell">
                    Nivel
                  </th>
                  <th className="p-4 text-xs font-semibold uppercase tracking-wider text-right">
                    Puntos
                  </th>
                  <th className="p-4 text-xs font-semibold uppercase tracking-wider text-right hidden md:table-cell">
                    Visitas
                  </th>
                  <th className="p-4 text-xs font-semibold uppercase tracking-wider hidden lg:table-cell">
                    Última visita
                  </th>
                  <th className="p-4 text-xs font-semibold uppercase tracking-wider w-16"></th>
                </tr>
              </thead>
              <tbody>
                {customers.map((c) => {
                  const lastName = unwrap(c.last_name);
                  const email = unwrap(c.email);
                  const tierName = getTierName(c.tier_id);

                  return (
                    <tr
                      key={c.id}
                      className="border-t border-[var(--border)] hover:bg-[var(--paper-hover)] transition-colors"
                    >
                      <td className="p-4 font-medium">
                        {c.first_name}
                        {lastName ? ` ${lastName}` : ""}
                      </td>
                      <td className="p-4 text-sm font-mono text-[var(--text-muted)]">
                        {c.phone}
                      </td>
                      <td className="p-4 text-sm text-[var(--text-muted)] hidden md:table-cell">
                        {email || "—"}
                      </td>
                      <td className="p-4 hidden lg:table-cell">
                        {tierName ? (
                          <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-[var(--brand)]/15 text-[var(--brand)]">
                            {tierName}
                          </span>
                        ) : (
                          <span className="text-xs text-[var(--text-muted)]">
                            —
                          </span>
                        )}
                      </td>
                      <td className="p-4 text-sm text-right font-semibold text-[var(--brand)]">
                        {c.current_points.toLocaleString("es-AR")}
                      </td>
                      <td className="p-4 text-sm text-right text-[var(--text-muted)] hidden md:table-cell">
                        {c.visit_count}
                      </td>
                      <td className="p-4 text-sm text-[var(--text-muted)] hidden lg:table-cell">
                        {formatLastVisit(c.last_visit_at)}
                      </td>
                      <td className="p-4">
                        <Link
                          href={`/admin/customers/${c.id}`}
                          className="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs font-medium
                            bg-[var(--brand)]/10 text-[var(--brand)] hover:bg-[var(--brand)]/20 transition-colors"
                        >
                          <Eye size={14} />
                          Ver
                        </Link>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* Empty state */}
      {!loading && customers.length === 0 && (
        <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] p-12 text-center">
          <Users
            size={48}
            className="mx-auto text-[var(--text-muted)] mb-4 opacity-50"
          />
          <h2 className="text-lg font-semibold mb-2">
            {search || tierFilter
              ? "No se encontraron clientes"
              : "Aún no hay clientes registrados"}
          </h2>
          <p className="text-[var(--text-muted)] text-sm mb-6">
            {search || tierFilter
              ? "Probá con otros filtros de búsqueda"
              : "Creá el primer cliente para empezar a usar el sistema de fidelización"}
          </p>
          {!search && !tierFilter && (
            <Link
              href="/admin/customers/new"
              className="inline-flex items-center gap-2 bg-[var(--brand)] text-black px-5 py-2.5 rounded-lg font-semibold hover:bg-[var(--brand-light)] transition-colors text-sm"
            >
              <Plus size={16} />
              Crear primer cliente
            </Link>
          )}
        </div>
      )}
    </div>
  );
}
