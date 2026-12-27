import { useId } from 'react';

import type { BoardMember, CaseDocument, DecisionSlot, SlotValue } from '@/api/gen/model';
import { Badge } from '@/components/ui/badge';
import { formatDate, formatUah, uk } from '@/i18n/uk';

const t = uk.decisionSlot;

export interface SlotCardProps {
  slot: DecisionSlot;
  // The protocol's documents and roster, to name what a value points at.
  documents: CaseDocument[];
  members: BoardMember[];
}

// One слот рішення entered before the protocol page: its current value and the other values, read-only.
export function SlotCard({ slot, documents, members }: SlotCardProps) {
  const headingId = useId();
  const currentId = useId();
  const othersId = useId();

  // The confirmed value stays current while a newer one waits beside it (AC-28b); values are newest first.
  const current = slot.values.find((v) => v.id === slot.confirmation?.slot_value_id) ?? slot.values[0];
  const others = slot.values.filter((v) => v !== current);

  const write = (v: SlotValue) => {
    if (v.amount_kopiyky !== null) return money(v.amount_kopiyky, v.currency ?? 'UAH');
    if (v.text_value !== null) return v.text_value;
    if (v.date_value !== null) {
      return v.date_end_value !== null ? t.term(formatDate(v.date_value), formatDate(v.date_end_value)) : formatDate(v.date_value);
    }
    if (v.person_member_id !== null) return members.find((m) => m.id === v.person_member_id)?.full_name ?? t.unknownPerson;
    return t.noValue;
  };

  const show = (v: SlotValue) => {
    const document = documents.find((d) => d.id === v.source_document_id);
    return (
      <div className="min-w-0 space-y-1">
        <p className="text-[15px] leading-[22px] break-words">{write(v)}</p>
        <p className="text-xs leading-4 text-muted-foreground">
          {t.origin[v.origin]}
          {document && ` · ${t.document(document.file.original_name)}`}
        </p>
        {v.source_fragment && <blockquote className="border-l-2 pl-3 text-[13px] text-muted-foreground">{v.source_fragment}</blockquote>}
      </div>
    );
  };

  return (
    <section aria-labelledby={headingId} className="space-y-3 border-b px-4 py-4 last:border-b-0 md:px-6">
      <div className="flex flex-wrap items-center gap-2">
        <h4 id={headingId} className="text-sm font-semibold">
          {t.kind[slot.kind]}
        </h4>
        <Badge variant="outline">{t.status[slot.status]}</Badge>
      </div>

      <div role="group" aria-labelledby={currentId}>
        <p id={currentId} className="sr-only">
          {t.current}
        </p>
        {current ? show(current) : <p className="text-[15px] text-muted-foreground">{t.noValue}</p>}
      </div>

      {others.length > 0 && (
        <div className="space-y-2">
          <p id={othersId} className="text-xs font-medium text-muted-foreground">
            {t.others}
          </p>
          <ul aria-labelledby={othersId} className="space-y-3">
            {others.map((v) => (
              <li key={v.id}>{show(v)}</li>
            ))}
          </ul>
        </div>
      )}
    </section>
  );
}

const money = (kopiyky: number, currency: NonNullable<SlotValue['currency']>) =>
  currency === 'UAH' ? formatUah(kopiyky / 100) : new Intl.NumberFormat('uk-UA', { style: 'currency', currency }).format(kopiyky / 100);
