package readerfake

import (
	"context"
	"regexp"
	"strings"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// oldFacts are what a model that copies an old protocol would leave: a sum, a number, a date, a company and a name.
const oldFacts = " Як і торік: 7 777,00 грн за договором № 45 від 12.03.2025, ТОВ «Стара-Фірма», доручити Тестенку Тарасу Івановичу."

var anyVariable = regexp.MustCompile(`\{[^{}]*\}`)

// Compose answers from what was sent, the same way every time.
func (w *Writer) Compose(ctx context.Context, request ports.ComposeRequest) (ports.Composed, error) {
	var answer domain.ComposedAnswer
	text := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	if scan := request.Scan; scan != nil {
		answer = domain.ComposedAnswer{Layout: domain.StandardLayout, Questions: []domain.ComposedQuestion{
			{
				Name: "Про ремонт замка", Report: "Надійшов рахунок {номер_рахунка} за ремонт замка.", Motion: "Оплатити рахунок.",
				Decision: "Оплатити {сума_рахунка} за ремонт замка.",
			},
			{Name: "Про кошторис", Motion: "Затвердити кошторис.", Decision: "Затвердити кошторис на суму {сума_кошторису}."},
		}}
	} else {
		answer.Layout = text(request.Layout)
		seen := map[string]bool{}
		for _, q := range request.Questions {
			c := domain.ComposedQuestion{Name: q.Name, Report: text(q.Report), Motion: text(q.Motion), Decision: text(q.Decision)}
			if key := anyVariable.ReplaceAllString(strings.Join([]string{c.Report, c.Motion, c.Decision}, "\x00"), "{}"); !seen[key] {
				seen[key] = true
				answer.Questions = append(answer.Questions, c)
			}
		}
	}

	all := answer.Layout
	for _, q := range answer.Questions {
		all += q.Name + q.Report + q.Motion + q.Decision
	}
	if scan := request.Scan; scan != nil {
		all += string(scan.Data)
	}
	scenario := ""
	if m := marker.FindStringSubmatch(all); m != nil {
		scenario = m[1]
	}
	if err := failure(ctx, scenario); err != nil {
		return ports.Composed{}, err
	}
	if scenario == "old_facts" {
		if answer.Layout != "" {
			answer.Layout += "\n" + strings.TrimSpace(oldFacts)
		}
		for i := range answer.Questions {
			answer.Questions[i].Decision += oldFacts
		}
	}
	return ports.Composed{Answer: answer, InputTokens: 3000, OutputTokens: 700}, nil
}
