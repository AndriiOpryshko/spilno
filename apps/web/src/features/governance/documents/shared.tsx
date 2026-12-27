import { keepPreviousData, useInfiniteQuery, type QueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { cn } from 'cn';
import { Fragment, useEffect, useState } from 'react';

import { getGetDocumentQueryKey, getListDocumentsQueryKey, getListProtocolsQueryKey, listDocuments } from '@/api/gen/endpoints/governance/governance';
import type { DocumentAmountsState, DocumentUse, FileRef, DocumentCard, LibraryDocumentDetail, ListDocumentsParams } from '@/api/gen/model';
import { Badge } from '@/components/ui/badge';
import { formatDate, uk } from '@/i18n/uk';

// «Кошторис № 14» when the card has them, the file name otherwise.
export const documentTitle = ({ card, file }: { card: Pick<DocumentCard, 'kind' | 'number'>; file: FileRef }) =>
  [card.kind && uk.documents.kind[card.kind], card.number && `№ ${card.number}`].filter(Boolean).join(' ') || file.original_name;

// The value once it has stopped changing: a search is not sent for every keystroke.
export function useDebounced(value: string, delayMs = 300) {
  const [settled, setSettled] = useState(value);
  useEffect(() => {
    const timer = setTimeout(() => setSettled(value), delayMs);
    return () => clearTimeout(timer);
  }, [value, delayMs]);
  return settled;
}

export function useDocumentPages(associationId: string, params: ListDocumentsParams) {
  return useInfiniteQuery({
    queryKey: [...getListDocumentsQueryKey(associationId, params), 'pages'],
    queryFn: ({ pageParam, signal }) => listDocuments(associationId, { ...params, ...(pageParam && { cursor: pageParam }) }, { signal }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.data.next_cursor ?? undefined,
    // The shown rows stay until the answer to a new search arrives.
    placeholderData: keepPreviousData,
    retry: false,
  });
}

type Version = { id: string; previous_version_id?: string | null };

export function ProtocolLinks({ associationId, uses }: { associationId: string; uses: DocumentUse[] }) {
  return uses.map((use, i) => (
    <Fragment key={use.protocol_id}>
      {i > 0 && ', '}
      <Link className="underline" to="/o/$associationId/protocols/$protocolId" params={{ associationId, protocolId: use.protocol_id }}>
        {formatDate(use.meeting_date)}
      </Link>
    </Fragment>
  ));
}

// The version number of a document: how many documents lead to it through previous_version_id.
export function versionOf(doc: Version, all: Version[]) {
  let n = 1;
  let previous = doc.previous_version_id;
  while (previous && n <= all.length) {
    n += 1;
    previous = all.find((d) => d.id === previous)?.previous_version_id ?? null;
  }
  return n;
}

// Every cached query whose URL starts with that of one of the keys.
export const underKeys =
  (...keys: (readonly [string, ...unknown[]])[]) =>
  ({ queryKey }: { queryKey: readonly unknown[] }) =>
    keys.some(([prefix]) => String(queryKey[0]).startsWith(prefix));

const look: Record<DocumentAmountsState, string> = {
  no_card: 'bg-warning-subtle text-warning',
  needs_review: 'bg-warning-subtle text-warning',
  no_amounts: 'bg-muted text-foreground',
  confirmed: 'bg-success-subtle text-success',
};

export function StateBadge({ state }: { state: DocumentAmountsState }) {
  return (
    <Badge variant="ghost" className={cn('px-2.5', look[state])}>
      {uk.documents.state[state]}
    </Badge>
  );
}

// The library, the other versions and the protocols show the card too. Every protocol URL starts with the list's.
function invalidateShown(queryClient: QueryClient, associationId: string, except?: string) {
  const stale = underKeys(getListDocumentsQueryKey(associationId), getListProtocolsQueryKey(associationId));
  return queryClient.invalidateQueries({ predicate: (query) => query.queryKey[0] !== except && stale(query) });
}

// After a change: the answer becomes the document's cache entry and the rest is read again.
export function storeDocument(queryClient: QueryClient, associationId: string, response: { data: LibraryDocumentDetail }) {
  const detailKey = getGetDocumentQueryKey(associationId, response.data.id);
  // A read that started before this change would bring the old revision back. Cancelling takes effect at once.
  void queryClient.cancelQueries({ queryKey: detailKey, exact: true });
  queryClient.setQueryData(detailKey, response);
  void invalidateShown(queryClient, associationId, detailKey[0]);
}

// Its own entry is dropped, not read again: that would be a 404.
export function forgetDocument(queryClient: QueryClient, associationId: string, documentId: string) {
  const detailKey = getGetDocumentQueryKey(associationId, documentId);
  queryClient.removeQueries({ queryKey: detailKey });
  return invalidateShown(queryClient, associationId, detailKey[0]);
}

export const refreshDocuments = (queryClient: QueryClient, associationId: string) => invalidateShown(queryClient, associationId);
