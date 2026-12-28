package domain

import (
	"slices"
	"testing"
)

// Facts and names a sample holds are reported as of the sample; a variable is no fact.
func TestFactsAndNamesOfASample(t *testing.T) {
	src := ProposalSource{
		Comment: "Подзвонити Марії та Петренку.",
		Templates: []LabelledTemplate{{Label: "T1", Template: DecisionTemplate{
			Name: "Зразок", Context: "Доповіла Іваненко Марія Петрівна.", Report: "Звернувся Тестенко Т.Т. і Петренко О.О.",
			Decision: "Оплатити {сума_рахунка_2} і 300 грн.",
		}}},
	}
	got, err := CheckAnswer(RawAnswer{Template: "T1", Questions: []RawQuestion{{Decision: []Piece{{
		Kind: PieceText, Text: "Тестенка П. П. і Іваненко Марію Петрівну повідомити разом з Петренком, 300 грн, 2 рази, Тест.",
	}}}}}, src)
	if err != nil {
		t.Fatal(err)
	}
	var reported []string
	for _, r := range got.Questions[0].Remarks {
		reported = append(reported, string(r.Kind)+" "+*r.Text)
	}
	for _, want := range []string{
		"in_template Тестенка П. П.", "in_template Іваненко Марію Петрівну", "in_description Петренком", "in_template 300", "nowhere 2",
	} {
		if !slices.Contains(reported, want) {
			t.Errorf("no %q in %q", want, reported)
		}
	}
	if len(reported) != 5 {
		t.Errorf("reported %q", reported)
	}
}
