import { readFileSync } from 'node:fs';
import path from 'node:path';

import { describe, expect, it } from 'vitest';

import type { AgendaItem, AgendaItemDocument, TextFragment } from '@/api/gen/model';

import { editText, outsideToken, shownWords, splitTypedAmounts, tokenFor, toFragments, toText, type Tokens } from './tokens';

const linked = (id: string, number: string) =>
  ({ id, document: { card: { kind: 'estimate', number }, file: { original_name: 'f.pdf' } } }) as AgendaItemDocument;
const item = (...documents: AgendaItemDocument[]) => ({ documents, slots: [{ id: 's1', kind: 'amount' }] }) as unknown as AgendaItem;

const fragments: TextFragment[] = [
  { text: 'Сума ' },
  { document: 'a', field: 'total' },
  { text: ', від ' },
  { meeting: 'date' },
  { meeting: 'chair' },
  { text: ' присутні ' },
  { meeting: 'present' },
  { text: ' ' },
  { slot: 's1' },
];

describe('tokens', () => {
  it('writes each value as a named token and reads the same fragments back', () => {
    const tokens: Tokens = new Map();
    const text = toText(fragments, tokens, item(linked('a', '14')));
    expect(text).toBe(
      'Сума [Кошторис № 14: Сума до сплати], від [Засідання: Дата][Засідання: Головуючий] присутні [Засідання: Присутні] [Раніше внесене: Сума]',
    );
    expect(JSON.stringify(toFragments(text, tokens))).toBe(JSON.stringify(fragments));
  });

  it('reads nothing and an empty text as no fragments', () => {
    expect(toFragments('', new Map())).toEqual([]);
  });

  it('takes a damaged or unknown token as plain text', () => {
    const tokens: Tokens = new Map();
    toText(fragments, tokens, item(linked('a', '14')));
    for (const text of ['[Кошторис № 14: Сума до сплати', 'Кошторис № 14: Сума до сплати]', '[Кошторис № 14: Сума до сплат]', '[x]']) {
      expect(toFragments(`до ${text} після`, tokens)).toEqual([{ text: `до ${text} після` }]);
    }
  });

  it('tells apart two documents of the same name', () => {
    const tokens: Tokens = new Map();
    const two: TextFragment[] = [
      { document: 'a', field: 'total' },
      { document: 'b', field: 'total' },
    ];
    const text = toText(two, tokens, item(linked('a', '14'), linked('b', '14')));
    expect(text).toBe('[Кошторис № 14: Сума до сплати][Кошторис № 14: Сума до сплати (2)]');
    expect(toFragments(text, tokens)).toEqual(two);
  });

  it('keeps a title with brackets or a newline from breaking the token', () => {
    const tokens: Tokens = new Map();
    const one: TextFragment[] = [{ document: 'a', field: 'number' }];
    const text = toText(one, tokens, item(linked('a', '1]\n[2')));
    expect(text).toBe('[Кошторис № 1) (2: Номер]');
    expect(toFragments(text, tokens)).toEqual(one);
  });

  it('keeps the meaning of a token when the document is renamed, and never gives it to another one', () => {
    const tokens: Tokens = new Map();
    const before = toText([{ document: 'a', field: 'total' }], tokens, item(linked('a', '14')));
    const after = item(linked('a', '15'), linked('b', '14'));
    expect(tokenFor(tokens, { document: 'a', field: 'total' }, after)).toBe(before);
    expect(tokenFor(tokens, { document: 'b', field: 'total' }, after)).toBe('[Кошторис № 14: Сума до сплати (2)]');
    expect(toFragments(before, tokens)).toEqual([{ document: 'a', field: 'total' }]);
  });

  it('moves a cursor inside a token to its end', () => {
    const tokens: Tokens = new Map();
    const text = `а ${toText([{ meeting: 'date' }], tokens, item())} б`;
    const end = text.indexOf(']') + 1;
    expect(outsideToken(text, 5, tokens)).toBe(end);
    expect(outsideToken(text, 2, tokens)).toBe(2);
    expect(outsideToken(text, end, tokens)).toBe(end);
  });
});

describe('computed sums and shares (AC-85, AC-86)', () => {
  const two = item(linked('a', '7'), linked('b', '8'));
  const sum = (share: { part: number; whole: number } | null = null, sign: 'plus' | 'minus' = 'plus'): TextFragment => ({
    computed: { terms: [{ document: 'a', field: 'total', sign: 'plus' }, { document: 'b', field: 'total', sign }], share },
  });

  it('names each computation, never gives two of them one token, and reads them back', () => {
    const tokens: Tokens = new Map();
    const all: TextFragment[] = [
      sum(),
      sum(null, 'minus'),
      sum({ part: 1, whole: 2 }),
      sum({ part: 1, whole: 3 }),
      sum(),
      { share: { part: 400000, whole: 5000000 } },
      { share: { part: 800000, whole: 10000000 } },
      { computed: { terms: [{ document: 'a', field: 'vat', sign: 'plus' }], share: null } },
    ];
    const text = toText(all, tokens, two);
    expect(text).toBe(
      '[Сума: Кошторис № 7 + Кошторис № 8][Сума: Кошторис № 7 − Кошторис № 8][Частка від: Кошторис № 7 + Кошторис № 8]' +
        '[Частка від: Кошторис № 7 + Кошторис № 8 (2)][Сума: Кошторис № 7 + Кошторис № 8][Частка 8,00 %][Частка 8,00 % (2)][Сума: Кошторис № 7 (ПДВ)]',
    );
    expect(toFragments(text, tokens)).toEqual(all);
  });

  it('keeps a name of many documents short', () => {
    const terms = ['a', 'b', 'a', 'b', 'a'].map((document) => ({ document, field: 'total' as const, sign: 'plus' as const }));
    expect(toText([{ computed: { terms, share: null } }], new Map(), two)).toBe('[Сума: Кошторис № 7 + Кошторис № 8 + Кошторис № 7 … (ще 2)]');
  });
});

// `|` is the cursor after the edit; `T` and `U` stand for two tokens.
describe('an edit that cuts into a token takes the whole token (AC-59)', () => {
  const T = '[Кошторис № 14: Сума до сплати]';
  const U = '[Засідання: Дата]';
  const tokens: Tokens = new Map([
    [T, { document: 'a', field: 'total' }],
    [U, { meeting: 'date' }],
  ]);
  const fill = (s: string) => s.replace(/T/g, T).replace(/U/g, U);
  const cut = T.slice(0, -1);

  it.each([
    ['backspace at the end', 'a T', `a ${cut}|`, 'a |'],
    ['delete at the start', 'T b', `|${T.slice(1)} b`, '| b'],
    ['typing inside', 'a T b', `a ${T.slice(0, 3)}x|${T.slice(3)} b`, 'a x| b'],
    ['a selection over part of a token', 'ab T c', `a|${T.slice(4)} c`, 'a| c'],
    ['typing over a selection that ends in a token', 'ab T c', `ax|${T.slice(4)} c`, 'ax| c'],
    ['pasting text into a token', 'T', `${T.slice(0, 5)}два слова|${T.slice(5)}`, 'два слова|'],
    ['pasting a token over another one', 'U T', 'T| T', 'T| T'],
    ['typing before a token', 'a T', 'a x|T', 'a x|T'],
    ['typing a bracket before a token', 'T', '[|T', '[|T'],
    ['typing after a token', 'T', 'T]|', 'T]|'],
    ['backspace right after a token', 'T.', 'T|', 'T|'],
    ['a selection over a whole token', 'a T b', 'a | b', 'a | b'],
    ['backspace in the first of two equal tokens', 'TT', `${cut}|T`, '|T'],
    ['backspace in the second of two equal tokens', 'TT', `T${cut}|`, 'T|'],
    ['delete at the start of the second of two equal tokens', 'T T', `T |${T.slice(1)}`, 'T |'],
  ])('%s', (_, before, after, expected) => {
    const typed = fill(after);
    const edit = editText(fill(before), typed.replace('|', ''), typed.indexOf('|'), tokens);
    expect(`${edit.text.slice(0, edit.cursor)}|${edit.text.slice(edit.cursor)}`).toBe(fill(expected));
  });
});

// The same rule as HasTypedAmount of the core, with the whole number marked.
describe('typed sums (AC-65)', () => {
  it.each([
    ['аванс 15 000 грн.', '15 000 грн'],
    ['аванс 15 000,50 гривень', '15 000,50 гривень'],
    ['1.000,00ГРН', '1.000,00ГРН'],
    ['дві 5 гривні', '5 гривні'],
    ['300₴', '300₴'],
    ['300\u00A0₴', '300\u00A0₴'],
    ['300\u202FГрн', '300\u202FГрн'],
  ])('%s', (text, sum) => {
    expect(splitTypedAmounts(text).filter((p) => p.typed).map((p) => p.text)).toEqual([sum]);
    expect(splitTypedAmounts(text).map((p) => p.text).join('')).toBe(text);
  });

  it.each(['15 000 доларів', 'грн 15', 'пункт 5, грн', '2027 рік'])('%s is not one', (text) => {
    expect(splitTypedAmounts(text)).toEqual([{ text, typed: false }]);
  });
});

describe('sums in words (AC-105)', () => {
  it('keeps the plain sum and the sum in words apart, and reads the flag back', () => {
    const tokens: Tokens = new Map();
    const both: TextFragment[] = [
      { document: 'a', field: 'total' },
      { document: 'a', field: 'total', in_words: true },
      { computed: { terms: [{ document: 'a', field: 'total', sign: 'plus' }], share: null }, in_words: true },
    ];
    const text = toText(both, tokens, item(linked('a', '14')));
    expect(text).toBe('[Кошторис № 14: Сума до сплати][Кошторис № 14: Сума до сплати, словами][Сума: Кошторис № 14, словами]');
    expect(toFragments(text, tokens)).toEqual(both);
  });
});

describe('a full stop typed after a value that ends with one', () => {
  // The values stand as the words they are shown as.
  const shown = (chair: string, after: string, next?: string) =>
    shownWords(
      [{ meeting: 'chair' }, ...(next === undefined ? [] : [{ meeting: 'date' } as const]), { text: after }],
      (f) => ('text' in f ? f.text : 'meeting' in f && f.meeting === 'chair' ? chair : next!),
    ).join('');

  it.each([
    ['Приклад П. П.', '. Повідомив', 'Приклад П. П. Повідомив'],
    ['ФОП Прикладенко П. П.', '.', 'ФОП Прикладенко П. П.'],
    ['ТОВ Тест', '. Далі', 'ТОВ Тест. Далі'],
    ['Приклад П. П.', ', який', 'Приклад П. П., який'],
    ['Приклад П. П.', '...', 'Приклад П. П....'],
    ['Приклад П. П.', '.. ', 'Приклад П. П... '],
    ['Приклад П. П.', ' . ', 'Приклад П. П. . '],
  ])('%s + «%s»', (chair, after, expected) => expect(shown(chair, after)).toBe(expected));

  it('looks at the value right before the text only', () => {
    expect(shown('П.', '.', '2027')).toBe('П.2027.');
    expect(shown('2027', '.', 'П.')).toBe('2027П.');
  });

  it('leaves two typed pieces as they are', () => {
    expect(shownWords([{ text: 'див.' }, { text: '.' }], (f) => ('text' in f ? f.text : ''))).toEqual(['див.', '.']);
  });
});

describe('a typed full stop after a value', () => {
  // The same table holds the PDF's words (Pieces in the core API).
  const table = JSON.parse(
    readFileSync(path.resolve(import.meta.dirname, '../../../../../../services/core/internal/governance/domain/testdata/full_stops.json'), 'utf8'),
  ) as { name: string; fragments: { text?: string; value?: string }[]; shown: string[] }[];

  it.each(table)('$name', ({ fragments: written, shown }) => {
    const read: TextFragment[] = written.map((f, i) => (f.text === undefined ? { slot: String(i) } : { text: f.text }));
    expect(shownWords(read, (f) => ('text' in f ? f.text : written[Number('slot' in f && f.slot)]!.value!))).toEqual(shown);
  });
});
