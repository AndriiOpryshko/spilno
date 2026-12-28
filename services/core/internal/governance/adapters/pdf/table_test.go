package pdf

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/pdf/pdftext"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

func tabled() domain.Printed {
	p := sample()
	p.Layout = domain.StandardLayout
	return p
}

// secondColumn is where the cells of the second of two columns start, in points.
const secondColumn = (left + width/2 + cellPadding) * 72 / 25.4

// inSecondColumn are the strings drawn there.
func inSecondColumn(t *testing.T, b []byte) (out []string) {
	t.Helper()
	for _, page := range pdftext.Pages(t, b) {
		for _, r := range page {
			if math.Abs(r.X-secondColumn) < 0.1 {
				out = append(out, r.S)
			}
		}
	}
	return out
}

func TestTableInATextAndInTheLayout(t *testing.T) {
	p := tabled()
	p.Items = p.Items[:1]
	p.Items[0].Decision = typed("Погодити:\n| Рахунок | Сума |\n| № 7 | 100,00 грн |\nДалі.")
	p.Layout = strings.Replace(p.Layout, "**Порядок денний:**", "| **Дата** | {дата_засідання} |\n| Голова | {головуючий} |\n\n**Порядок денний:**", 1)
	got := inSecondColumn(t, unmarkedPDF(t, p))
	want := []string{"28.12.2026", "Тестенко Іван Петрович", "Сума", "100,00 грн"}
	if !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
	text, _ := printed(t, p)
	inOrder(t, text, "Дата", "28.12.2026", "Голова", "Тестенко Іван Петрович", "Погодити:", "Рахунок Сума", "№ 7 100,00 грн", "Далі.")
	if strings.Contains(text, "|") {
		t.Errorf("bars are printed:\n%s", text)
	}
}

func TestLongTableRepeatsItsHeadingAndLosesNothing(t *testing.T) {
	p := tabled()
	rows := []string{"| Заголовок | Друга |"}
	for i := range 80 {
		rows = append(rows, fmt.Sprintf("| стрічка%d | x |", i))
	}
	// One row taller than a page.
	var tall []string
	for i := range 900 {
		tall = append(tall, fmt.Sprintf("слово%d", i))
	}
	rows = append(rows, "| "+strings.Join(tall, " ")+" | край |")
	p.Items[0].Decision = typed(strings.Join(rows, "\n"))
	b, err := Printer{}.Print(p)
	if err != nil {
		t.Fatal(err)
	}
	var all []string
	headed := 0
	for n, page := range pdftext.Pages(t, b) {
		text := strings.Join(pdftext.Lines(page), "\n")
		all = append(all, strings.Fields(text)...)
		if strings.Contains(text, "стрічка") || strings.Contains(text, "слово") {
			headed++
			if !strings.Contains(text, "Заголовок Друга") {
				t.Errorf("page %d has rows and no heading:\n%s", n+1, text)
			}
		}
		for _, r := range page {
			if r.Y < 20 { // points from the lower edge: below the footer's place
				t.Errorf("page %d: %q runs off", n+1, r.S)
			}
		}
	}
	if headed < 3 {
		t.Errorf("%d pages with rows", headed)
	}
	words := map[string]bool{}
	for _, w := range all {
		words[w] = true
	}
	for _, w := range append(tall, "стрічка0", "стрічка79", "край") {
		if !words[w] {
			t.Fatalf("%q is lost", w)
		}
	}
}

func TestMarksInCells(t *testing.T) {
	p := tabled()
	p.Items = p.Items[:1]
	value := &domain.Fragment{Slot: "s"}
	p.Items[0].Report, p.Items[0].Motion = nil, nil
	p.Items[0].Decision = []domain.PrintedPiece{
		{Text: "| Рахунок | Сума |\n| "}, {Text: "07.07.2025", Mark: domain.MarkFact}, {Text: " | "},
		{Text: "5,00 грн", Value: value, Mark: domain.MarkUnsure}, {Text: " |\n| дуже довга комірка яка переноситься на кілька рядків і ще трохи далі | x |"},
	}
	p.Items[0].Proposed = true
	b, err := Printer{}.Print(p)
	if err != nil {
		t.Fatal(err)
	}
	marked := pdftext.Marked(t, b)
	if marked[colour(fills[domain.MarkFact])] != "07.07.2025" || marked[colour(fills[domain.MarkUnsure])] != "5,00грн" {
		t.Errorf("%q", marked)
	}
	text, _ := printed(t, p)
	if strings.Count(text, proposedNote) != 1 {
		t.Errorf("not one note:\n%s", text)
	}
	sameAsMarked(t, p, unmarkedPDF(t, p))
}

func unmarkedPDF(t *testing.T, p domain.Printed) []byte {
	t.Helper()
	b, err := Printer{}.Print(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// A round frozen before layouts was voted on with these lines as lines.
func TestNoTablesInContentFrozenWithoutALayout(t *testing.T) {
	p := sample()
	p.Items[0].Decision = typed("| Рахунок | Сума |")
	text, _ := printed(t, p)
	inOrder(t, text, "| Рахунок | Сума |")
}

func TestNineColumnsAreLines(t *testing.T) {
	const wide = "|1|2|3|4|5|6|7|8|9|"
	p := tabled()
	p.Items[0].Decision = typed(wide + "\n| а | б |")
	p.Layout += "\n\n" + wide + "\n| в | г |"
	text, _ := printed(t, p)
	inOrder(t, text, wide, "| а | б |", wide, "| в | г |")
}
