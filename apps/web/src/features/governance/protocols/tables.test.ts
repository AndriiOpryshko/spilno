import { readFileSync } from 'node:fs';
import path from 'node:path';

import { describe, expect, it } from 'vitest';

import { insertTable, splitTables, type Piece } from './tables';

type Case = {
  name: string;
  fragments: ({ text: string } | { value: string })[];
  blocks: ({ text: string } | { table: string[][] })[];
};

const cases = JSON.parse(
  readFileSync(path.resolve(import.meta.dirname, '../../../../../../services/core/internal/governance/domain/testdata/tables.json'), 'utf8'),
) as Case[];
const joined = (pieces: Piece[]) => pieces.map((p) => p.text).join('');

describe('splitTables, the cases of the core', () => {
  it.each(cases)('$name', ({ fragments, blocks }) => {
    const pieces = fragments.map((f, at) => ('text' in f ? { text: f.text, typed: true, at } : { text: f.value, typed: false, at }));
    expect(splitTables(pieces).map((b) => ('rows' in b ? { table: b.rows.map((r) => r.map(joined)) } : { text: joined(b.lines) }))).toEqual(blocks);
  });
});

describe('insertTable', () => {
  const table = '|  |  |\n|  |  |';
  it.each([
    ['into an empty text', '', 0, table],
    ['at the start', 'далі', 0, `${table}\nдалі`],
    ['in the middle of a line', 'до після', 2, `до\n${table}\n після`],
    ['between lines', 'до\nпісля', 3, `до\n${table}\nпісля`],
    ['at the end', 'до', 2, `до\n${table}`],
    ['after a table, apart from it', '| a | b |', 9, `| a | b |\n\n${table}`],
    ['on an empty line under a table', '| a | b |\n', 10, `| a | b |\n\n${table}`],
    ['before a table, apart from it', '| a | b |', 0, `${table}\n\n| a | b |`],
  ])('%s', (_, text, at, expected) => {
    const next = insertTable(text, at);
    expect(next.text).toBe(expected);
    expect(next.text.slice(next.cursor - 2, next.cursor + 3)).toBe('|  | ');
  });
});
