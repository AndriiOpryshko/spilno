package domain

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

const (
	propLinkA = "0192f6a0-0000-7000-8000-00000000000a"
	propLinkB = "0192f6a0-0000-7000-8000-00000000000b"
)

func proposalSource() ProposalSource {
	kop := func(v int64) Amount { return Amount{Kopiyky: &v} }
	day := time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	part, whole, basis := int64(400000), int64(5000000), "3"
	return ProposalSource{
		Documents: []LabelledDocument{
			{Label: "D1", Link: propLinkA, Card: DocumentCard{Number: new("7"), DocumentDate: &day, Total: kop(1000000), VAT: kop(100), State: AmountsNeedsReview}},
			{Label: "D2", Link: strings.ToUpper(propLinkB), Card: DocumentCard{Total: kop(2000000)}},
		},
		Templates: []LabelledTemplate{
			{Label: "T1", Template: DecisionTemplate{ID: [16]byte{1}, SharePart: &part, ShareWhole: &whole}, BasisNumber: &basis, BasisDate: &day},
			{Label: "T2", Template: DecisionTemplate{ID: [16]byte{2}}},
		},
	}
}

func pieceText(s string) Piece { return Piece{Kind: PieceText, Text: s} }
func cardValue(document, field string) Piece {
	return Piece{Kind: PieceValue, Document: document, Field: field}
}
func sumTerm(document, field, sign string) PieceTerm { return PieceTerm{document, field, sign} }
func pieceSum(share bool, terms ...PieceTerm) Piece {
	return Piece{Kind: PieceSum, Terms: terms, Share: share}
}

// AC-85, AC-86: only a reference the item and the template can fill survives.
func TestCheckAnswerPieces(t *testing.T) {
	share := &Share{400000, 5000000}
	plus := func(link string) ComputedTerm { return ComputedTerm{link, FieldTotal, "plus"} }
	bad := []Fragment{{Text: "___"}}
	for name, tc := range map[string]struct {
		template string
		piece    Piece
		want     []Fragment
		docs     []string // beyond the listed D1
	}{
		"a value":                    {"", cardValue("D1", "number"), []Fragment{{Document: propLinkA, Field: FieldNumber}}, nil},
		"a document not listed":      {"", cardValue("D2", "total"), []Fragment{{Document: propLinkB, Field: FieldTotal}}, []string{propLinkB}},
		"a foreign document":         {"", cardValue("D9", "total"), bad, nil},
		"a field the card lacks":     {"", cardValue("D1", "counterparty"), bad, nil},
		"no such field":              {"", cardValue("D1", "iban"), bad, nil},
		"one plus term":              {"", pieceSum(false, sumTerm("D1", "total", "plus")), []Fragment{{Document: propLinkA, Field: FieldTotal}}, nil},
		"minus":                      {"", pieceSum(false, sumTerm("D2", "total", "plus"), sumTerm("D1", "total", "minus")), []Fragment{{Computed: &Computed{Terms: []ComputedTerm{plus(propLinkB), {propLinkA, FieldTotal, "minus"}}}}}, []string{propLinkB}},
		"the share of one term":      {"T1", pieceSum(true, sumTerm("D1", "total", "plus")), []Fragment{{Computed: &Computed{Terms: []ComputedTerm{plus(propLinkA)}, Share: share}}}, nil},
		"a share with no template":   {"", pieceSum(true, sumTerm("D1", "total", "plus")), bad, nil},
		"a share with no areas":      {"T2", pieceSum(true, sumTerm("D1", "total", "plus")), bad, nil},
		"one term missing":           {"", pieceSum(false, sumTerm("D1", "total", "plus"), sumTerm("D2", "net", "plus")), bad, []string{propLinkB}},
		"a term of no sum":           {"", pieceSum(false, sumTerm("D1", "number", "plus")), bad, nil},
		"a term of no sign":          {"", pieceSum(false, sumTerm("D1", "total", "times")), bad, nil},
		"no terms":                   {"", pieceSum(false), bad, nil},
		"21 terms":                   {"", pieceSum(false, slices.Repeat([]PieceTerm{sumTerm("D1", "total", "plus")}, 21)...), bad, nil},
		"zero":                       {"", pieceSum(false, sumTerm("D1", "total", "plus"), sumTerm("D1", "total", "minus")), bad, nil},
		"less than zero":             {"", pieceSum(false, sumTerm("D1", "total", "plus"), sumTerm("D2", "total", "minus")), bad, []string{propLinkB}},
		"a lone minus":               {"", pieceSum(false, sumTerm("D1", "total", "minus")), bad, nil},
		"the percent":                {"T1", Piece{Kind: PieceSharePercent}, []Fragment{{Share: share}}, nil},
		"the percent with no areas":  {"T2", Piece{Kind: PieceSharePercent}, bad, nil},
		"the basis number":           {"T1", Piece{Kind: PieceBasis, Field: "number"}, []Fragment{{Text: "3"}}, nil},
		"the basis date":             {"T1", Piece{Kind: PieceBasis, Field: "date"}, []Fragment{{Text: "05.01.2027"}}, nil},
		"a basis there is none of":   {"T2", Piece{Kind: PieceBasis, Field: "number"}, bad, nil},
		"the chair":                  {"", Piece{Kind: PieceMeeting, Field: "chair"}, []Fragment{{Meeting: "chair"}}, nil},
		"those present":              {"", Piece{Kind: PieceMeeting, Field: "present"}, bad, nil},
		"an unknown kind":            {"", Piece{Kind: "slot", Text: "x"}, bad, nil},
		"NUL and invalid UTF-8":      {"", pieceText("a\x00b\xff"), []Fragment{{Text: "ab"}}, nil},
		"an unknown template counts": {"T9", Piece{Kind: PieceSharePercent}, bad, nil},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := CheckAnswer(RawAnswer{Template: tc.template, Questions: []RawQuestion{{Documents: []string{"D1", "D1", "D7"}, Decision: []Piece{tc.piece}}}}, proposalSource())
			if err != nil {
				t.Fatal(err)
			}
			q := got.Questions[0]
			if !reflect.DeepEqual(q.Texts.Decision, tc.want) {
				t.Errorf("decision = %+v, want %+v", q.Texts.Decision, tc.want)
			}
			if want := append([]string{propLinkA}, tc.docs...); !slices.Equal(q.Documents, want) {
				t.Errorf("documents = %v, want %v", q.Documents, want)
			}
			reported := slices.ContainsFunc(q.Remarks, func(r Remark) bool { return r.Kind == RemarkBadReference && r.Text == nil && r.Part == PartDecision })
			if isBad := reflect.DeepEqual(tc.want, bad); reported != isBad {
				t.Errorf("bad reference reported %v, want %v: %+v", reported, isBad, q.Remarks)
			}
		})
	}
}

func TestCheckAnswerQuestions(t *testing.T) {
	ok := RawQuestion{Name: " Оплата\n насоса 5 ", Decision: []Piece{pieceText("Без ПДВ"), pieceText(" не платити."), cardValue("D1", "total")}, Documents: []string{"D1"}}
	got, err := CheckAnswer(RawAnswer{
		Template: "T2", Questions: []RawQuestion{ok, ok},
		Clarifications: []string{" ", " Хто платить? ", strings.Repeat("слово ", 80), "три", "чотири"},
	}, proposalSource())
	if err != nil {
		t.Fatal(err)
	}
	q := got.Questions[0]
	if *got.TemplateID != [16]byte{2} || *q.Name != "Оплата насоса 5" || len(q.Texts.Decision) != 2 || q.Texts.Report == nil || q.Texts.Motion == nil {
		t.Errorf("question = %+v", q)
	}
	var reported []string
	for _, r := range q.Remarks {
		reported = append(reported, r.Part+" "+*r.Text)
	}
	if want := []string{"subject 5", "decision Без ПДВ"}; !slices.Equal(reported, want) {
		t.Errorf("remarks = %q, want %q", reported, want)
	}
	c := got.Clarifications
	if len(c) != 3 || c[0] != "Хто платить?" || utf8.RuneCountInString(c[1]) > 300 || !strings.HasSuffix(c[1], "слово") || c[2] != "три" {
		t.Errorf("clarifications = %q", c)
	}

	named := proposalSource()
	named.HasName = true
	got, err = CheckAnswer(RawAnswer{Template: "T7", Questions: []RawQuestion{ok, ok}}, named)
	if err != nil || got.TemplateID != nil || got.Questions[0].Name != nil || got.Questions[1].Name == nil || got.Clarifications == nil {
		t.Errorf("named item: %+v, %v", got, err)
	}

	// It is stored as jsonb and read back as it was.
	raw, err := json.Marshal(got.Questions)
	if err != nil {
		t.Fatal(err)
	}
	var back []ProposedQuestion
	if err := json.Unmarshal(raw, &back); err != nil || !reflect.DeepEqual(back, got.Questions) {
		t.Errorf("read back %+v, %v from %s", back, err, raw)
	}

	one := func(q RawQuestion) RawAnswer { return RawAnswer{Questions: []RawQuestion{q}} }
	decision := []Piece{pieceText("так")}
	var many []Piece
	for range 251 {
		many = append(many, pieceText("а "), Piece{Kind: PieceMeeting, Field: "date"})
	}
	for name, raw := range map[string]RawAnswer{
		"no question":      {},
		"eleven questions": {Questions: slices.Repeat([]RawQuestion{ok}, 11)},
		"no decision":      one(RawQuestion{Report: decision}),
		"blank decision":   one(RawQuestion{Decision: []Piece{pieceText("  "), pieceText("")}}),
		"a long name":      one(RawQuestion{Name: strings.Repeat("я", 501), Decision: decision}),
		"a long text":      one(RawQuestion{Decision: []Piece{pieceText(strings.Repeat("я", 6000)), pieceText(strings.Repeat("я", 6000))}}),
		"502 fragments":    one(RawQuestion{Decision: many}),
	} {
		if _, err := CheckAnswer(raw, proposalSource()); !errors.Is(err, ErrMalformedAnswer) {
			t.Errorf("%s: %v, want malformed", name, err)
		}
	}
}

// Whatever a model answers, the check does not panic and its result can be saved.
func TestCheckAnswerOddInput(t *testing.T) {
	odd := []string{"", "D1", "D2", "D9", "T1", "total", "net", "number", "date", "plus", "minus", "chair", "\x00", "\xff", "«", "\"", "№ 7", "ТОВ ", "5 травня", "___", " ", "п'ять ", strings.Repeat("я", 3000)}
	r := rand.New(rand.NewPCG(1, 2))
	pick := func() string { return odd[r.IntN(len(odd))] }
	pieces := func() (out []Piece) {
		kinds := []PieceKind{PieceText, PieceValue, PieceSum, PieceSharePercent, PieceBasis, PieceMeeting, "?"}
		for range r.IntN(6) {
			p := Piece{Kind: kinds[r.IntN(len(kinds))], Text: pick() + pick(), Document: pick(), Field: pick(), Share: r.IntN(2) == 0}
			for range r.IntN(4) {
				p.Terms = append(p.Terms, sumTerm(pick(), pick(), pick()))
			}
			out = append(out, p)
		}
		return out
	}
	accepted := 0
	for range 3000 {
		raw := RawAnswer{Template: pick(), Clarifications: []string{pick()}}
		for range r.IntN(3) {
			raw.Questions = append(raw.Questions, RawQuestion{Documents: []string{pick()}, Name: pick(), Report: pieces(), Motion: pieces(), Decision: pieces()})
		}
		got, err := CheckAnswer(raw, proposalSource())
		if err != nil {
			continue
		}
		accepted++
		for _, q := range got.Questions {
			if _, _, _, err := CheckWording(q.Name, nil, q.Texts, q.Documents, nil); err != nil {
				t.Fatalf("%+v: %v", q, err)
			}
		}
	}
	if accepted < 100 {
		t.Errorf("only %d answers accepted", accepted)
	}
}

func TestAddRound(t *testing.T) {
	round := func(change string) PersonRound { return PersonRound{Change: change} }
	long := func(letter string) string { return strings.Repeat(letter, 3000) }
	rounds := AddRound(nil, round(long("а")))
	rounds = AddRound(rounds, PersonRound{Answers: []PersonAnswer{{Question: long("б"), Answer: long("б")}}})
	if len(rounds) != 1 || len(rounds[0].Answers) != 1 {
		t.Fatalf("9000 characters kept: %d rounds", len(rounds))
	}
	rounds = AddRound(rounds[:0], round(long("а")))
	rounds = AddRound(rounds, round(long("б")))
	rounds = AddRound(rounds, round(strings.Repeat("в", 2000)))
	if len(rounds) != 3 {
		t.Fatalf("8000 characters: %d rounds, want 3", len(rounds))
	}
	if rounds = AddRound(rounds, round("г")); len(rounds) != 3 || !strings.HasPrefix(rounds[0].Change, "б") || rounds[2].Change != "г" {
		t.Errorf("the oldest stays: %d rounds", len(rounds))
	}
}

func TestPiecesOf(t *testing.T) {
	got := PiecesOf([]Fragment{
		{Text: "a"}, {Meeting: "chair"}, {Meeting: "present"}, {Slot: "s"}, {Share: &Share{1, 2}},
		{Document: strings.ToUpper(propLinkA), Field: FieldTotal}, {Document: propLinkB, Field: FieldDate},
		{Computed: &Computed{Terms: []ComputedTerm{{propLinkA, FieldNet, "plus"}}, Share: &Share{1, 2}}},
		{Computed: &Computed{Terms: []ComputedTerm{{propLinkB, FieldNet, "plus"}}}},
	}, map[string]string{propLinkA: "D1"})
	unknown := pieceText("___")
	want := []Piece{pieceText("a"), {Kind: PieceMeeting, Field: "chair"}, unknown, unknown, {Kind: PieceSharePercent},
		cardValue("D1", "total"), unknown, pieceSum(true, sumTerm("D1", "net", "plus")), unknown}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("pieces = %+v, want %+v", got, want)
	}
}

// A number beside an inserted sum changes the sum: it is «nowhere» even when a person or the template wrote it.
func TestCheckAnswerBesideASum(t *testing.T) {
	src := proposalSource()
	src.Comment = "1 тис грн, половина, ½, 000, п'ять, 5 травня"
	sum := cardValue("D1", "total")
	computed := pieceSum(false, sumTerm("D2", "total", "plus"), sumTerm("D1", "total", "minus"))
	for name, tc := range map[string]struct {
		pieces []Piece
		want   []string
	}{
		"a digit before":           {[]Piece{pieceText("1"), sum}, []string{"nowhere 1"}},
		"thousands after":          {[]Piece{sum, pieceText(" тис. грн")}, []string{"nowhere тис"}},
		"half before":              {[]Piece{pieceText("половина "), computed}, []string{"nowhere половина"}},
		"half a sum":               {[]Piece{pieceText("пів "), sum}, []string{"nowhere пів"}},
		"zeros after":              {[]Piece{sum, pieceText("000")}, []string{"nowhere 000"}},
		"a symbol":                 {[]Piece{sum, pieceText(" ½")}, []string{"nowhere ½"}},
		"times":                    {[]Piece{sum, pieceText(" × п'ять")}, []string{"nowhere п'ять"}},
		"cyrillic x":               {[]Piece{pieceText("п'ять х "), sum}, []string{"nowhere п'ять"}},
		"in brackets":              {[]Piece{sum, pieceText(" – (п'ять)")}, []string{"nowhere п'ять"}},
		"after one said elsewhere": {[]Piece{pieceText("1 раз. "), sum, pieceText(" 1")}, []string{"nowhere 1"}},
		"words between":            {[]Piece{sum, pieceText(" грн, тис")}, []string{"in_description тис"}},
		"a date is no number":      {[]Piece{sum, pieceText(" 5 травня")}, []string{"in_description 5 травня"}},
		"no number":                {[]Piece{sum, pieceText(" за пів року")}, nil},
		"the percent as a value":   {[]Piece{sum, pieceText(" ("), {Kind: PieceSharePercent}, pieceText(")")}, nil},
		"beside another value":     {[]Piece{cardValue("D1", "number"), pieceText(" 000")}, []string{"in_description 000"}},
	} {
		got, err := CheckAnswer(RawAnswer{Template: "T1", Questions: []RawQuestion{{Decision: tc.pieces}}}, src)
		if err != nil {
			t.Fatal(err)
		}
		var remarks []string
		for _, r := range got.Questions[0].Remarks {
			remarks = append(remarks, string(r.Kind)+" "+*r.Text)
		}
		if !slices.Equal(remarks, tc.want) {
			t.Errorf("%s: remarks = %q, want %q", name, remarks, tc.want)
		}
	}
}

// One document's money is counted once in a sum: its net, its VAT or both.
func TestCheckAnswerSumCountsOnce(t *testing.T) {
	src := proposalSource()
	for i := range src.Documents {
		c := &src.Documents[i].Card
		total := int64(i+1) * 1200
		c.Total, c.VAT, c.Net = Amount{Kopiyky: new(total)}, Amount{Kopiyky: new(total / 6)}, Amount{Kopiyky: new(total - total/6)}
	}
	term := func(s string) PieceTerm { // «-D1.vat»
		sign := map[byte]string{'+': "plus", '-': "minus"}[s[0]]
		return sumTerm(s[1:3], s[4:], sign)
	}
	for sum, want := range map[string]bool{
		"+D1.total": true, "+D1.net +D1.vat": true, "+D1.total -D1.vat": true, "+D1.total -D1.net": true,
		"+D1.total +D2.total": true, "+D2.total -D1.total": true, "+D2.total -D1.total +D1.vat": true,
		"+D1.total +D1.total": false, "+D1.total +D1.vat": false, "+D1.total +D1.net": false, "+D2.total +D1.net -D1.vat": false,
		"+D2.total +D1.total -D1.total": false, "+D2.total +D1.total -D1.net -D1.vat": false,
		"+D2.total +D1.vat +D1.vat": false,
	} {
		var terms []PieceTerm
		for _, s := range strings.Fields(sum) {
			terms = append(terms, term(s))
		}
		got, err := CheckAnswer(RawAnswer{Questions: []RawQuestion{{Decision: []Piece{pieceSum(false, terms...)}}}}, src)
		if err != nil {
			t.Fatal(err)
		}
		q := got.Questions[0]
		bad := slices.ContainsFunc(q.Remarks, func(r Remark) bool { return r.Kind == RemarkBadReference })
		if bad == want || (q.Texts.Decision[0].Text == Unknown) == want {
			t.Errorf("%s: kept %v, want %v: %+v", sum, !bad, want, q)
		}
	}
}
