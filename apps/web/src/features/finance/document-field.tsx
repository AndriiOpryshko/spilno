// One document of the library: the chosen one as a link to its page, and the picker that changes it.
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';

import { useGetDocument } from '@/api/gen/endpoints/governance/governance';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogFooter, DialogTitleWithHint } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { documentTitle, StateBadge, useDebounced, useDocumentPages } from '@/features/governance/documents/shared';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { formatUah, uk } from '@/i18n/uk';

const t = uk.fund;

export function DocumentField({
  associationId,
  label,
  value,
  error,
  canWrite,
  onChange,
}: {
  associationId: string;
  label: string;
  // The document's id, '' for none.
  value: string;
  error?: string;
  canWrite: boolean;
  onChange: (id: string) => void;
}) {
  const id = useId();
  const [picking, setPicking] = useState(false);
  const query = useGetDocument(associationId, value, { query: { retry: false, enabled: !!value } });
  const chosen = value ? query.data?.data : undefined;

  return (
    <div role="group" aria-labelledby={id} aria-describedby={error ? `${id}-error` : undefined} className="grid gap-1.5">
      <span id={id} className="text-sm font-medium">
        {label}
      </span>
      <div className="flex flex-wrap items-center gap-2 text-sm">
        {!value && <span className="text-muted-foreground">{t.notPicked}</span>}
        {chosen && (
          <Link className="min-w-0 break-words underline" to="/o/$associationId/documents/$documentId" params={{ associationId, documentId: value }}>
            {documentTitle(chosen)}
          </Link>
        )}
        {value && !chosen && <span className="text-muted-foreground">{query.isError ? t.unreadableDocument : t.loadingDocument}</span>}
        {canWrite && (
          <Button type="button" size="sm" variant="outline" aria-describedby={id} onClick={() => setPicking(true)}>
            {value ? t.change : t.pick}
          </Button>
        )}
        {canWrite && value && (
          <Button type="button" size="sm" variant="ghost" aria-describedby={id} onClick={() => onChange('')}>
            {t.remove}
          </Button>
        )}
      </div>
      {error && (
        <p id={`${id}-error`} className="text-[13px] text-destructive">
          {error}
        </p>
      )}
      {picking && (
        <Picker
          associationId={associationId}
          title={label}
          value={value}
          onPick={(picked) => {
            onChange(picked);
            setPicking(false);
          }}
          onClose={() => setPicking(false)}
        />
      )}
    </div>
  );
}

// No form of its own: it is rendered inside the settings' one.
function Picker({
  associationId,
  title,
  value,
  onPick,
  onClose,
}: {
  associationId: string;
  title: string;
  value: string;
  onPick: (id: string) => void;
  onClose: () => void;
}) {
  const [text, setText] = useState('');
  const q = useDebounced(text.trim());
  const query = useDocumentPages(associationId, q ? { q } : {});
  const documents = (query.data?.pages ?? []).flatMap((page) => page.data.items);

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90svh] overflow-y-auto">
        <DialogTitleWithHint hint={t.documentsHint}>{title}</DialogTitleWithHint>
        <Input type="search" aria-label={uk.documents.search} placeholder={uk.documents.search} maxLength={200} value={text} onChange={(e) => setText(e.target.value)} />
        {query.isError && <RequestFallback error={query.error} onRetry={() => void query.refetch()} />}
        {query.isSuccess && documents.length === 0 && <p className="text-sm text-muted-foreground">{q ? uk.documents.noMatch : uk.documents.empty}</p>}
        {documents.length > 0 && (
          <ul aria-label={uk.documents.title} className="divide-y rounded-lg border">
            {documents.map((d) => {
              const total = d.card.total.amount_kopiyky;
              return (
                <li key={d.id}>
                  <button
                    type="button"
                    aria-current={d.id === value ? true : undefined}
                    className="flex w-full flex-wrap items-center gap-2 px-3 py-2 text-left text-sm hover:bg-muted aria-[current]:bg-muted"
                    onClick={() => onPick(d.id)}
                  >
                    <span className="min-w-0 flex-1 break-words">
                      {documentTitle(d)}
                      <span className="block text-xs text-muted-foreground">
                        {[d.card.counterparty, total !== null && uk.documents.total(formatUah(total / 100))].filter(Boolean).join(' · ')}
                      </span>
                    </span>
                    <StateBadge state={d.card.amounts_state} />
                  </button>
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
        <DialogFooter>
          <Button type="button" variant="outline" onClick={onClose}>
            {uk.protocolPage.cancel}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
