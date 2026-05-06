/**
 * Client-side list table — companion to admin_list_page.tsx
 *
 * TEMPLATE USAGE:
 *   1. Copy to: web/app/(admin)/admin/<features>/_components/<feature>-table.tsx
 *   2. Replace <Feature> / <feature> / <features> placeholders
 *   3. Adjust `columns` to match the entity
 *   4. Adjust filter dropdown options (this template has a generic filter)
 *
 * Conventions (Snailey Walker specific):
 *   - 'use client' because we need state for search/filter/pagination
 *   - TanStack Query with keepPreviousData for smooth pagination UX
 *   - Cursor-based pagination (NOT offset)
 *   - Debounced search 300ms
 *   - Empty state, loading skeleton, error toast all handled
 *   - Spanish strings hardcoded
 */
'use client';

import { useState } from 'react';
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import Link from 'next/link';
import { Search } from 'lucide-react';
import { toast } from 'sonner';

import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { Button } from '@/components/ui/button';
import { EmptyState } from '@/components/admin/empty-state';
import { TableSkeleton } from '@/components/admin/table-skeleton';
import { useDebounced } from '@/lib/hooks/use-debounced';
import { <feature>Api } from '@/lib/api/<feature>';

interface Props {
  accessToken: string;
}

export function <Feature>Table({ accessToken }: Props) {
  const [search, setSearch] = useState('');
  const [filter, setFilter] = useState<string>('all');
  const [cursor, setCursor] = useState<string | undefined>(undefined);
  const debouncedSearch = useDebounced(search, 300);

  const query = useQuery({
    queryKey: ['<features>', { search: debouncedSearch, filter, cursor }],
    queryFn: () =>
      <feature>Api.list(accessToken, {
        search: debouncedSearch,
        filter: filter === 'all' ? undefined : filter,
        cursor,
        limit: 20,
      }),
    placeholderData: keepPreviousData,
  });

  if (query.isError) {
    toast.error('No se pudieron cargar los <features>. Reintentá en unos segundos.');
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center gap-3 flex-wrap">
        <div className="relative flex-1 min-w-[200px] max-w-md">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 size-4 text-muted-foreground" />
          <Input
            value={search}
            onChange={(e) => {
              setSearch(e.target.value);
              setCursor(undefined);
            }}
            placeholder="Buscar..."
            className="pl-9"
          />
        </div>

        <Select
          value={filter}
          onValueChange={(v) => {
            setFilter(v);
            setCursor(undefined);
          }}
        >
          <SelectTrigger className="w-[200px]">
            <SelectValue placeholder="Filtrar" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">Todos</SelectItem>
            {/* Add entity-specific filter options here */}
          </SelectContent>
        </Select>
      </div>

      {query.isLoading ? (
        <TableSkeleton rows={5} />
      ) : query.data?.items.length === 0 ? (
        <EmptyState
          title="Aún no hay <features> registrados"
          description="Empezá creando el primero."
          action={
            <Button asChild>
              <Link href="/admin/<features>/new">Crear primer <feature></Link>
            </Button>
          }
        />
      ) : (
        <>
          <Table>
            <TableHeader>
              <TableRow>
                {/* Adjust columns per entity */}
                <TableHead>Nombre</TableHead>
                <TableHead>Creado</TableHead>
                <TableHead className="text-right" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {query.data?.items.map((item: any) => (
                <TableRow key={item.id}>
                  <TableCell className="font-medium">{item.name}</TableCell>
                  <TableCell className="text-muted-foreground">
                    {new Intl.DateTimeFormat('es-AR', { dateStyle: 'medium' }).format(
                      new Date(item.created_at),
                    )}
                  </TableCell>
                  <TableCell className="text-right">
                    <Button asChild variant="ghost" size="sm">
                      <Link href={`/admin/<features>/${item.id}`}>Ver</Link>
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>

          {query.data?.next_cursor && (
            <div className="flex justify-end">
              <Button
                variant="outline"
                onClick={() => setCursor(query.data!.next_cursor)}
                disabled={query.isFetching}
              >
                {query.isFetching ? 'Cargando...' : 'Cargar más'}
              </Button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
