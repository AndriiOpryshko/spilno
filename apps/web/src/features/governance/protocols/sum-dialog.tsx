import { useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';

import { useConfirmDocumentAmount, useGetDocument, useSaveDocumentCard } from '@/api/gen/endpoints/governance/governance';
import type { AgendaItem, DocumentCard, LibraryDocumentDetail, Protocol } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { InfoHint } from '@/components/ui/info-hint';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { formatUah, uk } from '@/i18n/uk';

import { amounts, cardRefusal, fromCard, readAmount, Sums, toInput, type Values } from '../documents/amounts';
import { documentTitle, ProtocolLinks, storeDocument } from '../documents/shared';
import { InlineAlert } from '../inline-alert';
import { useProtocolWrites } from './writes';

const t = uk.protocolPage.sumWindow;
const documents = uk.documents;

// The window that changes a sum of a text (AC-62): it writes the card of the document, the protocol stores nothing.
export function SumDialog({
  associationId,
  protocol,
  item,
  itemDocumentId,
  onClose,
}: {
  associationId: string;
  protocol: Protocol;
  item: AgendaItem;
  itemDocumentId: string;
  onClose: () => void;
}) {
  const id = useId();
  const queryClient = useQueryClient();
  const writes = useProtocolWrites(associationId, protocol.id);
  const linked = item.documents.find((d) => d.id === itemDocumentId);
  // The version the window works on; a newer one is taken only when asked, with the typed values dropped.
  const [documentId, setDocumentId] = useState(linked?.document.id ?? '');
  const query = useGetDocument(associationId, documentId, { query: { retry: false, enabled: !!documentId } });
  const detail = query.data?.data;
  // What the person types and the card they started from, as in the card form.
  const [draft, setDraft] = useState<{ base: DocumentCard; values: Values }>();
  const [unread, setUnread] = useState<string[]>([]);

  const mutation = {
    onSuccess: (response: { data: LibraryDocumentDetail }) => {
      storeDocument(queryClient, associationId, response);
      setDraft(undefined);
    },
    // A newer version appeared: the item has another document now.
    onError: (error: unknown) => {
      if (cardRefusal(error).code === 'governance.document_superseded') void writes.reread();
    },
  };
  const save = useSaveDocumentCard({ mutation });
  const confirm = useConfirmDocumentAmount({ mutation });
  const busy = save.isPending || confirm.isPending;
  const failed = (save.error ?? confirm.error) as unknown;
  const { gone, code, named, refusal } = cardRefusal(failed);
  const reset = () => {
    save.reset();
    confirm.reset();
  };

  if (!linked) return null;

  const loadCurrent = async () => {
    await writes.reread();
    if ((await query.refetch()).isError) return;
    setDocumentId(linked.document.id);
    setDraft(undefined);
    setUnread([]);
    reset();
  };

  const body = () => {
    if (query.isError) {
      const { status } = query.error as { status?: number };
      return status === 401 || status === 403 ? (
        <RequestFallback error={query.error} onRetry={() => void query.refetch()} />
      ) : (
        <InlineAlert
          title={t.loadError}
          action={
            <Button type="button" size="sm" variant="outline" onClick={() => void query.refetch()}>
              {t.retry}
            </Button>
          }
        />
      );
    }
    if (!detail) return <p className="text-sm text-muted-foreground">{documents.previewLoading}</p>;

    const base = draft?.base ?? detail.card;
    const saved = fromCard(base);
    const values = draft?.values ?? saved;
    const dirty = amounts.some((name) => values[name] !== saved[name]);
    const replaced = detail.superseded;
    const why = replaced ? documents.replaced : dirty ? undefined : t.unchanged;
    const errorOf = (field: string) => (unread.includes(field) ? documents.badAmount : named.includes(field) ? documents.fieldErrors[field] : undefined);
    const now = linked.document.card.total.amount_kopiyky;
    const others = detail.used_in.filter((u) => u.protocol_id !== protocol.id);
    const drafts = others.filter((u) => u.state === 'draft');
    const rest = others.filter((u) => u.state !== 'draft');

    const submit = (e: React.FormEvent) => {
      e.preventDefault();
      reset();
      const bad = amounts.filter((name) => readAmount(values[name]) === undefined).map((name) => `${name}_kopiyky`);
      setUnread(bad);
      // The operation replaces the whole card: everything but the sums goes back as it is.
      if (bad.length === 0) save.mutate({ associationId, documentId, data: toInput(base.revision, values) });
    };

    return (
      <>
        <form noValidate onSubmit={submit} className="grid gap-3">
          {now != null && <p className="text-sm">{t.now(formatUah(now / 100))}</p>}
          <Sums
            key={base.revision}
            id={id}
            base={base}
            values={values}
            dirty={dirty}
            replaced={replaced}
            busy={busy}
            errorOf={errorOf}
            memberName={(memberId) => protocol.roster_in_force.find((m) => m.id === memberId)?.full_name}
            onChange={(patch) => setDraft({ base, values: { ...values, ...patch } })}
            onConfirm={() => {
              reset();
              confirm.mutate({ associationId, documentId, data: { card_revision: base.revision, amount: 'all' } });
            }}
          />
          {gone && <RequestFallback error={failed} onRetry={reset} />}
          {!gone && refusal && (
            <InlineAlert
              title={refusal}
              action={
                (code === 'governance.document_card_conflict' || code === 'governance.document_superseded') && (
                  <Button type="button" size="sm" variant="outline" onClick={() => void loadCurrent()}>
                    {documents.loadCurrent}
                  </Button>
                )
              }
            />
          )}
          <div className="flex flex-wrap items-center gap-2">
            <Button type="submit" disabled={!!why || busy} aria-describedby={why ? `${id}-save-why` : undefined}>
              {save.isPending ? documents.saving : documents.save}
            </Button>
            {why && <InfoHint id={`${id}-save-why`}>{why}</InfoHint>}
            <Button type="button" variant="outline" onClick={onClose}>
              {t.close}
            </Button>
          </div>
        </form>
        <Link className="text-sm underline" to="/o/$associationId/documents/$documentId" params={{ associationId, documentId }} search={{ protocol: protocol.id }}>
          {t.openCard}
        </Link>
        {drafts.length > 0 && (
          <p className="text-sm">
            {t.drafts} <ProtocolLinks associationId={associationId} uses={drafts} />
          </p>
        )}
        {rest.length > 0 && (
          <p className="text-sm">
            {t.others} <ProtocolLinks associationId={associationId} uses={rest} />
          </p>
        )}
      </>
    );
  };

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90vh] max-w-lg overflow-y-auto">
        <DialogTitle className="break-words">{t.title(documentTitle(linked.document))}</DialogTitle>
        <DialogDescription asChild className="rounded-md bg-warning-subtle px-3 py-2 text-[13px] text-foreground">
          <p role="note">{t.warning}</p>
        </DialogDescription>
        {body()}
      </DialogContent>
    </Dialog>
  );
}
