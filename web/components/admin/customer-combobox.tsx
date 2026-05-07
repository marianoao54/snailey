"use client";

import { useState, useRef, useEffect, useCallback } from "react";

interface Customer {
  id: string;
  first_name: string;
  last_name: string | null;
  phone: string;
  email: string | null;
}

interface CustomerComboboxProps {
  onSelect: (customerId: string) => void;
  selectedId?: string;
}

export default function CustomerCombobox({ onSelect, selectedId }: CustomerComboboxProps) {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<Customer[]>([]);
  const [loading, setLoading] = useState(false);
  const [open, setOpen] = useState(false);
  const [selected, setSelected] = useState<Customer | null>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const searchCustomers = useCallback(async (term: string) => {
    if (term.length < 2) {
      setResults([]);
      return;
    }
    setLoading(true);
    try {
      const res = await fetch(`/api/customers?search=${encodeURIComponent(term)}`);
      if (res.ok) {
        const data = await res.json();
        setResults((data ?? []).slice(0, 10));
      }
    } catch {
      setResults([]);
    } finally {
      setLoading(false);
    }
  }, []);

  const handleInputChange = (value: string) => {
    setQuery(value);
    setSelected(null);
    onSelect("");
    setOpen(true);

    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => searchCustomers(value), 300);
  };

  const handleSelect = (customer: Customer) => {
    setSelected(customer);
    setQuery("");
    setOpen(false);
    onSelect(customer.id);
  };

  const handleClear = () => {
    setSelected(null);
    setQuery("");
    onSelect("");
    setResults([]);
  };

  // Close dropdown on outside click
  useEffect(() => {
    const handleClickOutside = (e: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, []);

  const displayName = (c: Customer) => {
    const name = [c.first_name, c.last_name].filter(Boolean).join(" ");
    return name || "Sin nombre";
  };

  const inputClass = "w-full bg-[var(--background)] border border-[var(--border)] rounded-lg p-2.5 text-sm focus:outline-none focus:border-[var(--brand)] focus:ring-1 focus:ring-[var(--brand)] transition-colors";

  return (
    <div ref={containerRef} className="relative">
      {selected ? (
        <div className="flex items-center gap-2">
          <div className={`${inputClass} flex items-center justify-between`}>
            <div>
              <span className="font-medium">{displayName(selected)}</span>
              <span className="text-[var(--text-muted)] ml-2 text-xs">{selected.phone}</span>
            </div>
            <button
              type="button"
              onClick={handleClear}
              className="text-[var(--text-muted)] hover:text-white transition-colors text-lg leading-none"
            >
              ×
            </button>
          </div>
        </div>
      ) : (
        <input
          type="text"
          className={inputClass}
          placeholder="Buscar por nombre, teléfono o email..."
          value={query}
          onChange={(e) => handleInputChange(e.target.value)}
          onFocus={() => { if (query.length >= 2) setOpen(true); }}
        />
      )}

      {open && (
        <div className="absolute z-50 mt-1 w-full bg-[var(--paper)] border border-[var(--border)] rounded-lg shadow-xl max-h-60 overflow-y-auto">
          {loading && (
            <div className="p-3 text-sm text-[var(--text-muted)] flex items-center gap-2">
              <div className="animate-spin h-3.5 w-3.5 border-t-2 border-[var(--brand)] rounded-full" />
              Buscando...
            </div>
          )}
          {!loading && query.length >= 2 && results.length === 0 && (
            <div className="p-3 text-sm text-[var(--text-muted)]">
              No se encontraron clientes
            </div>
          )}
          {!loading && query.length < 2 && (
            <div className="p-3 text-sm text-[var(--text-muted)]">
              Escribí al menos 2 caracteres
            </div>
          )}
          {results.map((c) => (
            <button
              key={c.id}
              type="button"
              className="w-full text-left px-3 py-2.5 hover:bg-[var(--paper-hover)] transition-colors flex items-center justify-between gap-2 border-b border-[var(--border)] last:border-0"
              onClick={() => handleSelect(c)}
            >
              <span className="font-medium text-sm">{displayName(c)}</span>
              <span className="text-xs text-[var(--text-muted)] shrink-0">{c.phone}</span>
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
