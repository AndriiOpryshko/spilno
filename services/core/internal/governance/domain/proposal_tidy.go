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
	heading  = regexp.MustCompile(`^(?i)[\s\p{Z}]*(?:вирішили|запропонував|запропоновано|пропозиція|розгляд|рішення)[\s\p{Z}]*:[\s\p{Z}]*`)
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

// withoutOpening cuts what a model wrote of «Доповідач: <chair>» at the start of a report: the word, chair pieces,
// typed «___», and pieces that cannot be filled and stand before the chair. Without the word or the chair nothing is cut.
func withoutOpening(pieces []Piece, unfillable func(Piece) bool) []Piece {
	chair, marked := false, false
	for i, p := range pieces {
		switch {
		case p.Kind == PieceChair:
			chair, marked = true, true
		case p.Kind == PieceText:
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
		case !chair && unfillable(p):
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
	return nil
}

// WithoutOpening is a report as the model is to write it: spilno adds the opening itself.
func WithoutOpening(pieces []Piece) []Piece {
	out := withoutOpening(pieces, func(p Piece) bool { return p.Kind == PieceText && p.Text == Unknown })
	return append([]Piece{}, out...)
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
	for _, f := range fragments {
		switch n := len(merged); {
		case f == Fragment{}:
		case f.Text != "" && n > 0 && merged[n-1].Text != "":
			merged[n-1].Text += f.Text
		default:
			merged = append(merged, f)
		}
	}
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
		s = spaces.ReplaceAllString(s, " ")
		s = stops.ReplaceAllStringFunc(s, func(dots string) string {
			if len(dots) == 2 {
				return "."
			}
			return dots
		})
		merged[i].Text = underscores.ReplaceAllString(s, Unknown)
	}
	merged = slices.DeleteFunc(merged, func(f Fragment) bool { return f == Fragment{} })

	var out []Fragment
	for i, f := range merged {
		if f.isValue() {
			if n := len(out); n > 0 && out[n-1].isValue() {
				out = append(out, Fragment{Text: " "})
			} else if n > 0 {
				if r, _ := utf8.DecodeLastRuneInString(out[n-1].Text); unicode.IsLetter(r) || unicode.IsDigit(r) {
					out[n-1].Text += " "
				}
			}
		} else if i > 0 && merged[i-1].isValue() {
			trimmed := strings.TrimLeftFunc(f.Text, unicode.IsSpace)
			switch r, _ := utf8.DecodeRuneInString(trimmed); {
			case strings.ContainsRune(",.;:)»", r):
				f.Text = trimmed
			case startsWithLetter(f.Text):
				f.Text = " " + f.Text
			}
		}
		out = append(out, f)
	}
	return out
}

// onlyDocument gives the references of p that name no document the only one of the question.
func onlyDocument(p Piece, label string) Piece {
	if label == "" {
		return p
	}
	if p.Kind == PieceValue && p.Document == "" {
		p.Document = label
	}
	p.Terms = slices.Clone(p.Terms)
	for i := range p.Terms {
		if p.Terms[i].Document == "" {
			p.Terms[i].Document = label
		}
	}
	return p
}
