import { createFileRoute } from '@tanstack/react-router';

import { ProtocolsScreen } from '@/features/governance/protocols/protocols-screen';

export const Route = createFileRoute('/o/$associationId/protocols/')({
  component: ProtocolsScreen,
});
