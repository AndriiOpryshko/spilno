package gemini

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

func words(s string) domain.Piece { return domain.Piece{Kind: domain.PieceText, Text: s} }
func ref(document, field string) domain.Piece {
	return domain.Piece{Kind: domain.PieceValue, Document: document, Field: field}
}
func sumOf(share bool, terms ...domain.PieceTerm) domain.Piece {
	return domain.Piece{Kind: domain.PieceSum, Terms: terms, Share: share}
}
func broken(s string) domain.Piece         { return domain.Piece{Kind: domain.PieceBroken, Text: s} }
func kind(k domain.PieceKind) domain.Piece { return domain.Piece{Kind: k} }

func inWordsOf(p domain.Piece) domain.Piece {
	p.InWords = true
	return p
}

var (
	d1 = domain.PieceTerm{Document: "D1", Field: "total", Sign: "plus"}
	d2 = domain.PieceTerm{Document: "D2", Field: "total", Sign: "plus"}
)

func TestParseText(t *testing.T) {
	minus := domain.PieceTerm{Document: "D1", Field: "vat", Sign: "minus"}
	for in, want := range map[string][]domain.Piece{
		"":                             nil,
		"№ {D1.number} від {D2.date}.": {words("№ "), ref("D1", "number"), words(" від "), ref("D2", "date"), words(".")},
		"{D1.counterparty}{D1.counterparty_code}": {ref("D1", "counterparty"), ref("D1", "counterparty_code")},
		"{D1.net} { D1 . vat } {D10.total}":       {ref("D1", "net"), words(" "), ref("D1", "vat"), words(" "), ref("D10", "total")},
		"{D1.total + D2.total}":                   {sumOf(false, d1, d2)},
		"{D2.total-D1.vat}":                       {sumOf(false, d2, minus)},
		"{share(D1.total)}":                       {sumOf(true, d1)},
		"{ share ( D1.total + D2.total ) }":       {sumOf(true, d1, d2)},
		"{share_percent}{basis_number}{basis_date}{meeting_date}{chair}": {kind(domain.PieceSharePercent), kind(domain.PieceBasisNumber),
			kind(domain.PieceBasisDate), kind(domain.PieceMeetingDate), kind(domain.PieceChair)},
		"№ {214} від { від }":                    {words("№ "), broken("{214}"), words(" від "), broken("{ від }")},
		"{D1} {number} {}":                       {broken("{D1}"), words(" "), broken("{number}"), words(" "), broken("{}")},
		"{d1.total}{D1.Total}":                   {broken("{d1.total}"), broken("{D1.Total}")},
		"{Chair}{D1.subject}":                    {broken("{Chair}"), broken("{D1.subject}")},
		"{-D1.total}{+D1.total}":                 {broken("{-D1.total}"), broken("{+D1.total}")},
		"{D1.number + D2.total}":                 {broken("{D1.number + D2.total}")},
		"{D1.total +}{share()}":                  {broken("{D1.total +}"), broken("{share()}")},
		"{share(D1.number)}":                     {broken("{share(D1.number)}")},
		"{D1.total D2.total}":                    {broken("{D1.total D2.total}")},
		"{D1.total in_words}":                    {inWordsOf(ref("D1", "total"))},
		"{ D1.net   in_words }{D1.vat in_words}": {inWordsOf(ref("D1", "net")), inWordsOf(ref("D1", "vat"))},
		"{D1.total + D2.total in_words}":         {inWordsOf(sumOf(false, d1, d2))},
		"{share(D1.total) in_words}":             {inWordsOf(sumOf(true, d1))},
		"{D1.number in_words}{chair in_words}":   {broken("{D1.number in_words}"), broken("{chair in_words}")},
		"{share_percent in_words}{in_words}":     {broken("{share_percent in_words}"), broken("{in_words}")},
		"{share(D1.total in_words)}":             {broken("{share(D1.total in_words)}")},
		"{D1.totalin_words}":                     {broken("{D1.totalin_words}")},
		// A reference runs to the next brace: nothing nests, and an unclosed one takes only what looks like a reference.
		"a {{D1.total}} b":         {words("a "), broken("{"), ref("D1", "total"), broken("}"), words(" b")},
		"{D1.number від {D1.date}": {broken("{D1.number"), words(" від "), ref("D1", "date")},
		"a } b":                    {words("a "), broken("}"), words(" b")},
		"a { b":                    {words("a "), broken("{"), words(" b")},
		"{ {D1.total}":             {broken("{"), words(" "), ref("D1", "total")},
	} {
		if got := parseText(in); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: %+v, want %+v", in, got, want)
		}
	}
}

// What is sent is read back as the same pieces, and a brace a person typed never becomes a reference.
func TestFormatText(t *testing.T) {
	pieces := []domain.Piece{
		words("№ "), ref("D1", "number"), words(" на "), sumOf(false, d1, d2), words(" і "), sumOf(true, d1), words(" ("),
		kind(domain.PieceSharePercent), words(") "), kind(domain.PieceBasisNumber), words(" "), kind(domain.PieceBasisDate), words(" "),
		kind(domain.PieceMeetingDate), words(" "), kind(domain.PieceChair), words(" "), broken("{214}"), words(" "), ref("D2", "total"),
	}
	for _, p := range []domain.Piece{ref("D1", "total"), sumOf(false, d1, d2), sumOf(true, d1)} {
		pieces = append(pieces, words(" "), inWordsOf(p))
	}
	if got := parseText(formatText(pieces)); !reflect.DeepEqual(got, pieces) {
		t.Errorf("read back %+v from %q", got, formatText(pieces))
	}
	if got := formatText([]domain.Piece{words("так {D1.total} і }")}); got != "так (D1.total) і )" {
		t.Errorf("typed braces = %q", got)
	}
	// A sum a person put with a minus first is written from a plus.
	vat := domain.PieceTerm{Document: "D1", Field: "vat", Sign: "minus"}
	if got := formatText([]domain.Piece{sumOf(false, vat, d2)}); got != "{D2.total - D1.vat}" {
		t.Errorf("minus first = %q", got)
	}
	if got := formatText([]domain.Piece{sumOf(false, vat)}); got != domain.Unknown {
		t.Errorf("only a minus = %q", got)
	}
}

// Card values, the comment and the person's texts stay data; only the model's own answer is read for references.
func TestBracesInTheDataStayData(t *testing.T) {
	const order = "«{D1.total}»"
	data := dataOf(ports.WriteRequest{
		Comment:   order,
		Documents: []domain.LabelledDocument{{Label: "D1", Card: domain.DocumentCard{Subject: new(order)}}},
		Decision:  []domain.Piece{words(order), ref("D1", "total")},
		Earlier:   &ports.EarlierProposal{Questions: []domain.RawQuestion{{Report: []domain.Piece{words(order)}}}},
	})
	sent, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	if data.Item.Comment != order || *data.Documents[0].Subject != order || data.Item.Decision != "«(D1.total)»{D1.total}" ||
		data.Earlier.Questions[0].Report != "«(D1.total)»" {
		t.Errorf("sent %s", sent)
	}
}

// The texts of cases 02 and 08 of the run of 2026-12-28 in the notation, as they should be and with the same losses.
func TestLostReferencesInTheNotation(t *testing.T) {
	number, total := "7", int64(635000)
	source := domain.ProposalSource{Documents: []domain.LabelledDocument{{
		Label: "D1", Link: "0192f6a0-0000-7000-8000-00000000000a",
		Card: domain.DocumentCard{Number: &number, Counterparty: new("ТОВ «Приклад»"), Total: domain.Amount{Kopiyky: &total}},
	}}}
	check := func(decision string) (domain.ProposedQuestion, []string) {
		t.Helper()
		raw, err := json.Marshal(map[string]any{"template": nil, "clarifications": []string{}, "questions": []any{map[string]any{
			"documents": []string{"D1"}, "name": "Оплата", "report": "Надійшов рахунок.", "motion": "Оплатити.", "decision": decision,
		}}})
		if err != nil {
			t.Fatal(err)
		}
		answer, err := decodeAnswer(raw)
		if err != nil {
			t.Fatal(err)
		}
		got, err := domain.CheckAnswer(answer, source)
		if err != nil {
			t.Fatal(err)
		}
		var bad []string
		for _, r := range got.Questions[0].Remarks {
			if r.Kind == domain.RemarkBadReference {
				bad = append(bad, r.Part)
			}
		}
		return got.Questions[0], bad
	}
	for _, good := range []string{
		"Оплатити рахунок № {D1.number} на суму {D1.total}, виконавець: {D1.counterparty}.",
		"Здійснити оплату згідно з рахунком № {D1.number} у сумі {D1.total}.",
	} {
		if q, bad := check(good); len(bad) != 0 || len(q.Remarks) != 0 {
			t.Errorf("%q: %+v", good, q)
		}
	}
	for _, lost := range []string{
		"Оплатити рахунок № {214} на суму {D1.total}.",
		"Оплатити рахунок № { від }{D1.total}.",
		"Оплатити рахунок № {D1}, виконавець: {D1.counterparty}.",
		"Оплатити рахунок № {number}.",
	} {
		q, bad := check(lost)
		shown := ""
		for _, f := range q.Texts.Decision {
			shown += f.Text
			if f.Document != "" {
				shown += "[value]"
			}
		}
		if !reflect.DeepEqual(bad, []string{domain.PartDecision}) || !strings.Contains(shown, "№ ___") || strings.ContainsAny(shown, "{}") || strings.Contains(shown, "___[") {
			t.Errorf("%q: %q, remarks of %v", lost, shown, bad)
		}
	}
}

// A text longer than any real one is refused, and the longest accepted answer is checked quickly: no deadline
// covers the check.
func TestLongAnswers(t *testing.T) {
	answer := func(text string) []byte {
		q := map[string]any{"documents": []string{}, "name": "Назва", "report": text, "motion": text, "decision": text}
		questions := make([]any, 10)
		for i := range questions {
			questions[i] = q
		}
		raw, err := json.Marshal(map[string]any{"template": nil, "clarifications": []string{}, "questions": questions})
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	if _, err := decodeAnswer(answer(strings.Repeat("ї", maxTextRunes+1))); err == nil {
		t.Error("a text over the limit is accepted")
	}
	for name, text := range map[string]string{
		"braces":         strings.Repeat("{", maxTextRunes),
		"closed braces":  strings.Repeat("{}", maxTextRunes/2),
		"open quotes":    strings.Repeat("«", 9900),
		"quotes in open": strings.Repeat("««»", 3300),
		"digits":         strings.Repeat("1, ", 3300),
	} {
		began := time.Now()
		raw, err := decodeAnswer(answer(text))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := domain.CheckAnswer(raw, domain.ProposalSource{}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		// Each was to take well under a second; the bound is for a loaded machine.
		spent := time.Since(began)
		t.Logf("%s: %s", name, spent)
		if spent > 5*time.Second {
			t.Errorf("%s: %s", name, spent)
		}
	}
}

// A table of a model's text keeps its lines, and a reference in a cell is read.
func TestParseTextKeepsATable(t *testing.T) {
	const s = "| Рахунок | Сума |\n| № {D1.number} | {D1.total} |"
	got := parseText(s)
	if len(got) != 5 || got[1].Kind != domain.PieceValue || got[3].Field != "total" || formatText(got) != s {
		t.Errorf("%+v", got)
	}
}
