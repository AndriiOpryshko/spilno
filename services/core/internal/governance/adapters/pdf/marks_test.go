package pdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/pdf/pdftext"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// markedAll cuts every text of p into words with marks of each kind, and marks the names.
func markedAll(p domain.Printed) domain.Printed {
	n := 0
	next := func() domain.Mark { n++; return domain.Mark(n % 4) }
	cut := func(pieces []domain.PrintedPiece) (out []domain.PrintedPiece) {
		for _, piece := range pieces {
			for part := range strings.SplitAfterSeq(piece.Text, " ") {
				out = append(out, domain.PrintedPiece{Text: part, Value: piece.Value, Mark: next()})
			}
		}
		return out
	}
	p.Chair.Mark = domain.MarkUnsure
	p.Items = slices.Clone(p.Items)
	for i := range p.Items {
		it := &p.Items[i]
		it.Report, it.Motion, it.Decision = cut(it.Report), cut(it.Motion), cut(it.Decision)
		if strings.TrimSpace(it.Subject) != "" {
			it.SubjectPieces = cut([]domain.PrintedPiece{{Text: it.Subject}})
		}
	}
	return p
}

// sameAsMarked fails unless the marked p draws the strings of unmarked, p's PDF, at the same places on the same pages.
func sameAsMarked(t *testing.T, p domain.Printed, unmarked []byte) {
	t.Helper()
	b, err := Printer{}.Print(markedAll(p))
	if err != nil {
		t.Fatal(err)
	}
	want, got := pdftext.Pages(t, unmarked), pdftext.Pages(t, b)
	if len(want) != len(got) {
		t.Fatalf("marks make %d pages of %d", len(got), len(want))
	}
	for i := range want {
		if !slices.Equal(want[i], got[i]) {
			t.Fatalf("marks move page %d:\n%v\n%v", i+1, want[i], got[i])
		}
	}
}

func colour(c [3]int) string {
	return fmt.Sprintf("%.3f %.3f %.3f", float64(c[0])/255, float64(c[1])/255, float64(c[2])/255)
}

func unspaced(parts ...string) string {
	return strings.Map(func(r rune) rune {
		if separator(r) {
			return -1
		}
		return r
	}, strings.Join(parts, ""))
}

// Each kind of mark is under exactly the characters marked, over line and page breaks, long words and glued spaces.
func TestMarksAreUnderTheMarkedWords(t *testing.T) {
	var many []string
	for i := range 700 {
		many = append(many, fmt.Sprintf("слово%d", i))
	}
	long := strings.Join(many, " ")     // lines and pages
	endless := strings.Repeat("Ш", 200) // one word cut over lines
	value := &domain.Fragment{Field: domain.FieldTotal}

	p := sample()
	p.Number = 0
	p.Chair = domain.PrintedMember{FullName: domain.Unknown, Mark: domain.MarkUnsure}
	first := &p.Items[0]
	first.SubjectPieces = []domain.PrintedPiece{{Text: "Про оплату матеріалів для "}, {Text: "ремонту", Mark: domain.MarkFact}, {Text: " вхідної групи"}}
	first.Report = []domain.PrintedPiece{
		{Text: "Початок. "}, {Text: long, Mark: domain.MarkProposal}, {Text: " " + endless, Mark: domain.MarkFact}, {Text: " кінець."},
	}
	first.Decision = []domain.PrintedPiece{
		{Text: "Сплатити "}, {Text: "4\u00a0910,00\u00a0грн", Value: value, Mark: domain.MarkUnsure}, {Text: ".\nрядок "},
		{Text: "15", Mark: domain.MarkFact},
	}

	b, err := Printer{}.Print(p)
	if err != nil {
		t.Fatal(err)
	}
	got := pdftext.Marked(t, b)
	unsure := unspaced(domain.Unknown, "4910,00грн")
	// In the order drawn: the chair, the name in the agenda and above the item, the report, «Вирішили».
	want := map[domain.Mark]string{
		domain.MarkProposal: unspaced(long),
		domain.MarkUnsure:   unsure,
		domain.MarkFact:     unspaced("ремонту", "ремонту", endless, "15"),
	}
	for m, w := range want {
		if g := got[colour(fills[m])]; g != w {
			t.Errorf("mark %d is under %d characters, want %d:\n%.200q\n%.200q", m, len(g), len(w), g, w)
		}
	}
	pages := pdftext.Fills(t, b)
	if len(pages) < 3 {
		t.Fatalf("%d pages: the marked text does not cross one", len(pages))
	}
	for _, page := range pages[:2] {
		if !slices.ContainsFunc(page, func(f pdftext.Fill) bool { return f.Color == colour(margins[domain.MarkProposal]) }) {
			t.Errorf("no line in the margin of a marked page")
		}
	}
	for _, page := range pdftext.Pages(t, b) {
		for _, r := range page {
			if r.S == proposedNote {
				t.Errorf("«пропозиція» without a proposed item")
			}
		}
	}
}

// An empty name and an empty «Вирішили» have no word: the colour stands where they would.
func TestMarksTheEmptyPlaces(t *testing.T) {
	p := sample()
	p.Number = 0
	p.Items = p.Items[:1]
	it := &p.Items[0]
	it.Subject, it.SubjectPieces, it.Decision = "", []domain.PrintedPiece{{Mark: domain.MarkUnsure}}, []domain.PrintedPiece{{Mark: domain.MarkUnsure}}
	b, err := Printer{}.Print(p)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, page := range pdftext.Fills(t, b) {
		for _, f := range page {
			if f.Color == colour(fills[domain.MarkUnsure]) && f.W > 0 {
				n++
			}
		}
	}
	if n != 3 { // the agenda line, the heading of the item, «Вирішили»
		t.Errorf("%d places marked, want 3", n)
	}
}

// «пропозиція» stands in the left margin and moves nothing.
func TestProposedNoteIsInTheMargin(t *testing.T) {
	p := sample()
	without, err := Printer{}.Print(p)
	if err != nil {
		t.Fatal(err)
	}
	p.Items[1].Proposed = true
	with, err := Printer{}.Print(p)
	if err != nil {
		t.Fatal(err)
	}
	notes := 0
	var rest [][]pdftext.Run
	for _, page := range pdftext.Pages(t, with) {
		var kept []pdftext.Run
		for _, r := range page {
			if r.S == proposedNote {
				notes++
				if r.X > 20 {
					t.Errorf("the note is at %.1f points", r.X)
				}
				continue
			}
			kept = append(kept, r)
		}
		rest = append(rest, kept)
	}
	if notes != 1 {
		t.Fatalf("%d notes", notes)
	}
	// The note's font is set and set back, the words are where they were.
	for i, page := range pdftext.Pages(t, without) {
		if !slices.EqualFunc(page, rest[i], func(a, b pdftext.Run) bool { return a.X == b.X && a.Y == b.Y && a.S == b.S }) {
			t.Errorf("page %d moved", i+1)
		}
	}
}
