// Package pdftext reads back the text of a PDF this module laid out, for tests.
package pdftext

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Run is one string drawn on a page, in points from the lower left corner, and the font and size it was drawn in.
type Run struct {
	X, Y, Size float64
	S          string
	Font       string // fpdf's name of it
}

// Fill is one filled rectangle of a page, in points from the lower left corner; H is negative, downwards from Y.
type Fill struct {
	X, Y, W, H float64
	Color      string // «r g b» as written
}

var (
	streamRe = regexp.MustCompile(`(?s)stream\n(.*?)\nendstream`)
	textRe   = regexp.MustCompile(`(?s)/(\S+) ([\d.]+) Tf ET|BT ([\d.-]+) ([\d.-]+) Td \(((?:\\.|[^\\)])*)\) Tj ET`)
	fillRe   = regexp.MustCompile(`([\d.]+ [\d.]+ [\d.]+) rg|([\d.-]+) ([\d.-]+) ([\d.-]+) ([\d.-]+) re f`)
)

// Pages reads back the strings of every page from the content streams.
func Pages(t testing.TB, pdf []byte) [][]Run {
	t.Helper()
	unescape := strings.NewReplacer(`\\`, `\`, `\(`, `(`, `\)`, `)`, `\r`, "\r")
	var out [][]Run
	for _, content := range streams(t, pdf) {
		var page []Run
		size, font := 0.0, ""
		for _, tm := range textRe.FindAllSubmatch(content, -1) {
			if len(tm[2]) > 0 {
				font, size = string(tm[1]), number(tm[2])
				continue
			}
			raw := []byte(unescape.Replace(string(tm[5])))
			units := make([]uint16, len(raw)/2)
			for i := range units {
				units[i] = binary.BigEndian.Uint16(raw[2*i:])
			}
			page = append(page, Run{number(tm[3]), number(tm[4]), size, string(utf16.Decode(units)), font})
		}
		if page != nil {
			out = append(out, page)
		}
	}
	return out
}

// Fills reads back the filled rectangles of every page with text, in the order of Pages.
func Fills(t testing.TB, pdf []byte) [][]Fill {
	t.Helper()
	var out [][]Fill
	for _, content := range streams(t, pdf) {
		if !textRe.Match(content) {
			continue
		}
		var page []Fill
		color := ""
		for _, m := range fillRe.FindAllSubmatch(content, -1) {
			if len(m[1]) > 0 {
				color = string(m[1])
				continue
			}
			page = append(page, Fill{number(m[2]), number(m[3]), number(m[4]), number(m[5]), color})
		}
		out = append(out, page)
	}
	return out
}

// Marked are the characters that stand on a filled rectangle, by its colour, in drawing order and without spaces. The
// bold face is that of the first string of the first page, the mark of a preview.
func Marked(t testing.TB, pdf []byte) map[string]string {
	t.Helper()
	_, here, _, _ := runtime.Caller(0)
	face := func(name string) *sfnt.Font {
		data, err := os.ReadFile(filepath.Join(filepath.Dir(here), "..", "fonts", name))
		if err != nil {
			t.Fatal(err)
		}
		f, err := sfnt.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	regular, bold := face("LiberationSerif-Regular.ttf"), face("LiberationSerif-Bold.ttf")
	var buf sfnt.Buffer
	pages, fills, out := Pages(t, pdf), Fills(t, pdf), map[string]string{}
	for n, page := range pages {
		for _, r := range page {
			f := regular
			if r.Font == pages[0][0].Font {
				f = bold
			}
			x := r.X
			for _, c := range r.S {
				index, err := f.GlyphIndex(&buf, c)
				if err != nil {
					t.Fatal(err)
				}
				advance, err := f.GlyphAdvance(&buf, index, fixed.I(1000), font.HintingNone)
				if err != nil {
					t.Fatal(err)
				}
				w := float64(advance) / 64 / 1000 * r.Size
				for _, fill := range fills[n] {
					if c != ' ' && c != '\u00a0' && x+w/2 > fill.X && x+w/2 < fill.X+fill.W && r.Y < fill.Y && r.Y > fill.Y+fill.H {
						out[fill.Color] += string(c)
					}
				}
				x += w
			}
		}
	}
	return out
}

func number(b []byte) float64 {
	v, _ := strconv.ParseFloat(string(b), 64)
	return v
}

// streams are the content streams of the PDF, inflated.
func streams(t testing.TB, pdf []byte) (out [][]byte) {
	t.Helper()
	for _, m := range streamRe.FindAllSubmatch(pdf, -1) {
		r, err := zlib.NewReader(bytes.NewReader(m[1]))
		if err != nil {
			continue
		}
		content, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, content)
	}
	return out
}

// Lines joins what is drawn at one height, in drawing order; spaces are collapsed, no-break spaces kept.
func Lines(page []Run) []string {
	var out []string
	last := -1.0
	for _, r := range page {
		if r.Y != last {
			out, last = append(out, ""), r.Y
		}
		out[len(out)-1] = strings.Join(strings.FieldsFunc(out[len(out)-1]+" "+r.S, func(c rune) bool { return c == ' ' }), " ")
	}
	return out
}
