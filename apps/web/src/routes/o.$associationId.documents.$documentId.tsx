import { createFileRoute } from '@tanstack/react-router';

import { DocumentScreen } from '@/features/governance/documents/document-screen';

export const Route = createFileRoute('/o/$associationId/documents/$documentId')({
  component: DocumentPage,
});

function DocumentPage() {
  const { documentId } = Route.useParams();
  return <DocumentScreen key={documentId} documentId={documentId} />;
}
