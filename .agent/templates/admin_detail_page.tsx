/**
 * Admin detail/edit page template — Next.js 14 App Router.
 *
 * TEMPLATE USAGE:
 *   1. Copy to: web/app/(admin)/admin/<feature>/[id]/page.tsx
 *      (and a sibling new/page.tsx that uses the same form with no initial data)
 *   2. Replace <Feature> / <feature> placeholders globally
 *   3. Adjust the zod schema fields and form fields to match the entity
 *   4. The schema is co-located so the same one is used for create + update
 *
 * Conventions:
 *   - One zod schema, exported, reused for client validation AND API client typing
 *   - react-hook-form + zodResolver
 *   - Optimistic update on save (TanStack Query mutation)
 *   - Confirm dialog on delete (shadcn AlertDialog)
 *   - Success/error toasts via sonner
 */
'use client';

import { useEffect } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import {
  Form, FormControl, FormField, FormItem, FormLabel, FormMessage,
} from '@/components/ui/form';
import {
  AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent,
  AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle,
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog';
import { PageHeader } from '@/components/admin/page-header';
import { <feature>Api } from '@/lib/api/<feature>';

// --- Schema (single source of truth) ---
export const <feature>FormSchema = z.object({
  name: z.string().min(1, 'requerido').max(120),
  description: z.string().max(2000).optional().or(z.literal('')),
  // ... add fields per entity
});
export type <Feature>FormValues = z.infer<typeof <feature>FormSchema>;

export default function <Feature>DetailPage() {
  const t = useTranslations('admin.<feature>');
  const router = useRouter();
  const params = useParams<{ id: string }>();
  const isNew = params.id === 'new';
  const qc = useQueryClient();

  const fetchQuery = useQuery({
    queryKey: ['<feature>', params.id],
    queryFn: () => <feature>Api.get(params.id),
    enabled: !isNew,
  });

  const form = useForm<<Feature>FormValues>({
    resolver: zodResolver(<feature>FormSchema),
    defaultValues: { name: '', description: '' },
  });

  useEffect(() => {
    if (fetchQuery.data) {
      form.reset({
        name: fetchQuery.data.name,
        description: fetchQuery.data.description ?? '',
      });
    }
  }, [fetchQuery.data, form]);

  const saveMutation = useMutation({
    mutationFn: (values: <Feature>FormValues) =>
      isNew ? <feature>Api.create(values) : <feature>Api.update(params.id, values),
    onSuccess: (data) => {
      qc.invalidateQueries({ queryKey: ['<feature>'] });
      toast.success(t(isNew ? 'createSuccess' : 'updateSuccess'));
      if (isNew) router.replace(`/admin/<feature>/${data.id}`);
    },
    onError: (err) => toast.error((err as Error).message ?? t('saveError')),
  });

  const deleteMutation = useMutation({
    mutationFn: () => <feature>Api.delete(params.id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['<feature>'] });
      toast.success(t('deleteSuccess'));
      router.replace('/admin/<feature>');
    },
    onError: (err) => toast.error((err as Error).message ?? t('deleteError')),
  });

  if (!isNew && fetchQuery.isLoading) return null;

  return (
    <div className="space-y-6 max-w-2xl">
      <PageHeader
        title={isNew ? t('createTitle') : t('editTitle')}
        description={isNew ? t('createDescription') : t('editDescription')}
      />

      <Form {...form}>
        <form
          onSubmit={form.handleSubmit((values) => saveMutation.mutate(values))}
          className="space-y-5"
        >
          <FormField
            control={form.control}
            name="name"
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('field.name')}</FormLabel>
                <FormControl><Input {...field} /></FormControl>
                <FormMessage />
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name="description"
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('field.description')}</FormLabel>
                <FormControl><Textarea rows={5} {...field} /></FormControl>
                <FormMessage />
              </FormItem>
            )}
          />

          <div className="flex items-center justify-between pt-4">
            <Button type="submit" disabled={saveMutation.isPending}>
              {saveMutation.isPending ? t('saving') : t('save')}
            </Button>

            {!isNew && (
              <AlertDialog>
                <AlertDialogTrigger asChild>
                  <Button type="button" variant="destructive">{t('delete')}</Button>
                </AlertDialogTrigger>
                <AlertDialogContent>
                  <AlertDialogHeader>
                    <AlertDialogTitle>{t('deleteConfirmTitle')}</AlertDialogTitle>
                    <AlertDialogDescription>{t('deleteConfirmDescription')}</AlertDialogDescription>
                  </AlertDialogHeader>
                  <AlertDialogFooter>
                    <AlertDialogCancel>{t('cancel')}</AlertDialogCancel>
                    <AlertDialogAction onClick={() => deleteMutation.mutate()}>
                      {t('confirmDelete')}
                    </AlertDialogAction>
                  </AlertDialogFooter>
                </AlertDialogContent>
              </AlertDialog>
            )}
          </div>
        </form>
      </Form>
    </div>
  );
}
