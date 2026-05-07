"use client";

import { useEffect, useState, useRef } from "react";
import { useSession } from "next-auth/react";

type ScanMode = "camera" | "manual";
type ScanState = "idle" | "scanning" | "result" | "error";

interface CouponResult {
  success: boolean;
  message: string;
  coupon?: {
    id: string;
    customer_id: string;
    reward_type: string;
    status: string;
    expires_at: string;
    redeemed_at: string | null;
  };
  benefit_claim?: {
    id: string;
    customer_id: string;
    benefit_type: string;
  };
}

export default function ValidatePage() {
  const { data: session }: any = useSession();
  const [scanState, setScanState] = useState<ScanState>("idle");
  const [mode, setMode] = useState<ScanMode>("camera");
  const [result, setResult] = useState<CouponResult | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [manualCode, setManualCode] = useState("");
  const [cameraError, setCameraError] = useState<string | null>(null);
  const scannerRef = useRef<any>(null);
  const mountedRef = useRef(true);

  useEffect(() => {
    mountedRef.current = true;
    return () => { mountedRef.current = false; };
  }, []);

  const validateCoupon = async (qrToken: string) => {
    setScanState("scanning");
    try {
      const apiUrl = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
      const res = await fetch(`${apiUrl}/v1/admin/coupons/validate`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${session?.accessToken}`,
        },
        body: JSON.stringify({ qr_token: qrToken }),
      });
      const data = await res.json();
      if (res.ok && data.success) {
        setResult(data);
        setScanState("result");
      } else {
        setError(data?.error?.message || data?.message || "Cupón inválido o ya canjeado");
        setScanState("error");
      }
    } catch {
      setError("Error de red al validar cupón");
      setScanState("error");
    }
  };

  const startCamera = async () => {
    setCameraError(null);
    try {
      // Dynamic import to avoid SSR issues
      const { Html5Qrcode } = await import("html5-qrcode");
      const scanner = new Html5Qrcode("qr-reader");
      scannerRef.current = scanner;

      await scanner.start(
        { facingMode: "environment" },
        { fps: 10, qrbox: { width: 250, height: 250 } },
        async (decodedText) => {
          try { await scanner.stop(); } catch {}
          scannerRef.current = null;
          validateCoupon(decodedText);
        },
        () => {} // frame-level errors, ignore
      );
      setScanState("scanning");
    } catch (err: any) {
      setCameraError(
        err?.message?.includes("NotAllowed") || err?.message?.includes("Permission")
          ? "Permiso de cámara denegado. Revisá la configuración del navegador."
          : "No se pudo acceder a la cámara. Probá con el modo manual."
      );
    }
  };

  const stopCamera = async () => {
    if (scannerRef.current) {
      try { await scannerRef.current.stop(); } catch {}
      scannerRef.current = null;
    }
  };

  // Cleanup on unmount
  useEffect(() => {
    return () => { stopCamera(); };
  }, []);

  const handleManualSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (manualCode.trim()) {
      validateCoupon(manualCode.trim());
    }
  };

  const resetScanner = () => {
    setResult(null);
    setError(null);
    setManualCode("");
    setScanState("idle");
    setCameraError(null);
  };

  const inputClass = "w-full bg-[var(--background)] border border-[var(--border)] rounded-lg p-2.5 text-sm focus:outline-none focus:border-[var(--brand)] focus:ring-1 focus:ring-[var(--brand)] transition-colors";

  return (
    <div className="text-white flex flex-col items-center">
      <h1 className="text-2xl font-bold mb-6 self-start">Validar Cupón</h1>

      {/* Mode selector */}
      {scanState === "idle" && (
        <div className="w-full max-w-md space-y-4">
          <div className="flex gap-2 bg-[var(--paper)] p-1 rounded-lg border border-[var(--border)]">
            <button
              type="button"
              onClick={() => setMode("camera")}
              className={`flex-1 py-2 px-3 rounded-md text-sm font-medium transition-colors ${
                mode === "camera"
                  ? "bg-[var(--brand)] text-black"
                  : "text-[var(--text-muted)] hover:text-white"
              }`}
            >
              📷 Cámara
            </button>
            <button
              type="button"
              onClick={() => setMode("manual")}
              className={`flex-1 py-2 px-3 rounded-md text-sm font-medium transition-colors ${
                mode === "manual"
                  ? "bg-[var(--brand)] text-black"
                  : "text-[var(--text-muted)] hover:text-white"
              }`}
            >
              ⌨️ Manual
            </button>
          </div>

          {mode === "camera" && (
            <div className="bg-[var(--paper)] p-6 rounded-xl border border-[var(--border)] flex flex-col items-center gap-4">
              <div id="qr-reader" className="w-full" />
              {cameraError && (
                <div className="bg-[var(--danger)]/10 border border-[var(--danger)]/40 rounded-lg p-3 text-sm text-[var(--danger)] w-full text-center">
                  {cameraError}
                </div>
              )}
              <button
                type="button"
                onClick={startCamera}
                className="w-full bg-[var(--brand)] text-black font-semibold p-2.5 rounded-lg hover:bg-[var(--brand-light)] transition-colors"
              >
                Iniciar Cámara
              </button>
              <p className="text-xs text-[var(--text-muted)] text-center">
                Apuntá la cámara al código QR del cupón del cliente
              </p>
            </div>
          )}

          {mode === "manual" && (
            <form onSubmit={handleManualSubmit} className="bg-[var(--paper)] p-6 rounded-xl border border-[var(--border)] flex flex-col gap-4">
              <div>
                <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">
                  Código del Cupón
                </label>
                <input
                  type="text"
                  className={`${inputClass} font-mono text-xs`}
                  value={manualCode}
                  onChange={(e) => setManualCode(e.target.value)}
                  placeholder="Pegá o escribí el código QR del cupón..."
                  required
                />
              </div>
              <button
                type="submit"
                disabled={!manualCode.trim()}
                className="bg-[var(--brand)] text-black font-semibold p-2.5 rounded-lg hover:bg-[var(--brand-light)] transition-colors disabled:opacity-50"
              >
                Validar Cupón
              </button>
            </form>
          )}
        </div>
      )}

      {/* Scanning state */}
      {scanState === "scanning" && (
        <div className="w-full max-w-md bg-[var(--paper)] p-6 rounded-xl border border-[var(--border)] flex flex-col items-center gap-4">
          {mode === "camera" && <div id="qr-reader" className="w-full" />}
          <div className="flex items-center gap-2 text-[var(--text-muted)]">
            <div className="animate-spin h-4 w-4 border-t-2 border-[var(--brand)] rounded-full" />
            <span className="text-sm">
              {mode === "camera" ? "Escaneando..." : "Validando..."}
            </span>
          </div>
        </div>
      )}

      {/* Success result */}
      {scanState === "result" && result && (
        <div className="w-full max-w-md bg-emerald-500/10 border border-emerald-500/30 rounded-xl p-6 flex flex-col items-center gap-3">
          <div className="w-12 h-12 rounded-full bg-emerald-500/20 flex items-center justify-center text-2xl">
            ✅
          </div>
          <h2 className="text-xl font-bold text-emerald-400">¡Cupón Canjeado!</h2>
          <p className="text-sm text-[var(--text-muted)]">Recompensa entregada exitosamente.</p>

          {result.coupon && (
            <div className="w-full mt-2 bg-black/20 rounded-lg p-3 space-y-1">
              <div className="flex justify-between text-xs">
                <span className="text-[var(--text-muted)]">Tipo</span>
                <span className="font-medium">{result.coupon.reward_type}</span>
              </div>
              <div className="flex justify-between text-xs">
                <span className="text-[var(--text-muted)]">Estado</span>
                <span className="font-medium text-emerald-400">{result.coupon.status}</span>
              </div>
            </div>
          )}

          <button
            onClick={resetScanner}
            className="mt-3 w-full px-6 py-2.5 bg-[var(--brand)] text-black font-semibold rounded-lg hover:bg-[var(--brand-light)] transition-colors"
          >
            Escanear Otro
          </button>
        </div>
      )}

      {/* Error result */}
      {scanState === "error" && (
        <div className="w-full max-w-md bg-red-500/10 border border-red-500/30 rounded-xl p-6 flex flex-col items-center gap-3">
          <div className="w-12 h-12 rounded-full bg-red-500/20 flex items-center justify-center text-2xl">
            ❌
          </div>
          <h2 className="text-xl font-bold text-red-400">Error</h2>
          <p className="text-sm text-[var(--text-muted)] text-center">{error}</p>
          <button
            onClick={resetScanner}
            className="mt-3 w-full px-6 py-2.5 bg-[var(--brand)] text-black font-semibold rounded-lg hover:bg-[var(--brand-light)] transition-colors"
          >
            Reintentar
          </button>
        </div>
      )}
    </div>
  );
}
