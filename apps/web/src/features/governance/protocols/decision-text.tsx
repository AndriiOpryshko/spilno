import { Link } from '@tanstack/react-router';
import { Fragment, useId, useLayoutEffect, useRef, useState } from 'react';

import type { AgendaItem, Protocol, TextFragment } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { Label } from '@/components/ui/label';
import { selectClass } from '@/components/ui/select-class';
import { Textarea } from '@/components/ui/textarea';
import { formatDate, formatUah, uk } from '@/i18n/uk';

import { documentTitle } from '../documents/shared';
import { ComputedSum } from './computed-sum';
import { amountInWords, computedSum, documentsOf, percentText } from './computed';
import { SumDialog } from './sum-dialog';
import { insertTable } from './tables';
import { TextBlocks } from './text-blocks';
import { editText, labelOf, outsideToken, shownWords, splitTypedAmounts, tokenFor, toFragments, toText, type Tokens, type ValueFragment } from './tokens';

const t = uk.protocolPage;

export const isSum = (field: string): field is 'net' | 'vat' | 'total' => field === 'net' || field === 'vat' || field === 'total';

const sumText = (kopiyky: number, inWords?: boolean) => `${formatUah(kopiyky / 100)}${inWords ? ` (${amountInWords(kopiyky)})` : ''}`;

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
      return kopiyky === null ? t.missingValue : sumText(kopiyky, fragment.in_words);
    }
    if (field === 'date') return card.document_date ? formatDate(card.document_date) : t.missingValue;
    return card[field] ?? t.missingValue;
  }
  if ('computed' in fragment) {
    const terms = fragment.computed.terms.map(({ document, field, sign }) => ({
      kopiyky: item.documents.find((d) => d.id === document)?.document.card[field].amount_kopiyky ?? null,
      sign,
    }));
    const kopiyky = computedSum(terms, fragment.computed.share);
    return kopiyky === null ? t.missingValue : sumText(kopiyky, fragment.in_words);
  }
  if ('share' in fragment) return percentText(fragment.share);
  if ('meeting' in fragment) {
    if (fragment.meeting === 'date') return formatDate(protocol.meeting.meeting_date);
    if (fragment.meeting === 'chair') return protocol.roster_in_force.find((m) => m.id === protocol.meeting.chair_board_member_id)?.full_name ?? t.missingValue;
    // Who is present is known only after the meeting.
    return '___';
  }
  return fragment satisfies never;
}

// A sum is unconfirmed while the card of any document it comes from is (AC-85).
const isUnconfirmed = (fragment: TextFragment, item: AgendaItem) =>
  documentsOf(fragment).some((id) => item.documents.find((d) => d.id === id)?.document.card.amounts_state === 'needs_review');

const chip = 'rounded border px-1';
const look = (words: string) => `${chip} ${words === t.missingValue ? 'border-warning bg-warning-subtle text-warning' : 'bg-muted'}`;
const unconfirmedMark = <span className="ml-1 rounded bg-warning-subtle px-1 text-xs text-warning">{t.unconfirmed}</span>;

type Shared = { associationId: string; item: AgendaItem; protocol: Protocol };

// The words of a text as TextBlocks takes them.
const piecesOf = (value: TextFragment[], shown: string[]) => value.map((f, at) => ({ text: shown[at]!, typed: 'text' in f, at }));

// The text read-only, with real values; a computed sum still says how it was calculated.
export function RenderedText({ value, associationId, item, protocol }: Shared & { value: TextFragment[] }) {
  if (value.length === 0) return <p className="text-sm text-muted-foreground">{t.noText}</p>;
  const shown = shownWords(value, (f) => fragmentText(f, item, protocol));
  return (
    <TextBlocks
      pieces={piecesOf(value, shown)}
      className="text-sm leading-6 break-words whitespace-pre-wrap"
      draw={({ text: words, at }, key) => {
        const f = value[at];
        if (!f || !('computed' in f)) return <Fragment key={key}>{words}</Fragment>;
        return (
          <span key={key}>
            <ComputedSum associationId={associationId} protocol={protocol} item={item} computed={f.computed} words={words} name={labelOf(f, item)} className={look(words)} />
            {words !== t.missingValue && isUnconfirmed(f, item) && unconfirmedMark}
          </span>
        );
      }}
    />
  );
}

// The three texts read-only. An empty «Розгляд» or «Запропонував» is not shown, so an earlier text reads as before;
// `headed` names «Вирішили» also when it stands alone.
export function ItemTexts({ texts, headed, ...shared }: Shared & { texts: Pick<AgendaItem, 'report_fragments' | 'motion_fragments' | 'fragments'>; headed?: boolean }) {
  const earlier = [
    [t.report, texts.report_fragments],
    [t.motion, texts.motion_fragments],
  ].filter(([, value]) => value!.length > 0) as [string, TextFragment[]][];
  const shown: [string, TextFragment[]][] = [...earlier, [t.text, texts.fragments]];
  return shown.map(([name, value]) => (
    <div key={name} className="space-y-1">
      {(headed || earlier.length > 0) && <h3 className="text-sm font-medium">{name}</h3>}
      <RenderedText value={value} {...shared} />
    </div>
  ));
}

// What «Вставити значення» offers: the values the cards of the item's documents and the meeting have (AC-59).
function offered(item: AgendaItem, protocol: Protocol): ValueFragment[] {
  const fields = ['total', 'net', 'vat', 'number', 'date', 'counterparty', 'counterparty_code'] as const;
  const all: ValueFragment[] = [
    ...item.documents.flatMap((d) => fields.map((field) => ({ document: d.id, field }))),
    { meeting: 'date' },
    { meeting: 'chair' },
  ];
  return all.filter((f) => fragmentText(f, item, protocol) !== t.missingValue);
}

// A remark has plain spaces and straight apostrophes; the text may not.
const wordsPattern = (words: string) =>
  words
    .replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
    .replace(/\s+/g, '\\s+')
    .replace(/['’ʼ]/g, "['’ʼ]");

// The given words marked in a plain piece of a text.
export function marked(text: string, words: string[]) {
  if (words.length === 0) return text;
  const pattern = new RegExp(`(${words.map(wordsPattern).join('|')})`);
  return text.split(pattern).map((piece, i) =>
    i % 2 ? (
      <mark key={i} className="bg-warning-subtle font-semibold text-foreground underline decoration-wavy">
        {piece}
      </mark>
    ) : (
      piece
    ),
  );
}

// The text as it will read, with the values marked, sums that open their window and sums typed by hand.
// Without `onSum` (a proposal) a sum only shows itself; `highlight` marks words to check.
export function Shown({
  value,
  associationId,
  item,
  protocol,
  onSum,
  highlight = [],
}: Shared & { value: TextFragment[]; onSum?: (itemDocumentId: string) => void; highlight?: string[] }) {
  const shown = shownWords(value, (f) => fragmentText(f, item, protocol));
  return (
    <TextBlocks
      pieces={piecesOf(value, shown)}
      className="text-sm leading-7 break-words whitespace-pre-wrap"
      draw={({ text: words, typed, at }, i) => {
        if (typed) {
          return splitTypedAmounts(words).map((piece, n) =>
            piece.typed ? (
              <mark key={`${i}-${n}`} className="bg-warning-subtle text-foreground underline decoration-wavy">
                {piece.text}
              </mark>
            ) : (
              <Fragment key={`${i}-${n}`}>{marked(piece.text, highlight)}</Fragment>
            ),
          );
        }
        const f = value[at]! as ValueFragment;
        const unconfirmed = words !== t.missingValue && isUnconfirmed(f, item);
        if ('computed' in f) {
          return (
            <span key={i}>
              <ComputedSum
                associationId={associationId}
                protocol={protocol}
                item={item}
                computed={f.computed}
                words={words}
                name={labelOf(f, item)}
                className={`${look(words)} cursor-pointer underline`}
                onSum={onSum}
              />
              {unconfirmed && unconfirmedMark}
            </span>
          );
        }
        if (!('document' in f) || !isSum(f.field) || !onSum) {
          return (
            <span key={i}>
              <span className={look(words)}>{words}</span>
              {/* Only a sum is confirmed: a number or a name from the card is not marked. */}
              {unconfirmed && 'document' in f && isSum(f.field) && unconfirmedMark}
            </span>
          );
        }
        return (
          <span key={i}>
            <button type="button" aria-label={t.changeSum(words, labelOf(f, item))} className={`${look(words)} cursor-pointer underline`} onClick={() => onSum(f.document)}>
              {words}
            </button>
            {unconfirmed && unconfirmedMark}
          </span>
        );
      }}
    />
  );
}

export interface DecisionTextProps {
  associationId: string;
  protocol: Protocol;
  item: AgendaItem;
  label: string;
  hint: string;
  placeholder: string;
  value: TextFragment[];
  /** The wording the server holds. */
  saved: TextFragment[];
  onChange: (value: TextFragment[]) => void;
  /** «Вирішили»: always open in full. The others are one line until they are written in. */
  main: boolean;
  /** Id of the form the field belongs to. */
  form?: string;
  disabled?: boolean;
  error?: string;
}

// The editor of one text of an item: a plain field where a value stands as a named token, and the text as it will read.
export function DecisionText({ associationId, protocol, item, label, hint, placeholder, value, saved, onChange, main, form, disabled, error }: DecisionTextProps) {
  const id = useId();
  const field = useRef<HTMLTextAreaElement>(null);
  // Until the field had the cursor, a value goes to the end.
  const focused = useRef(false);
  const cursor = useRef<number>(null);
  const [chosen, setChosen] = useState('');
  const [sumOf, setSumOf] = useState<string>();
  const [words, setWords] = useState(false);
  // The tokens of the text being typed: a rename or a new link meanwhile only adds to them.
  const [kept, setKept] = useState<Tokens>(() => new Map());

  const typing = JSON.stringify(value) !== JSON.stringify(saved);
  const [opened, setOpened] = useState(false);
  const full = main || opened || value.length > 0;
  const tokens: Tokens = new Map(typing ? kept : []);
  const options = offered(item, protocol).map((fragment) => ({ fragment, token: tokenFor(tokens, fragment, item) }));
  const text = toText(value, tokens, item);
  const picked = options.find((o) => o.token === chosen);
  const pickedSum = picked && 'document' in picked.fragment && isSum(picked.fragment.field) ? picked.fragment : undefined;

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
    const token = words && pickedSum ? tokenFor(tokens, { ...pickedSum, in_words: true }, item) : picked.token;
    cursor.current = start + token.length;
    setChosen('');
    setWords(false);
    write(text.slice(0, start) + token + text.slice(end));
  };

  const addTable = () => {
    const element = field.current!;
    const next = insertTable(text, outsideToken(text, focused.current ? element.selectionEnd : text.length, tokens));
    cursor.current = next.cursor;
    write(next.text);
  };

  const empty = item.documents.filter((d) => !options.some((o) => 'document' in o.fragment && o.fragment.document === d.id));
  const typed = value.flatMap((f) => ('text' in f ? splitTypedAmounts(f.text).filter((p) => p.typed).map((p) => `«${p.text}»`) : []));
  const describedBy = error ? `${id}-error` : undefined;

  return (
    <div className="grid gap-2">
      <div className="flex items-center gap-1">
        <Label htmlFor={id}>{label}</Label>
        <InfoHint>{hint}</InfoHint>
      </div>
      <Textarea
        ref={field}
        id={id}
        form={form}
        rows={main ? 4 : full ? 3 : 1}
        className={full ? undefined : 'min-h-9'}
        disabled={disabled}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy}
        value={text}
        placeholder={placeholder}
        onFocus={() => {
          focused.current = true;
          setOpened(true);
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

      {full && (
        <>
          <div className="flex flex-wrap items-end gap-2">
            <div className="grid min-w-0 flex-1 basis-56 gap-1.5">
              <Label htmlFor={`${id}-insert`}>{main ? t.insert : t.insertInto(label)}</Label>
              <select id={`${id}-insert`} className={selectClass} disabled={disabled} value={picked ? chosen : ''} onChange={(e) => setChosen(e.target.value)}>
                <option value="">{t.insertChoose}</option>
                {options.map((o) => (
                  <option key={o.token} value={o.token}>
                    {t.option(o.token.slice(1, -1), fragmentText(o.fragment, item, protocol))}
                  </option>
                ))}
              </select>
            </div>
            {pickedSum && (
              <label className="flex h-9 items-center gap-2 text-sm">
                <input type="checkbox" className="size-4 accent-primary" disabled={disabled} checked={words} onChange={(e) => setWords(e.target.checked)} />
                {t.insertWords}
              </label>
            )}
            <div className="flex items-center gap-1">
              <Button type="button" variant="outline" disabled={disabled || !picked} aria-label={main ? undefined : t.insertDoInto(label)} aria-describedby={picked ? undefined : `${id}-choose`} onClick={insert}>
                {t.insertDo}
              </Button>
              {!picked && <InfoHint id={`${id}-choose`}>{t.chooseFirst}</InfoHint>}
            </div>
            <Button type="button" variant="outline" disabled={disabled} aria-label={main ? undefined : t.insertTableInto(label)} onClick={addTable}>
              {t.insertTable}
            </Button>
          </div>
          {/* Said once for the item, under «Вирішили». */}
          {main &&
            empty.map((d) => (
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
        </>
      )}

      {value.length > 0 && (
        <div role="group" aria-labelledby={`${id}-shown`} className="space-y-1 rounded-lg border p-3">
          <p id={`${id}-shown`} className="text-xs font-semibold text-muted-foreground">
            {main ? t.asShown : t.asShownOf(label)}
          </p>
          <Shown value={value} associationId={associationId} item={item} protocol={protocol} onSum={setSumOf} />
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
