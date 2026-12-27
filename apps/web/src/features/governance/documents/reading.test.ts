import { describe, expect, it } from 'vitest';

import type { DocumentReading } from '@/api/gen/model';

import { applyReading, modelFields, type Values } from './amounts';

const empty: Values = { kind: '', number: '', document_date: '', counterparty: '', counterparty_code: '', subject: '', due_text: '', description: '', net: '', vat: '', total: '' };
const reading = (over: Partial<DocumentReading> = {}): DocumentReading => ({
  id: 'r',
  kind: null,
  number: null,
  document_date: null,
  counterparty: null, counterparty_code: null,
  subject: null,
  due_text: null,
  net_kopiyky: null,
  vat_kopiyky: null,
  total_kopiyky: null,
  amounts_issue: null,
  page_count: null,
  parts: [],
  unsaved: true,
  finished_at: '2027-01-10T10:00:00Z',
  ...over,
});
const plain = (v: Values) => ({ net: v.net.replace(/\s/g, ''), vat: v.vat.replace(/\s/g, ''), total: v.total.replace(/\s/g, '') });
const typed: Values = { ...empty, number: '7', description: 'мій опис', net: '10', vat: '2', total: '12' };

describe('applyReading (AC-69, AC-71, AC-73)', () => {
  const read = reading({ kind: 'invoice', number: '208', subject: 'Насос', total_kopiyky: 5130000 });

  it('«Замінити всі» takes what the reading has and leaves the rest and «Ваш опис»', () => {
    const next = applyReading({ ...typed, counterparty: 'ТОВ' }, read, 'all');
    expect(next).toMatchObject({ kind: 'invoice', number: '208', subject: 'Насос', counterparty: 'ТОВ', description: 'мій опис' });
    expect(plain(next)).toEqual({ net: '', vat: '', total: '51300,00' });
  });

  it('«Лише порожні» changes no filled field, and fills no sum beside a filled one', () => {
    expect(applyReading(typed, read, 'empty')).toEqual({ ...typed, kind: 'invoice', subject: 'Насос' });
    for (const name of ['net', 'vat', 'total'] as const) {
      expect(plain(applyReading({ ...empty, [name]: '1' }, read, 'empty'))).toEqual({ net: '', vat: '', total: '', [name]: '1' });
    }
    expect(plain(applyReading(empty, read, 'empty'))).toEqual({ net: '', vat: '', total: '51300,00' });
  });

  it('takes the ЄДРПОУ by the same two rules and marks it (AC-96)', () => {
    const r = reading({ counterparty_code: '00000000' });
    expect(applyReading({ ...typed, counterparty_code: '11111111' }, r, 'all').counterparty_code).toBe('00000000');
    expect(applyReading({ ...typed, counterparty_code: '11111111' }, r, 'empty').counterparty_code).toBe('11111111');
    expect(applyReading(empty, r, 'empty').counterparty_code).toBe('00000000');
    expect(modelFields(applyReading(empty, r, 'all'), [r]).has('counterparty_code')).toBe(true);
  });

  it('keeps the sums when the reading has none or says why', () => {
    expect(applyReading(typed, reading(), 'all')).toEqual(typed);
    expect(applyReading(typed, reading({ amounts_issue: 'several_totals', total_kopiyky: 100 }), 'all')).toEqual(typed);
  });

  it.each([
    ['20 %, no «Без ПДВ» printed', { vat_kopiyky: 855000, total_kopiyky: 5130000 }, { net: '42750,00', vat: '8550,00', total: '51300,00' }],
    ['20 %, all printed', { net_kopiyky: 4275000, vat_kopiyky: 855000, total_kopiyky: 5130000 }, { net: '42750,00', vat: '8550,00', total: '51300,00' }],
    ['7 %', { vat_kopiyky: 700, total_kopiyky: 10700 }, { net: '', vat: '7,00', total: '107,00' }],
    ['off by a kopiyka', { vat_kopiyky: 855001, total_kopiyky: 5130000 }, { net: '', vat: '8550,01', total: '51300,00' }],
    ['total only', { total_kopiyky: 100 }, { net: '', vat: '', total: '1,00' }],
  ])('writes the printed sums: %s', (_, sums, written) => {
    expect(plain(applyReading(empty, reading(sums), 'all'))).toEqual(written);
  });

  it('marks the fields that hold what a reading gave, not a computed «Без ПДВ» and not «Ваш опис»', () => {
    const r = reading({ number: '208', vat_kopiyky: 855000, total_kopiyky: 5130000 });
    const values = applyReading({ ...empty, description: 'опис', subject: 'мій' }, r, 'all');
    expect([...modelFields(values, [r])].sort()).toEqual(['number', 'total', 'vat']);
    expect([...modelFields({ ...values, number: '209', total: '51300' }, [r, null, undefined])].sort()).toEqual(['total', 'vat']);
    // A field kept from the card keeps the mark of the card's own reading.
    expect(modelFields(values, [r, reading({ subject: 'мій' })]).has('subject')).toBe(true);
  });
});
