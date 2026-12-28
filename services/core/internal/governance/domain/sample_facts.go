package domain

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// What a sample of an item brings into a protocol (ADR-0025): its texts with variables, and the facts and names a
// person left typed in it.

// SampleSpans are the typed words and the variables of a text of a sample, in order; braces that hold no variable
// stay words.
func SampleSpans(text string) []LayoutSpan {
	var out []LayoutSpan
	at := 0
	for _, m := range variable.FindAllStringSubmatchIndex(text, -1) {
		if m[0] > at {
			out = append(out, LayoutSpan{Text: text[at:m[0]]})
		}
		out, at = append(out, LayoutSpan{Var: text[m[2]:m[3]]}), m[1]
	}
	if at < len(text) {
		out = append(out, LayoutSpan{Text: text[at:]})
	}
	return out
}

// SampleSubject is the name of an item added from the sample: no variable gets into a protocol.
func SampleSubject(name string) string { return unreferenced(name) }

// TypedFacts are the facts and names typed in the name, the note and the texts, each once a field (AC-123).
func (t DecisionTemplate) TypedFacts() []FieldIssue {
	var out []FieldIssue
	for _, f := range []struct{ pointer, text string }{
		{"/name", t.Name}, {"/context", t.Context}, {"/report", t.Report}, {"/motion", t.Motion}, {"/decision", t.Decision},
	} {
		words := TypedIn(f.text)
		for i, w := range words {
			if !slices.Contains(words[:i], w) {
				out = append(out, FieldIssue{f.pointer, w})
			}
		}
	}
	return out
}

// sampleTexts is everything a sample says that a fact of a proposal may come from, variables taken out.
func sampleTexts(t DecisionTemplate) []string {
	out := []string{t.Name, t.Context, t.Report, t.Motion, t.Decision}
	for i := range out {
		out[i] = variable.ReplaceAllString(out[i], "|")
	}
	return out
}

// nameWords are the words of the names of people in the texts, initials left out.
func nameWords(texts ...string) []string {
	var out []string
	for _, text := range texts {
		text = plain(visible(text))
		for _, at := range FindNames(text) {
			for _, w := range nameWord.FindAllString(text[at[0]:at[1]], -1) {
				if utf8.RuneCountInString(w) >= 3 {
					out = append(out, w)
				}
			}
		}
	}
	return out
}

// sameWord reports two forms of one word: the same beginning, but for at most two letters of the shorter one.
//
// shortcut: a name that changes inside («Кіт» and «Кота», «Швець» and «Шевця») or is shorter than three letters is
// not recognised; the screen says the text has to be read.
func sameWord(a, b string) bool {
	x, y := []rune(strings.ToLower(a)), []rune(strings.ToLower(b))
	n := 0
	for n < len(x) && n < len(y) && x[n] == y[n] {
		n++
	}
	return n >= max(3, min(len(x), len(y))-2) && max(len(x), len(y))-min(len(x), len(y)) <= 3
}

func knownWord(words []string, w string) bool {
	return slices.ContainsFunc(words, func(known string) bool { return sameWord(known, w) })
}

// nameRemarks are the names of people a sample holds that stand in text, each once: in_description when the person
// gave every word of it too, else in_template. A whole name of the text is reported when one of its words is known.
func (k knownFacts) nameRemarks(part, text string) []Remark {
	if len(k.names) == 0 {
		return nil
	}
	text = plain(text)
	names := FindNames(text)
	var out []Remark
	seen := map[string]bool{}
	for _, w := range nameWord.FindAllStringIndex(text, -1) {
		word := text[w[0]:w[1]]
		if r, _ := utf8.DecodeRuneInString(word); !unicode.IsUpper(r) || utf8.RuneCountInString(word) < 3 || !knownWord(k.names, word) {
			continue
		}
		found := word
		if i := slices.IndexFunc(names, func(n [2]int) bool { return n[0] <= w[0] && w[1] <= n[1] }); i >= 0 {
			found = text[names[i][0]:names[i][1]]
		}
		if seen[found] {
			continue
		}
		seen[found] = true
		// Highlighted unless the person gave the whole name: a shared first name makes no old name theirs.
		kind := RemarkInDescription
		for _, part := range nameWord.FindAllString(found, -1) {
			if utf8.RuneCountInString(part) >= 3 && !knownWord(k.said, part) {
				kind = RemarkInTemplate
			}
		}
		out = append(out, Remark{Part: part, Kind: kind, Text: &found})
	}
	return out
}
