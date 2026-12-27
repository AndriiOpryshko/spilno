import { keepPreviousData, useInfiniteQuery } from '@tanstack/react-query';
import { Link, useNavigate, useParams } from '@tanstack/react-router';
import { useEffect, useMemo, useState } from 'react';

import { getListDocumentsQueryKey, listDocuments } from '@/api/gen/endpoints/governance/governance';
import { DocumentKind, type LibraryDocument, type ListDocumentsParams } from '@/api/gen/model';
import { TopBar } from '@/components/app-shell';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { selectClass } from '@/components/ui/select-class';
import { Skeleton } from '@/components/ui/skeleton';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { formatDate, formatUah, uk } from '@/i18n/uk';

import { isDisabledProblem, useAssociationName } from '../association';
import { StatusGlyph } from '../status-glyph';
import { DocumentUpload } from './document-upload';
import { documentTitle, ProtocolLinks, StateBadge } from './shared';

const t = uk.documents;
const searchDelayMs = 300;

// The association's documents, the latest version of each (AC-45, AC-46, AC-53).
export function LibraryScreen() {
  const { associationId } = useParams({ from: '/o/$associationId' });
  const associationName = useAssociationName(associationId);
  const navigate = useNavigate();
  const [text, setText] = useState('');
  const [q, setQ] = useState('');
  const [kind, setKind] = useState<DocumentKind | ''>('');
  const [unconfirmed, setUnconfirmed] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => setQ(text.trim()), searchDelayMs);
    return () => clearTimeout(timer);
  }, [text]);

  const params: ListDocumentsParams = { ...(q && { q }), ...(kind && { kind }), ...(unconfirmed && { unconfirmed }) };
  const query = useInfiniteQuery({
    queryKey: [...getListDocumentsQueryKey(associationId, params), 'pages'],
    queryFn: ({ pageParam, signal }) => listDocuments(associationId, { ...params, ...(pageParam && { cursor: pageParam }) }, { signal }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.data.next_cursor ?? undefined,
    // The shown rows stay until the answer to a new search arrives.
    placeholderData: keepPreviousData,
    retry: false,
  });
  const items = useMemo(() => (query.data?.pages ?? []).flatMap((page) => page.data.items), [query.data]);
  const filtered = Object.keys(params).length > 0;
  const disabled = isDisabledProblem(query.error);

  return (
    <>
      <TopBar crumbs={[{ label: uk.nav.documents }]} associationName={associationName} />
      <div className="space-y-6 px-4 py-6 lg:px-8 lg:py-8">
        <h1 className="text-[26px] font-semibold lg:text-[28px]">{t.title}</h1>
        {!disabled && (
          <>
            <DocumentUpload
              associationId={associationId}
              onUploaded={(document) => void navigate({ to: '/o/$associationId/documents/$documentId', params: { associationId, documentId: document.id } })}
            />
            <div role="search" className="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center">
              <Input
                type="search"
                aria-label={t.search}
                placeholder={t.search}
                maxLength={200}
                className="sm:max-w-sm"
                value={text}
                onChange={(e) => setText(e.target.value)}
              />
              <select aria-label={t.type} className={`${selectClass} sm:w-auto`} value={kind} onChange={(e) => setKind(e.target.value as DocumentKind | '')}>
                <option value="">{t.allKinds}</option>
                {Object.values(DocumentKind).map((k) => (
                  <option key={k} value={k}>
                    {t.kind[k]}
                  </option>
                ))}
              </select>
              <Label className="flex min-h-9 items-center gap-2">
                <input type="checkbox" className="size-4 accent-primary" checked={unconfirmed} onChange={(e) => setUnconfirmed(e.target.checked)} />
                {t.unconfirmedOnly}
              </Label>
            </div>
          </>
        )}

        {query.isPending && (
          <div className="space-y-2" aria-busy>
            {[0, 1, 2].map((i) => (
              <Skeleton key={i} className="h-14 w-full rounded-lg" />
            ))}
          </div>
        )}
        {query.isError && !disabled && <RequestFallback error={query.error} onRetry={() => void query.refetch()} />}
        {query.isSuccess && !query.isPlaceholderData && items.length === 0 && (
          <div className="flex flex-col items-center gap-2 rounded-lg border bg-card px-6 py-8 text-center">
            <StatusGlyph state="neutral" />
            <p className="font-semibold">{filtered ? t.noMatch : t.empty}</p>
            <p className="text-[13px] text-muted-foreground">{filtered ? t.noMatchHint : t.emptyHint}</p>
          </div>
        )}
        {/* A failed «Показати ще» or refetch keeps the loaded rows under the error. */}
        {!disabled && items.length > 0 && (
          <ul aria-label={t.title} aria-busy={query.isPlaceholderData} className="overflow-hidden rounded-lg border bg-card shadow-[0_1px_3px_rgba(22,22,40,0.05)]">
            {items.map((d) => (
              <li key={d.id} className="flex flex-col border-b last:border-b-0 sm:flex-row sm:items-center">
                <DocumentRow document={d} associationId={associationId} />
                <p className="px-4 pb-3 text-xs sm:w-52 sm:py-3">
                  <span className="text-muted-foreground">{t.usedIn}: </span>
                  {d.used_in.length === 0 ? '—' : <ProtocolLinks associationId={associationId} uses={d.used_in} />}
                </p>
              </li>
            ))}
          </ul>
        )}
        {!disabled && query.hasNextPage && (
          <Button variant="outline" disabled={query.isFetchingNextPage} onClick={() => query.fetchNextPage()}>
            {query.isFetchingNextPage ? t.loadingMore : t.more}
          </Button>
        )}
      </div>
    </>
  );
}

function DocumentRow({ document, associationId }: { document: LibraryDocument; associationId: string }) {
  const { card } = document;
  const total = card.total.amount_kopiyky;
  const details = [card.counterparty, card.document_date && t.date(formatDate(card.document_date)), total !== null && t.total(formatUah(total / 100))].filter(Boolean);
  return (
    <Link
      to="/o/$associationId/documents/$documentId"
      params={{ associationId, documentId: document.id }}
      className="flex min-w-0 flex-1 flex-col gap-1 px-4 py-3 outline-none hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring sm:flex-row sm:items-center sm:justify-between sm:gap-3"
    >
      <span className="min-w-0 space-y-1">
        <span className="block text-sm font-medium break-words">{documentTitle(document)}</span>
        {details.length > 0 && <span className="block text-xs break-words text-muted-foreground">{details.join(' · ')}</span>}
      </span>
      <StateBadge state={card.amounts_state} />
    </Link>
  );
}
