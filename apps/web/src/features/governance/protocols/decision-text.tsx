import { useId } from 'react';

import type { AgendaItem, Protocol, TextFragment } from '@/api/gen/model';
import { InfoHint } from '@/components/ui/info-hint';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { formatDate, formatUah, uk } from '@/i18n/uk';

const t = uk.protocolPage;

// The words of one fragment with the values of today: a slot shows its confirmed value, else the newest.
export function fragmentText(fragment: TextFragment, item: AgendaItem, protocol: Protocol): string {
  if ('text' in fragment) return fragment.text;
  if ('slot' in fragment) {
    const slot = item.slots.find((s) => s.id === fragment.slot);
    const value = slot?.values.find((v) => v.id === slot.confirmation?.slot_value_id) ?? slot?.values[0];
    if (!value) return uk.decisionSlot.noValue;
    if (value.amount_kopiyky !== null) return formatUah(value.amount_kopiyky / 100);
    if (value.date_value !== null) {
      return value.date_end_value ? uk.decisionSlot.term(formatDate(value.date_value), formatDate(value.date_end_value)) : formatDate(value.date_value);
    }
    if (value.person_member_id !== null) {
      return protocol.roster_in_force.find((m) => m.id === value.person_member_id)?.full_name ?? uk.decisionSlot.unknownPerson;
    }
    return value.text_value ?? uk.decisionSlot.noValue;
  }
  if ('document' in fragment) {
    const card = item.documents.find((d) => d.id === fragment.document)?.text_card;
    if (!card) return t.missingValue;
    const { field } = fragment;
    if (field === 'net' || field === 'vat' || field === 'total') {
      const kopiyky = card[field].amount_kopiyky;
      return kopiyky === null ? t.missingValue : formatUah(kopiyky / 100);
    }
    if (field === 'date') return card.document_date ? formatDate(card.document_date) : t.missingValue;
    return card[field] ?? t.missingValue;
  }
  if (fragment.meeting === 'date') return formatDate(protocol.meeting.meeting_date);
  if (fragment.meeting === 'chair') return protocol.roster_in_force.find((m) => m.id === protocol.meeting.chair_board_member_id)?.full_name ?? t.missingValue;
  // Who is present is known only after the meeting.
  return '___';
}

// The text read-only, with real values.
export function RenderedText({ value, item, protocol }: { value: TextFragment[]; item: AgendaItem; protocol: Protocol }) {
  if (value.length === 0) return <p className="text-sm text-muted-foreground">{t.noText}</p>;
  return <p className="text-sm leading-6 break-words whitespace-pre-wrap">{value.map((f) => fragmentText(f, item, protocol)).join('')}</p>;
}

export interface DecisionTextProps {
  protocol: Protocol;
  item: AgendaItem;
  value: TextFragment[];
  onChange: (value: TextFragment[]) => void;
  /** Id of the form the field belongs to. */
  form?: string;
  disabled?: boolean;
  error?: string;
}

// The editor of the decision text. A plain field for now: a text that holds values is shown, not edited, so that
// nothing of it is lost.
export function DecisionText({ protocol, item, value, onChange, form, disabled, error }: DecisionTextProps) {
  const id = useId();
  if (!value.every((f) => 'text' in f)) {
    return (
      <div role="group" aria-labelledby={`${id}-label`} className="grid gap-1.5">
        <div className="flex items-center gap-1">
          <p id={`${id}-label`} className="text-sm font-medium">
            {t.text}
          </p>
          <InfoHint>{t.textWithValues}</InfoHint>
        </div>
        <RenderedText value={value} item={item} protocol={protocol} />
      </div>
    );
  }
  return (
    <div className="grid gap-1.5">
      <Label htmlFor={id}>{t.text}</Label>
      <Textarea
        id={id}
        form={form}
        rows={4}
        disabled={disabled}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${id}-error` : undefined}
        value={value.map((f) => ('text' in f ? f.text : '')).join('')}
        onChange={(e) => onChange(e.target.value ? [{ text: e.target.value }] : [])}
      />
      {error && (
        <p id={`${id}-error`} className="text-[13px] text-destructive">
          {error}
        </p>
      )}
    </div>
  );
}
