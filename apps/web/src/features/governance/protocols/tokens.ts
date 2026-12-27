// A value in the decision text stands in the text field as a named token, `[Кошторис № 14: Сума до сплати]`. The state is
// always the fragments; these functions write them as that text and read it back.
import type { AgendaItem, TextFragment } from '@/api/gen/model';
import { uk } from '@/i18n/uk';

import { documentTitle } from '../documents/shared';

const t = uk.protocolPage.token;

export type ValueFragment = Exclude<TextFragment, { text: string }>;
export type Tokens = Map<string, ValueFragment>;

const keyOf = (f: ValueFragment) => {
  if ('document' in f) return `d:${f.document}:${f.field}`;
  if ('slot' in f) return `s:${f.slot}`;
  if ('meeting' in f) return `m:${f.meeting}`;
  return `c:${JSON.stringify(f)}`;
};

export function labelOf(f: ValueFragment, item: AgendaItem) {
  if ('meeting' in f) return t.meeting[f.meeting];
  if ('computed' in f) return t.computed;
  if ('share' in f) return t.share;
  if ('slot' in f) {
    const kind = item.slots.find((s) => s.id === f.slot)?.kind;
    return t.earlier(kind ? uk.decisionSlot.kind[kind] : t.value);
  }
  const linked = item.documents.find((d) => d.id === f.document);
  return `${linked ? documentTitle(linked.document) : t.document}: ${t.field[f.field]}`;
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

export const splitTypedAmounts = (text: string) =>
  text
    .split(typedSum)
    .map((piece, i) => ({ text: piece, typed: i % 2 === 1 }))
    .filter((p) => p.text);
