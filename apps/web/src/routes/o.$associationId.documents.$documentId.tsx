import { createFileRoute } from '@tanstack/react-router';

import { DocumentScreen } from '@/features/governance/documents/document-screen';

const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export const Route = createFileRoute('/o/$associationId/documents/$documentId')({
  // The protocol the card was opened from. Only an id: it becomes part of the «Назад до протоколу» address.
  // `undefined` rather than no key: the router keeps the raw parameter of a key that is left out.
  validateSearch: (search: Record<string, unknown>): { protocol?: string } => ({
    protocol: typeof search.protocol === 'string' && uuid.test(search.protocol) ? search.protocol : undefined,
  }),
  component: DocumentPage,
});

function DocumentPage() {
  const { documentId } = Route.useParams();
  const { protocol } = Route.useSearch();
  return <DocumentScreen key={documentId} documentId={documentId} protocol={protocol} />;
}
