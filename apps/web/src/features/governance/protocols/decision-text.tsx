import { Link } from '@tanstack/react-router';
import { useId, useLayoutEffect, useRef, useState } from 'react';

import type { AgendaItem, Protocol, TextFragment } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { Label } from '@/components/ui/label';
import { selectClass } from '@/components/ui/select-class';
import { Textarea } from '@/components/ui/textarea';
import { formatDate, formatUah, uk } from '@/i18n/uk';

import { documentTitle } from '../documents/shared';
import { SumDialog } from './sum-dialog';
import { editText, labelOf, outsideToken, splitTypedAmounts, tokenFor, toFragments, toText, type Tokens, type ValueFragment } from './tokens';

const t = uk.protocolPage;

export const isSum = (field: string): field is 'net' | 'vat' | 'total' => field === 'net' || field === 'vat' || field === 'total';

// The words of one fragment with the values of today: a slot shows its confirmed value, else the newest; a document
// shows the current card of its newest version.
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
    const card = item.documents.find((d) => d.id === fragment.document)?.document.card;
    if (!card) return t.missingValue;
    const { field } = fragment;
    if (isSum(field)) {
      const kopiyky = card[field].amount_kopiyky;
      return kopiyky === null ? t.missingValue : formatUah(kopiyky / 100);
    }
    if (field === 'date') return card.document_date ? formatDate(card.document_date) : t.missingValue;
    return card[field] ?? t.missingValue;
  }
  // A computed sum and a share are shown by the editor of the three texts (board-protocol T48).
  if (!('meeting' in fragment)) return t.missingValue;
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

// What «Вставити значення» offers: the values the cards of the item's documents and the meeting have (AC-59).
function offered(item: AgendaItem, protocol: Protocol): ValueFragment[] {
  const fields = ['total', 'net', 'vat', 'number', 'date', 'counterparty'] as const;
  const all: ValueFragment[] = [
    ...item.documents.flatMap((d) => fields.map((field) => ({ document: d.id, field }))),
    { meeting: 'date' },
    { meeting: 'chair' },
  ];
  return all.filter((f) => fragmentText(f, item, protocol) !== t.missingValue);
}

const chip = 'rounded border px-1';

// The text as it will read, with the values marked, sums that open their window and sums typed by hand.
function Shown({ value, item, protocol, onSum }: { value: TextFragment[]; item: AgendaItem; protocol: Protocol; onSum: (itemDocumentId: string) => void }) {
  return (
    <p className="text-sm leading-7 break-words whitespace-pre-wrap">
      {value.map((f, i) => {
        if ('text' in f) {
          return splitTypedAmounts(f.text).map((piece, n) =>
            piece.typed ? (
              <mark key={`${i}-${n}`} className="bg-warning-subtle text-foreground underline decoration-wavy">
                {piece.text}
              </mark>
            ) : (
              piece.text
            ),
          );
        }
        const words = fragmentText(f, item, protocol);
        const look = `${chip} ${words === t.missingValue ? 'border-warning bg-warning-subtle text-warning' : 'bg-muted'}`;
        if (!('document' in f) || !isSum(f.field)) {
          return (
            <span key={i} className={look}>
              {words}
            </span>
          );
        }
        const unconfirmed = words !== t.missingValue && item.documents.find((d) => d.id === f.document)?.document.card.amounts_state === 'needs_review';
        return (
          <span key={i}>
            <button type="button" aria-label={t.changeSum(words, labelOf(f, item))} className={`${look} cursor-pointer underline`} onClick={() => onSum(f.document)}>
              {words}
            </button>
            {unconfirmed && <span className="ml-1 rounded bg-warning-subtle px-1 text-xs text-warning">{t.unconfirmed}</span>}
          </span>
        );
      })}
    </p>
  );
}

export interface DecisionTextProps {
  associationId: string;
  protocol: Protocol;
  item: AgendaItem;
  value: TextFragment[];
  onChange: (value: TextFragment[]) => void;
  /** Id of the form the field belongs to. */
  form?: string;
  disabled?: boolean;
  error?: string;
}

// The editor of the decision text: a plain field where a value stands as a named token, and the text as it will read.
export function DecisionText({ associationId, protocol, item, value, onChange, form, disabled, error }: DecisionTextProps) {
  const id = useId();
  const field = useRef<HTMLTextAreaElement>(null);
  // Until the field had the cursor, a value goes to the end.
  const focused = useRef(false);
  const cursor = useRef<number>(null);
  const [chosen, setChosen] = useState('');
  const [sumOf, setSumOf] = useState<string>();
  // The tokens of the text being typed: a rename or a new link meanwhile only adds to them.
  const [kept, setKept] = useState<Tokens>(() => new Map());

  const typing = JSON.stringify(value) !== JSON.stringify(item.fragments);
  const tokens: Tokens = new Map(typing ? kept : []);
  const options = offered(item, protocol).map((fragment) => ({ fragment, token: tokenFor(tokens, fragment, item) }));
  const text = toText(value, tokens, item);
  const picked = options.find((o) => o.token === chosen);

  useLayoutEffect(() => {
    if (cursor.current === null) return;
    field.current?.focus();
    field.current?.setSelectionRange(cursor.current, cursor.current);
    cursor.current = null;
  });

  const write = (next: string) => {
    setKept(tokens);
    onChange(toFragments(next, tokens));
  };
  const insert = () => {
    if (!picked) return;
    const element = field.current!;
    const start = outsideToken(text, focused.current ? element.selectionStart : text.length, tokens);
    const end = outsideToken(text, focused.current ? element.selectionEnd : text.length, tokens);
    cursor.current = start + picked.token.length;
    setChosen('');
    write(text.slice(0, start) + picked.token + text.slice(end));
  };

  const empty = item.documents.filter((d) => !options.some((o) => 'document' in o.fragment && o.fragment.document === d.id));
  const typed = value.flatMap((f) => ('text' in f ? splitTypedAmounts(f.text).filter((p) => p.typed).map((p) => `«${p.text}»`) : []));
  const describedBy = error ? `${id}-error` : undefined;

  return (
    <div className="grid gap-2">
      <div className="flex items-center gap-1">
        <Label htmlFor={id}>{t.text}</Label>
        <InfoHint>{t.textHint}</InfoHint>
      </div>
      <Textarea
        ref={field}
        id={id}
        form={form}
        rows={4}
        disabled={disabled}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy}
        value={text}
        placeholder={t.textExample}
        onFocus={() => {
          focused.current = true;
        }}
        onChange={(e) => {
          const edit = editText(text, e.target.value, e.target.selectionEnd, tokens);
          if (edit.text !== e.target.value) cursor.current = edit.cursor;
          write(edit.text);
        }}
      />
      {error && (
        <p id={`${id}-error`} className="text-[13px] text-destructive">
          {error}
        </p>
      )}

      <div className="flex flex-wrap items-end gap-2">
        <div className="grid min-w-0 flex-1 basis-56 gap-1.5">
          <Label htmlFor={`${id}-insert`}>{t.insert}</Label>
          <select id={`${id}-insert`} className={selectClass} disabled={disabled} value={picked ? chosen : ''} onChange={(e) => setChosen(e.target.value)}>
            <option value="">{t.insertChoose}</option>
            {options.map((o) => (
              <option key={o.token} value={o.token}>
                {t.option(o.token.slice(1, -1), fragmentText(o.fragment, item, protocol))}
              </option>
            ))}
          </select>
        </div>
        <div className="flex items-center gap-1">
          <Button type="button" variant="outline" disabled={disabled || !picked} aria-describedby={picked ? undefined : `${id}-choose`} onClick={insert}>
            {t.insertDo}
          </Button>
          {!picked && <InfoHint id={`${id}-choose`}>{t.chooseFirst}</InfoHint>}
        </div>
      </div>
      {empty.map((d) => (
        <p key={d.id} role="note" className="rounded-md bg-warning-subtle px-3 py-2 text-[13px] break-words">
          {t.noValues(documentTitle(d.document))}{' '}
          <Link
            className="underline"
            aria-label={t.checkCardOf(documentTitle(d.document))}
            to="/o/$associationId/documents/$documentId"
            params={{ associationId, documentId: d.document.id }}
            search={{ protocol: protocol.id }}
          >
            {t.checkCard}
          </Link>
        </p>
      ))}

      {value.length > 0 && (
        <div role="group" aria-labelledby={`${id}-shown`} className="space-y-1 rounded-lg border p-3">
          <p id={`${id}-shown`} className="text-xs font-semibold text-muted-foreground">
            {t.asShown}
          </p>
          <Shown value={value} item={item} protocol={protocol} onSum={setSumOf} />
        </div>
      )}
      {typed.length > 0 && (
        <p role="note" className="rounded-md bg-warning-subtle px-3 py-2 text-[13px]">
          {t.typedSum(typed.join(', '))}
        </p>
      )}
      {sumOf && <SumDialog associationId={associationId} protocol={protocol} item={item} itemDocumentId={sumOf} onClose={() => setSumOf(undefined)} />}
    </div>
  );
}
