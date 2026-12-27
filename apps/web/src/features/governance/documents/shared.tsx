import type { QueryClient } from '@tanstack/react-query';
import { cn } from 'cn';

import { getGetDocumentQueryKey, getListCasesQueryKey, getListDocumentsQueryKey, type uploadDocumentResponseSuccess } from '@/api/gen/endpoints/governance/governance';
import type { DocumentAmountsState, FileRef, DocumentCard } from '@/api/gen/model';
import { Badge } from '@/components/ui/badge';
import { uk } from '@/i18n/uk';

// «Кошторис № 14» when the card has them, the file name otherwise.
export const documentTitle = ({ card, file }: { card: DocumentCard; file: FileRef }) =>
  [card.kind && uk.documents.kind[card.kind], card.number && `№ ${card.number}`].filter(Boolean).join(' ') || file.original_name;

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
export function storeDocument(queryClient: QueryClient, associationId: string, response: uploadDocumentResponseSuccess | { data: uploadDocumentResponseSuccess['data'] }) {
  const detailKey = getGetDocumentQueryKey(associationId, response.data.id);
  queryClient.setQueryData(detailKey, response);
  const prefixes = [getListDocumentsQueryKey(associationId)[0], getListCasesQueryKey(associationId)[0]];
  void queryClient.invalidateQueries({
    predicate: ({ queryKey }) => queryKey[0] !== detailKey[0] && prefixes.some((prefix) => String(queryKey[0]).startsWith(prefix)),
  });
}
