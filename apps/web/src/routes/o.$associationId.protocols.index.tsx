import { createFileRoute } from '@tanstack/react-router';

import { ProtocolsScreen } from '@/features/governance/protocols/protocols-screen';

export const Route = createFileRoute('/o/$associationId/protocols/')({
  // The first tab is the address without a `tab`.
  validateSearch: (s: Record<string, unknown>): { tab?: 'signed' } => ({ tab: s.tab === 'signed' ? s.tab : undefined }),
  component: ProtocolsPage,
});

function ProtocolsPage() {
  const { associationId } = Route.useParams();
  return <ProtocolsScreen key={associationId} tab={Route.useSearch().tab} />;
}
