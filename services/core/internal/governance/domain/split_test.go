package domain

import (
	"errors"
	"slices"
	"testing"
)

// AC-79: every page in a range, ranges inside the file, one page may be shared.
func TestCheckPageRanges(t *testing.T) {
	for name, tc := range map[string]struct {
		ranges []PageRange
		want   []string
	}{
		"whole":            {[]PageRange{{1, 1}, {2, 3}}, nil},
		"shared page":      {[]PageRange{{2, 3}, {1, 2}}, nil},
		"identical":        {[]PageRange{{1, 3}, {1, 3}}, nil},
		"nested":           {[]PageRange{{1, 3}, {2, 2}}, nil},
		"gap":              {[]PageRange{{1, 1}, {3, 3}}, []string{"/parts"}},
		"first page":       {[]PageRange{{2, 3}, {3, 3}}, []string{"/parts"}},
		"last page":        {[]PageRange{{1, 1}, {1, 2}}, []string{"/parts"}},
		"past the end":     {[]PageRange{{1, 3}, {3, 4}}, []string{"/parts/1"}},
		"page zero":        {[]PageRange{{0, 3}, {1, 3}}, []string{"/parts/0"}},
		"first > last":     {[]PageRange{{3, 2}, {1, 3}}, []string{"/parts/0"}},
		"each is named":    {[]PageRange{{4, 4}, {5, 5}}, []string{"/parts/0", "/parts/1"}},
		"no ranges at all": {nil, []string{"/parts"}},
	} {
		var got []string
		if fields, ok := errors.AsType[*CodedFieldsError](CheckPageRanges(tc.ranges, 3)); ok {
			got = fields.Pointers()
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: pointers = %v, want %v", name, got, tc.want)
		}
	}
}

// AC-78: beside two documents that were read, one nothing was read of keeps its pages and gets no values.
func TestPartsOfAnUnreadDocument(t *testing.T) {
	read := func(page int, number string) FoundDocument {
		return FoundDocument{FirstPage: page, LastPage: page, Printed: PrintedDocument{Number: number}}
	}
	unread := FoundDocument{FirstPage: 3, LastPage: 3, Printed: PrintedDocument{Kind: "other", AmountsIssue: IssueUnreadable}}

	parts := PartsOf([]FoundDocument{read(1, "1"), read(2, "2"), unread})
	if len(parts) != 3 || parts[2] != (ReadingPart{FirstPage: 3, LastPage: 3}) {
		t.Fatalf("parts = %+v, want the third with pages only", parts)
	}
	if got := ProposedFor([]PageRange{{1, 1}, {2, 2}, {3, 3}}, parts); got[0] == nil || got[1] == nil || got[2] != nil {
		t.Errorf("proposed = %v, want none for the third", got)
	}
	if got := PartsOf([]FoundDocument{read(1, "1"), unread}); len(got) != 1 || got[0].FirstPage != 1 {
		t.Errorf("one document read = %+v, want it alone", got)
	}
	if got := PartsOf([]FoundDocument{unread, unread}); len(got) != 0 {
		t.Errorf("nothing read = %+v", got)
	}
}
