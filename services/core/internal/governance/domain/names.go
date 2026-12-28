package domain

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The search of people's names typed in a sample or a layout (ADR-0025). It goes by form: three capitalised words one
// of which is a patronymic, or a surname with two initials.
//
// shortcut: a name of two words, with one initial or in capitals with an unusual patronymic is not found; the screen
// says the text has to be read.

var (
	// The endings of a patronymic in its case forms: «Петрович», «Ігоревича», «Іллічу», «Іванівною», «Іллінічна».
	patronymic = regexp.MustCompile(`(?:(?:йов|ьов|ов|єв|ев)ич(?:а|у|ем|е)?|\p{L}{3}[иі]ч(?:а|у|ем)?|[іїи]вн(?:а|и|і|у|ою|о)|\p{L}ічн(?:а|и|і|у|ою|о))$`)
	nameWord   = regexp.MustCompile(`\p{L}+(?:['-]\p{L}+)*`)
	initials   = []*regexp.Regexp{
		regexp.MustCompile(`\p{Lu}[\p{L}'-]+ \p{Lu}\. ?\p{Lu}\.`),
		regexp.MustCompile(`\p{Lu}\. ?\p{Lu}\. ?\p{Lu}[\p{L}'-]+`),
	}
)

// FindNames are the byte ranges of s that hold a person's name, in order and not overlapping.
func FindNames(s string) [][2]int {
	text, from, to := plainAt(s)
	var found [][2]int
	add := func(a, b int) { found = append(found, [2]int{from[a], to[b-1]}) }

	words := nameWord.FindAllStringIndex(text, -1)
	// named reports whether word i is capitalised and only a space parts it from the word before.
	capital := func(i int) bool {
		r, _ := utf8.DecodeRuneInString(text[words[i][0]:])
		return unicode.IsUpper(r)
	}
	joined := func(a, b int) bool {
		if a < 0 || b >= len(words) {
			return false
		}
		for i := a; i <= b; i++ {
			if !capital(i) || i > a && text[words[i-1][1]:words[i][0]] != " " {
				return false
			}
		}
		return true
	}
	for i, w := range words {
		if !capital(i) || !patronymic.MatchString(strings.ToLower(text[w[0]:w[1]])) {
			continue
		}
		if joined(i-2, i) { // surname, name, patronymic
			add(words[i-2][0], w[1])
		}
		if joined(i-1, i+1) { // name, patronymic, surname
			add(words[i-1][0], words[i+1][1])
		}
	}
	for _, re := range initials {
		for _, m := range re.FindAllStringIndex(text, -1) {
			if r, _ := utf8.DecodeLastRuneInString(text[:m[0]]); !unicode.IsLetter(r) {
				add(m[0], m[1])
			}
		}
	}
	return merged(found)
}

// TypedPlaces are the byte ranges of s that hold a fact typed as text (AC-87) or a person's name, in order and not
// overlapping.
func TypedPlaces(s string) [][2]int {
	text, from, to := plainAt(s)
	found := FindNames(s)
	for _, f := range findFacts(text, true) {
		found = append(found, [2]int{from[f.at], to[f.to-1]})
	}
	return merged(found)
}

// merged sorts ranges and joins the overlapping ones.
func merged(in [][2]int) (out [][2]int) {
	slices.SortFunc(in, func(a, b [2]int) int { return cmp.Compare(a[0], b[0]) })
	for _, r := range in {
		if n := len(out); n > 0 && r[0] < out[n-1][1] {
			out[n-1][1] = max(out[n-1][1], r[1])
			continue
		}
		out = append(out, r)
	}
	return out
}
