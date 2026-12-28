package pdf

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/pdf/pdftext"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// golden is a content as frozen before layouts, and every string the printer of that time drew from it.
type golden struct {
	Content json.RawMessage `json:"content"`
	Pages   [][]string      `json:"pages"` // «x y size text»
}

func drawn(t *testing.T, b []byte) (out [][]string) {
	t.Helper()
	for _, page := range pdftext.Pages(t, b) {
		var runs []string
		for _, r := range page {
			runs = append(runs, fmt.Sprintf("%.2f %.2f %g %s", r.X, r.Y, r.Size, r.S))
		}
		out = append(out, runs)
	}
	return out
}

// testdata/frozen_t49.json was drawn by the printer that had the layout in its code (T49). A round frozen then holds
// no layout: it, and the standard layout, give the same pages.
func TestStandardLayoutGivesThePagesMadeBeforeLayouts(t *testing.T) {
	raw, err := os.ReadFile("testdata/frozen_t49.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []golden
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		var p domain.Printed
		if err := json.Unmarshal(c.Content, &p); err != nil {
			t.Fatal(err)
		}
		if p.Layout != "" {
			t.Fatalf("case %d holds a layout", i)
		}
		for _, layout := range []string{"", domain.StandardLayout} {
			p.Layout = layout
			b, err := Printer{}.Print(p)
			if err != nil {
				t.Fatal(err)
			}
			got := drawn(t, b)
			if len(got) != len(c.Pages) {
				t.Fatalf("case %d: %d pages, want %d", i, len(got), len(c.Pages))
			}
			for n := range got {
				if !slices.Equal(got[n], c.Pages[n]) {
					t.Errorf("case %d page %d:\n%q\nwant\n%q", i, n+1, got[n], c.Pages[n])
				}
			}
		}
	}
}
