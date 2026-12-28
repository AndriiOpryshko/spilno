// Sums computed from cards and shares of areas (AC-85, AC-86, ADR-0023). The web twin of the core's computation,
// tested over the same table: integers only, rounded half up once, at the end.
import type { AreaShare, ComputedTerm, TextFragment } from '@/api/gen/model';

export type ResolvedTerm = { kopiyky: number | null; sign: ComputedTerm['sign'] };

// Half up, for a numerator that is not negative.
const divide = (n: bigint, d: bigint) => (2n * n + d) / (2n * d);

// null while a term has no sum, or when the result is not positive.
export function computedSum(terms: ResolvedTerm[], share: AreaShare | null): number | null {
  let sum = 0n;
  for (const { kopiyky, sign } of terms) {
    if (kopiyky === null) return null;
    sum += sign === 'minus' ? -BigInt(kopiyky) : BigInt(kopiyky);
  }
  if (sum <= 0n) return null;
  const result = share ? divide(sum * BigInt(share.part), BigInt(share.whole)) : sum;
  // Twenty of the largest sums stay within the integers a number holds exactly.
  return result > 0n ? Number(result) : null;
}

// Hundredths as they are read, «4 000,00».
export const hundredths = (value: number) => `${Math.trunc(value / 100).toLocaleString('uk-UA')},${String(value % 100).padStart(2, '0')}`;

// A sum in words (AC-105), the twin of the core's AmountInWords, tested over the same table. Kopiykas, not negative.
const units = ['', 'одна', 'дві', 'три', 'чотири', 'п\'ять', 'шість', 'сім', 'вісім', 'дев\'ять', 'десять', 'одинадцять', 'дванадцять', 'тринадцять', 'чотирнадцять', 'п\'ятнадцять', 'шістнадцять', 'сімнадцять', 'вісімнадцять', 'дев\'ятнадцять'];
const tens = ['', '', 'двадцять', 'тридцять', 'сорок', 'п\'ятдесят', 'шістдесят', 'сімдесят', 'вісімдесят', 'дев\'яносто'];
const hundreds = ['', 'сто', 'двісті', 'триста', 'чотириста', 'п\'ятсот', 'шістсот', 'сімсот', 'вісімсот', 'дев\'ятсот'];
// The groups above the units; the largest a sum of a text reaches is trillions.
const scales: [string, string, string][] = [
  ['тисяча', 'тисячі', 'тисяч'],
  ['мільйон', 'мільйони', 'мільйонів'],
  ['мільярд', 'мільярди', 'мільярдів'],
  ['трильйон', 'трильйони', 'трильйонів'],
];

// The form for n: 1 (and 21), 2 to 4 (and 22), or the rest, 11 to 14 among them.
const plural = (n: number, [one, few, many]: [string, string, string]) => {
  if (n % 10 === 1 && n % 100 !== 11) return one;
  return n % 10 >= 2 && n % 10 <= 4 && (n % 100 < 12 || n % 100 > 14) ? few : many;
};

// «дванадцять тисяч шістсот гривень 00 копійок»
export function amountInWords(kopiyky: number): string {
  const hryvni = Math.trunc(kopiyky / 100);
  const rest = kopiyky % 100;
  const words: string[] = [];
  for (let i = scales.length; i >= 0; i--) {
    const n = Math.trunc(hryvni / 1000 ** i) % 1000;
    if (!n) continue;
    let last = n % 100;
    words.push(hundreds[Math.trunc(n / 100)]!);
    if (last >= 20) {
      words.push(tens[Math.trunc(last / 10)]!);
      last %= 10;
    }
    // «гривня» and «тисяча» are feminine, «мільйон» and above are not.
    words.push(i >= 2 && last === 1 ? 'один' : i >= 2 && last === 2 ? 'два' : units[last]!);
    if (i) words.push(plural(n, scales[i - 1]!));
  }
  const whole = hryvni ? words.filter(Boolean).join(' ') : 'нуль';
  return `${whole} ${plural(hryvni, ['гривня', 'гривні', 'гривень'])} ${String(rest).padStart(2, '0')} ${plural(rest, ['копійка', 'копійки', 'копійок'])}`;
}

// «8,00 %»: for reading only, never to compute from.
export const percentText = ({ part, whole }: AreaShare) => `${hundredths(Number(divide(BigInt(part) * 10000n, BigInt(whole))))} %`;

// The documents of the item a fragment takes a value from.
export function documentsOf(fragment: TextFragment): string[] {
  if ('document' in fragment) return [fragment.document];
  if ('computed' in fragment) return fragment.computed.terms.map((term) => term.document);
  if ('text' in fragment || 'slot' in fragment || 'meeting' in fragment || 'share' in fragment) return [];
  return fragment satisfies never;
}
