import { Link } from '@tanstack/react-router';

import type { RegistryDecision } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { formatDate, formatUah, uk } from '@/i18n/uk';

interface RegistryResultsProps {
  associationId: string;
  items: RegistryDecision[];
  hasMore: boolean;
  loadingMore?: boolean;
  onMore: () => void;
}

export function RegistryResults({ associationId, items, hasMore, loadingMore = false, onMore }: RegistryResultsProps) {
  return (
    <div className="space-y-4">
      <ul aria-label={uk.registry.list} className="overflow-hidden rounded-lg border bg-card">
        {items.map((decision) => (
          <DecisionRow key={decision.agenda_item_id} associationId={associationId} decision={decision} />
        ))}
      </ul>
      {hasMore && (
        <Button variant="outline" disabled={loadingMore} onClick={onMore}>
          {loadingMore ? uk.registry.loadingMore : uk.registry.more}
        </Button>
      )}
    </div>
  );
}

function DecisionRow({ associationId, decision }: { associationId: string; decision: RegistryDecision }) {
  return (
    <li className="flex flex-wrap items-baseline gap-x-4 gap-y-1 border-b px-4 py-3 last:border-b-0">
      <span className="w-16 text-sm font-semibold tabular-nums">
        {uk.registry.number(decision.number)}
        {decision.paper_number !== decision.number && <span className="block text-xs font-normal text-muted-foreground">{uk.registry.paper(decision.paper_number)}</span>}
      </span>
      <span className="w-24 text-[13px] text-muted-foreground tabular-nums">{formatDate(decision.meeting_date)}</span>
      <div className="min-w-0 flex-1 basis-64">
        <Link to="/o/$associationId/registry/$protocolId" params={{ associationId, protocolId: decision.protocol_id }} className="text-sm font-medium underline-offset-2 hover:underline">
          {decision.subject}
        </Link>
        {decision.counterparty && <p className="text-[13px] text-muted-foreground">{decision.counterparty}</p>}
      </div>
      {decision.amount_kopiyky !== null && <span className="text-sm font-semibold tabular-nums">{formatUah(decision.amount_kopiyky / 100)}</span>}
    </li>
  );
}
