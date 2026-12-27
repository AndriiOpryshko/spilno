import { Link } from '@tanstack/react-router';
import { useId, useRef, useState } from 'react';
import { flushSync } from 'react-dom';

import { useLinkAgendaItemDocuments, useUnlinkAgendaItemDocument } from '@/api/gen/endpoints/governance/governance';
import type { AgendaItem, AgendaItemDocument, LibraryDocumentDetail, Protocol, TextFragment } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { useRights } from '@/features/identity/shell/use-rights';
import { formatUah, uk } from '@/i18n/uk';

import { documentTitle, StateBadge } from '../documents/shared';
import { DocumentUpload } from '../documents/document-upload';
import { InlineAlert } from '../inline-alert';
import { documentsOf } from './computed';
import { isSum } from './decision-text';
import { DocumentPicker } from './document-picker';
import { Refused, useProtocolWrites } from './writes';

const t = uk.protocolPage;

const money = (kopiyky: number | null | undefined) => (kopiyky == null ? t.missingSum : formatUah(kopiyky / 100));

// «Документи пункту» (AC-58, AC-60, AC-61, AC-63). `typed` is the three texts on screen, saved or not.
export function ItemDocuments({
  associationId,
  protocol,
  item,
  typed,
}: {
  associationId: string;
  protocol: Protocol;
  item: AgendaItem;
  typed: TextFragment[];
}) {
  const headingId = useId();
  const writes = useProtocolWrites(associationId, protocol.id);
  const link = useLinkAgendaItemDocuments({ mutation: writes.mutation });
  const unlink = useUnlinkAgendaItemDocument({ mutation: writes.mutation });
  const [picking, setPicking] = useState(false);
  const [uploaded, setUploaded] = useState<LibraryDocumentDetail>();
  const [uploading, setUploading] = useState(false);
  const toggle = useRef<HTMLButtonElement>(null);
  const [inText, setInText] = useState(false);
  const draft = protocol.state === 'draft';
  const editable = useRights(associationId).canEdit && draft;
  const at = { associationId, protocolId: protocol.id, agendaItemId: item.id };

  const add = (document: LibraryDocumentDetail) =>
    link.mutate(
      { ...at, data: { protocol_revision: writes.latestRevision(protocol.revision), document_ids: [document.id] } },
      { onSuccess: () => setUploaded(undefined) },
    );

  // The toggle is hidden while the form is open: it is shown again before it takes the cursor back.
  const closeUpload = () => {
    flushSync(() => setUploading(false));
    toggle.current?.focus();
  };

  const drop = (itemDocumentId: string) => {
    unlink.reset();
    // A value typed and not yet saved is not known to the server.
    const used = typed.some((f) => documentsOf(f).includes(itemDocumentId));
    setInText(used);
    if (!used) unlink.mutate({ ...at, itemDocumentId, params: { protocol_revision: writes.latestRevision(protocol.revision) } });
  };

  return (
    // Not a region: every item has one with the same name.
    <div className="space-y-3">
      <div className="flex items-center gap-1">
        <h3 id={headingId} className="text-sm font-semibold">
          {t.documents}
        </h3>
        <InfoHint>{t.documentsHint}</InfoHint>
      </div>
      {item.documents.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t.noDocuments}</p>
      ) : (
        <ul aria-labelledby={headingId} className="divide-y rounded-lg border">
          {item.documents.map((linked) => (
            <li key={linked.id} className="space-y-2 px-3 py-2">
              <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                <div className="min-w-0 flex-1 basis-48">
                  <p className="text-sm font-medium break-words">{documentTitle(linked.document)}</p>
                  {linked.document.card.counterparty && <p className="text-xs break-words text-muted-foreground">{linked.document.card.counterparty}</p>}
                </div>
                <p className="text-sm">{t.total(money(linked.document.card.total.amount_kopiyky))}</p>
                <StateBadge state={linked.document.card.amounts_state} />
                <Link
                  className="text-sm underline"
                  aria-label={t.openDocument(documentTitle(linked.document))}
                  to="/o/$associationId/documents/$documentId"
                  params={{ associationId, documentId: linked.document.id }}
                  search={{ protocol: protocol.id }}
                >
                  {t.open}
                </Link>
                {editable && (
                  <Button size="sm" variant="outline" aria-label={t.unlinkLabel(documentTitle(linked.document))} disabled={unlink.isPending} onClick={() => drop(linked.id)}>
                    {t.unlink}
                  </Button>
                )}
              </div>
              {draft && <Notes associationId={associationId} protocolId={protocol.id} linked={linked} typed={typed} />}
            </li>
          ))}
        </ul>
      )}
      {inText && <InlineAlert title={t.refusal['governance.document_in_text']!} />}
      <Refused error={unlink.error} onRetry={unlink.reset} />

      {editable && (
        <>
          <div className="flex flex-wrap gap-2">
            <Button ref={toggle} variant="outline" hidden={uploading} aria-expanded={uploading} onClick={() => setUploading(true)}>
              {uk.documents.upload}
            </Button>
            <Button variant="outline" onClick={() => setPicking(true)}>
              {t.pick}
            </Button>
          </div>
          {uploading && (
            <DocumentUpload
              associationId={associationId}
              onCancel={closeUpload}
              onUploaded={(document) => {
                closeUpload();
                setUploaded(document);
                add(document);
              }}
            />
          )}
          {uploaded && link.isError && (
            <div className="space-y-2">
              <Refused error={link.error} onRetry={link.reset} />
              <InlineAlert
                title={t.notLinked(documentTitle(uploaded))}
                action={
                  <Button size="sm" variant="outline" disabled={link.isPending} onClick={() => add(uploaded)}>
                    {t.linkAgain}
                  </Button>
                }
              />
            </div>
          )}
          {picking && <DocumentPicker {...at} protocol={protocol} item={item} onClose={() => setPicking(false)} />}
        </>
      )}
    </div>
  );
}

// What is not confirmed in the text, and what changed under it since it was written.
function Notes({ associationId, protocolId, linked, typed }: { associationId: string; protocolId: string; linked: AgendaItemDocument; typed: TextFragment[] }) {
  const title = documentTitle(linked.document);
  const { card } = linked.document;
  const takesSum = (f: TextFragment) => {
    if ('document' in f) return f.document === linked.id && isSum(f.field) && card[f.field].amount_kopiyky != null;
    return 'computed' in f && f.computed.terms.some((term) => term.document === linked.id && card[term.field].amount_kopiyky != null);
  };
  const unconfirmed = card.amounts_state === 'needs_review' && typed.some(takesSum);
  return (
    <>
      {unconfirmed && (
        <p role="note" className="rounded-md bg-warning-subtle px-3 py-2 text-[13px]">
          {t.sumUnconfirmed(title)}{' '}
          <Link
            className="underline"
            aria-label={t.checkCardOf(title)}
            to="/o/$associationId/documents/$documentId"
            params={{ associationId, documentId: linked.document.id }}
            search={{ protocol: protocolId }}
          >
            {t.checkCard}
          </Link>
        </p>
      )}
      {linked.changed_amounts.map(({ amount, previous_kopiyky }) => (
        <p key={amount} role="note" className="rounded-md bg-warning-subtle px-3 py-2 text-[13px]">
          {t.changed(title, uk.documents.amount[amount], money(previous_kopiyky), card[amount].amount_kopiyky == null ? undefined : money(card[amount].amount_kopiyky))}
        </p>
      ))}
    </>
  );
}
