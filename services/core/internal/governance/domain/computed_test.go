package domain

import (
	"encoding/json"
	"os"
	"testing"
)

// The table is shared with the web (AC-85, AC-86).
func TestComputeSum(t *testing.T) {
	data, err := os.ReadFile("testdata/computed_sums.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name  string
		Terms []struct {
			Kopiyky *int64
			Sign    string
		}
		Share *Share
		Want  *int64
	}
	if err := json.Unmarshal(data, &cases); err != nil || len(cases) == 0 {
		t.Fatalf("table: %d rows, %v", len(cases), err)
	}
	for _, c := range cases {
		terms := make([]SumTerm, len(c.Terms))
		for i, term := range c.Terms {
			terms[i] = SumTerm{term.Kopiyky, term.Sign}
		}
		switch got := ComputeSum(terms, c.Share); {
		case (got == nil) != (c.Want == nil):
			t.Errorf("%s: got %v, want %v", c.Name, got, c.Want)
		case got != nil && *got != *c.Want:
			t.Errorf("%s: got %d, want %d", c.Name, *got, *c.Want)
		}
	}
}
