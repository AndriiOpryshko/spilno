package pdf

import (
	_ "embed"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"golang.org/x/image/font/sfnt"
	"golang.org/x/text/unicode/norm"
)

var (
	//go:embed fonts/LiberationSerif-Regular.ttf
	regularTTF []byte
	//go:embed fonts/LiberationSerif-Bold.ttf
	boldTTF []byte
)

var parsedFonts = sync.OnceValues(func() ([]*sfnt.Font, error) {
	regular, err := sfnt.Parse(regularTTF)
	if err != nil {
		return nil, err
	}
	bold, err := sfnt.Parse(boldTTF)
	return []*sfnt.Font{regular, bold}, err
})

// clean makes any text drawable: line breaks become \n, other controls and invisible marks go, and what the fonts
// cannot draw is replaced by U+FFFD. Runes beyond the BMP must never reach fpdf: it indexes its width tables by rune.
func clean(fonts []*sfnt.Font, s string) string {
	s = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\v", "\n", "\f", "\n", "\u2028", "\n", "\u2029", "\n").
		Replace(norm.NFC.String(s))
	var buf sfnt.Buffer
	has := func(r rune) bool {
		return !slices.ContainsFunc(fonts, func(f *sfnt.Font) bool {
			i, err := f.GlyphIndex(&buf, r)
			return err != nil || i == 0
		})
	}
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n':
			return r
		case r == '\t':
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r), unicode.Is(unicode.Variation_Selector, r):
			return -1
		case r <= 0xFFFF && has(r):
			return r
		case r == '\u202f':
			return '\u00a0'
		case unicode.Is(unicode.Zs, r):
			return ' '
		default:
			return utf8.RuneError
		}
	}, s)
}

// words splits at breaking spaces only: a no-break space stays inside its word.
func words(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '\n' })
}

// wrap fills lines with words; the first line may be narrower or wider than the rest. A word wider than a whole
// line is cut between characters.
func wrap(ws []string, first, rest float64, width func(string) float64) [][]string {
	var lines [][]string
	var line []string
	limit, used := first, 0.0
	space := width(" ")
	flush := func() {
		lines = append(lines, line)
		line, limit, used = nil, rest, 0
	}
	for _, w := range ws {
		ww := width(w)
		if len(line) > 0 && used+space+ww > limit {
			flush()
		}
		for len(line) == 0 && ww > limit {
			n := 0
			for i, r := range w {
				if i > 0 && !unicode.IsMark(r&^boldBit) && width(w[:i+utf8.RuneLen(r)]) > limit {
					n = i
					break
				}
			}
			if n == 0 {
				break
			}
			line = []string{w[:n]}
			// Widths add up (no kerning): the rest is not measured again for every line.
			ww -= width(w[:n])
			flush()
			w = w[n:]
		}
		if len(line) > 0 {
			used += space
		}
		line, used = append(line, w), used+ww
	}
	if len(line) > 0 {
		flush()
	}
	return lines
}

// glueTails ties a short word, or a number closing a quotation, to the word before it («ЗРАЗКОВА 1»).
func glueTails(s string) string {
	var out []string
	for _, w := range words(s) {
		bare := strings.TrimRight(w, ".,;:")
		number, quoted := strings.CutSuffix(bare, "»")
		short := utf8.RuneCountInString(w) <= 2 ||
			quoted && number != "" && strings.IndexFunc(number, func(r rune) bool { return !unicode.IsDigit(r) }) < 0
		if short && len(out) > 0 {
			out[len(out)-1] += "\u00a0" + w
		} else {
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}
