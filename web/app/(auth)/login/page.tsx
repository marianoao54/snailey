"use client";

import { signIn } from "next-auth/react";
import { useState } from "react";
import { useRouter } from "next/navigation";
import { Eye, EyeOff, Loader2 } from "lucide-react";
import Link from "next/link";

function SnaileyLogo() {
  return (
    <svg
      viewBox="0 0 80 80"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className="w-20 h-20 mx-auto mb-4"
    >
      <circle cx="40" cy="40" r="38" stroke="#C9A96E" strokeWidth="2.5" fill="none" />
      <path
        d="M40 18c-6 0-11 3-14 8s-3 11 0 16c2 4 6 7 10 8l-2 6c-1 2 0 4 2 5s4 0 5-2l3-8c1 0 2 0 3-1l-2 9c-1 2 0 4 2 5s4 0 5-2l3-12c4-3 7-7 8-12s0-11-3-16-8-8-14-8h-6z"
        fill="#C9A96E"
        opacity="0.9"
      />
      <circle cx="34" cy="36" r="2.5" fill="#0A0A0A" />
      <circle cx="46" cy="36" r="2.5" fill="#0A0A0A" />
    </svg>
  );
}

export default function LoginPage() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [isLoading, setIsLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setIsLoading(true);

    try {
      const res = await signIn("credentials", {
        email,
        password,
        redirect: false,
      });

      if (res?.error) {
        setError("Email o contraseña incorrectos");
      } else {
        router.push("/dashboard");
      }
    } catch {
      setError("No se pudo conectar con el servidor");
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="flex min-h-screen items-center justify-center bg-[var(--background)] p-4">
      <div className="w-full max-w-sm">
        <SnaileyLogo />

        <div className="rounded-xl bg-[var(--paper)] p-8 shadow-2xl border border-[var(--border)]">
          <h1 className="text-2xl font-bold text-center text-[var(--brand)] mb-1">
            Snailey Admin
          </h1>
          <p className="text-center text-[var(--text-muted)] text-sm mb-8">
            Panel de gestión · Snailey Walker
          </p>

          <form onSubmit={handleSubmit} className="flex flex-col gap-5">
            <div>
              <label htmlFor="login-email" className="mb-1.5 block text-sm font-medium text-[var(--text-muted)]">
                Email
              </label>
              <input
                id="login-email"
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                autoComplete="off"
                placeholder="admin@snaileywalker.com"
                className="w-full rounded-lg border border-[var(--border)] bg-[var(--paper)] px-3 py-2.5 text-sm
                  focus:outline-none focus:border-[var(--brand)] focus:ring-1 focus:ring-[var(--brand)]
                  placeholder:text-[var(--text-muted)]/50 transition-colors"
                required
              />
            </div>

            <div>
              <label htmlFor="login-password" className="mb-1.5 block text-sm font-medium text-[var(--text-muted)]">
                Contraseña
              </label>
              <div className="relative">
                <input
                  id="login-password"
                  type={showPassword ? "text" : "password"}
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  autoComplete="off"
                  placeholder="••••••••"
                  className="w-full rounded-lg border border-[var(--border)] bg-[var(--paper)] px-3 py-2.5 pr-10 text-sm
                    focus:outline-none focus:border-[var(--brand)] focus:ring-1 focus:ring-[var(--brand)]
                    placeholder:text-[var(--text-muted)]/50 transition-colors"
                  required
                />
                <button
                  type="button"
                  onClick={() => setShowPassword(!showPassword)}
                  className="absolute right-3 top-1/2 -translate-y-1/2 text-[var(--text-muted)] hover:text-[var(--foreground)] transition-colors"
                  tabIndex={-1}
                  aria-label={showPassword ? "Ocultar contraseña" : "Mostrar contraseña"}
                >
                  {showPassword ? <EyeOff size={18} /> : <Eye size={18} />}
                </button>
              </div>
            </div>

            {error && (
              <div className="rounded-lg bg-[var(--danger)]/10 border border-[var(--danger)]/30 px-3 py-2.5">
                <p className="text-[var(--danger)] text-sm text-center">{error}</p>
              </div>
            )}

            <button
              type="submit"
              disabled={isLoading}
              className="mt-1 rounded-lg bg-[var(--brand)] px-4 py-2.5 font-semibold text-black
                hover:bg-[var(--brand-light)] transition-colors disabled:opacity-60 disabled:cursor-not-allowed
                flex items-center justify-center gap-2"
            >
              {isLoading ? (
                <>
                  <Loader2 size={18} className="animate-spin" />
                  Ingresando...
                </>
              ) : (
                "Ingresar"
              )}
            </button>
          </form>

          <div className="mt-5 text-center">
            <Link
              href="/forgot-password"
              className="text-sm text-[var(--text-muted)] hover:text-[var(--brand)] transition-colors"
            >
              ¿Olvidaste tu contraseña?
            </Link>
          </div>
        </div>

        <p className="mt-6 text-center text-xs text-[var(--text-muted)]/60">
          © {new Date().getFullYear()} Snailey Walker · Palermo, Buenos Aires
        </p>
      </div>
    </div>
  );
}
