package domain

import (
	"slices"
	"strings"
	"unicode"
)

// Tables in a text (ADR-0025): neighbouring lines that start and end with a typed «|» and have at least two cells,
// the first one the heading. Only typed text makes bars and rows, so a «|» or a line break inside a value stays in
// its cell. The web splits the same way: testdata/tables.json holds both.

// MaxTableColumns is the widest table; the lines of a wider one stay plain lines.
const MaxTableColumns = 8

var lineBreaks = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\v", "\n", "\f", "\n", "\u2028", "\n", "\u2029", "\n")

// TextBlock is a run of plain lines of a text, or a table.
type TextBlock struct {
	Pieces []PrintedPiece     // the lines, a typed "\n" between them
	Rows   [][][]PrintedPiece // of a table: rows of cells, every row as long as the longest
}

// SplitTables cuts a text into its plain lines and its tables. A run of no text is left out.
func SplitTables(pieces []PrintedPiece) (out []TextBlock) {
	lines := [][]PrintedPiece{nil}
	for _, p := range pieces {
		if p.Value != nil {
			lines[len(lines)-1] = append(lines[len(lines)-1], p)
			continue
		}
		for i, part := range strings.Split(lineBreaks.Replace(p.Text), "\n") {
			if i > 0 {
				lines = append(lines, nil)
			}
			if part != "" {
				piece := p
				piece.Text = part
				lines[len(lines)-1] = append(lines[len(lines)-1], piece)
			}
		}
	}

	var (
		text []PrintedPiece
		held int // plain lines in text
	)
	flush := func() {
		if len(text) > 0 {
			out = append(out, TextBlock{Pieces: text})
		}
		text, held = nil, 0
	}
	plainLine := func(line []PrintedPiece) {
		if held > 0 {
			text = append(text, PrintedPiece{Text: "\n"})
		}
		text, held = append(text, line...), held+1
	}
	for i := 0; i < len(lines); {
		var rows [][][]PrintedPiece
		columns, end := 0, i
		for ; end < len(lines); end++ {
			cells, ok := rowCells(lines[end],
				func(p PrintedPiece) (string, bool) { return p.Text, p.Value == nil },
				func(p PrintedPiece, s string) PrintedPiece { p.Text = s; return p })
			if !ok {
				break
			}
			rows, columns = append(rows, cells), max(columns, len(cells))
		}
		if rows == nil || columns > MaxTableColumns {
			end = max(end, i+1)
			for ; i < end; i++ {
				plainLine(lines[i])
			}
			continue
		}
		flush()
		for r := range rows {
			rows[r] = append(rows[r], make([][]PrintedPiece, columns-len(rows[r]))...)
		}
		out, i = append(out, TextBlock{Rows: rows}), end
	}
	flush()
	return out
}

// Cells cuts a line of a layout that is a row of a table into its cells.
func (l LayoutLine) Cells() ([][]LayoutSpan, bool) {
	return rowCells(l.Spans,
		func(s LayoutSpan) (string, bool) { return s.Text, s.Var == "" },
		func(s LayoutSpan, text string) LayoutSpan { s.Text = text; return s })
}

// rowCells cuts a line at its typed bars, false when it is no row. typed gives the text of a typed part, with puts
// another text into one.
func rowCells[T any](line []T, typed func(T) (string, bool), with func(T, string) T) ([][]T, bool) {
	// trim drops the typed spaces at both ends.
	trim := func(parts []T) []T {
		parts = slices.Clone(parts)
		for len(parts) > 0 {
			s, ok := typed(parts[0])
			if !ok {
				break
			}
			if s = strings.TrimLeftFunc(s, unicode.IsSpace); s != "" {
				parts[0] = with(parts[0], s)
				break
			}
			parts = parts[1:]
		}
		for n := len(parts) - 1; n >= 0; n-- {
			s, ok := typed(parts[n])
			if !ok {
				break
			}
			if s = strings.TrimRightFunc(s, unicode.IsSpace); s != "" {
				parts[n] = with(parts[n], s)
				break
			}
			parts = parts[:n]
		}
		return parts
	}
	line = trim(line)
	if len(line) == 0 {
		return nil, false
	}
	first, ok := typed(line[0])
	last, ok2 := typed(line[len(line)-1])
	if !ok || !ok2 || !strings.HasPrefix(first, "|") || !strings.HasSuffix(last, "|") {
		return nil, false
	}
	var (
		cells [][]T
		cell  []T
	)
	for _, part := range line {
		s, ok := typed(part)
		if !ok {
			cell = append(cell, part)
			continue
		}
		for i, segment := range strings.Split(s, "|") {
			if i > 0 {
				cells, cell = append(cells, trim(cell)), nil
			}
			if segment != "" {
				cell = append(cell, with(part, segment))
			}
		}
	}
	// What stands before the first bar is no cell, and nothing stands after the last one.
	if len(cells) < 3 {
		return nil, false
	}
	return cells[1:], true
}
