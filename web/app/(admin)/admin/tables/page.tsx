"use client";

import { useEffect, useState, useCallback } from "react";
import { useSession } from "next-auth/react";
import { toast } from "sonner";
import { FileDown, Pencil, Plus, Trash2, X } from "lucide-react";

interface TableItem {
  id: string;
  name: string;
  zone: string;
  qr_token: string;
  created_at: string;
}

const ZONE_LABELS: Record<string, string> = {
  afuera: "Afuera",
  barra: "Barra",
  salon: "Salón",
};

export default function TablesPage() {
  const { data: session }: any = useSession();
  const [tables, setTables] = useState<TableItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [zoneFilter, setZoneFilter] = useState("");
  const [showModal, setShowModal] = useState(false);
  const [editingTable, setEditingTable] = useState<TableItem | null>(null);
  const [formName, setFormName] = useState("");
  const [formZone, setFormZone] = useState("");
  const [saving, setSaving] = useState(false);
  const [downloading, setDownloading] = useState(false);
  const [deleteConfirm, setDeleteConfirm] = useState<string | null>(null);

  const fetchTables = useCallback(async () => {
    setLoading(true);
    try {
      const res = await fetch("/api/tables");
      if (res.ok) setTables(await res.json());
    } catch {}
    setLoading(false);
  }, []);

  useEffect(() => { fetchTables(); }, [fetchTables]);

  const zones = Array.from(new Set(tables.map((t) => t.zone).filter(Boolean)));
  const filtered = zoneFilter ? tables.filter((t) => t.zone === zoneFilter) : tables;

  const openCreate = () => {
    setEditingTable(null);
    setFormName("");
    setFormZone("salon");
    setShowModal(true);
  };

  const openEdit = (table: TableItem) => {
    setEditingTable(table);
    setFormName(table.name);
    setFormZone(table.zone);
    setShowModal(true);
  };

  const handleSave = async () => {
    if (!formName.trim()) return;
    setSaving(true);
    try {
      if (editingTable) {
        const res = await fetch(`/api/tables?id=${editingTable.id}`, {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ name: formName.trim(), zone: formZone }),
        });
        if (res.ok) {
          toast.success("Mesa actualizada");
        } else {
          toast.error("Error al actualizar");
        }
      } else {
        const res = await fetch("/api/tables", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ name: formName.trim(), zone: formZone }),
        });
        if (res.ok) {
          toast.success("Mesa creada");
        } else {
          toast.error("Error al crear mesa");
        }
      }
      setShowModal(false);
      fetchTables();
    } catch {
      toast.error("Error de red");
    }
    setSaving(false);
  };

  const handleDelete = async (id: string) => {
    try {
      const res = await fetch(`/api/tables?id=${id}`, { method: "DELETE" });
      if (res.ok || res.status === 204) {
        toast.success("Mesa eliminada");
        fetchTables();
      } else {
        toast.error("Error al eliminar");
      }
    } catch {
      toast.error("Error de red");
    }
    setDeleteConfirm(null);
  };

  const handleDownloadPDF = async () => {
    setDownloading(true);
    try {
      const params = zoneFilter ? `&zone=${zoneFilter}` : "";
      const res = await fetch(`/api/tables?pdf=stickers${params}`);
      if (res.ok) {
        const blob = await res.blob();
        const url = URL.createObjectURL(blob);
        const a = document.createElement("a");
        a.href = url;
        a.download = "snailey-mesas-stickers.pdf";
        a.click();
        URL.revokeObjectURL(url);
        toast.success("PDF descargado");
      } else {
        toast.error("Error al generar PDF");
      }
    } catch {
      toast.error("Error de red");
    }
    setDownloading(false);
  };

  const inputClass = "w-full bg-[var(--background)] border border-[var(--border)] rounded-lg p-2.5 text-sm focus:outline-none focus:border-[var(--brand)] focus:ring-1 focus:ring-[var(--brand)] transition-colors";

  return (
    <div className="text-white">
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-2xl font-bold">Mesas</h1>
        <div className="flex gap-2">
          <button
            onClick={handleDownloadPDF}
            disabled={downloading}
            className="flex items-center gap-2 bg-[var(--paper)] border border-[var(--border)] text-[var(--text-muted)] px-4 py-2 rounded-lg font-medium hover:bg-[var(--paper-hover)] hover:text-white transition-colors text-sm disabled:opacity-50"
          >
            <FileDown size={16} />
            {downloading ? "Generando..." : "PDF de stickers"}
          </button>
          <button
            onClick={openCreate}
            className="flex items-center gap-2 bg-[var(--brand)] text-black px-4 py-2 rounded-lg font-semibold hover:bg-[var(--brand-light)] transition-colors text-sm"
          >
            <Plus size={16} />
            Agregar mesa
          </button>
        </div>
      </div>

      {/* Zone filter */}
      <div className="mb-4">
        <select
          className="bg-[var(--background)] border border-[var(--border)] rounded-lg p-2 text-sm focus:outline-none focus:border-[var(--brand)] w-48"
          value={zoneFilter}
          onChange={(e) => setZoneFilter(e.target.value)}
        >
          <option value="">Todas las zonas ({tables.length})</option>
          {zones.map((z) => (
            <option key={z} value={z}>
              {ZONE_LABELS[z] || z} ({tables.filter((t) => t.zone === z).length})
            </option>
          ))}
        </select>
      </div>

      <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] overflow-hidden">
        <table className="w-full text-left">
          <thead className="bg-black/30 text-[var(--text-muted)]">
            <tr>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Nombre</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">Zona</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider">QR Token</th>
              <th className="p-4 text-xs font-semibold uppercase tracking-wider w-24">Acciones</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr>
                <td colSpan={4} className="p-8 text-center">
                  <div className="animate-spin h-6 w-6 border-t-2 border-[var(--brand)] rounded-full mx-auto" />
                </td>
              </tr>
            ) : filtered.length === 0 ? (
              <tr>
                <td colSpan={4} className="p-8 text-center text-[var(--text-muted)]">
                  No hay mesas{zoneFilter ? " en esta zona" : ""}.
                </td>
              </tr>
            ) : (
              filtered.map((t) => (
                <tr key={t.id} className="border-t border-[var(--border)] hover:bg-[var(--paper-hover)] transition-colors">
                  <td className="p-4 font-medium text-sm">{t.name}</td>
                  <td className="p-4">
                    <span className="text-xs px-2 py-1 rounded-full bg-[var(--brand)]/10 text-[var(--brand)] font-medium">
                      {ZONE_LABELS[t.zone] || t.zone || "—"}
                    </span>
                  </td>
                  <td className="p-4 text-xs text-[var(--text-muted)] font-mono">
                    {t.qr_token.slice(0, 12)}...
                  </td>
                  <td className="p-4">
                    <div className="flex gap-1">
                      <button
                        onClick={() => openEdit(t)}
                        className="p-1.5 rounded-md hover:bg-[var(--background)] transition-colors text-[var(--text-muted)] hover:text-white"
                        title="Editar"
                      >
                        <Pencil size={14} />
                      </button>
                      {deleteConfirm === t.id ? (
                        <div className="flex items-center gap-1">
                          <button
                            onClick={() => handleDelete(t.id)}
                            className="text-xs bg-red-500 text-white px-2 py-1 rounded-md"
                          >
                            Confirmar
                          </button>
                          <button
                            onClick={() => setDeleteConfirm(null)}
                            className="text-xs text-[var(--text-muted)] px-1"
                          >
                            <X size={14} />
                          </button>
                        </div>
                      ) : (
                        <button
                          onClick={() => setDeleteConfirm(t.id)}
                          className="p-1.5 rounded-md hover:bg-red-500/10 transition-colors text-[var(--text-muted)] hover:text-red-400"
                          title="Eliminar"
                        >
                          <Trash2 size={14} />
                        </button>
                      )}
                    </div>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {/* Counts */}
      {!loading && (
        <p className="text-xs text-[var(--text-muted)] mt-3">
          {filtered.length} mesa{filtered.length !== 1 ? "s" : ""} {zoneFilter ? `en ${ZONE_LABELS[zoneFilter] || zoneFilter}` : "total"}
        </p>
      )}

      {/* Modal */}
      {showModal && (
        <div className="fixed inset-0 bg-black/60 flex items-center justify-center z-50 p-4" onClick={() => setShowModal(false)}>
          <div className="bg-[var(--paper)] rounded-xl border border-[var(--border)] p-6 w-full max-w-md" onClick={(e) => e.stopPropagation()}>
            <h2 className="text-lg font-bold mb-4">{editingTable ? "Editar Mesa" : "Nueva Mesa"}</h2>
            <div className="space-y-4">
              <div>
                <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">Nombre</label>
                <input
                  type="text"
                  className={inputClass}
                  value={formName}
                  onChange={(e) => setFormName(e.target.value)}
                  placeholder="Ej: Salón 20"
                  autoFocus
                />
              </div>
              <div>
                <label className="block text-sm mb-1.5 text-[var(--text-muted)] font-medium">Zona</label>
                <select
                  className={inputClass}
                  value={formZone}
                  onChange={(e) => setFormZone(e.target.value)}
                >
                  <option value="afuera">Afuera</option>
                  <option value="barra">Barra</option>
                  <option value="salon">Salón</option>
                </select>
              </div>
            </div>
            <div className="flex gap-2 mt-6">
              <button
                onClick={handleSave}
                disabled={saving || !formName.trim()}
                className="flex-1 bg-[var(--brand)] text-black font-semibold p-2.5 rounded-lg hover:bg-[var(--brand-light)] transition-colors disabled:opacity-50 text-sm"
              >
                {saving ? "Guardando..." : editingTable ? "Guardar Cambios" : "Crear Mesa"}
              </button>
              <button
                onClick={() => setShowModal(false)}
                className="flex-1 bg-[var(--background)] text-[var(--text-muted)] p-2.5 rounded-lg hover:bg-[var(--paper-hover)] transition-colors text-sm"
              >
                Cancelar
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
