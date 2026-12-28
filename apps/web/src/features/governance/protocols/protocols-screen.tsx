import { useInfiniteQuery } from '@tanstack/react-query';
import { Link, useNavigate, useParams } from '@tanstack/react-router';
import { useMemo, useState } from 'react';

import { getListProtocolsQueryKey, listProtocols } from '@/api/gen/endpoints/governance/governance';
import type { ProtocolSummary } from '@/api/gen/model';
import { TopBar } from '@/components/app-shell';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { Skeleton } from '@/components/ui/skeleton';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { AdminBoardHint } from '@/features/identity/shell/admin-board-hint';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { useRights } from '@/features/identity/shell/use-rights';
import { formatDate, uk } from '@/i18n/uk';

import { isDisabledProblem, useAssociationName } from '../association';
import { DeleteDraft } from '../drafts/delete-draft';
import { InlineAlert } from '../inline-alert';
import { ProtocolStateBadge } from '../protocol-state-badge';
import { emptyFilters, type FilterValues, invalidFields, isFiltered, type Search, toSearchParams } from '../registry/filters';
import { RegistryFilters } from '../registry/registry-filters';
import { EmptyRegistry, SignedDecisions } from '../registry/registry-screen';
import { StatusGlyph } from '../status-glyph';
import { isOpen } from './is-open';
import { NewProtocolDialog } from './new-protocol-dialog';
import { Renumber } from './renumber';

const t = uk.protocols;

// «Протоколи»: every protocol, and the decisions of the signed ones. One search serves both tabs and lives here,
// so it survives a switch; only the open tab is mounted and reads. The route remounts it for another association.
export function ProtocolsScreen({ tab }: { tab?: 'signed' }) {
  const { associationId } = useParams({ from: '/o/$associationId' });
  const associationName = useAssociationName(associationId);
  const navigate = useNavigate();
  const [form, setForm] = useState<FilterValues>(emptyFilters);
  const [applied, setApplied] = useState<FilterValues>(emptyFilters);
  const search: Search = { form, setForm, applied, apply: () => setApplied(form) };

  return (
    <>
      <TopBar crumbs={[{ label: t.title }]} associationName={associationName} />
      <div className="space-y-6 px-4 py-6 lg:px-8 lg:py-8">
        <h1 className="text-[26px] font-semibold lg:text-[28px]">{t.title}</h1>
        {/* Manual: focus alone, as on a return to the window after Back, must not navigate. */}
        <Tabs
          activationMode="manual"
          value={tab ?? 'all'}
          onValueChange={(next) => void navigate({ to: '/o/$associationId/protocols', params: { associationId }, search: next === 'signed' ? { tab: next } : {} })}
        >
          <TabsList aria-label={t.tabs.label}>
            <TabsTrigger value="all">{t.tabs.all}</TabsTrigger>
            <TabsTrigger value="signed">{t.tabs.signed}</TabsTrigger>
          </TabsList>
          <TabsContent value="all" className="mt-6 space-y-6">
            <AllProtocols associationId={associationId} search={search} />
          </TabsContent>
          <TabsContent value="signed" className="mt-6 space-y-6">
            <SignedDecisions associationId={associationId} search={search} />
          </TabsContent>
        </Tabs>
      </div>
    </>
  );
}

// Every protocol of the association, newest first as the API orders them: where the work starts (AC-55, AC-66).
function AllProtocols({ associationId, search: { form, setForm, applied, apply } }: { associationId: string; search: Search }) {
  const navigate = useNavigate();
  const [creating, setCreating] = useState(false);
  const { canEdit } = useRights(associationId);
  const params = useMemo(() => ({ ...toSearchParams(applied), state: applied.state || undefined }), [applied]);
  const query = useInfiniteQuery({
    queryKey: [...getListProtocolsQueryKey(associationId), 'pages', params],
    queryFn: ({ pageParam, signal }) => listProtocols(associationId, { limit: 100, ...params, ...(pageParam && { cursor: pageParam }) }, { signal }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.data.next_cursor ?? undefined,
    retry: false,
  });
  const items = useMemo(() => (query.data?.pages ?? []).flatMap((page) => page.data.items), [query.data]);
  const refused = invalidFields(query.error);
  const filtered = isFiltered(applied) || applied.state !== '';

  // A вимкнене ОСББ refuses this list; the layout's notice says why.
  if (isDisabledProblem(query.error)) return null;

  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-1">
          <h2 className="text-lg font-semibold">{t.list}</h2>
          <InfoHint>{t.hint}</InfoHint>
        </div>
        {/* A search on its way or refused leaves the button in place. */}
        {canEdit && (query.data || filtered) && <Button onClick={() => setCreating(true)}>{t.new}</Button>}
      </div>
      <AdminBoardHint associationId={associationId} />
      {creating && (
        <NewProtocolDialog
          associationId={associationId}
          onCreated={(protocolId) => void navigate({ to: '/o/$associationId/protocols/$protocolId', params: { associationId, protocolId } })}
          onClose={() => setCreating(false)}
        />
      )}

      <RegistryFilters withState values={form} onChange={setForm} onSubmit={apply} invalid={refused.fields} pending={query.isFetching && !query.isFetchingNextPage} />

      {/* It concerns every protocol, so a filter that finds nothing leaves it in place. */}
      {(items.length > 0 || filtered) && <Renumber associationId={associationId} />}

      {query.isPending && (
        <div className="space-y-2" aria-busy>
          {[0, 1, 2].map((i) => (
            <Skeleton key={i} className="h-14 w-full rounded-lg" />
          ))}
        </div>
      )}
      {query.isError && refused.invalid && <InlineAlert title={uk.registry.filters.invalidTitle}>{uk.registry.filters.invalidHint}</InlineAlert>}
      {query.isError && !refused.invalid && <RequestFallback error={query.error} onRetry={() => void query.refetch()} />}
      {query.isSuccess && items.length === 0 && filtered && <EmptyRegistry filtered />}
      {query.isSuccess && items.length === 0 && !filtered && (
        <div className="flex flex-col items-center gap-2 rounded-lg border bg-card px-6 py-8 text-center">
          <StatusGlyph state="neutral" />
          <p className="font-semibold">{t.empty}</p>
          {canEdit && <p className="text-[13px] text-muted-foreground">{t.emptyHint}</p>}
        </div>
      )}
      {/* A failed «Показати ще» or refetch keeps the loaded rows under the error. */}
      {items.length > 0 && <ProtocolList associationId={associationId} items={items} canEdit={canEdit} />}
      {query.hasNextPage && (
        <Button variant="outline" disabled={query.isFetchingNextPage} onClick={() => query.fetchNextPage()}>
          {query.isFetchingNextPage ? t.loadingMore : t.more}
        </Button>
      )}
    </>
  );
}

function ProtocolList({ associationId, items, canEdit }: { associationId: string; items: ProtocolSummary[]; canEdit: boolean }) {
  return (
    <ul aria-label={t.list} className="overflow-hidden rounded-lg border bg-card shadow-[0_1px_3px_rgba(22,22,40,0.05)]">
      {items.map((p) => {
        const name = p.agenda_subjects.join(' · ') || t.untitled;
        return (
          <li key={p.id} className="flex flex-wrap items-center border-b last:border-b-0">
            <Link
              to="/o/$associationId/protocols/$protocolId"
              params={{ associationId, protocolId: p.id }}
              className="flex min-w-0 flex-1 basis-72 flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 py-3 outline-none hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring"
            >
              <span className="min-w-0 space-y-1">
                <span className="block text-sm font-medium break-words">{name}</span>
                <span className="block text-xs text-muted-foreground">
                  {p.number !== null && `${uk.registry.number(p.number, p.paper_number)} · `}
                  {t.meeting(formatDate(p.meeting_date))}
                </span>
              </span>
              <ProtocolStateBadge state={p.state} />
            </Link>
            {canEdit && isOpen(p) && (
              <span className="px-4 py-2">
                <DeleteDraft associationId={associationId} protocol={p} label={uk.protocolPage.remove.of(name)} />
              </span>
            )}
          </li>
        );
      })}
    </ul>
  );
}
