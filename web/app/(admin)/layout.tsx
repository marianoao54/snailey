"use client";

import { usePathname } from "next/navigation";
import Link from "next/link";
import { AdminSidebar } from "@/components/admin/admin-sidebar";
import { ChevronRight } from "lucide-react";
import { Toaster } from "sonner";

const breadcrumbLabels: Record<string, string> = {
  dashboard: "Dashboard",
  admin: "Admin",
  events: "Eventos",
  customers: "Clientes",
  transactions: "Transacciones",
  coupons: "Cupones",
  validate: "Validar Cupón",
  tables: "Mesas",
  tiers: "Niveles",
  broadcasts: "Broadcasts",
  settings: "Ajustes",
  admins: "Administradores",
  new: "Nuevo",
};

function Breadcrumb() {
  const pathname = usePathname();
  const segments = pathname.split("/").filter(Boolean);

  if (segments.length === 0) return null;

  // UUID regex to detect dynamic [id] segments
  const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

  const crumbs = segments.map((seg, i) => {
    const href = "/" + segments.slice(0, i + 1).join("/");
    const isUUID = uuidRegex.test(seg);
    const label = isUUID ? "Detalle" : (breadcrumbLabels[seg] || seg);
    const isLast = i === segments.length - 1;

    return (
      <span key={href} className="flex items-center gap-1.5">
        {i > 0 && <ChevronRight size={14} className="text-[var(--text-muted)]/40" />}
        {isLast ? (
          <span className="text-[var(--foreground)] font-medium">{label}</span>
        ) : (
          <Link
            href={href}
            className="text-[var(--text-muted)] hover:text-[var(--foreground)] transition-colors"
          >
            {label}
          </Link>
        )}
      </span>
    );
  });

  return (
    <div className="flex items-center gap-1.5 text-sm">
      {crumbs}
    </div>
  );
}

export default function AdminLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className="flex min-h-screen bg-[var(--background)]">
      <AdminSidebar />

      <div className="flex-1 flex flex-col min-h-screen md:min-w-0">
        {/* Header */}
        <header className="sticky top-0 z-30 bg-[var(--background)]/80 backdrop-blur-sm border-b border-[var(--border)] px-6 py-4 md:px-8">
          <div className="ml-10 md:ml-0">
            <Breadcrumb />
          </div>
        </header>

        {/* Content */}
        <main className="flex-1 px-6 py-6 md:px-8 md:py-8 max-w-7xl w-full">
          {children}
        </main>
        <Toaster theme="dark" position="top-right" richColors />
      </div>
    </div>
  );
}
