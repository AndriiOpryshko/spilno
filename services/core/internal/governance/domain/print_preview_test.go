package domain

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// shown writes the pieces with their marks: «?» unsure, «!» an old fact, «+» proposed.
func shown(pieces []PrintedPiece) string {
	var b strings.Builder
	for _, p := range pieces {
		switch p.Mark {
		case MarkNone:
			b.WriteString(p.Text)
		default:
			b.WriteString("[" + map[Mark]string{MarkProposal: "+", MarkUnsure: "?", MarkFact: "!"}[p.Mark] + p.Text + "]")
		}
	}
	return b.String()
}

func TestPreviewMarks(t *testing.T) {
	amount := int64(100000)
	number := "7"
	date := time.Date(2027, 1, 12, 0, 0, 0, 0, time.UTC)
	doc := func(state AmountsState) PDFDocument {
		return PDFDocument{ID: [16]byte{1}, Card: DocumentCard{State: state, Total: Amount{Kopiyky: &amount}, Number: &number}}
	}
	link := doc(AmountsConfirmed).linkID()
	total := Fragment{Document: link, Field: FieldTotal}
	numberOf := Fragment{Document: link, Field: FieldNumber}
	missing := Fragment{Document: link, Field: FieldCounterparty}
	typed := func(s string) Fragment { return Fragment{Text: s} }

	for name, c := range map[string]struct {
		state AmountsState
		facts []string
		in    []Fragment
		want  string
	}{
		"nothing to mark": {AmountsConfirmed, nil, []Fragment{typed("Рахунок № "), numberOf, typed(" на "), total},
			"Рахунок № 7 на 1\u00a0000,00 грн"},
		"missing":          {AmountsConfirmed, nil, []Fragment{typed("від "), missing}, "від [?___]"},
		"typed blank":      {AmountsConfirmed, nil, []Fragment{typed("Суму ____ грн.")}, "Суму [?____] грн."},
		"sum to review":    {AmountsNeedsReview, nil, []Fragment{numberOf, typed(" "), total}, "7 [?1\u00a0000,00 грн]"},
		"card never saved": {AmountsNoCard, nil, []Fragment{numberOf}, "[?7]"},
		"computed sum to review": {AmountsNeedsReview, nil, []Fragment{{Computed: &Computed{Terms: []ComputedTerm{{Document: link, Field: FieldTotal, Sign: "plus"}}}}},
			"[?1\u00a0000,00 грн]"},
		"old sum written otherwise": {AmountsConfirmed, []string{"1 234,00"}, []Fragment{typed("Сплатити 1234 грн, не 12340 грн.")},
			"Сплатити [!1234] грн, не 12340 грн."},
		"old date in words": {AmountsConfirmed, []string{"13.05.2026"}, []Fragment{typed("від  13 травня 2026 року.")},
			"від  [!13 травня 2026 року]."},
		"old company": {AmountsConfirmed, []string{"ТОВ «Приклад Буд»"}, []Fragment{typed("з ТОВ “Приклад Буд” і далі")},
			"з [!ТОВ “Приклад Буд”] і далі"},
		"old number cut by hidden characters": {AmountsConfirmed, []string{"4567"}, []Fragment{typed("№ 45\u200b67.")}, "[!№ 45\u200b67]."},
		"old number beside a value": {AmountsConfirmed, []string{"50"}, []Fragment{total, typed(" + 50")},
			"1\u00a0000,00 грн + [!50]"},
		"old number in two pieces": {AmountsConfirmed, []string{"4567"}, []Fragment{typed("№ 45"), typed("67")}, "[!№ 45][!67]"},
		"old words of numbers": {AmountsConfirmed, []string{"двадцять п'ять"}, []Fragment{typed("за двадцять п’ять днів")},
			"за [!двадцять п’ять] днів"},
	} {
		it := PDFItem{Subject: str("Про оплату"), Texts: Texts{Decision: c.in}, Documents: []PDFDocument{doc(c.state)}}
		got := it.Preview(date, "Тестенко Т.Т.", c.facts, false, false)
		if s := shown(got.Decision); s != c.want {
			t.Errorf("%s: %q, want %q", name, s, c.want)
		}
		// The words are those the vote prints.
		strict, _ := it.Pieces(c.in, date, "Тестенко Т.Т.")
		if a, b := joined(got.Decision), joined(strict); a != b {
			t.Errorf("%s: %q is not %q", name, a, b)
		}
	}
}

func joined(pieces []PrintedPiece) (out string) {
	for _, p := range pieces {
		out += p.Text
	}
	return out
}

func TestPreviewOfEmptyAndProposedItems(t *testing.T) {
	got := PDFItem{}.Preview(time.Time{}, "", nil, false, false)
	for name, pieces := range map[string][]PrintedPiece{"subject": got.SubjectPieces, "decision": got.Decision} {
		if len(pieces) != 1 || pieces[0] != (PrintedPiece{Mark: MarkUnsure}) {
			t.Errorf("empty %s: %+v", name, pieces)
		}
	}
	if len(got.Report) != 0 || len(got.Motion) != 0 || got.Proposed {
		t.Errorf("%+v", got)
	}

	it := PDFItem{Subject: str("Про замок"), Texts: Texts{Report: []Fragment{{Meeting: "chair"}}, Decision: []Fragment{{Text: "Оплатити 500."}}}}
	got = it.Preview(time.Time{}, "", []string{"500"}, true, true)
	if s := []string{shown(got.SubjectPieces), shown(got.Report), shown(got.Decision)}; !got.Proposed ||
		!slices.Equal(s, []string{"[+Про замок]", "[?___]", "[+Оплатити ][!500][+.]"}) {
		t.Errorf("%q", s)
	}
}
