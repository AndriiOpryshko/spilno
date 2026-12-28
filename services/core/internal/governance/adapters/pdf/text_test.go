package pdf

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// A word of many lines is not measured again in full for every line.
func TestWrapMeasuresALongWordOnce(t *testing.T) {
	word := strings.Repeat("щ", 10_000)
	measured := 0
	width := func(s string) float64 {
		n := utf8.RuneCountInString(s)
		measured += n
		return float64(n)
	}
	lines := wrap([]string{word, "і"}, 10, 10, width)
	if len(lines) != 1001 || strings.Join(lines[0], "") != strings.Repeat("щ", 10) || strings.Join(lines[1000], " ") != "і" {
		t.Fatalf("%d lines", len(lines))
	}
	if measured > 20*10_000 {
		t.Errorf("%d characters measured for a word of 10000", measured)
	}
}
