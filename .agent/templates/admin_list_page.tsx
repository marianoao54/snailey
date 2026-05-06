/**
 * Admin list page template — Next.js 14 App Router.
 *
 * TEMPLATE USAGE:
 *   1. Copy to: web/app/(admin)/admin/<feature>/page.tsx
 *   2. Replace <Feature> / <feature> / <features> placeholders globally
 *   3. Adjust columns array + filter fields to match the entity
 *   4. Add to sidebar nav in components/admin-sidebar.tsx
 *
 * Conventions:
 *   - Server component for initial render + SEO metadata
 *   - Client subcomponent (<FeatureTable>) for interactive table + filters
 *   - Data fetching via TanStack Query in client; SSR hydration not required for admin
 *   - Spanish strings via next-intl messages, never hard-coded
 *   - shadcn/ui Table + Input + Button + Select primitives
 */
import { Suspense } from 'react';
import Link from 'next/link';
import { getTranslations } from 'next-intl/server';

import { Button } from '@/components/ui/button';
import { PageHeader } from '@/components/admin/page-header';
import { TableSkeleton } from '@/components/admin/table-skeleton';
import { <Feature>Table } from './_components/<feature>-table';

export async function generateMetadata() {
  const t = await getTranslations('admin.<feature>');
  return { title: `${t('listTitle')} · Snailey Walker Admin` };
}

export default async function <Feature>ListPage() {
  const t = await getTranslations('admin.<feature>');

  return (
    <div className="space-y-6">
      <PageHeader
        title={t('listTitle')}
        description={t('listDescription')}
        action={
          <Button asChild>
            <Link href="/admin/<features>/new">{t('createButton')}</Link>
          </Button>
        }
      />

      <Suspense fallback={<TableSkeleton rows={10} />}>
        <<Feature>Table />
      </Suspense>
    </div>
  );
}
