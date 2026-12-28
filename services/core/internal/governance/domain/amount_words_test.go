package domain

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
)

func TestAmountsInWords(t *testing.T) {
	data, err := os.ReadFile("testdata/amounts_in_words.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kopiyky       int64
		Digits, Words string
	}
	if err := json.Unmarshal(data, &cases); err != nil || len(cases) == 0 {
		t.Fatal(len(cases), err)
	}
	for _, c := range cases {
		if got := FormatUAH(c.Kopiyky); got != c.Digits {
			t.Errorf("FormatUAH(%d) = %q, want %q", c.Kopiyky, got, c.Digits)
		}
		if got := AmountInWords(c.Kopiyky); got != c.Words {
			t.Errorf("AmountInWords(%d) = %q, want %q", c.Kopiyky, got, c.Words)
		}
	}
}

func TestInWordsOnlyOnASum(t *testing.T) {
	link := "0192f6a0-0000-7000-8000-000000000d01"
	sum := &Computed{Terms: []ComputedTerm{{Document: link, Field: FieldTotal, Sign: "plus"}}}
	_, _, texts, err := CheckWording(nil, nil, Texts{Decision: []Fragment{
		{Document: link, Field: FieldNet, InWords: true}, {Computed: sum, InWords: true},
	}}, []string{link}, nil)
	if err != nil || len(texts.Decision) != 2 || !texts.Decision[0].InWords || !texts.Decision[1].InWords {
		t.Fatalf("%+v, %v", texts, err)
	}
	_, _, _, err = CheckWording(nil, nil, Texts{Decision: []Fragment{
		{InWords: true}, {Text: "a", InWords: true}, {Meeting: "date", InWords: true}, {Document: link, Field: FieldNumber, InWords: true},
		{Share: &Share{Part: 1, Whole: 2}, InWords: true},
	}}, []string{link}, nil)
	var broken *CodedFieldsError
	if !errors.As(err, &broken) || len(broken.Fields) != 5 {
		t.Fatalf("%v", err)
	}
}

// The flag of a model is kept on a sum, dropped elsewhere, and goes back to the model with the text.
func TestInWordsOfAModel(t *testing.T) {
	link := "0192f6a0-0000-7000-8000-000000000d01"
	docs := []LabelledDocument{{Label: "D1", Link: link, Card: DocumentCard{
		Number: new("14"), Net: Amount{Kopiyky: new(int64(100))}, Total: Amount{Kopiyky: new(int64(120))},
	}}}
	got, err := CheckAnswer(RawAnswer{Questions: []RawQuestion{{Name: "n", Decision: []Piece{
		{Kind: PieceValue, Document: "D1", Field: "total", InWords: true},
		{Kind: PieceValue, Document: "D1", Field: "number", InWords: true},
		{Kind: PieceSum, Terms: []PieceTerm{{"D1", "total", "plus"}}, InWords: true},
		{Kind: PieceSum, Terms: []PieceTerm{{"D1", "total", "plus"}, {"D1", "net", "minus"}}, InWords: true},
		{Kind: PieceText, Text: " дванадцять тисяч гривень", InWords: true},
		{Kind: PieceMeetingDate, InWords: true},
	}}}}, ProposalSource{Documents: docs})
	if err != nil {
		t.Fatal(err)
	}
	q := got.Questions[0]
	var flags []bool
	for _, f := range q.Texts.Decision {
		if f.Text == " " {
			continue // put between two values by spilno
		}
		flags = append(flags, f.InWords)
	}
	if !slices.Equal(flags, []bool{true, false, true, true, false, false}) {
		t.Errorf("flags = %v", flags)
	}
	// Words of a sum typed by the model are reported like its digits (AC-87).
	if len(q.Remarks) != 1 || q.Remarks[0].Kind != RemarkNowhere || *q.Remarks[0].Text != "дванадцять тисяч" {
		t.Errorf("remarks = %+v", q.Remarks)
	}
	var back []bool
	for _, p := range PiecesOf(q.Texts.Decision, map[string]string{link: "D1"}) {
		if p.Text == " " {
			continue
		}
		back = append(back, p.InWords)
	}
	if !slices.Equal(back, flags) {
		t.Errorf("sent back = %v", back)
	}
}
