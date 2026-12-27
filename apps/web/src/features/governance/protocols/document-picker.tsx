import { useState } from 'react';

import { useLinkAgendaItemDocuments } from '@/api/gen/endpoints/governance/governance';
import type { AgendaItem, Protocol } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogFooter, DialogTitleWithHint } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { formatUah, uk } from '@/i18n/uk';

import { documentTitle, StateBadge, useDebounced, useDocumentPages } from '../documents/shared';
import { Refused, useProtocolWrites } from './writes';

const t = uk.protocolPage;
const most = 20;

// «Вибрати із завантажених»: several documents of the library into one item (AC-58).
export function DocumentPicker({
  associationId,
  protocol,
  item,
  onClose,
}: {
  associationId: string;
  protocol: Protocol;
  item: AgendaItem;
  onClose: () => void;
}) {
  const [text, setText] = useState('');
  const q = useDebounced(text.trim());
  const query = useDocumentPages(associationId, q ? { q } : {});
  const documents = (query.data?.pages ?? []).flatMap((page) => page.data.items);
  const [chosen, setChosen] = useState<string[]>([]);
  const writes = useProtocolWrites(associationId, protocol.id);
  const link = useLinkAgendaItemDocuments({ mutation: writes.mutation });
  const linked = new Set(item.documents.map((d) => d.document.id));

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    link.mutate(
      {
        associationId,
        protocolId: protocol.id,
        agendaItemId: item.id,
        data: { protocol_revision: writes.latestRevision(protocol.revision), document_ids: chosen },
      },
      { onSuccess: onClose },
    );
  };

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90svh] overflow-y-auto">
        <DialogTitleWithHint hint={t.pickHint}>{t.pick}</DialogTitleWithHint>
        <form onSubmit={submit} className="grid gap-4">
          <Input type="search" aria-label={uk.documents.search} placeholder={uk.documents.search} maxLength={200} value={text} onChange={(e) => setText(e.target.value)} />
          {query.isError && <RequestFallback error={query.error} onRetry={() => void query.refetch()} />}
          {query.isSuccess && documents.length === 0 && <p className="text-sm text-muted-foreground">{q ? uk.documents.noMatch : uk.documents.empty}</p>}
          {documents.length > 0 && (
            <ul aria-label={uk.documents.title} className="divide-y rounded-lg border">
              {documents.map((d) => {
                const has = linked.has(d.id);
                const checked = chosen.includes(d.id);
                const total = d.card.total.amount_kopiyky;
                return (
                  <li key={d.id}>
                    <label className="flex flex-wrap items-center gap-2 px-3 py-2 text-sm">
                      <input
                        type="checkbox"
                        className="size-4 accent-primary"
                        checked={has || checked}
                        disabled={has || (!checked && chosen.length >= most)}
                        onChange={() => setChosen((ids) => (checked ? ids.filter((id) => id !== d.id) : [...ids, d.id]))}
                      />
                      <span className="min-w-0 flex-1 break-words">
                        {documentTitle(d)}
                        <span className="block text-xs text-muted-foreground">
                          {[d.card.counterparty, total !== null && uk.documents.total(formatUah(total / 100)), has && t.alreadyLinked].filter(Boolean).join(' · ')}
                        </span>
                      </span>
                      <StateBadge state={d.card.amounts_state} />
                    </label>
                  </li>
                );
              })}
            </ul>
          )}
          {query.hasNextPage && (
            <Button type="button" variant="outline" disabled={query.isFetchingNextPage} onClick={() => query.fetchNextPage()}>
              {query.isFetchingNextPage ? uk.documents.loadingMore : uk.documents.more}
            </Button>
          )}
          {chosen.length >= most && <p className="text-[13px] text-muted-foreground">{t.atMost(most)}</p>}
          <Refused error={link.error} onRetry={link.reset} />
          <DialogFooter>
            <Button type="button" variant="outline" onClick={onClose}>
              {t.cancel}
            </Button>
            <Button type="submit" disabled={chosen.length === 0 || link.isPending}>
              {t.addChosen(chosen.length)}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
