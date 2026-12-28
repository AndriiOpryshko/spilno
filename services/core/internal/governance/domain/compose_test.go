package domain

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestCheckComposed(t *testing.T) {
	q := ComposedQuestion{Name: " Ремонт ", Decision: "Оплатити {сума_рахунка} за договором № 45."}
	got, ok := CheckComposed(ComposedAnswer{Questions: []ComposedQuestion{q, q, {Name: "порожнє"}}}, []string{"Оплатити {сума_рахунка}."})
	if !ok || got.Layout != nil || len(got.Questions) != 1 || got.Questions[0].Name != "Ремонт" || got.Questions[0].Report != nil ||
		len(got.NewFacts) != 1 || !strings.Contains(got.NewFacts[0], "45") {
		t.Errorf("%v %+v", ok, got)
	}
	// The same fact that was sent is not new; a scan has sent nothing.
	if got, _ := CheckComposed(ComposedAnswer{Questions: []ComposedQuestion{q}}, []string{"№ 45"}); len(got.NewFacts) != 0 {
		t.Errorf("sent: %v", got.NewFacts)
	}
	many := make([]ComposedQuestion, 21)
	for i := range many {
		many[i].Decision = fmt.Sprint("Рішення ", strings.Repeat("а", i+1))
	}
	var facts strings.Builder
	for i := range maxNewFacts + 1 {
		fmt.Fprintf(&facts, "Договір № %d-А. ", i+100)
	}
	long := strings.Repeat("Текст ", 1000)
	for name, a := range map[string]ComposedAnswer{
		"long text":   {Questions: []ComposedQuestion{{Decision: long}}},
		"long layout": {Layout: strings.Repeat("а", maxExampleLayout+1)},
		"long name":   {Questions: []ComposedQuestion{{Name: strings.Repeat("а", 501), Decision: "Так."}}},
		"NUL":         {Layout: "а\x00"},
		"too many":    {Questions: many},
		"facts":       {},
	} {
		if name == "facts" {
			// Over the bound only with facts spread over several texts.
			a = ComposedAnswer{}
			all := strings.SplitAfter(facts.String(), ". ")
			for part := range slices.Chunk(all, 200) {
				a.Questions = append(a.Questions, ComposedQuestion{Decision: strings.Join(part, "")})
			}
		}
		if _, ok := CheckComposed(a, nil); ok {
			t.Errorf("%s: accepted", name)
		}
	}
}
