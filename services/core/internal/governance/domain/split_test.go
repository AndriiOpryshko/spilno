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
