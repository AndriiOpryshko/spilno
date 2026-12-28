// Package pdftext reads back the text of a PDF this module laid out, for tests.
package pdftext

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"io"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
)

// Run is one string drawn on a page, in points from the lower left corner, and the font size it was drawn in.
type Run struct {
	X, Y, Size float64
	S          string
}

var (
	streamRe = regexp.MustCompile(`(?s)stream\n(.*?)\nendstream`)
	textRe   = regexp.MustCompile(`(?s)([\d.]+) Tf ET|BT ([\d.-]+) ([\d.-]+) Td \(((?:\\.|[^\\)])*)\) Tj ET`)
)

// Pages reads back the strings of every page from the content streams.
func Pages(t testing.TB, pdf []byte) [][]Run {
	t.Helper()
	unescape := strings.NewReplacer(`\\`, `\`, `\(`, `(`, `\)`, `)`, `\r`, "\r")
	var out [][]Run
	for _, m := range streamRe.FindAllSubmatch(pdf, -1) {
		r, err := zlib.NewReader(bytes.NewReader(m[1]))
		if err != nil {
			continue
		}
		content, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		var page []Run
		size := 0.0
		for _, tm := range textRe.FindAllSubmatch(content, -1) {
			if len(tm[1]) > 0 {
				size, _ = strconv.ParseFloat(string(tm[1]), 64)
				continue
			}
			raw := []byte(unescape.Replace(string(tm[4])))
			units := make([]uint16, len(raw)/2)
			for i := range units {
				units[i] = binary.BigEndian.Uint16(raw[2*i:])
			}
			x, _ := strconv.ParseFloat(string(tm[2]), 64)
			y, _ := strconv.ParseFloat(string(tm[3]), 64)
			page = append(page, Run{x, y, size, string(utf16.Decode(units))})
		}
		if page != nil {
			out = append(out, page)
		}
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
