"use client";

import { useRouter } from "next/navigation";
import PublishButton from "@/components/admin/publish-button";

interface EventRowsClientProps {
  events: any[];
  token: string;
}

export function EventRowsClient({ events, token }: EventRowsClientProps) {
  const router = useRouter();

  return (
    <tbody>
      {events.map((e: any) => (
        <tr
          key={e.id}
          className="border-t border-[var(--border)] hover:bg-[var(--paper-hover)] transition-colors cursor-pointer group"
          onClick={() => router.push(`/admin/events/${e.id}`)}
        >
          <td className="p-4 text-sm">
            {new Date(e.starts_at).toLocaleString()}
          </td>
          <td className="p-4 font-medium group-hover:text-[var(--brand)] transition-colors">
            {e.title}
          </td>
          <td className="p-4 text-sm text-[var(--text-muted)]">
            {e.location || "Snailey Walker"}
          </td>
          <td className="p-4" onClick={(ev) => ev.stopPropagation()}>
            <PublishButton eventId={e.id} isPublished={e.is_published} token={token} />
          </td>
        </tr>
      ))}
      {events.length === 0 && (
        <tr>
          <td colSpan={4} className="p-8 text-center text-[var(--text-muted)]">
            No hay eventos creados.
          </td>
        </tr>
      )}
    </tbody>
  );
}
