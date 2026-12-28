import { describe, expect, it } from 'vitest';

import { groupFacts, linesOf, swapFact } from './example';

const piece = (str: string, x: number, y: number, width = str.length * 5) => ({ str, x, y, width, height: 10 });

describe('linesOf', () => {
  it('keeps lines by the places of the pieces, whatever their order', () => {
    const text = linesOf([
      piece('денний', 95, 700),
      piece('Порядок', 50, 700.5),
      piece('1. Про', 50, 686),
      piece(' ', 80, 686),
      piece('дах.', 90, 686),
      // A wide gap is an empty line; pieces of one word are not parted.
      piece('Слух', 50, 640, 20),
      piece('али:', 70, 640),
    ]);
    expect(text).toBe('Порядок денний\n1. Про дах.\n\nСлухали:');
  });

  it('gives nothing for a page without text', () => {
    expect(linesOf([piece('  ', 0, 0)])).toBe('');
  });
});

describe('facts put back and taken again', () => {
  const [fact] = groupFacts([
    { variable: '{номер_рахунка}', text: '15' },
    { variable: '{номер_рахунка}', text: '№15' },
  ]);

  it('swaps everywhere and leaves a longer number alone', () => {
    const back = swapFact('Рахунок {номер_рахунка}, ще раз {номер_рахунка}. Всього 150.', fact!);
    expect(back).toBe('Рахунок 15, ще раз 15. Всього 150.');
    expect(swapFact(back, { ...fact!, back: true })).toBe('Рахунок {номер_рахунка}, ще раз {номер_рахунка}. Всього 150.');
  });
});
