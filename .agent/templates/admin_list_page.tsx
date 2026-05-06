/**
 * Admin list page template — Next.js 14 App Router (Server Component).
 *
 * TEMPLATE USAGE:
 *   1. Copy to: web/app/(admin)/admin/<features>/page.tsx
 *   2. Replace <Feature> / <feature> / <features> placeholders globally
 *   3. Adjust the SSR fetch to call your API client
 *   4. Pair with admin_list_table.tsx for the interactive client side
 *   5. Sidebar link should already exist; if not, add to admin-sidebar.tsx
 *
 * Conventions (Snailey Walker specific):
 *   - Server component for initial render + auth check
 *   - Uses getServerSession(authOptions) from web/lib/auth.ts (NOT bare getServerSession)
 *   - Uses INTERNAL_API_URL || NEXT_PUBLIC_API_URL fallback chain (SSR fetch from inside Docker)
 *   - Spanish strings hardcoded in es-AR (i18n is TECH_DEBT)
 *   - shadcn/ui Button, PageHeader, TableSkeleton primitives
 *   - Suspense boundary so the table can stream while the rest renders
 */
import { Suspense } from 'react';
import Link from 'next/link';
import { redirect } from 'next/navigation';
import { getServerSession } from 'next-auth';

import { authOptions } from '@/lib/auth';
import { Button } from '@/components/ui/button';
import { PageHeader } from '@/components/admin/page-header';
import { TableSkeleton } from '@/components/admin/table-skeleton';
import { <Feature>Table } from './_components/<feature>-table';

export const metadata = {
  title: '<Features> · Snailey Walker Admin',
};

// Force dynamic rendering — page reads from session and live DB.
export const dynamic = 'force-dynamic';

export default async function <Feature>ListPage() {
  const session = await getServerSession(authOptions);
  if (!session?.accessToken) {
    redirect('/login');
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="<Features>"
        description="Gestioná los <features> registrados en el sistema."
        action={
          <Button asChild>
            <Link href="/admin/<features>/new">Crear <feature></Link>
          </Button>
        }
      />

      <Suspense fallback={<TableSkeleton rows={10} />}>
        <<Feature>Table accessToken={session.accessToken} />
      </Suspense>
    </div>
  );
}
