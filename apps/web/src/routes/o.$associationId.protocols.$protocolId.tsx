import { createFileRoute } from '@tanstack/react-router';

import { ProtocolPage } from '@/features/governance/protocols/protocol-page';

export const Route = createFileRoute('/o/$associationId/protocols/$protocolId')({
  component: Page,
});

function Page() {
  const { associationId, protocolId } = Route.useParams();
  return <ProtocolPage key={protocolId} associationId={associationId} protocolId={protocolId} />;
}
