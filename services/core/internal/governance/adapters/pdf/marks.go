package pdf

import (
	"slices"
	"unicode/utf8"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// The marks of the preview (ADR-0025): colour under the words and a line in the margin, drawn without moving or adding
// a word of the protocol. Only the note of a proposed item is text, in the margin.
//
// A mark is found by the number of its character among the visible ones of a block: cleaning a piece, joining the
// pieces, wrapping and gluing short tails add, drop and reorder only spaces and line breaks.

const (
	proposedNote = "пропозиція"
	noteX        = 4.0
	noteSize     = 9.0
	blankWidth   = 30.0 // of the colour where words are missing
	marginX      = left - 4
	marginWidth  = 0.8
)

// fills are the colours under the words, lines the darker ones in the margin.
var (
	fills = map[domain.Mark][3]int{
		domain.MarkProposal: {205, 228, 255}, domain.MarkUnsure: {255, 236, 140}, domain.MarkFact: {255, 190, 175},
	}
	margins = map[domain.Mark][3]int{
		domain.MarkProposal: {60, 120, 215}, domain.MarkUnsure: {215, 160, 0}, domain.MarkFact: {205, 60, 40},
	}
)

func separator(r rune) bool { return r == ' ' || r == '\n' || r == '\u00a0' }

// visible counts the characters a mark can stand under.
func visible(s string) (n int) {
	for _, r := range s {
		if !separator(r) {
			n++
		}
	}
	return n
}

// marks are those of the visible characters of the joined pieces, nil when nothing is marked.
func (d *document) marks(pieces []domain.PrintedPiece) []domain.Mark {
	if !slices.ContainsFunc(pieces, func(p domain.PrintedPiece) bool { return p.Mark != 0 }) {
		return nil
	}
	var out []domain.Mark
	for _, p := range pieces {
		for range visible(clean(d.fonts, p.Text)) {
			out = append(out, p.Mark)
		}
	}
	return out
}

// blankMark is the mark of pieces that hold no word.
func blankMark(pieces []domain.PrintedPiece) (out domain.Mark) {
	for _, p := range pieces {
		if visible(p.Text) > 0 {
			return 0
		}
		out = max(out, p.Mark)
	}
	return out
}

func (d *document) fill(m domain.Mark, x, y, w, h float64) {
	c := fills[m]
	d.pdf.SetFillColor(c[0], c[1], c[2])
	d.pdf.Rect(x, y, w, h, "F")
	d.pdf.SetFillColor(0, 0, 0) // text is wrapped in another operator while the fill is not its colour
}

// margin draws the line beside a marked line of text.
func (d *document) margin(m domain.Mark, y, h float64) {
	if m == 0 {
		return
	}
	c := margins[m]
	d.pdf.SetFillColor(c[0], c[1], c[2])
	d.pdf.Rect(marginX, y, marginWidth, h, "F")
	d.pdf.SetFillColor(0, 0, 0)
}

// highlight colours the marked characters of a line set from x, with extra between its words, and returns the greatest
// mark of the line. first is the number of the line's first visible character in marks.
func (d *document) highlight(marks []domain.Mark, first int, line []string, x, y, h, extra float64, measure func(string) float64,
) (greatest domain.Mark) {
	if first >= len(marks) {
		return 0
	}
	var (
		run      domain.Mark
		from, to float64
	)
	flush := func() {
		if run != 0 {
			d.fill(run, from, y, to-from, h)
			greatest, run = max(greatest, run), 0
		}
	}
	n := first
	for _, word := range line {
		for i, r := range word {
			var m domain.Mark
			switch {
			case separator(r):
				m = run // a glued space takes the colour before it
			case n < len(marks):
				m = marks[n]
				n++
			}
			// A space between two words of one mark is coloured too: the run goes on.
			if m != run {
				flush()
				run, from = m, x+measure(word[:i])
			}
			to = x + measure(word[:i+utf8.RuneLen(r)])
		}
		x += measure(word+" ") + extra
	}
	flush()
	return greatest
}
