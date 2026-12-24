import { createFileRoute } from '@tanstack/react-router';

import { DraftView } from '@/features/governance/drafts/draft-view';

export const Route = createFileRoute('/o/$associationId/protocols/$protocolId')({
  component: DraftPage,
});

function DraftPage() {
  const { associationId, protocolId } = Route.useParams();
  return <DraftView key={protocolId} associationId={associationId} protocolId={protocolId} />;
}
