import { Link } from '@tanstack/react-router';
import { useState } from 'react';

import type { AgendaItem, Protocol, TextFragment } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { formatUah, uk } from '@/i18n/uk';

import { documentTitle } from '../documents/shared';
import { hundredths, percentText } from './computed';

const t = uk.protocolPage;
const c = t.calculation;

// A computed sum in a text: the value, and behind it how it was calculated (AC-85, AC-86). Every term leads to the
// sum window where the text can be changed (`onSum`), else to the card of its document.
export function ComputedSum({
  associationId,
  protocol,
  item,
  computed: { terms, share },
  words,
  name,
  className,
  onSum,
}: {
  associationId: string;
  protocol: Protocol;
  item: AgendaItem;
  computed: Extract<TextFragment, { computed: unknown }>['computed'];
  words: string;
  name: string;
  className: string;
  onSum?: (itemDocumentId: string) => void;
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button type="button" aria-label={t.howComputed(words, name)} className={`${className} cursor-pointer underline`} onClick={() => setOpen(true)}>
        {words}
      </button>
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="max-h-[90vh] max-w-lg overflow-y-auto">
          <DialogTitle>{c.title}</DialogTitle>
          <DialogDescription>{c.about}</DialogDescription>
          <ul className="space-y-2 text-sm">
            {terms.map((term, i) => {
              const linked = item.documents.find((d) => d.id === term.document);
              const sign = term.sign === 'minus' ? '− ' : i ? '+ ' : '';
              if (!linked) {
                return (
                  <li key={i}>
                    {sign}
                    {c.gone}
                  </li>
                );
              }
              const { card } = linked.document;
              const title = documentTitle(linked.document);
              const kopiyky = card[term.field].amount_kopiyky;
              return (
                <li key={i} className="flex flex-wrap items-center gap-x-3 gap-y-1">
                  <span className="min-w-0 break-words">
                    {sign}
                    {title}: {uk.documents.amount[term.field]} {kopiyky === null ? t.missingValue : formatUah(kopiyky / 100)}
                    {kopiyky !== null && card.amounts_state === 'needs_review' && ` (${t.unconfirmed})`}
                  </span>
                  {onSum ? (
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      aria-label={c.change(title)}
                      onClick={() => {
                        setOpen(false);
                        onSum(term.document);
                      }}
                    >
                      {c.changeShort}
                    </Button>
                  ) : (
                    <Link
                      className="underline"
                      aria-label={t.checkCardOf(title)}
                      to="/o/$associationId/documents/$documentId"
                      params={{ associationId, documentId: linked.document.id }}
                      search={{ protocol: protocol.id }}
                    >
                      {t.checkCard}
                    </Link>
                  )}
                </li>
              );
            })}
          </ul>
          {share && <p className="text-sm">{c.area(hundredths(share.part), hundredths(share.whole), percentText(share))}</p>}
          <p className="text-sm font-medium">{c.result(words)}</p>
          <Button type="button" variant="outline" onClick={() => setOpen(false)}>
            {c.close}
          </Button>
        </DialogContent>
      </Dialog>
    </>
  );
}
