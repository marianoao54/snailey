"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { signOut, useSession } from "next-auth/react";
import { useState } from "react";
import {
  LayoutDashboard,
  Calendar,
  Users,
  DollarSign,
  Gift,
  CheckCircle,
  Armchair,
  Star,
  Megaphone,
  Settings,
  UserCog,
  LogOut,
  Menu,
  X,
} from "lucide-react";

interface NavItem {
  label: string;
  href: string;
  icon: React.ElementType;
  superadminOnly?: boolean;
}

const navItems: NavItem[] = [
  { label: "Dashboard", href: "/dashboard", icon: LayoutDashboard },
  { label: "Eventos", href: "/admin/events", icon: Calendar },
  { label: "Clientes", href: "/admin/customers", icon: Users },
  { label: "Transacciones", href: "/admin/transactions", icon: DollarSign },
  { label: "Cupones", href: "/admin/coupons", icon: Gift },
  { label: "Validar Cupón", href: "/admin/validate", icon: CheckCircle },
  { label: "Mesas", href: "/admin/tables", icon: Armchair },
  { label: "Niveles", href: "/admin/tiers", icon: Star },
  { label: "Broadcasts", href: "/admin/broadcasts", icon: Megaphone },
  { label: "Ajustes", href: "/admin/settings", icon: Settings },
  { label: "Administradores", href: "/admin/admins", icon: UserCog, superadminOnly: true },
];

function getInitials(name: string): string {
  return name
    .split(" ")
    .map((w) => w[0])
    .join("")
    .toUpperCase()
    .slice(0, 2);
}

export function AdminSidebar() {
  const pathname = usePathname();
  const { data: session } = useSession();
  const [mobileOpen, setMobileOpen] = useState(false);

  const userRole = (session?.user as any)?.role;
  const userName = session?.user?.name || "Admin";
  const userEmail = session?.user?.email || "";

  const filteredItems = navItems.filter(
    (item) => !item.superadminOnly || userRole === "superadmin"
  );

  const isActive = (href: string) => {
    if (href === "/dashboard") return pathname === "/dashboard";
    return pathname.startsWith(href);
  };

  const handleLogout = () => {
    signOut({ callbackUrl: "/login" });
  };

  const sidebarContent = (
    <div className="flex flex-col h-full">
      {/* Brand */}
      <div className="px-5 py-6 border-b border-[var(--border)]">
        <Link href="/dashboard" className="block" onClick={() => setMobileOpen(false)}>
          <h2 className="text-lg font-bold text-[var(--brand)] tracking-tight">
            Snailey Walker
          </h2>
          <p className="text-xs text-[var(--text-muted)] mt-0.5">Panel de administración</p>
        </Link>
      </div>

      {/* Navigation */}
      <nav className="flex-1 overflow-y-auto py-4 px-3">
        <ul className="flex flex-col gap-0.5">
          {filteredItems.map((item) => {
            const Icon = item.icon;
            const active = isActive(item.href);
            return (
              <li key={item.href}>
                <Link
                  href={item.href}
                  onClick={() => setMobileOpen(false)}
                  className={`flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-all duration-150
                    ${
                      active
                        ? "bg-[var(--brand)]/10 text-[var(--brand)]"
                        : "text-[var(--text-muted)] hover:bg-[var(--paper-hover)] hover:text-[var(--foreground)]"
                    }`}
                >
                  <Icon size={18} strokeWidth={active ? 2.2 : 1.8} />
                  <span>{item.label}</span>
                  {active && (
                    <span className="ml-auto w-1.5 h-1.5 rounded-full bg-[var(--brand)]" />
                  )}
                </Link>
              </li>
            );
          })}
        </ul>
      </nav>

      {/* User section */}
      <div className="border-t border-[var(--border)] p-4">
        <div className="flex items-center gap-3 mb-3">
          <div className="w-9 h-9 rounded-full bg-[var(--brand)]/20 flex items-center justify-center flex-shrink-0">
            <span className="text-xs font-bold text-[var(--brand)]">
              {getInitials(userName)}
            </span>
          </div>
          <div className="min-w-0 flex-1">
            <p className="text-sm font-medium truncate">{userName}</p>
            <p className="text-xs text-[var(--text-muted)] truncate">{userEmail}</p>
          </div>
        </div>
        <button
          onClick={handleLogout}
          className="flex items-center gap-2 w-full px-3 py-2 rounded-lg text-sm text-[var(--text-muted)]
            hover:bg-[var(--danger)]/10 hover:text-[var(--danger)] transition-colors"
        >
          <LogOut size={16} />
          Cerrar sesión
        </button>
      </div>
    </div>
  );

  return (
    <>
      {/* Mobile hamburger button */}
      <button
        onClick={() => setMobileOpen(true)}
        className="fixed top-4 left-4 z-50 p-2 rounded-lg bg-[var(--paper)] border border-[var(--border)]
          text-[var(--foreground)] md:hidden shadow-lg"
        aria-label="Abrir menú"
      >
        <Menu size={20} />
      </button>

      {/* Mobile overlay */}
      {mobileOpen && (
        <div
          className="fixed inset-0 z-40 bg-black/60 md:hidden"
          onClick={() => setMobileOpen(false)}
        />
      )}

      {/* Mobile sidebar */}
      <aside
        className={`fixed top-0 left-0 z-50 h-full w-[var(--sidebar-width)] bg-[var(--paper)] border-r border-[var(--border)]
          transform transition-transform duration-200 ease-out md:hidden
          ${mobileOpen ? "translate-x-0" : "-translate-x-full"}`}
      >
        <button
          onClick={() => setMobileOpen(false)}
          className="absolute top-4 right-4 p-1 rounded-md text-[var(--text-muted)] hover:text-[var(--foreground)]"
          aria-label="Cerrar menú"
        >
          <X size={18} />
        </button>
        {sidebarContent}
      </aside>

      {/* Desktop sidebar */}
      <aside className="hidden md:flex flex-col w-[var(--sidebar-width)] h-screen bg-[var(--paper)] border-r border-[var(--border)] flex-shrink-0 sticky top-0">
        {sidebarContent}
      </aside>
    </>
  );
}
