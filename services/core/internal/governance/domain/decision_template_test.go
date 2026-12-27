package domain

import (
	"slices"
	"strings"
	"testing"
)

func TestDecisionTemplateClean(t *testing.T) {
	area := func(v int64) *int64 { return &v }
	doc := &[16]byte{1}
	valid := func(change func(*DecisionTemplate)) DecisionTemplate {
		x := DecisionTemplate{Name: "Спільні витрати", Context: "Платить компанія"}
		if change != nil {
			change(&x)
		}
		return x
	}
	for name, tc := range map[string]struct {
		in   DecisionTemplate
		want []string
	}{
		"texts only":      {valid(nil), nil},
		"areas and basis": {valid(func(x *DecisionTemplate) { x.SharePart, x.ShareWhole, x.BasisDocumentID = area(1), area(1), doc }), nil},
		"longest": {valid(func(x *DecisionTemplate) {
			x.Name, x.Context = strings.Repeat("ї", 100), " "+strings.Repeat("ї", 2000)+"\n"
		}), nil},
		"largest area":       {valid(func(x *DecisionTemplate) { x.SharePart, x.ShareWhole = area(99999999999), area(99999999999) }), nil},
		"blank":              {valid(func(x *DecisionTemplate) { x.Name, x.Context = " \n", "" }), []string{"/name", "/context"}},
		"too long":           {valid(func(x *DecisionTemplate) { x.Name, x.Context = strings.Repeat("a", 101), strings.Repeat("a", 2001) }), []string{"/name", "/context"}},
		"NUL":                {valid(func(x *DecisionTemplate) { x.Name, x.Context = "a\x00b", "a\x00" }), []string{"/name", "/context"}},
		"part only":          {valid(func(x *DecisionTemplate) { x.SharePart = area(1) }), []string{"/share_whole"}},
		"whole only":         {valid(func(x *DecisionTemplate) { x.ShareWhole = area(1) }), []string{"/share_part"}},
		"part over whole":    {valid(func(x *DecisionTemplate) { x.SharePart, x.ShareWhole = area(2), area(1) }), []string{"/share_part"}},
		"zero part":          {valid(func(x *DecisionTemplate) { x.SharePart, x.ShareWhole = area(0), area(1) }), []string{"/share_part"}},
		"whole too large":    {valid(func(x *DecisionTemplate) { x.SharePart, x.ShareWhole = area(1), area(100000000000) }), []string{"/share_part"}},
		"basis without area": {valid(func(x *DecisionTemplate) { x.BasisDocumentID = doc }), []string{"/basis_document_id"}},
		"everything at once": {DecisionTemplate{BasisDocumentID: doc}, []string{"/name", "/context", "/basis_document_id"}},
	} {
		t.Run(name, func(t *testing.T) {
			got, issues := tc.in.Clean()
			var pointers []string
			for _, i := range issues {
				pointers = append(pointers, i.Pointer)
			}
			if !slices.Equal(pointers, tc.want) {
				t.Errorf("pointers = %v, want %v", pointers, tc.want)
			}
			if tc.want == nil && (got.Name != strings.TrimSpace(tc.in.Name) || got.Context != strings.TrimSpace(tc.in.Context)) {
				t.Errorf("texts are not trimmed: %+v", got)
			}
		})
	}
}
