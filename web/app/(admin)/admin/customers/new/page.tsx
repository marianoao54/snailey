"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useSession } from "next-auth/react";
import Link from "next/link";
import { ArrowLeft, Loader2, UserPlus } from "lucide-react";
import { toast } from "sonner";

export default function NewCustomerPage() {
  const router = useRouter();
  const { data: session } = useSession();
  const token = (session as any)?.accessToken;

  const [form, setForm] = useState({
    first_name: "",
    last_name: "",
    phone: "",
    email: "",
    birthday: "",
  });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [submitting, setSubmitting] = useState(false);

  const validate = () => {
    const errs: Record<string, string> = {};
    if (!form.first_name.trim()) errs.first_name = "El nombre es obligatorio";
    if (!form.phone.trim()) {
      errs.phone = "El teléfono es obligatorio";
    } else if (!/^\+\d{10,15}$/.test(form.phone.trim())) {
      errs.phone = "Formato E.164: debe empezar con + y tener al menos 10 dígitos";
    }
    if (form.email && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) {
      errs.email = "Email inválido";
    }
    return errs;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const errs = validate();
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;
    if (!token) return;

    setSubmitting(true);
    try {
      const res = await fetch(`/api/customers`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          phone: form.phone.trim(),
          first_name: form.first_name.trim(),
          last_name: form.last_name.trim() || undefined,
          email: form.email.trim() || undefined,
          birthday: form.birthday || undefined,
        }),
      });

      if (res.status === 409) {
        setErrors({ phone: "Ya existe un cliente con este teléfono" });
        setSubmitting(false);
        return;
      }

      if (!res.ok) {
        throw new Error("Failed to create");
      }

      const customer = await res.json();
      toast.success("Cliente creado exitosamente");
      router.push(`/admin/customers/${customer.id}`);
    } catch {
      toast.error("Error al crear el cliente");
    } finally {
      setSubmitting(false);
    }
  };

  const inputClass = (field: string) =>
    `w-full px-4 py-2.5 bg-[var(--background)] border rounded-lg text-sm text-[var(--foreground)]
    placeholder-[var(--text-muted)] focus:outline-none focus:ring-2 transition-all
    ${errors[field]
      ? "border-[var(--danger)] focus:ring-[var(--danger)]/30"
      : "border-[var(--border)] focus:ring-[var(--brand)]/30 focus:border-[var(--brand)]"
    }`;

  return (
    <div className="text-white max-w-2xl">
      <Link
        href="/admin/customers"
        className="inline-flex items-center gap-1.5 text-sm text-[var(--text-muted)] hover:text-[var(--foreground)] transition-colors mb-6"
      >
        <ArrowLeft size={16} />
        Volver a Clientes
      </Link>

      <h1 className="text-2xl font-bold mb-6">Crear Cliente</h1>

      <form onSubmit={handleSubmit}>
        <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] p-6 space-y-5">
          {/* First Name */}
          <div>
            <label className="block text-sm font-medium mb-1.5">
              Nombre <span className="text-[var(--danger)]">*</span>
            </label>
            <input
              type="text"
              value={form.first_name}
              onChange={(e) => setForm({ ...form, first_name: e.target.value })}
              placeholder="Ana"
              className={inputClass("first_name")}
            />
            {errors.first_name && (
              <p className="text-xs text-[var(--danger)] mt-1">{errors.first_name}</p>
            )}
          </div>

          {/* Last Name */}
          <div>
            <label className="block text-sm font-medium mb-1.5">Apellido</label>
            <input
              type="text"
              value={form.last_name}
              onChange={(e) => setForm({ ...form, last_name: e.target.value })}
              placeholder="García"
              className={inputClass("last_name")}
            />
          </div>

          {/* Phone */}
          <div>
            <label className="block text-sm font-medium mb-1.5">
              Teléfono <span className="text-[var(--danger)]">*</span>
            </label>
            <input
              type="tel"
              value={form.phone}
              onChange={(e) => {
                setForm({ ...form, phone: e.target.value });
                if (errors.phone) setErrors({ ...errors, phone: "" });
              }}
              placeholder="+5491155550010"
              className={inputClass("phone")}
            />
            {errors.phone && (
              <p className="text-xs text-[var(--danger)] mt-1">{errors.phone}</p>
            )}
          </div>

          {/* Email */}
          <div>
            <label className="block text-sm font-medium mb-1.5">Email</label>
            <input
              type="email"
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              placeholder="ana@ejemplo.com"
              className={inputClass("email")}
            />
            {errors.email && (
              <p className="text-xs text-[var(--danger)] mt-1">{errors.email}</p>
            )}
          </div>

          {/* Birthday */}
          <div>
            <label className="block text-sm font-medium mb-1.5">
              Fecha de nacimiento
            </label>
            <input
              type="date"
              value={form.birthday}
              onChange={(e) => setForm({ ...form, birthday: e.target.value })}
              className={inputClass("birthday")}
            />
          </div>
        </div>

        {/* Actions */}
        <div className="flex gap-3 mt-6">
          <button
            type="submit"
            disabled={submitting}
            className="inline-flex items-center gap-2 bg-[var(--brand)] text-black px-6 py-2.5 rounded-lg
              font-semibold hover:bg-[var(--brand-light)] transition-colors text-sm disabled:opacity-50"
          >
            {submitting ? (
              <Loader2 size={16} className="animate-spin" />
            ) : (
              <UserPlus size={16} />
            )}
            Crear Cliente
          </button>
          <Link
            href="/admin/customers"
            className="px-6 py-2.5 rounded-lg text-sm font-medium border border-[var(--border)]
              text-[var(--text-muted)] hover:bg-[var(--paper-hover)] transition-colors"
          >
            Cancelar
          </Link>
        </div>
      </form>
    </div>
  );
}
