// Tables in a text (ADR-0025), split as SplitTables of services/core/internal/governance/domain/tables.go does; both
// are held to its testdata/tables.json.

// A part of a text: typed words, or a value; `at` is its fragment.
export type Piece = { text: string; typed: boolean; at: number };
export type Block = { lines: Piece[] } | { rows: Piece[][][] };

const maxColumns = 8;
const lineBreaks = /\r\n|[\r\n\v\f\u2028\u2029]/;

// Only the typed spaces at both ends of a line or a cell go.
function trim(parts: Piece[]) {
  const out = [...parts];
  for (const [i, pattern] of [
    [0, /^\p{White_Space}+/u],
    [-1, /\p{White_Space}+$/u],
  ] as const) {
    for (let p = out.at(i); p?.typed; p = out.at(i)) {
      const text = p.text.replace(pattern, '');
      if (text) {
        out.splice(i, 1, { ...p, text });
        break;
      }
      out.splice(i, 1);
    }
  }
  return out;
}

// The cells of a line that is a row of a table.
function rowCells(line: Piece[]) {
  const parts = trim(line);
  const first = parts[0];
  const last = parts.at(-1);
  if (!first?.typed || !last?.typed || !first.text.startsWith('|') || !last.text.endsWith('|')) return;
  const cells: Piece[][] = [];
  let cell: Piece[] = [];
  for (const part of parts) {
    if (!part.typed) {
      cell.push(part);
      continue;
    }
    part.text.split('|').forEach((text, i) => {
      if (i > 0) {
        cells.push(trim(cell));
        cell = [];
      }
      if (text) cell.push({ ...part, text });
    });
  }
  // What stands before the first bar is no cell.
  return cells.length < 3 ? undefined : cells.slice(1);
}

export function splitTables(pieces: Piece[]): Block[] {
  const lines: Piece[][] = [[]];
  for (const piece of pieces) {
    if (!piece.typed) {
      lines.at(-1)!.push(piece);
      continue;
    }
    piece.text.split(lineBreaks).forEach((text, i) => {
      if (i > 0) lines.push([]);
      if (text) lines.at(-1)!.push({ ...piece, text });
    });
  }

  const out: Block[] = [];
  let plain: Piece[] = [];
  let held = 0;
  // Typed neighbours are one, so that words to check are found across a line break.
  const add = (piece: Piece) => {
    const last = plain.at(-1);
    if (piece.typed && last?.typed) plain[plain.length - 1] = { ...last, text: last.text + piece.text };
    else plain.push(piece);
  };
  const flush = () => {
    if (plain.length > 0) out.push({ lines: plain });
    plain = [];
    held = 0;
  };
  for (let i = 0; i < lines.length; ) {
    const rows: Piece[][][] = [];
    let end = i;
    for (; end < lines.length; end++) {
      const cells = rowCells(lines[end]!);
      if (!cells) break;
      rows.push(cells);
    }
    const columns = Math.max(0, ...rows.map((r) => r.length));
    if (rows.length === 0 || columns > maxColumns) {
      for (end = Math.max(end, i + 1); i < end; i++) {
        if (held++ > 0) add({ text: '\n', typed: true, at: -1 });
        lines[i]!.forEach(add);
      }
      continue;
    }
    flush();
    out.push({ rows: rows.map((r) => [...r, ...Array.from({ length: columns - r.length }, () => [])]) });
    i = end;
  }
  flush();
  return out;
}

const emptyTable = '|  |  |\n|  |  |';

// An empty table on lines of its own at `at`; the cursor goes to its first cell. Nothing of the text is replaced.
export function insertTable(text: string, at: number) {
  const before = text.slice(0, at);
  const after = text.slice(at);
  // A blank line keeps it apart from a table it would otherwise continue.
  const lead = !before ? '' : before.endsWith('\n') ? (/\|[^\S\n]*\n$/.test(before) ? '\n' : '') : before.trimEnd().endsWith('|') ? '\n\n' : '\n';
  const tail = !after ? '' : after.startsWith('\n') ? (/^\n[^\S\n]*\|/.test(after) ? '\n' : '') : after.trimStart().startsWith('|') ? '\n\n' : '\n';
  return { text: before + lead + emptyTable + tail + after, cursor: before.length + lead.length + 2 };
}
