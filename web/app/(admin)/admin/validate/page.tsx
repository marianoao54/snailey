"use client";

import { useEffect, useState } from "react";
import { useSession } from "next-auth/react";
import { Html5QrcodeScanner } from "html5-qrcode";

export default function ValidatePage() {
  const { data: session }: any = useSession();
  const [result, setResult] = useState<any>(null);
  const [error, setError] = useState<string | null>(null);
  const [scanning, setScanning] = useState(true);

  useEffect(() => {
    if (!scanning) return;

    const scanner = new Html5QrcodeScanner(
      "reader",
      { fps: 10, qrbox: { width: 250, height: 250 } },
      false
    );

    scanner.render(
      async (decodedText) => {
        scanner.clear();
        setScanning(false);
        try {
          const res = await fetch(`${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/v1/admin/validate`, {
            method: "POST",
            headers: {
              "Content-Type": "application/json",
              Authorization: `Bearer ${session?.accessToken}`,
            },
            body: JSON.stringify({ qr_token: decodedText }),
          });
          const data = await res.json();
          if (res.ok) {
            setResult(data);
          } else {
            setError(data.message || "Error al validar cupón");
          }
        } catch (e) {
          setError("Error de red");
        }
      },
      (err) => {}
    );

    return () => {
      scanner.clear().catch(console.error);
    };
  }, [scanning, session]);

  return (
    <div className="text-white flex flex-col items-center">
      <h1 className="text-2xl font-bold mb-6 self-start">Validar Cupón</h1>

      {scanning && (
        <div className="w-full max-w-md bg-[var(--paper)] p-4 rounded-xl border border-[var(--border)]">
          <div id="reader" className="w-full h-full text-black"></div>
        </div>
      )}

      {!scanning && result && (
        <div className="text-center bg-[var(--success)]/10 border border-[var(--success)]/40 rounded-xl p-6 w-full max-w-md">
          <h2 className="text-xl font-bold text-[var(--success)] mb-2">¡Cupón Canjeado!</h2>
          <p className="text-[var(--text-muted)]">Recompensa entregada exitosamente.</p>
          <button
            onClick={() => { setResult(null); setError(null); setScanning(true); }}
            className="mt-6 px-6 py-2.5 bg-[var(--brand)] text-black font-semibold rounded-lg w-full hover:bg-[var(--brand-light)] transition-colors"
          >
            Escanear Otro
          </button>
        </div>
      )}

      {!scanning && error && (
        <div className="text-center bg-[var(--danger)]/10 border border-[var(--danger)]/40 rounded-xl p-6 w-full max-w-md">
          <h2 className="text-xl font-bold text-[var(--danger)] mb-2">Error</h2>
          <p className="text-[var(--text-muted)]">{error}</p>
          <button
            onClick={() => { setResult(null); setError(null); setScanning(true); }}
            className="mt-6 px-6 py-2.5 bg-[var(--brand)] text-black font-semibold rounded-lg w-full hover:bg-[var(--brand-light)] transition-colors"
          >
            Reintentar
          </button>
        </div>
      )}
    </div>
  );
}
