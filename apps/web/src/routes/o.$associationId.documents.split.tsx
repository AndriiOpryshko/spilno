import { createFileRoute } from '@tanstack/react-router';

import { SplitWindow } from '@/features/governance/documents/split-window';

const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export const Route = createFileRoute('/o/$associationId/documents/split')({
  // `ids` names the documents one file became, comma-separated (AC-82); `protocol` is where the split started.
  // Only ids: they become parts of addresses. `undefined` rather than no key: the router keeps a raw parameter.
  validateSearch: (search: Record<string, unknown>): { ids?: string; protocol?: string } => ({
    ids: typeof search.ids === 'string' ? [...new Set(search.ids.split(',').filter((id) => uuid.test(id)))].slice(0, 20).join(',') || undefined : undefined,
    protocol: typeof search.protocol === 'string' && uuid.test(search.protocol) ? search.protocol : undefined,
  }),
  component: SplitPage,
});

function SplitPage() {
  const { ids, protocol } = Route.useSearch();
  return <SplitWindow key={ids} ids={ids?.split(',') ?? []} protocol={protocol} />;
}
