// A value in the decision text stands in the text field as a named token, `[Кошторис № 14: Сума до сплати]`. The state is
// always the fragments; these functions write them as that text and read it back.
import type { AgendaItem, TextFragment } from '@/api/gen/model';
import { uk } from '@/i18n/uk';

import { documentTitle } from '../documents/shared';
import { percentText } from './computed';

const t = uk.protocolPage.token;

export type ValueFragment = Exclude<TextFragment, { text: string }>;
export type Tokens = Map<string, ValueFragment>;

type Computed = Extract<TextFragment, { computed: unknown }>['computed'];

export const inWords = (f: ValueFragment) => 'in_words' in f && !!f.in_words;

// A sum in words and the same sum in digits are two tokens.
const keyOf = (f: ValueFragment): string => `${valueKey(f)}${inWords(f) ? ':words' : ''}`;

const valueKey = (f: ValueFragment): string => {
  if ('document' in f) return `d:${f.document}:${f.field}`;
  if ('slot' in f) return `s:${f.slot}`;
  if ('meeting' in f) return `m:${f.meeting}`;
  if ('computed' in f) {
    const { terms, share } = f.computed;
    return `c:${terms.map((x) => `${x.sign}:${x.document}:${x.field}`).join()}:${share?.part}/${share?.whole}`;
  }
  if ('share' in f) return `p:${f.share.part}/${f.share.whole}`;
  return f satisfies never;
};

const titleOf = (itemDocumentId: string, item: AgendaItem) => {
  const linked = item.documents.find((d) => d.id === itemDocumentId);
  return linked ? documentTitle(linked.document) : t.document;
};

// «Сума: Рахунок № 7 + Рахунок № 8». Up to three documents are named, so that the token stays readable.
function computedLabel({ terms, share }: Computed, item: AgendaItem) {
  const named = terms.slice(0, 3).map((term, i) => {
    const sign = term.sign === 'minus' ? '− ' : i ? '+ ' : '';
    return `${sign}${titleOf(term.document, item)}${term.field === 'total' ? '' : ` (${t.field[term.field]})`}`;
  });
  if (terms.length > named.length) named.push(t.more(terms.length - named.length));
  return `${share ? t.shareOf : t.sum}: ${named.join(' ')}`;
}

export function labelOf(f: ValueFragment, item: AgendaItem): string {
  return inWords(f) ? t.inWords(valueLabel(f, item)) : valueLabel(f, item);
}

function valueLabel(f: ValueFragment, item: AgendaItem): string {
  if ('meeting' in f) return t.meeting[f.meeting];
  if ('computed' in f) return computedLabel(f.computed, item);
  if ('share' in f) return t.percent(percentText(f.share));
  if ('slot' in f) {
    const kind = item.slots.find((s) => s.id === f.slot)?.kind;
    return t.earlier(kind ? uk.decisionSlot.kind[kind] : t.value);
  }
  if ('document' in f) return `${titleOf(f.document, item)}: ${t.field[f.field]}`;
  return f satisfies never;
}

// The token of a value. One already given stays, whatever the document is called now; a new one never takes the
// name of another.
export function tokenFor(tokens: Tokens, fragment: ValueFragment, item: AgendaItem) {
  for (const [token, f] of tokens) if (keyOf(f) === keyOf(fragment)) return token;
  const label = labelOf(fragment, item).replace(/\[/g, '(').replace(/\]/g, ')').replace(/\s*[\r\n]+\s*/g, ' ');
  let token = `[${label}]`;
  for (let n = 2; tokens.has(token); n++) token = `[${label} (${n})]`;
  tokens.set(token, fragment);
  return token;
}

export const toText = (fragments: TextFragment[], tokens: Tokens, item: AgendaItem) =>
  fragments.map((f) => ('text' in f ? f.text : tokenFor(tokens, f, item))).join('');

const bracketed = /(\[[^[\]\r\n]*\])/;

// What is not a known token, a damaged one too, is plain text.
export function toFragments(text: string, tokens: Tokens): TextFragment[] {
  const out: TextFragment[] = [];
  for (const piece of text.split(bracketed)) {
    const value = tokens.get(piece);
    const last = out.at(-1);
    if (value) out.push(value);
    else if (piece && last && 'text' in last) out[out.length - 1] = { text: last.text + piece };
    else if (piece) out.push({ text: piece });
  }
  return out;
}

// What an edit of the field leaves. A token it cuts into goes whole and what was typed stays. `cursor` is where the
// field has it after the edit: among repeated characters it tells which ones changed.
export function editText(before: string, after: string, cursor: number, tokens: Tokens) {
  let suffix = 0;
  while (suffix < Math.min(before.length, after.length - cursor) && before.at(-1 - suffix) === after.at(-1 - suffix)) suffix++;
  let start = 0;
  while (start < Math.min(before.length, after.length) - suffix && before[start] === after[start]) start++;
  let end = before.length - suffix;

  const spans: [number, number][] = [];
  let at = 0;
  for (const piece of before.split(bracketed)) {
    if (tokens.has(piece)) spans.push([at, at + piece.length]);
    at += piece.length;
  }
  // A pasted token may begin or end like the one it replaces: what they share was typed too.
  const known = [...tokens.keys()];
  for (const [a, b] of spans) {
    if (a < start && start < b && known.some((k) => after.startsWith(k, a))) start = a;
    const tail = after.slice(0, after.length - (before.length - b));
    if (a < end && end < b && known.some((k) => tail.endsWith(k))) end = b;
  }
  const typed = after.slice(start, after.length - (before.length - end));
  for (const [a, b] of spans) {
    if (a < end && b > start) {
      start = Math.min(a, start);
      end = Math.max(b, end);
    }
  }
  return { text: before.slice(0, start) + typed + before.slice(end), cursor: start + typed.length };
}

// Nothing is inserted into the middle of a token.
export function outsideToken(text: string, position: number, tokens: Tokens) {
  let start = 0;
  for (const piece of text.split(bracketed)) {
    const end = start + piece.length;
    if (position > start && position < end && tokens.has(piece)) return end;
    start = end;
  }
  return position;
}

// The rule of HasTypedAmount (services/core/internal/governance/domain/decision_text.go), taking the whole number
// with its digit groups and decimals.
const typedSum = /(\d+(?:[ \u00A0\u202F.,'’]\d+)*[\t\n\f\r \u00A0\u202F]*(?:грн|гривень|гривні|₴))/iu;

// The words of each fragment as the text reads: after a value that ends with a full stop («Приклад П. П.») a typed one is
// not shown. Only where a text is shown: the stored fragments and the field keep it, the value may change later.
export const shownWords = (fragments: TextFragment[], words: (fragment: TextFragment) => string) => {
  const all = fragments.map(words);
  return all.map((w, i) => {
    const before = fragments[i - 1];
    return 'text' in fragments[i]! && before && !('text' in before) && all[i - 1]!.endsWith('.') && /^\.(?!\.)/.test(w) ? w.slice(1) : w;
  });
};

export const splitTypedAmounts = (text: string) =>
  text
    .split(typedSum)
    .map((piece, i) => ({ text: piece, typed: i % 2 === 1 }))
    .filter((p) => p.text);
