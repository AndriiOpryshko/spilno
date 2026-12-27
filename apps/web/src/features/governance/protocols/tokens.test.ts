import { describe, expect, it } from 'vitest';

import type { AgendaItem, AgendaItemDocument, TextFragment } from '@/api/gen/model';

import { outsideToken, splitTypedAmounts, tokenFor, toFragments, toText, type Tokens } from './tokens';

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
