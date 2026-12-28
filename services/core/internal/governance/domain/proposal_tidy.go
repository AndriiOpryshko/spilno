package domain

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// What spilno mends in a model's text before the facts are searched (ADR-0023). A saved text is never touched.

var (
	// The forms of «гривня», at the start of the text that follows a sum.
	currency = regexp.MustCompile(`^(?i)[\s\p{Z}]*(?:грн|гривн(?:ями|ях|ям|ею|я|і|ю|е)|гривень|uah|₴)`)
	// The sign or the word of a percent, at the start of the text that follows an inserted percent.
	percent = regexp.MustCompile(`^(?i)[\s\p{Z}]*(?:%|(?:відсоток|відсотка|відсотку|відсотком|відсотків|відсотки|відсотками|відсотках|відсоткам|проценти|процентів|процента|проценту|процентом|процентами|процентах|процентам|процент))`)
	// What a braced reference or a lone brace is where none is read.
	braced  = regexp.MustCompile(`\{[^{}]*\}|[{}]`)
	heading = regexp.MustCompile(`^(?i)[\s\p{Z}]*(?:вирішили|запропонував|запропоновано|пропозиція|розгляд|рішення)[\s\p{Z}]*:[\s\p{Z}]*`)
	// What may stand between the pieces of an opening: a typed «___», the colon, the stop.
	openingNoise = regexp.MustCompile(`^(?:[\s\p{Z}.:—–-]|_)+`)
	openingWord  = regexp.MustCompile(`^(?i)доповідач(?:ка)?`)
	spaces       = regexp.MustCompile(`[ \t\p{Zs}]{2,}`)
	stops        = regexp.MustCompile(`\.+`)
	underscores  = regexp.MustCompile(`_{4,}`)
	letters      = regexp.MustCompile(`\p{L}+(?:['’ʼ]\p{L}+)*`)
)

var latinTwins = func() map[rune]rune {
	out := map[rune]rune{}
	cyrillicOf := []rune("іаеорсхуАВСЕНІКМОРТХ")
	for i, r := range []rune("iaeopcxyABCEHIKMOPTX") {
		out[r] = cyrillicOf[i]
	}
	return out
}()

// composed puts й and ї written as two characters back into one, before the marks are dropped.
var composed = strings.NewReplacer("и\u0306", "й", "И\u0306", "Й", "і\u0308", "ї", "І\u0308", "Ї")

// visible drops what no screen shows or what turns the text around, so that it hides no typed fact: format
// characters, combining marks such as a stress, and private use, which the search marks sums with.
func visible(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.In(r, unicode.Cf, unicode.Mn, unicode.Co) {
			return -1
		}
		return r
	}, composed.Replace(s))
}

// cyrillic mends the Latin look-alikes in a word that otherwise holds Cyrillic letters.
func cyrillic(s string) string {
	return letters.ReplaceAllStringFunc(s, func(word string) string {
		if !strings.ContainsFunc(word, func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }) {
			return word
		}
		if strings.ContainsFunc(word, func(r rune) bool { return unicode.Is(unicode.Latin, r) && latinTwins[r] == 0 }) {
			return word
		}
		return strings.Map(func(r rune) rune {
			if twin := latinTwins[r]; twin != 0 {
				return twin
			}
			return r
		}, word)
	})
}

func startsWithLetter(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// withoutCurrency drops a currency typed after a sum: it is printed with the value. The stop of «грн.» stays where it
// may end a sentence.
func withoutCurrency(s string) string {
	found := currency.FindString(s)
	rest := s[len(found):]
	if found == "" || startsWithLetter(rest) {
		return s
	}
	after, dot := strings.CutPrefix(rest, ".")
	if !dot {
		return rest
	}
	next := strings.TrimLeftFunc(after, unicode.IsSpace)
	r, _ := utf8.DecodeRuneInString(next)
	if next == "" || unicode.IsUpper(r) { // the end of the text, also before a value, or a new sentence
		return rest
	}
	return after
}

// withoutPercent drops what is typed after a percent: it is printed with its sign. «відсоткової» stays.
func withoutPercent(s string) string {
	found := percent.FindString(s)
	rest := s[len(found):]
	if found == "" || !strings.HasSuffix(found, "%") && startsWithLetter(rest) {
		return s
	}
	return rest
}

// withoutDoubledStops makes «..» a stop; «3..5» is a range and stays.
func withoutDoubledStops(s string) string {
	var out strings.Builder
	done := 0
	for _, m := range stops.FindAllStringIndex(s, -1) {
		before, _ := utf8.DecodeLastRuneInString(s[:m[0]])
		after, _ := utf8.DecodeRuneInString(s[m[1]:])
		if m[1]-m[0] == 2 && (!unicode.IsDigit(before) || !unicode.IsDigit(after)) {
			out.WriteString(s[done : m[0]+1])
			done = m[1]
		}
	}
	out.WriteString(s[done:])
	return out.String()
}

func withoutHeading(s string) string {
	found := heading.FindString(s)
	if found == "" {
		return s
	}
	rest := s[len(found):]
	if r, size := utf8.DecodeRuneInString(rest); size > 0 {
		rest = string(unicode.ToUpper(r)) + rest[size:]
	}
	return rest
}

// WithoutOpening is a report without «Доповідач: <chair>» at its start, which spilno writes itself: it cuts the
// word, chair pieces and typed «___». Without the word or the chair nothing is cut.
func WithoutOpening(pieces []Piece) []Piece {
	marked := false
	for i, p := range pieces {
		switch p.Kind {
		case PieceChair:
			marked = true
		case PieceText:
			rest := cyrillic(p.Text)
			for {
				rest = rest[len(openingNoise.FindString(rest)):]
				word := openingWord.FindString(rest)
				if word == "" || startsWithLetter(rest[len(word):]) {
					break
				}
				rest, marked = rest[len(word):], true
			}
			if rest != "" {
				if !marked {
					return pieces
				}
				p.Text = rest
				return append([]Piece{p}, pieces[i+1:]...)
			}
		default:
			if !marked {
				return pieces
			}
			return pieces[i:]
		}
	}
	if !marked {
		return pieces
	}
	return []Piece{}
}

// opened puts «Доповідач: » and the chair before a report.
func opened(rest []Fragment) []Fragment {
	out := []Fragment{{Text: "Доповідач: "}, {Meeting: "chair"}}
	if len(rest) == 0 {
		return out
	}
	separator := ". " // a value, a capital or a number begins a sentence
	if first := rest[0].Text; first != "" {
		r, _ := utf8.DecodeRuneInString(first)
		switch {
		case strings.HasPrefix(strings.TrimLeft(first, " "), "|"): // a table starts on a line of its own
			separator = ".\n"
		case strings.ContainsRune(",;:)»", r):
			separator = ""
		case unicode.IsLower(r) || r == '(' || r == '_':
			separator = " "
		}
	}
	return append(append(out, Fragment{Text: separator}), rest...)
}

// tidy mends the joints of one text of a model.
func tidy(fragments []Fragment) []Fragment {
	var merged []Fragment
	var run strings.Builder // texts next to each other, joined once
	flush := func() {
		if run.Len() > 0 {
			merged = append(merged, Fragment{Text: run.String()})
			run.Reset()
		}
	}
	for _, f := range fragments {
		switch {
		case f == Fragment{}:
		case f.Text != "":
			run.WriteString(f.Text)
		default:
			flush()
			merged = append(merged, f)
		}
	}
	flush()
	if len(merged) > 0 && merged[0].Text != "" {
		merged[0].Text = withoutHeading(merged[0].Text)
	}
	for i := range merged {
		s := merged[i].Text
		if s == "" {
			continue
		}
		if i > 0 && merged[i-1].isSum() {
			s = withoutCurrency(s)
		}
		if i > 0 && merged[i-1].Share != nil {
			s = withoutPercent(s)
		}
		s = spaces.ReplaceAllString(s, " ")
		s = withoutDoubledStops(s)
		merged[i].Text = underscores.ReplaceAllString(s, Unknown)
	}
	merged = slices.DeleteFunc(merged, func(f Fragment) bool { return f == Fragment{} })

	var out []Fragment
	for i, f := range merged {
		if f.isValue() {
			if n := len(out); n > 0 && out[n-1].isValue() {
				out = append(out, Fragment{Text: " "})
			} else if n > 0 {
				if r, _ := utf8.DecodeLastRuneInString(out[n-1].Text); unicode.IsLetter(r) || unicode.IsDigit(r) || strings.HasSuffix(out[n-1].Text, Unknown) {
					out[n-1].Text += " "
				}
			}
		} else if i > 0 && merged[i-1].isValue() {
			trimmed := strings.TrimLeftFunc(f.Text, unicode.IsSpace)
			switch r, _ := utf8.DecodeRuneInString(trimmed); {
			case strings.ContainsRune(",.;:)»", r):
				f.Text = trimmed
			case startsWithLetter(f.Text) || strings.HasPrefix(f.Text, Unknown):
				f.Text = " " + f.Text
			}
		}
		out = append(out, f)
	}
	return out
}
