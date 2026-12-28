package governance_test

import (
	"maps"
	"testing"
)

// Sums in words go through saving, storage and reading (AC-105).
func TestSumInWordsIsKept(t *testing.T) {
	e := newPageEnv(t)
	doc := e.confirmedDocument(t, "a.pdf", 100)
	p := wantPage(t, e.link(t, e.newProtocol(t), 0, doc.ID), 200)
	link := p.Items[0].Documents[0].ID

	words := func(f any) map[string]any {
		out := map[string]any{"in_words": true}
		switch f := f.(type) {
		case map[string]string:
			for k, v := range f {
				out[k] = v
			}
		case map[string]any:
			maps.Copy(out, f)
		}
		return out
	}
	saved := wantPage(t, e.wording(t, p, 0, map[string]any{
		"report_fragments": []any{words(value(link, "total")), text(" і "), value(link, "total")},
		"fragments":        []any{words(computed(nil, plus(link, "total")))},
	}), 200).Items[0]
	if saved.Report[0]["in_words"] != true || saved.Report[2]["in_words"] != nil || saved.Fragments[0]["in_words"] != true {
		t.Fatalf("saved = %+v", saved)
	}
	p = e.readProtocol(t, p.ID)
	if got := p.Items[0]; libMarshal(t, got) != libMarshal(t, saved) {
		t.Errorf("read back = %+v", got)
	}
	wantProblem(t, "words of a number", e.wording(t, p, 0, map[string]any{
		"fragments": []any{words(value(link, "number"))},
	}), 422, "", "/fragments/0")
}
