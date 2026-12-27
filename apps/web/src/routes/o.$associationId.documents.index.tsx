import { createFileRoute } from '@tanstack/react-router';

import { LibraryScreen } from '@/features/governance/documents/library-screen';

export const Route = createFileRoute('/o/$associationId/documents/')({
  component: LibraryScreen,
});
