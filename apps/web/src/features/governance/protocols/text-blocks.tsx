import type { ReactNode } from 'react';

import { uk } from '@/i18n/uk';

import { splitTables, type Piece } from './tables';

// A text with its tables, each piece drawn by `draw`. Without a table it is one paragraph.
export function TextBlocks({ pieces, className, draw }: { pieces: Piece[]; className: string; draw: (piece: Piece, key: number) => ReactNode }) {
  const blocks = splitTables(pieces);
  if (!blocks.some((b) => 'rows' in b)) return <p className={className}>{pieces.map(draw)}</p>;
  return (
    <div className="space-y-2">
      {blocks.map((block, i) =>
        'lines' in block ? (
          <p key={i} className={`${className} break-words whitespace-pre-wrap`}>
            {block.lines.map(draw)}
          </p>
        ) : (
          // Of no width of its own, so that a wide table scrolls here and not the page.
          <div key={i} role="group" aria-label={uk.protocolPage.table} tabIndex={0} className="w-0 min-w-full overflow-x-auto">
            <table className={`${className} w-full table-fixed border-collapse`} style={{ minWidth: `${block.rows[0]!.length * 7}rem` }}>
              <thead>
                <Row cells={block.rows[0]!} heading draw={draw} />
              </thead>
              <tbody>
                {block.rows.slice(1).map((cells, r) => (
                  <Row key={r} cells={cells} draw={draw} />
                ))}
              </tbody>
            </table>
          </div>
        ),
      )}
    </div>
  );
}

function Row({ cells, heading, draw }: { cells: Piece[][]; heading?: boolean; draw: (piece: Piece, key: number) => ReactNode }) {
  return (
    <tr>
      {cells.map((cell, i) => {
        // A screen reader is told of no heading that says nothing.
        const Cell = heading && cell.length > 0 ? 'th' : 'td';
        return (
          <Cell key={i} scope={Cell === 'th' ? 'col' : undefined} className="border px-2 py-1 text-left align-top break-words whitespace-pre-wrap">
            {cell.map(draw)}
          </Cell>
        );
      })}
    </tr>
  );
}
