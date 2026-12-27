package domain

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// TextField is what a decision text can take from a document card (ADR-0020).
type TextField string

// Fields of a card a text can show; the first three are the sums.
const (
	FieldNet          TextField = "net"
	FieldVAT          TextField = "vat"
	FieldTotal        TextField = "total"
	FieldNumber       TextField = "number"
	FieldDate         TextField = "date"
	FieldCounterparty TextField = "counterparty"
)

// Fragment is one piece of a decision text (ADR-0011, ADR-0020). Exactly one of Text, Slot, Meeting and
// Document is set; Field goes with Document only. A zero Fragment is an empty text.
type Fragment struct {
	Text     string    `json:"text,omitempty"`
	Slot     string    `json:"slot,omitempty"`     // slot id
	Meeting  string    `json:"meeting,omitempty"`  // date, chair or present
	Document string    `json:"document,omitempty"` // id of the link between the item and the document
	Field    TextField `json:"field,omitempty"`
}

// ParseFragments reads a stored decision text.
func ParseFragments(raw json.RawMessage) ([]Fragment, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var out []Fragment
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("parse text fragments: %w", err)
	}
	return out, nil
}

// CheckWording validates the wording of an agenda item and returns it in the form to store: subject and
// description trimmed (blank is nil), ids in lower case, adjacent texts merged and empty ones dropped.
// links and slots are the ids the item has. Broken fields are all named in one *CodedFieldsError without a code.
func CheckWording(subject, description *string, fragments []Fragment, links, slots []string) (*string, *string, []Fragment, error) {
	var issues []FieldIssue
	line := func(pointer string, value *string, max int) *string {
		if value == nil {
			return nil
		}
		v := strings.TrimSpace(*value)
		switch {
		case v == "":
			return nil
		case strings.ContainsRune(v, 0):
			issues = append(issues, FieldIssue{pointer, "must not contain the NUL character"})
		case utf8.RuneCountInString(v) > max:
			issues = append(issues, FieldIssue{pointer, fmt.Sprintf("must be at most %d characters", max)})
		}
		return &v
	}
	subject = line("/subject", subject, 500)
	description = line("/description", description, 2000)

	var out []Fragment
	for i, f := range fragments {
		if detail := f.broken(links, slots); detail != "" {
			issues = append(issues, FieldIssue{fmt.Sprintf("/fragments/%d", i), detail})
			continue
		}
		f.Slot, f.Document = strings.ToLower(f.Slot), strings.ToLower(f.Document)
		switch {
		case f == Fragment{}:
		case f.Text != "" && len(out) > 0 && out[len(out)-1].Text != "":
			out[len(out)-1].Text += f.Text
		default:
			out = append(out, f)
		}
	}
	if len(issues) > 0 {
		return nil, nil, nil, &CodedFieldsError{Fields: issues}
	}
	return subject, description, out, nil
}

// broken says what is wrong with f, "" when nothing is.
func (f Fragment) broken(links, slots []string) string {
	kinds := 0
	for _, v := range []string{f.Text, f.Slot, f.Meeting, f.Document} {
		if v != "" {
			kinds++
		}
	}
	has := func(ids []string, id string) bool {
		return slices.ContainsFunc(ids, func(v string) bool { return strings.EqualFold(v, id) })
	}
	switch {
	case kinds > 1, f.Field != "" && f.Document == "":
		return "must be exactly one kind of fragment"
	case strings.ContainsRune(f.Text, 0):
		return "must not contain the NUL character"
	case f.Slot != "" && !has(slots, f.Slot):
		return "names no slot of this item"
	case f.Meeting != "" && f.Meeting != "date" && f.Meeting != "chair" && f.Meeting != "present":
		return "names no meeting fact"
	case f.Document != "" && !has(links, f.Document):
		return "names no document of this item"
	case f.Document != "" && !slices.Contains([]TextField{FieldNet, FieldVAT, FieldTotal, FieldNumber, FieldDate, FieldCounterparty}, f.Field):
		return "names no field of a document card"
	}
	return ""
}

// CardRevision is one saved card of one version of a document.
type CardRevision struct {
	DocumentID [16]byte // the version
	Card       DocumentCard
	At         time.Time
}

// TextCard is the revision whose values a decision text shows: the newest one that is confirmed or has no
// amounts, saved not after at when at is set. revisions are those of all versions of a document, oldest first.
func TextCard(revisions []CardRevision, at *time.Time) (CardRevision, bool) {
	for _, r := range slices.Backward(revisions) {
		if (r.Card.State == AmountsConfirmed || r.Card.State == AmountsNone) && (at == nil || !r.At.After(*at)) {
			return r, true
		}
	}
	return CardRevision{}, false
}

// ChangedAmount is a sum of a text that differs from what its author saw; nil Previous means there was none.
type ChangedAmount struct {
	Amount   AmountName
	Previous *int64
}

// ChangedAmounts compares, for each sum the text shows, the text card now with the one at savedAt (AC-61).
// There is nothing to compare when the document had no text card then.
func ChangedAmounts(revisions []CardRevision, savedAt time.Time, shown []AmountName) []ChangedAmount {
	before, ok := TextCard(revisions, &savedAt)
	if !ok {
		return nil
	}
	now, _ := TextCard(revisions, nil) // exists, since before does
	var out []ChangedAmount
	for _, name := range []AmountName{AmountNet, AmountVAT, AmountTotal} {
		if !slices.Contains(shown, name) {
			continue
		}
		was, is := before.Card.amount(name).Kopiyky, now.Card.amount(name).Kopiyky
		if (was == nil) != (is == nil) || was != nil && *was != *is {
			out = append(out, ChangedAmount{name, was})
		}
	}
	return out
}

func (c DocumentCard) amount(name AmountName) Amount {
	switch name {
	case AmountNet:
		return c.Net
	case AmountVAT:
		return c.VAT
	}
	return c.Total
}

// UsesDocument reports whether the text holds a value of the linked document (AC-63).
func UsesDocument(fragments []Fragment, linkID string) bool {
	return slices.ContainsFunc(fragments, func(f Fragment) bool { return strings.EqualFold(f.Document, linkID) })
}

// ShownAmounts lists the sums of the linked document the text holds, each once, in the order net, vat, total.
func ShownAmounts(fragments []Fragment, linkID string) []AmountName {
	var out []AmountName
	for _, name := range []AmountName{AmountNet, AmountVAT, AmountTotal} {
		if slices.ContainsFunc(fragments, func(f Fragment) bool {
			return strings.EqualFold(f.Document, linkID) && f.Field == TextField(name)
		}) {
			out = append(out, name)
		}
	}
	return out
}

// CardValueMissing reports whether the card has no value for field.
func CardValueMissing(card DocumentCard, field TextField) bool {
	switch field {
	case FieldNet, FieldVAT, FieldTotal:
		return card.amount(AmountName(field)).Kopiyky == nil
	case FieldNumber:
		return card.Number == nil
	case FieldDate:
		return card.DocumentDate == nil
	case FieldCounterparty:
		return card.Counterparty == nil
	}
	return true
}

// The last digit before the unit is enough, so digit groups and decimals need no pattern of their own.
var typedAmount = regexp.MustCompile(`(?i)\d[\s\x{00A0}\x{202F}]*(?:грн|гривень|гривні|₴)`)

// HasTypedAmount reports whether text holds a sum in гривні written by hand (AC-65).
func HasTypedAmount(text string) bool { return typedAmount.MatchString(text) }

// PDFIssueKind names one line of «Перед PDF»; the web words it.
type PDFIssueKind string

// Lines of «Перед PDF» (AC-64, AC-65).
const (
	IssueChairMissing       PDFIssueKind = "chair_missing"
	IssueNoItems            PDFIssueKind = "no_items"
	IssueSubjectMissing     PDFIssueKind = "subject_missing"
	IssueTextMissing        PDFIssueKind = "text_missing"
	IssueCardMissing        PDFIssueKind = "card_missing"
	IssueAmountsUnconfirmed PDFIssueKind = "amounts_unconfirmed"
	IssueValueMissing       PDFIssueKind = "value_missing"
	IssueTypedAmount        PDFIssueKind = "typed_amount"
)

// PDFIssue is one line of «Перед PDF»; the ids are nil when the line is not about an item or a document.
type PDFIssue struct {
	Kind           PDFIssueKind
	Blocking       bool
	AgendaItemID   *[16]byte
	ItemDocumentID *[16]byte
}

// PDFInput is what «Перед PDF» looks at; Items are in agenda order.
type PDFInput struct {
	HasChair bool
	Items    []PDFItem
}

// PDFItem is one agenda item of a PDFInput.
type PDFItem struct {
	ID        [16]byte
	Subject   *string
	Fragments []Fragment
	Documents []PDFDocument
}

// PDFDocument is a document of an item; TextCard is nil when the document has none.
type PDFDocument struct {
	ID       [16]byte // of the link
	Card     DocumentCard
	TextCard *DocumentCard
}

// BeforePDF names everything a protocol still misses, at once; the list is empty, not nil, when nothing is.
func BeforePDF(in PDFInput) []PDFIssue {
	out := []PDFIssue{}
	add := func(kind PDFIssueKind, item, doc *[16]byte) {
		out = append(out, PDFIssue{Kind: kind, Blocking: kind != IssueTypedAmount, AgendaItemID: item, ItemDocumentID: doc})
	}
	if !in.HasChair {
		add(IssueChairMissing, nil, nil)
	}
	if len(in.Items) == 0 {
		add(IssueNoItems, nil, nil)
	}
	for _, it := range in.Items {
		if it.Subject == nil || strings.TrimSpace(*it.Subject) == "" {
			add(IssueSubjectMissing, &it.ID, nil)
		}
		// The typed text, with a mark where a value stands so that a digit and «грн» around it do not meet.
		var text strings.Builder
		hasValue := false
		for _, f := range it.Fragments {
			if f.Slot != "" || f.Meeting != "" || f.Document != "" {
				hasValue = true
				text.WriteByte('|')
			}
			text.WriteString(f.Text)
		}
		if !hasValue && strings.TrimSpace(text.String()) == "" {
			add(IssueTextMissing, &it.ID, nil)
		}
		for _, d := range it.Documents {
			switch d.Card.State {
			case AmountsNoCard:
				add(IssueCardMissing, &it.ID, &d.ID)
			case AmountsNeedsReview:
				add(IssueAmountsUnconfirmed, &it.ID, &d.ID)
			}
			if d.lacksValue(it.Fragments) {
				add(IssueValueMissing, &it.ID, &d.ID)
			}
		}
		if HasTypedAmount(text.String()) {
			add(IssueTypedAmount, &it.ID, nil)
		}
	}
	return out
}

// lacksValue reports whether the text names a value of d that its text card does not have.
func (d PDFDocument) lacksValue(fragments []Fragment) bool {
	id := fmt.Sprintf("%x-%x-%x-%x-%x", d.ID[0:4], d.ID[4:6], d.ID[6:8], d.ID[8:10], d.ID[10:])
	return slices.ContainsFunc(fragments, func(f Fragment) bool {
		return strings.EqualFold(f.Document, id) && (d.TextCard == nil || CardValueMissing(*d.TextCard, f.Field))
	})
}
