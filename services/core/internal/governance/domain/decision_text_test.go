package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	linkA = "0a000000-0000-0000-0000-000000000000"
	linkB = "0b000000-0000-0000-0000-000000000000"
	slotA = "0c000000-0000-0000-0000-000000000000"
)

var (
	linkAID = [16]byte{0x0a}
	linkBID = [16]byte{0x0b}
)

func txt(s string) Fragment                 { return Fragment{Text: s} }
func val(link string, f TextField) Fragment { return Fragment{Document: link, Field: f} }

// checkDecision is CheckWording of «Вирішили» alone.
func checkDecision(subject, description *string, fragments []Fragment, links, slots []string) (*string, *string, []Fragment, error) {
	s, d, texts, err := CheckWording(subject, description, Texts{Decision: fragments}, links, slots)
	return s, d, texts.Decision, err
}

func TestParseFragments(t *testing.T) {
	for _, raw := range []string{"", "null", "[]"} {
		if got, err := ParseFragments(json.RawMessage(raw)); err != nil || len(got) != 0 {
			t.Errorf("%q: got %v, %v", raw, got, err)
		}
	}
	raw := `[{"text":"a"},{"slot":"` + slotA + `"},{"meeting":"date"},{"document":"` + linkA + `","field":"total"}]`
	got, err := ParseFragments(json.RawMessage(raw))
	want := []Fragment{txt("a"), {Slot: slotA}, {Meeting: "date"}, val(linkA, FieldTotal)}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %v, %v", got, err)
	}
	if out, _ := json.Marshal(got); string(out) != raw {
		t.Errorf("round trip %s", out)
	}
	if _, err := ParseFragments(json.RawMessage(`{`)); err == nil {
		t.Error("broken JSON accepted")
	}
}

func TestCheckWording(t *testing.T) {
	subject, description, got, err := checkDecision(str("  Ремонт "), str("   "), []Fragment{
		txt("a"), txt(""), txt("b"), val(strings.ToUpper(linkA), FieldTotal), txt(""),
		{Slot: strings.ToUpper(slotA)}, {Meeting: "chair"}, txt("c"),
	}, []string{linkA}, []string{slotA})
	want := []Fragment{txt("ab"), val(linkA, FieldTotal), {Slot: slotA}, {Meeting: "chair"}, txt("c")}
	if err != nil || subject == nil || *subject != "Ремонт" || description != nil || !slices.Equal(got, want) {
		t.Fatalf("got %v %v %v %v", subject, description, got, err)
	}
	if _, _, _, err := checkDecision(str(strings.Repeat("я", 500)), str(strings.Repeat("я", 2000)), nil, nil, nil); err != nil {
		t.Errorf("at the limits: %v", err)
	}

	for _, tc := range []struct {
		name                 string
		subject, description *string
		fragments            []Fragment
		want                 []string
	}{
		{"too long", str(strings.Repeat("я", 501)), str(strings.Repeat("я", 2001)), nil, []string{"/subject", "/description"}},
		{"NUL", str("a\x00"), str("\x00b"), []Fragment{txt("ok"), txt("\x00")}, []string{"/subject", "/description", "/fragments/1"}},
		{"ids of another item", nil, nil, []Fragment{val(linkB, FieldNet), {Slot: linkA}}, []string{"/fragments/0", "/fragments/1"}},
		{"unknown values", nil, nil, []Fragment{val(linkA, "sum"), {Meeting: "quorum"}, {Document: linkA}, {Field: FieldNet}},
			[]string{"/fragments/0", "/fragments/1", "/fragments/2", "/fragments/3"}},
		{"two kinds at once", nil, nil, []Fragment{txt(""), {Text: "a", Slot: slotA}, {Slot: slotA, Meeting: "date"}},
			[]string{"/fragments/1", "/fragments/2"}},
	} {
		_, _, out, err := checkDecision(tc.subject, tc.description, tc.fragments, []string{linkA}, []string{slotA})
		var fe *CodedFieldsError
		if !errors.As(err, &fe) || fe.Code != "" || !slices.Equal(fe.Pointers(), tc.want) || out != nil {
			t.Errorf("%s: got %v", tc.name, err)
		}
	}
}

func rev(day int, state AmountsState, total *int64) CardRevision {
	c := amounts(nil, nil, total)
	c.State = state
	return CardRevision{Card: c, At: time.Date(2027, 1, day, 0, 0, 0, 0, time.UTC)}
}

// AC-61: what changed since the wording was saved.
func TestChangedAmounts(t *testing.T) {
	saved := rev(5, "", nil).At
	for _, tc := range []struct {
		name      string
		revisions []CardRevision // the last is the current card
		changed   []ChangedAmount
	}{
		{"changed, not confirmed", []CardRevision{rev(1, AmountsNeedsReview, kop(100)), rev(6, AmountsNeedsReview, kop(200))},
			[]ChangedAmount{{AmountTotal, kop(100)}}},
		{"new version without sums", []CardRevision{rev(1, AmountsConfirmed, kop(100)), rev(6, AmountsNoCard, nil)}, []ChangedAmount{{AmountTotal, kop(100)}}},
		{"amount appeared", []CardRevision{rev(1, AmountsNone, nil), rev(6, AmountsConfirmed, kop(100))}, []ChangedAmount{{AmountTotal, nil}}},
		{"wording saved after the change", []CardRevision{rev(1, AmountsConfirmed, kop(100)), rev(5, AmountsConfirmed, kop(200))}, nil},
		{"same value again", []CardRevision{rev(1, AmountsConfirmed, kop(100)), rev(6, AmountsConfirmed, kop(100))}, nil},
		{"no card at save", []CardRevision{rev(6, AmountsConfirmed, kop(100))}, nil},
	} {
		got := ChangedAmounts(tc.revisions, saved, tc.revisions[len(tc.revisions)-1].Card, []AmountName{AmountTotal, AmountTotal})
		if !reflect.DeepEqual(got, tc.changed) {
			t.Errorf("%s: changed %v", tc.name, got)
		}
	}

	all := func(day int, v int64) CardRevision {
		c := amounts(kop(v), kop(v), kop(v))
		return CardRevision{Card: c, At: rev(day, "", nil).At}
	}
	got := ChangedAmounts([]CardRevision{all(1, 1)}, saved, all(6, 2).Card, []AmountName{AmountTotal, AmountNet, AmountTotal, AmountVAT})
	want := []ChangedAmount{{AmountNet, kop(1)}, {AmountVAT, kop(1)}, {AmountTotal, kop(1)}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("order: %v", got)
	}
}

func TestDocumentValuesInText(t *testing.T) {
	text := []Fragment{val(linkA, FieldTotal), val(linkA, FieldNumber), val(linkB, FieldVAT), val(linkA, FieldNet), val(linkA, FieldTotal)}
	if !UsesDocument(text, linkA) || !UsesDocument(text, strings.ToUpper(linkB)) || UsesDocument(text, slotA) {
		t.Error("UsesDocument")
	}
	if got := ShownAmounts(text, linkA); !slices.Equal(got, []AmountName{AmountNet, AmountTotal}) {
		t.Errorf("ShownAmounts %v", got)
	}
}

func TestCardValueMissing(t *testing.T) {
	full := amounts(kop(1), kop(0), kop(1))
	full.Number, full.Counterparty, full.DocumentDate, full.CounterpartyCode = str("1"), str("x"), &cardTime, str("12345678")
	for _, f := range []TextField{FieldNet, FieldVAT, FieldTotal, FieldNumber, FieldDate, FieldCounterparty, FieldCounterpartyCode} {
		if CardValueMissing(full, f) || !CardValueMissing(DocumentCard{}, f) {
			t.Errorf("field %s", f)
		}
	}
}

// AC-65
func TestHasTypedAmount(t *testing.T) {
	for _, s := range []string{"15 000 грн", "15000,50 грн.", "1₴", "15\u00a0000\u00a0грн", "15\u202f000.50\u202f₴", "5 ГРИВЕНЬ", "2 гривні", "100грн"} {
		if !HasTypedAmount(s) {
			t.Errorf("%q not found", s)
		}
	}
	for _, s := range []string{"№ 208", "2027 року", "грн", "у грн", "15, грн"} {
		if HasTypedAmount(s) {
			t.Errorf("%q found", s)
		}
	}
}

// AC-64, AC-65
func TestBeforePDF(t *testing.T) {
	item := [16]byte{9}
	card := func(state AmountsState, total *int64) DocumentCard {
		c := amounts(nil, nil, total)
		c.State = state
		return c
	}
	good := card(AmountsConfirmed, kop(1))
	doc := func(id [16]byte, c DocumentCard) PDFDocument { return PDFDocument{ID: id, Card: c} }
	one := func(subject *string, fragments []Fragment, docs ...PDFDocument) PDFInput {
		return PDFInput{HasChair: true, Items: []PDFItem{{ID: item, Subject: subject, Texts: Texts{Decision: fragments}, Documents: docs}}}
	}
	line := func(kind PDFIssueKind, doc *[16]byte) PDFIssue {
		return PDFIssue{Kind: kind, Blocking: kind != IssueTypedAmount, AgendaItemID: &item, ItemDocumentID: doc}
	}
	ok := []Fragment{txt("Затвердити "), val(linkA, FieldTotal)}

	for _, tc := range []struct {
		name string
		in   PDFInput
		want []PDFIssue
	}{
		{"nothing missing", one(str("a"), ok, doc(linkAID, good)), []PDFIssue{}},
		{"meeting fact is text", one(str("a"), []Fragment{{Meeting: "date"}}), []PDFIssue{}},
		{"chair_missing", PDFInput{Items: one(str("a"), []Fragment{txt("x")}).Items}, []PDFIssue{{Kind: IssueChairMissing, Blocking: true}}},
		{"no_items", PDFInput{HasChair: true}, []PDFIssue{{Kind: IssueNoItems, Blocking: true}}},
		{"subject_missing", one(str("  "), []Fragment{txt("x")}), []PDFIssue{line(IssueSubjectMissing, nil)}},
		{"text_missing", one(str("a"), []Fragment{txt(" \n ")}), []PDFIssue{line(IssueTextMissing, nil)}},
		{"card_missing", one(str("a"), []Fragment{txt("x")}, doc(linkAID, card(AmountsNoCard, nil))), []PDFIssue{line(IssueCardMissing, &linkAID)}},
		{"amounts_unconfirmed", one(str("a"), ok, doc(linkAID, card(AmountsNeedsReview, kop(2)))), []PDFIssue{line(IssueAmountsUnconfirmed, &linkAID)}},
		{"value_missing", one(str("a"), []Fragment{val(linkA, FieldTotal), val(linkA, FieldNumber)}, doc(linkAID, good)), []PDFIssue{line(IssueValueMissing, &linkAID)}},
		{"new version without sums", one(str("a"), ok, doc(linkAID, card(AmountsNone, nil))), []PDFIssue{line(IssueValueMissing, &linkAID)}},
		{"typed_amount", one(str("a"), []Fragment{txt("15 "), txt("грн і 2 грн")}), []PDFIssue{line(IssueTypedAmount, nil)}},
		{"value between a digit and грн", one(str("a"), []Fragment{txt("п. 1"), {Meeting: "date"}, txt(" грн")}), []PDFIssue{}},
		{"all at once", PDFInput{Items: one(nil, []Fragment{txt("5 грн")},
			doc(linkBID, card(AmountsNeedsReview, kop(2))), doc(linkAID, card(AmountsNoCard, nil))).Items},
			[]PDFIssue{{Kind: IssueChairMissing, Blocking: true}, line(IssueSubjectMissing, nil),
				line(IssueAmountsUnconfirmed, &linkBID), line(IssueCardMissing, &linkAID), line(IssueTypedAmount, nil)}},
		{"unconfirmed and value missing", one(str("a"), []Fragment{val(linkA, FieldTotal), val(linkA, FieldNumber)}, doc(linkAID, card(AmountsNeedsReview, kop(2)))),
			[]PDFIssue{line(IssueAmountsUnconfirmed, &linkAID), line(IssueValueMissing, &linkAID)}},
		{"no card and value missing", one(str("a"), ok, doc(linkAID, card(AmountsNoCard, nil))),
			[]PDFIssue{line(IssueCardMissing, &linkAID), line(IssueValueMissing, &linkAID)}},
	} {
		if got := BeforePDF(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v", tc.name, got)
		}
	}
}

func sum(share *Share, terms ...ComputedTerm) Fragment {
	return Fragment{Computed: &Computed{Terms: terms, Share: share}}
}
func term(link string, f TextField, sign string) ComputedTerm { return ComputedTerm{link, f, sign} }

// AC-85, AC-86: the JSON of the contract, checked and stored.
func TestComputedFragments(t *testing.T) {
	raw := `[{"computed":{"terms":[{"document":"` + linkA + `","field":"total","sign":"plus"}],"share":null}},` +
		`{"computed":{"terms":[{"document":"` + linkA + `","field":"vat","sign":"minus"}],"share":{"part":1,"whole":2}}},{"share":{"part":2,"whole":2}}]`
	parsed, err := ParseFragments(json.RawMessage(raw))
	if err != nil {
		t.Fatal(err)
	}
	if out, _ := json.Marshal(parsed); string(out) != raw {
		t.Errorf("round trip %s", out)
	}
	upper := sum(nil, term(strings.ToUpper(linkA), FieldNet, "plus"))
	_, _, got, err := checkDecision(nil, nil, []Fragment{upper}, []string{linkA}, nil)
	if err != nil || got[0].Computed.Terms[0].Document != linkA || upper.Computed.Terms[0].Document == linkA {
		t.Errorf("lower case: %+v %v", got, err)
	}

	ok := term(linkA, FieldTotal, "plus")
	many := make([]ComputedTerm, 21)
	for i := range many {
		many[i] = ok
	}
	bad := []Fragment{
		sum(nil), sum(nil, many...), sum(nil, term(linkB, FieldTotal, "plus")), sum(nil, term(linkA, FieldNumber, "plus")),
		sum(nil, term(linkA, FieldTotal, "times")), sum(&Share{0, 1}, ok), sum(&Share{2, 1}, ok), {Share: &Share{1, 100000000000}},
		{Text: "a", Share: &Share{1, 2}}, {Field: FieldNet, Computed: &Computed{Terms: []ComputedTerm{ok}}},
	}
	_, _, _, err = CheckWording(nil, nil, Texts{Report: bad, Motion: []Fragment{sum(nil)}, Decision: []Fragment{sum(nil)}}, []string{linkA}, nil)
	var fe *CodedFieldsError
	want := []string{}
	for i := range bad {
		want = append(want, fmt.Sprintf("/report_fragments/%d", i))
	}
	want = append(want, "/motion_fragments/0", "/fragments/0")
	if !errors.As(err, &fe) || !slices.Equal(fe.Pointers(), want) {
		t.Errorf("got %v", err)
	}

	text := []Fragment{sum(nil, term(linkA, FieldVAT, "plus"), term(linkB, FieldTotal, "minus"))}
	if !UsesDocument(text, linkA) || !UsesDocument(text, linkB) || UsesDocument(text, slotA) ||
		!slices.Equal(ShownAmounts(text, linkA), []AmountName{AmountVAT}) || !slices.Equal(ShownAmounts(text, linkB), []AmountName{AmountTotal}) {
		t.Error("a term is not counted for its document")
	}
}

// AC-64, AC-85, AC-95: «Перед PDF» over the three texts and computed sums.
func TestBeforePDFOfThreeTexts(t *testing.T) {
	item := [16]byte{9}
	card := func(state AmountsState, total *int64) DocumentCard {
		c := amounts(nil, nil, total)
		c.State = state
		return c
	}
	a, b := PDFDocument{ID: linkAID, Card: card(AmountsConfirmed, kop(100))}, PDFDocument{ID: linkBID, Card: card(AmountsConfirmed, kop(100))}
	line := func(kind PDFIssueKind, doc *[16]byte) PDFIssue {
		return PDFIssue{Kind: kind, Blocking: kind != IssueTypedAmount, AgendaItemID: &item, ItemDocumentID: doc}
	}
	x := []Fragment{txt("x")}
	balance := sum(nil, term(linkA, FieldTotal, "plus"), term(linkB, FieldTotal, "minus"))
	unconfirmed := PDFDocument{ID: linkBID, Card: card(AmountsNeedsReview, kop(1))}
	for _, tc := range []struct {
		name  string
		texts Texts
		docs  []PDFDocument
		want  []PDFIssue
	}{
		{"only «Вирішили» blocks", Texts{Report: x, Motion: x}, nil, []PDFIssue{line(IssueTextMissing, nil)}},
		{"the other two may be empty", Texts{Decision: x}, nil, []PDFIssue{}},
		{"a computed sum is a value", Texts{Decision: []Fragment{sum(nil, term(linkA, FieldTotal, "plus"))}}, []PDFDocument{a}, []PDFIssue{}},
		{"a percent is a value", Texts{Decision: []Fragment{{Share: &Share{1, 2}}}}, nil, []PDFIssue{}},
		{"missing in «Розгляд»", Texts{Report: []Fragment{val(linkA, FieldNumber)}, Decision: x}, []PDFDocument{a}, []PDFIssue{line(IssueValueMissing, &linkAID)}},
		{"missing in «Запропонував»", Texts{Motion: []Fragment{val(linkA, FieldCounterpartyCode)}, Decision: x}, []PDFDocument{a}, []PDFIssue{line(IssueValueMissing, &linkAID)}},
		{"a missing term", Texts{Motion: []Fragment{sum(nil, term(linkA, FieldTotal, "plus"), term(linkB, FieldVAT, "plus"))}, Decision: x},
			[]PDFDocument{a, b}, []PDFIssue{line(IssueValueMissing, &linkBID)}},
		{"no result is the item's", Texts{Report: []Fragment{balance}, Decision: []Fragment{balance}}, []PDFDocument{a, b}, []PDFIssue{line(IssueValueMissing, nil)}},
		{"an unconfirmed term", Texts{Motion: []Fragment{sum(nil, term(linkB, FieldTotal, "plus"))}, Decision: x}, []PDFDocument{unconfirmed},
			[]PDFIssue{line(IssueAmountsUnconfirmed, &linkBID)}},
		{"typed in two texts, said once", Texts{Report: []Fragment{txt("5 грн")}, Motion: []Fragment{txt("5 грн")}, Decision: x}, nil, []PDFIssue{line(IssueTypedAmount, nil)}},
		{"texts are not joined", Texts{Report: []Fragment{txt("п. 5")}, Motion: []Fragment{txt("грн")}, Decision: x}, nil, []PDFIssue{}},
	} {
		got := BeforePDF(PDFInput{HasChair: true, Items: []PDFItem{{ID: item, Subject: str("a"), Texts: tc.texts, Documents: tc.docs}}})
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v", tc.name, got)
		}
	}
}
