/**
 * Client-side list table — companion to admin_list_page.tsx
 *
 * TEMPLATE USAGE:
 *   1. Copy to: web/app/(admin)/admin/<feature>/_components/<feature>-table.tsx
 *   2. Replace <Feature> / <feature> placeholders
 *   3. Adjust `columns` to match the entity
 *   4. Adjust filter fields (search field is generic; add status/tier filters as needed)
 */
'use client';

import { useState } from 'react';
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { Search } from 'lucide-react';

import { Input } from '@/components/ui/input';
import {
  Table, TableBody, TableCell, TableHead, TableHeader, TableRow,
} from '@/components/ui/table';
import { Button } from '@/components/ui/button';
import { EmptyState } from '@/components/admin/empty-state';
import { <feature>Api } from '@/lib/api/<feature>';
import { useDebounced } from '@/lib/hooks/use-debounced';

export function <Feature>Table() {
  const t = useTranslations('admin.<feature>');
  const [search, setSearch] = useState('');
  const [cursor, setCursor] = useState<string | undefined>(undefined);
  const debouncedSearch = useDebounced(search, 300);

  const query = useQuery({
    queryKey: ['<feature>', { search: debouncedSearch, cursor }],
    queryFn: () => <feature>Api.list({ search: debouncedSearch, cursor, limit: 20 }),
    placeholderData: keepPreviousData,
  });

  return (
    <div className="space-y-4">
      <div className="flex items-center gap-3">
        <div className="relative flex-1 max-w-sm">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 size-4 text-muted-foreground" />
          <Input
            value={search}
            onChange={(e) => { setSearch(e.target.value); setCursor(undefined); }}
            placeholder={t('searchPlaceholder')}
            className="pl-9"
          />
        </div>
      </div>

      {query.isLoading ? null : query.data?.items.length === 0 ? (
        <EmptyState
          title={t('emptyTitle')}
          description={t('emptyDescription')}
          action={<Button asChild><Link href="/admin/<feature>/new">{t('createButton')}</Link></Button>}
        />
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t('col.name')}</TableHead>
              <TableHead>{t('col.createdAt')}</TableHead>
              <TableHead className="text-right" />
            </TableRow>
          </TableHeader>
          <TableBody>
            {query.data?.items.map((item) => (
              <TableRow key={item.id}>
                <TableCell className="font-medium">{item.name}</TableCell>
                <TableCell className="text-muted-foreground">
                  {new Intl.DateTimeFormat('es-AR', { dateStyle: 'medium' }).format(new Date(item.created_at))}
                </TableCell>
                <TableCell className="text-right">
                  <Button asChild variant="ghost" size="sm">
                    <Link href={`/admin/<feature>/${item.id}`}>{t('viewAction')}</Link>
                  </Button>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}

      {query.data?.next_cursor && (
        <div className="flex justify-end">
          <Button variant="outline" onClick={() => setCursor(query.data.next_cursor)}>
            {t('loadMore')}
          </Button>
        </div>
      )}
    </div>
  );
}
