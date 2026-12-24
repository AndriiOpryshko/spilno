import { createFileRoute } from '@tanstack/react-router';

import { uk } from '@/i18n/uk';

export const Route = createFileRoute('/o/$associationId/protocols/$protocolId')({
  component: DraftPage,
});

function DraftPage() {
  return <h1 className="px-4 py-6 text-[26px] font-semibold lg:px-8">{uk.draft.title}</h1>;
}
