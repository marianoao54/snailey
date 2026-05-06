import Link from "next/link";

export default function ForgotPasswordPage() {
  return (
    <div className="flex min-h-screen items-center justify-center bg-[var(--background)] p-4">
      <div className="w-full max-w-sm text-center">
        <div className="rounded-xl bg-[var(--paper)] p-8 shadow-2xl border border-[var(--border)]">
          <div className="mb-6">
            <div className="w-16 h-16 mx-auto rounded-full bg-[var(--brand)]/10 flex items-center justify-center mb-4">
              <span className="text-3xl">🔑</span>
            </div>
            <h1 className="text-xl font-bold text-[var(--brand)]">
              Recuperar contraseña
            </h1>
          </div>

          <p className="text-[var(--text-muted)] text-sm mb-6">
            Próximamente — contactá al admin para restablecer tu contraseña.
          </p>

          <Link
            href="/login"
            className="inline-block rounded-lg bg-[var(--brand)] px-6 py-2.5 font-semibold text-black
              hover:bg-[var(--brand-light)] transition-colors text-sm"
          >
            Volver al login
          </Link>
        </div>
      </div>
    </div>
  );
}
