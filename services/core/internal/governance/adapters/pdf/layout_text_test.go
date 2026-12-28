package pdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/pdf/pdftext"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// Parts in another order, optional ones left out, own words, markup inside lines.
const ownLayout = `**{назва_осбб}**, засідання {дата_засідання}

>>Протокол **{номер_протоколу}** зборів<<
Присутні:
{список_присутніх}
{порядок_денний}

{початок_питання}
**{назва_питання}**
{таблиця_голосування}

**Слухали:**
{розгляд}

Пропозиція:
{запропонував}

**Ухвалили:**
{вирішили}
{кінець_питання}

Непарна **позначка і >>стрілка
**Тут:** дуже довгий власний рядок, який не вміщається в один і переноситься далі, бо слів у ньому забагато для ширини сторінки.
{підписи}`

func TestOwnLayout(t *testing.T) {
	p := sample()
	p.Layout = ownLayout
	text, byPage := printed(t, p)
	inOrder(t, text,
		"«ЗРАЗКОВА\u00a01» , засідання 28.12.2026", "Протокол № 34 зборів", "Присутні:", "1. Тестенко Іван Петрович",
		"1. Про оплату матеріалів", "Про оплату матеріалів", "Член правління", "Слухали:", "Доповідач повідомив",
		"Пропозиція:", "Погодити оплату", "Ухвалили:", "Оплату провести", "Про укладення договору", "Ухвалили:",
		"Непарна **позначка і >>стрілка", "Тут: дуже довгий власний рядок", "сторінки.", "(підпис)",
	)
	for _, gone := range []string{"Головуючий", "Секретар", "ЄДРПОУ 00000000", "Дата засідання", "Питання №"} {
		if strings.Contains(text, gone) {
			t.Errorf("%q is printed", gone)
		}
	}
	if len(byPage) != 2 {
		t.Errorf("%d pages", len(byPage))
	}

	p.Items[0].Report, p.Items[0].Motion = nil, nil
	p.Items = p.Items[:1]
	text, _ = printed(t, p)
	inOrder(t, text, "Член правління", "Ухвалили:")
	if strings.Contains(text, "Слухали") || strings.Contains(text, "Пропозиція") {
		t.Errorf("the heading of an empty text is printed:\n%s", text)
	}
}

// Markup and braces in a value or an item's text are never read.
func TestValuesAreNeverMarkup(t *testing.T) {
	const s = ">>**{підписи}**<< {невідоме}"
	p := sample()
	p.Association.Name, p.Board[0].FullName, p.MeetingForm = s, s, s
	p.Chair = p.Board[0]
	p.Items[0].Subject = s
	p.Items[0].Decision = typed(s)
	text, _ := printed(t, p)
	// The name, the date's line, attendance, chair, agenda, heading, table, «Вирішили», signatures' heading and line.
	if n := strings.Count(text, "{невідоме}"); n < 9 {
		t.Errorf("printed %d times:\n%s", n, text)
	}
	inOrder(t, text, "Вирішили:\n"+s+"\n")
}

// A heading stays with what follows and a continued table repeats its head in a layout of its own too.
func TestOwnLayoutBreaksPages(t *testing.T) {
	for extra := range 60 {
		p := sample()
		p.Layout = strings.Replace(ownLayout, "**Ухвалили:**\n", "**Ухвалили:**\n\n", 1)
		p.Items[0].Report = typed(strings.Repeat("Рядок тексту.\n", extra) + "Кінець.")
		_, byPage := printed(t, p)
		for n, page := range byPage {
			if last := page[len(page)-2]; slices.Contains([]string{"Слухали:", "Пропозиція:", "Ухвалили:", "Присутні:"}, last) {
				t.Fatalf("%d extra lines: page %d ends with %q", extra, n+1, last)
			}
		}
	}
	p := sample()
	p.Layout = ownLayout
	var names []string
	for i := range 40 {
		names = append(names, fmt.Sprintf("Тестовий Член %02d", i+1))
	}
	p.Board = members(names...)
	text, _ := printed(t, p)
	if c := strings.Count(text, "№ Член правління"); c < 4 {
		t.Errorf("%d table heads for two tables over pages", c)
	}
}

// The preview marks what is typed in the layout; the PDF of the vote does not, and the marks move nothing.
func TestMarksFactsTypedInTheLayout(t *testing.T) {
	p := sample()
	p.Number = 0
	p.Layout = strings.Replace(domain.StandardLayout, "Дата засідання: {дата_засідання}",
		"Рішення від 05.03.2025, Тестенко Т.Т.\n**Вартість 700 грн**\nДата засідання: {дата_засідання}", 1)
	p.Layout = strings.Replace(p.Layout, "Дата засідання: {", "Дата 07.07.2025 засідання: {", 1)
	vote, err := Printer{}.Print(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := pdftext.Marked(t, vote); len(got) != 0 {
		t.Errorf("marks in the PDF of the vote: %v", got)
	}
	p.MarkLayout = true
	preview, err := Printer{}.Print(p)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := pdftext.Marked(t, preview)[colour(fills[domain.MarkFact])], unspaced("05.03.2025", "Тестенко Т.Т.", "700", "07.07.2025"); got != want {
		t.Errorf("marked %q, want %q", got, want)
	}
	for i, page := range pdftext.Pages(t, preview) {
		if !slices.Equal(page, pdftext.Pages(t, vote)[i]) {
			t.Errorf("marks move page %d", i+1)
		}
	}
}

func TestInvalidLayoutIsNotPrinted(t *testing.T) {
	p := sample()
	p.Layout = "таємний текст"
	if _, err := (Printer{}).Print(p); err == nil || strings.Contains(err.Error(), "таємний") {
		t.Fatalf("error %v", err)
	}
}
