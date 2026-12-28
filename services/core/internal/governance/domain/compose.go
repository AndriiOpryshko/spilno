package domain

import (
	"strings"
	"unicode/utf8"
)

// Samples composed by a model from an example (ADR-0025, AC-125, AC-133, AC-134). Its answer is checked here: the
// schema sent to it holds no lengths or counts. An answer over a limit is refused whole, never cut.

// maxNewFacts is the contract's bound of new_facts.
const maxNewFacts = 1000

// ComposedAnswer is the answer of a model as it wrote it; "" for an absent text.
type ComposedAnswer struct {
	Layout    string
	Questions []ComposedQuestion
}

// ComposedQuestion is one sample of an answer.
type ComposedQuestion struct{ Name, Report, Motion, Decision string }

// Composition is a checked answer. NewFacts are the facts and names in it that the sent texts did not hold.
type Composition struct {
	Layout    *string
	Questions []ExampleQuestion
	NewFacts  []string
}

// CheckComposed checks an answer against the limits of the contract and reports the facts in it that are not in sent,
// every one when sent is nil, as for a scan. Questions with the same three texts come once. The layout may break a rule
// of a layout: the person edits it, and saving names every reason. False refuses the answer.
func CheckComposed(a ComposedAnswer, sent []string) (Composition, bool) {
	out := Composition{Questions: []ExampleQuestion{}, NewFacts: []string{}}
	var answered []string
	broken := false
	text := func(s string, max int) *string {
		s = strings.TrimSpace(lineBreaks.Replace(s))
		if utf8.RuneCountInString(s) > max || strings.ContainsRune(s, 0) {
			broken = true
		}
		if s == "" {
			return nil
		}
		answered = append(answered, s)
		return &s
	}
	out.Layout = text(a.Layout, maxExampleLayout)
	seen := map[[3]string]bool{}
	for _, q := range a.Questions {
		key := [3]string{strings.TrimSpace(q.Report), strings.TrimSpace(q.Motion), strings.TrimSpace(q.Decision)}
		if key == [3]string{} || seen[key] {
			continue
		}
		seen[key] = true
		var name string
		if n := text(q.Name, maxExampleName); n != nil {
			name = *n
		}
		out.Questions = append(out.Questions, ExampleQuestion{
			Name: name, Report: text(q.Report, maxSampleText), Motion: text(q.Motion, maxSampleText), Decision: text(q.Decision, maxSampleText),
		})
	}
	if broken || len(out.Questions) > maxExampleQuestions {
		return Composition{}, false
	}
	if facts := NewFacts(answered, sent); len(facts) > maxNewFacts {
		return Composition{}, false
	} else if len(facts) > 0 {
		out.NewFacts = facts
	}
	return out, true
}
