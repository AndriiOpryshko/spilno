import { createFileRoute } from '@tanstack/react-router';

import { DocumentScreen } from '@/features/governance/documents/document-screen';

const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export const Route = createFileRoute('/o/$associationId/documents/$documentId')({
  // The protocol the card was opened from. Only an id: it becomes part of the «Назад до протоколу» address.
  // `undefined` rather than no key: the router keeps the raw parameter of a key that is left out.
  // `split` names the documents one file became, comma-separated: each page links to the others (AC-79).
  validateSearch: (search: Record<string, unknown>): { protocol?: string; split?: string } => ({
    protocol: typeof search.protocol === 'string' && uuid.test(search.protocol) ? search.protocol : undefined,
    split: typeof search.split === 'string' ? [...new Set(search.split.split(',').filter((id) => uuid.test(id)))].slice(0, 20).join(',') || undefined : undefined,
  }),
  component: DocumentPage,
});

function DocumentPage() {
  const { documentId } = Route.useParams();
  const { protocol, split } = Route.useSearch();
  return <DocumentScreen key={documentId} documentId={documentId} protocol={protocol} split={split?.split(',')} />;
}
