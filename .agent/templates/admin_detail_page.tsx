/**
 * Admin detail / create / edit page template — Next.js 14 App Router.
 *
 * TEMPLATE USAGE:
 *   1. Copy to BOTH:
 *      - web/app/(admin)/admin/<features>/new/page.tsx (uses isNew=true)
 *      - web/app/(admin)/admin/<features>/[id]/page.tsx (uses isNew=false)
 *      Or share via a single component that branches on params.id === 'new'
 *   2. Replace <Feature> / <feature> / <features> placeholders globally
 *   3. Adjust the zod schema fields and form fields to match the entity
 *   4. The schema is the single source of truth for create + update + API typing
 *
 * Conventions (Snailey Walker specific):
 *   - 'use client' because of forms with state
 *   - One zod schema, exported, reused for create + update + API client typing
 *   - react-hook-form + zodResolver
 *   - Optimistic update on save (TanStack Query mutation)
 *   - Confirm dialog on delete (shadcn AlertDialog)
 *   - Success/error toasts via sonner
 *   - Spanish strings hardcoded
 *   - On 409 (duplicate phone/email), show inline error on the conflicting field
 */
'use client';

import { useEffect } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { useSession } from 'next-auth/react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog';
import { PageHeader } from '@/components/admin/page-header';
import { <feature>Api } from '@/lib/api/<feature>';

// --- Schema (single source of truth) ---
export const <feature>FormSchema = z.object({
  name: z.string().min(1, 'Requerido').max(120, 'Máximo 120 caracteres'),
  description: z.string().max(2000).optional().or(z.literal('')),
  // ... add fields per entity
});
export type <Feature>FormValues = z.infer<typeof <feature>FormSchema>;

export default function <Feature>DetailPage() {
  const router = useRouter();
  const params = useParams<{ id?: string }>();
  const { data: session } = useSession();
  const isNew = !params?.id || params.id === 'new';
  const qc = useQueryClient();

  const accessToken = session?.accessToken as string | undefined;

  const fetchQuery = useQuery({
    queryKey: ['<feature>', params?.id],
    queryFn: () => <feature>Api.get(accessToken!, params!.id!),
    enabled: !isNew && !!accessToken,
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
      isNew
        ? <feature>Api.create(accessToken!, values)
        : <feature>Api.update(accessToken!, params!.id!, values),
    onSuccess: (data) => {
      qc.invalidateQueries({ queryKey: ['<features>'] });
      toast.success(isNew ? '<Feature> creado' : 'Cambios guardados');
      if (isNew) {
        router.replace(`/admin/<features>/${data.id}`);
      }
    },
    onError: (err: any) => {
      // Handle 409 Conflict (e.g., duplicate phone/email) with inline field error
      if (err?.status === 409 && err?.field) {
        form.setError(err.field, { type: 'manual', message: err.message });
      } else {
        toast.error(err?.message ?? 'No se pudo guardar. Reintentá.');
      }
    },
  });

  const deleteMutation = useMutation({
    mutationFn: () => <feature>Api.delete(accessToken!, params!.id!),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['<features>'] });
      toast.success('<Feature> eliminado');
      router.replace('/admin/<features>');
    },
    onError: (err: any) =>
      toast.error(err?.message ?? 'No se pudo eliminar.'),
  });

  if (!isNew && fetchQuery.isLoading) {
    return <div className="text-muted-foreground">Cargando...</div>;
  }

  if (!accessToken) {
    return null; // Session loading or unauthenticated; layout handles redirect.
  }

  return (
    <div className="space-y-6 max-w-2xl">
      <PageHeader
        title={isNew ? 'Crear <feature>' : 'Editar <feature>'}
        description={
          isNew
            ? 'Completá los campos para registrar un nuevo <feature>.'
            : 'Modificá los datos del <feature>.'
        }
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
                <FormLabel>Nombre</FormLabel>
                <FormControl>
                  <Input {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name="description"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Descripción</FormLabel>
                <FormControl>
                  <Textarea rows={5} {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />

          <div className="flex items-center justify-between pt-4">
            <div className="flex gap-3">
              <Button type="submit" disabled={saveMutation.isPending}>
                {saveMutation.isPending ? 'Guardando...' : 'Guardar'}
              </Button>
              <Button
                type="button"
                variant="outline"
                onClick={() => router.back()}
              >
                Cancelar
              </Button>
            </div>

            {!isNew && (
              <AlertDialog>
                <AlertDialogTrigger asChild>
                  <Button type="button" variant="destructive">
                    Eliminar
                  </Button>
                </AlertDialogTrigger>
                <AlertDialogContent>
                  <AlertDialogHeader>
                    <AlertDialogTitle>¿Eliminar <feature>?</AlertDialogTitle>
                    <AlertDialogDescription>
                      Esta acción no se puede deshacer.
                    </AlertDialogDescription>
                  </AlertDialogHeader>
                  <AlertDialogFooter>
                    <AlertDialogCancel>Cancelar</AlertDialogCancel>
                    <AlertDialogAction onClick={() => deleteMutation.mutate()}>
                      Eliminar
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
