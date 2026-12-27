import { useQueries } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';

import { getListProtocolsQueryOptions } from '@/api/gen/endpoints/governance/governance';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { Skeleton } from '@/components/ui/skeleton';
import { formatDate, uk } from '@/i18n/uk';

import { DeleteDraft } from '../drafts/delete-draft';
import { InlineAlert } from '../inline-alert';
import { ProtocolStateBadge } from '../protocol-state-badge';

const t = uk.registry.drafts;

// The API filters by one state, so each open state is its own request.
// shortcut: the newest 100 of each state, with no «показати ще»; page it when a board keeps more than that open.
const openStates = ['draft', 'ready_for_vote', 'ready_for_signing'] as const;

// The protocols that are not signed yet, above the registry of the signed ones: the way back to a чернетка.
export function OpenProtocols({ associationId }: { associationId: string }) {
  const queries = useQueries({
    queries: openStates.map((state) => getListProtocolsQueryOptions(associationId, { state, limit: 100 }, { query: { retry: false } })),
  });
  const items = queries.flatMap((q) => q.data?.data.items ?? []).sort((a, b) => b.created_at.localeCompare(a.created_at));
  const error = queries.find((q) => q.isError)?.error as { status?: number } | undefined;

  // A вимкнене ОСББ keeps only the registry open (ADR-0007); a lost session is answered by the registry below.
  if (error?.status === 401 || error?.status === 403) return null;
  return (
    <section aria-labelledby="open-protocols-title" className="space-y-3">
      <div className="flex items-center gap-1">
        <h2 id="open-protocols-title" className="text-lg font-semibold">
          {t.title}
        </h2>
        <InfoHint>{t.hint}</InfoHint>
      </div>
      {error ? (
        <InlineAlert
          title={t.failed}
          action={
            <Button variant="outline" onClick={() => queries.forEach((q) => void q.refetch())}>
              {uk.registry.retry}
            </Button>
          }
        />
      ) : queries.some((q) => q.isPending) ? (
        <Skeleton className="h-14 w-full rounded-lg" aria-busy />
      ) : items.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t.empty}</p>
      ) : (
        <ul aria-labelledby="open-protocols-title" className="overflow-hidden rounded-lg border bg-card">
          {items.map((p) => (
            <li key={p.id} className="flex flex-wrap items-center border-b pr-4 last:border-b-0">
              <Link
                to="/o/$associationId/protocols/$protocolId"
                params={{ associationId, protocolId: p.id }}
                className="flex min-w-0 flex-1 basis-72 flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 py-3 outline-none hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring"
              >
                <span className="min-w-0 space-y-1">
                  <span className="block text-sm font-medium">{p.case_titles.join(' · ') || t.untitled}</span>
                  <span className="block text-xs text-muted-foreground">
                    {p.number !== null && `${uk.registry.number(p.number)} · `}
                    {t.meeting(formatDate(p.meeting_date))}
                  </span>
                </span>
                <ProtocolStateBadge state={p.state} />
              </Link>
              <DeleteDraft associationId={associationId} protocol={p} label={uk.draft.remove.of(p.case_titles.join(' · ') || t.untitled)} />
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
