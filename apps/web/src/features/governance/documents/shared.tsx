import type { QueryClient } from '@tanstack/react-query';
import { cn } from 'cn';

import { getGetDocumentQueryKey, getListCasesQueryKey, getListDocumentsQueryKey } from '@/api/gen/endpoints/governance/governance';
import type { DocumentAmountsState, FileRef, DocumentCard, LibraryDocumentDetail } from '@/api/gen/model';
import { Badge } from '@/components/ui/badge';
import { uk } from '@/i18n/uk';

// «Кошторис № 14» when the card has them, the file name otherwise.
export const documentTitle = ({ card, file }: { card: DocumentCard; file: FileRef }) =>
  [card.kind && uk.documents.kind[card.kind], card.number && `№ ${card.number}`].filter(Boolean).join(' ') || file.original_name;

type Version = { id: string; previous_version_id?: string | null };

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

// After a change: the answer becomes the document's cache entry; the library, the other versions and the
// справи (they list the same files) are read again.
export function storeDocument(queryClient: QueryClient, associationId: string, response: { data: LibraryDocumentDetail }) {
  const detailKey = getGetDocumentQueryKey(associationId, response.data.id);
  queryClient.setQueryData(detailKey, response);
  const stale = underKeys(getListDocumentsQueryKey(associationId), getListCasesQueryKey(associationId));
  void queryClient.invalidateQueries({ predicate: (query) => query.queryKey[0] !== detailKey[0] && stale(query) });
}
