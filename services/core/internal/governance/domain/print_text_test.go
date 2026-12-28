package domain

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Each case reads as the web's fragmentText writes the same value.
func TestPieces(t *testing.T) {
	link := uuid.New()
	number, party, code, currency, eur, typed, person := "14", "ТОВ «Тест Буд»", "00000000", "UAH", "EUR", "з резерву", "Тестенко Іван"
	amount := func(v int64) Amount { return Amount{Kopiyky: &v} }
	kop := int64(1260000)
	date := time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	end := time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)
	item := PDFItem{
		Documents: []PDFDocument{{ID: link, Card: DocumentCard{
			Number: &number, Counterparty: &party, CounterpartyCode: &code, DocumentDate: &date,
			Net: amount(1050000), VAT: amount(210000), Total: amount(1260000),
		}}},
		Slots: map[string]PDFSlot{"s": {Confirmed: true, Words: "10,00 грн"}},
	}
	id := link.String()
	term := func(f TextField, sign string) ComputedTerm { return ComputedTerm{Document: id, Field: f, Sign: sign} }
	for name, c := range map[string]struct {
		f    Fragment
		want string
	}{
		"typed":           {Fragment{Text: "Погодити "}, "Погодити "},
		"total":           {Fragment{Document: id, Field: FieldTotal}, "12\u00a0600,00 грн"},
		"total in words":  {Fragment{Document: id, Field: FieldTotal, InWords: true}, "12\u00a0600,00 грн (дванадцять тисяч шістсот гривень 00 копійок)"},
		"number":          {Fragment{Document: id, Field: FieldNumber}, "14"},
		"date":            {Fragment{Document: id, Field: FieldDate}, "05.01.2027"},
		"counterparty":    {Fragment{Document: id, Field: FieldCounterparty}, party},
		"code":            {Fragment{Document: id, Field: FieldCounterpartyCode}, code},
		"sum of two":      {Fragment{Computed: &Computed{Terms: []ComputedTerm{term(FieldNet, "plus"), term(FieldVAT, "plus")}}}, "12\u00a0600,00 грн"},
		"share of a sum":  {Fragment{Computed: &Computed{Terms: []ComputedTerm{term(FieldTotal, "plus")}, Share: &Share{1, 3}}}, "4\u00a0200,00 грн"},
		"share":           {Fragment{Share: &Share{Part: 2, Whole: 3}}, "66,67 %"},
		"meeting date":    {Fragment{Meeting: "date"}, "12.01.2027"},
		"meeting chair":   {Fragment{Meeting: "chair"}, person},
		"meeting present": {Fragment{Meeting: "present"}, "___"},
		"slot":            {Fragment{Slot: "s"}, "10,00 грн"},
	} {
		got, ok := item.Pieces([]Fragment{c.f}, time.Date(2027, 1, 12, 0, 0, 0, 0, time.UTC), person)
		if !ok || len(got) != 1 || got[0].Text != c.want || (got[0].Value != nil) != c.f.isValue() {
			t.Errorf("%s: %+v, %t; want %q", name, got, ok, c.want)
		}
	}
	for name, f := range map[string]Fragment{
		"no card value": {Document: uuid.NewString(), Field: FieldTotal},
		"no slot value": {Slot: "other"},
		"sum of zero":   {Computed: &Computed{Terms: []ComputedTerm{term(FieldNet, "plus"), term(FieldNet, "minus")}}},
	} {
		if got, ok := item.Pieces([]Fragment{f}, date, person); ok {
			t.Errorf("%s: printed %+v", name, got)
		}
	}
	for want, got := range map[string]string{
		"10,00 грн":               SlotWords(&[]int64{1000}[0], &currency, nil, nil, nil, nil),
		"":                        SlotWords(&kop, &eur, nil, nil, nil, nil),
		"05.01.2027 – 01.02.2027": SlotWords(nil, nil, &date, &end, nil, nil),
		"05.01.2027":              SlotWords(nil, nil, &date, nil, nil, nil),
		person:                    SlotWords(nil, nil, nil, nil, &person, nil),
		typed:                     SlotWords(nil, nil, nil, nil, nil, &typed),
	} {
		if got != want {
			t.Errorf("SlotWords = %q, want %q", got, want)
		}
	}
}

// AC-64: a слот рішення that is not confirmed never reaches the PDF.
func TestBeforePDFBlocksAnUnconfirmedSlot(t *testing.T) {
	subject, id := "Тема", [16]byte{1}
	for name, c := range map[string]struct {
		slot PDFSlot
		want []PDFIssueKind
	}{
		"confirmed":   {PDFSlot{Confirmed: true, Words: "10,00 грн"}, nil},
		"unconfirmed": {PDFSlot{Words: "10,00 грн"}, []PDFIssueKind{IssueAmountsUnconfirmed}},
		"no value":    {PDFSlot{Confirmed: true}, []PDFIssueKind{IssueValueMissing}},
	} {
		got := BeforePDF(PDFInput{HasChair: true, Items: []PDFItem{{
			ID: id, Subject: &subject, Texts: Texts{Report: []Fragment{{Slot: "s"}}, Decision: []Fragment{{Text: "Погодити."}}},
			Slots: map[string]PDFSlot{"s": c.slot},
		}}})
		var kinds []PDFIssueKind
		for _, i := range got {
			if !i.Blocking || i.ItemDocumentID != nil || i.AgendaItemID == nil {
				t.Errorf("%s: %+v", name, i)
			}
			kinds = append(kinds, i.Kind)
		}
		if !slices.Equal(kinds, c.want) {
			t.Errorf("%s: %v, want %v", name, kinds, c.want)
		}
	}
}

// The same table holds the web's shownWords.
func TestFullStops(t *testing.T) {
	data, err := os.ReadFile("testdata/full_stops.json")
	if err != nil {
		t.Fatal(err)
	}
	var table []struct {
		Name      string
		Fragments []struct{ Text, Value *string }
		Shown     []string
	}
	if err := json.Unmarshal(data, &table); err != nil || len(table) == 0 {
		t.Fatal(len(table), err)
	}
	for _, c := range table {
		item := PDFItem{Slots: map[string]PDFSlot{}}
		var fragments []Fragment
		for i, f := range c.Fragments {
			if f.Text != nil {
				fragments = append(fragments, Fragment{Text: *f.Text})
				continue
			}
			slot := strconv.Itoa(i)
			item.Slots[slot] = PDFSlot{Confirmed: true, Words: *f.Value}
			fragments = append(fragments, Fragment{Slot: slot})
		}
		pieces, ok := item.Pieces(fragments, time.Time{}, "")
		var got []string
		for _, p := range pieces {
			got = append(got, p.Text)
		}
		if !ok || !slices.Equal(got, c.Shown) {
			t.Errorf("%s: %q, want %q", c.Name, got, c.Shown)
		}
	}
}
