import { readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';

import { formatUah } from '@/i18n/uk';

import { amountInWords, computedSum, percentText, type ResolvedTerm } from './computed';

// The table the Go core is tested by too (ADR-0023): the same sum to the kopiyka on both sides.
const file = path.resolve(import.meta.dirname, '../../../../../../services/core/internal/governance/domain/testdata/computed_sums.json');
const cases = JSON.parse(readFileSync(file, 'utf8')) as { name: string; terms: ResolvedTerm[]; share: { part: number; whole: number } | null; want: number | null }[];

describe('computed sums (AC-85, AC-86)', () => {
  it.each(cases)('$name', ({ terms, share, want }) => {
    expect(computedSum(terms, share)).toBe(want);
  });

  it.each([
    [400000, 5000000, '8,00 %'],
    [400000, 4900000, '8,16 %'],
    [1, 3, '33,33 %'],
    [1, 20000, '0,01 %'],
    [1, 20001, '0,00 %'],
    [99999999999, 99999999999, '100,00 %'],
  ])('prints %d of %d with two decimals, half up', (part, whole, text) => {
    expect(percentText({ part, whole })).toBe(text);
  });
});

describe('sums in words (AC-105)', () => {
  const table = JSON.parse(readFileSync(path.resolve(file, '../amounts_in_words.json'), 'utf8')) as { kopiyky: number; digits: string; words: string }[];

  it.each(table)('$digits', ({ kopiyky, digits, words }) => {
    expect(formatUah(kopiyky / 100)).toBe(digits);
    expect(amountInWords(kopiyky)).toBe(words);
  });
});
