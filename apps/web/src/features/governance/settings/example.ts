// The text of an example on the screen: a PDF's text, and the variables put in place of its facts (AC-124, ADR-0025).
import { loadPdfjs } from '../pdf-pages';

// A protocol is a few pages; the text is bounded as the API bounds it.
export const maxPages = 30;
export const maxText = 100_000;
// Fewer letters than this in a whole PDF is a scan (a stamp or a page number is not its text).
const minLetters = 30;

export type Piece = { str: string; x: number; y: number; width: number; height: number };

// The lines of a page by the places of its pieces, so that headings stay on lines of their own. A wide gap between
// two lines is an empty line.
export function linesOf(pieces: Piece[]) {
  const lines: { y: number; height: number; pieces: Piece[] }[] = [];
  for (const piece of pieces.filter((p) => p.str.trim()).sort((a, b) => b.y - a.y)) {
    const line = lines.at(-1);
    if (line && line.y - piece.y <= Math.max(2, piece.height / 2)) line.pieces.push(piece);
    else lines.push({ y: piece.y, height: piece.height, pieces: [piece] });
  }
  return lines
    .map((line, i) => {
      let text = '';
      let end = 0;
      for (const p of line.pieces.sort((a, b) => a.x - b.x)) {
        // A space is about a quarter of the letters' height; pieces of one word stand closer.
        if (text && p.x - end > p.height * 0.15) text += ' ';
        text += p.str;
        end = p.x + p.width;
      }
      const above = lines[i - 1];
      return (above && above.y - line.y > line.height * 1.8 ? '\n' : '') + text.replace(/\s+/g, ' ').trim();
    })
    .join('\n');
}

export type PdfText = { text: string } | { refusal: 'scan' | 'pdf_broken' | 'too_many_pages' | 'text_too_long' };

export async function pdfText(file: File): Promise<PdfText> {
  try {
    const pdfjs = await loadPdfjs();
    const task = pdfjs.getDocument({ data: await file.arrayBuffer(), verbosity: 0 });
    try {
      const pdf = await task.promise;
      if (pdf.numPages > maxPages) return { refusal: 'too_many_pages' };
      const pages: string[] = [];
      let length = 0;
      for (let n = 1; n <= pdf.numPages; n++) {
        const { items } = await (await pdf.getPage(n)).getTextContent();
        const text = linesOf(
          items.flatMap((i) => ('str' in i ? [{ str: i.str, x: i.transform[4] as number, y: i.transform[5] as number, width: i.width, height: i.height }] : [])),
        );
        length += [...text].length + 1;
        if (length > maxText) return { refusal: 'text_too_long' };
        pages.push(text);
      }
      const text = pages.join('\n');
      return (text.match(/\p{L}/gu)?.length ?? 0) < minLetters ? { refusal: 'scan' } : { text };
    } finally {
      void task.destroy();
    }
  } catch {
    // Nothing is logged: the message may quote the document.
    return { refusal: 'pdf_broken' };
  }
}

// What stood in the example where a variable is now; `back` once the person put it back.
export type Fact = { variable: string; texts: string[]; back: boolean };

export function groupFacts(facts: { variable: string; text: string }[]): Fact[] {
  const by = new Map<string, string[]>();
  for (const f of facts) by.set(f.variable, [...(by.get(f.variable) ?? []), f.text]);
  return [...by].map(([variable, texts]) => ({ variable, texts, back: false }));
}

// The same value may be worded differently; the first wording is put back.
const worded = (fact: Fact) => fact.texts[0]!.replace(/\s*\n\s*/g, ' ');

// Puts the fact back where its variable stands, or takes it again; a number inside a longer word or number stays.
export function swapFact(text: string, fact: Fact) {
  if (!fact.back) return text.replaceAll(fact.variable, () => worded(fact));
  const words = worded(fact).replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  return text.replace(new RegExp(`(?<![\\p{L}\\p{N}])${words}(?![\\p{L}\\p{N}])`, 'gu'), () => fact.variable);
}

// A name of a variable, without its braces (ADR-0025).
export const variableName = /^[а-щьюяєіїґ0-9_]{1,40}$/i;
