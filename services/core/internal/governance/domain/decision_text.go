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
	// FieldCounterpartyCode is the counterparty's ЄДРПОУ.
	FieldCounterpartyCode TextField = "counterparty_code"
)

// Fragment is one piece of a decision text (ADR-0011, ADR-0020, ADR-0023). Exactly one of Text, Slot, Meeting,
// Document, Computed and Share is set; Field goes with Document only, InWords with a sum only. A zero Fragment is
// an empty text.
type Fragment struct {
	Text     string    `json:"text,omitempty"`
	Slot     string    `json:"slot,omitempty"`     // slot id
	Meeting  string    `json:"meeting,omitempty"`  // date, chair or present
	Document string    `json:"document,omitempty"` // id of the link between the item and the document
	Field    TextField `json:"field,omitempty"`
	Computed *Computed `json:"computed,omitempty"` // a sum of card sums
	Share    *Share    `json:"share,omitempty"`    // the percent of the areas
	InWords  bool      `json:"in_words,omitempty"` // the sum also in words (AC-105)
}

// Texts are the three texts of an agenda item (AC-95); Decision is «Вирішили».
type Texts struct {
	Report   []Fragment `json:"report"`
	Motion   []Fragment `json:"motion"`
	Decision []Fragment `json:"decision"`
}

// All is every fragment of the three texts, for the rules that look at any of them.
func (t Texts) All() []Fragment { return slices.Concat(t.Report, t.Motion, t.Decision) }

// ParseTexts reads the stored texts; an absent one is empty.
func ParseTexts(report, motion, decision json.RawMessage) (out Texts, err error) {
	if out.Report, err = ParseFragments(report); err != nil {
		return Texts{}, err
	}
	if out.Motion, err = ParseFragments(motion); err != nil {
		return Texts{}, err
	}
	out.Decision, err = ParseFragments(decision)
	return out, err
}

// isSum reports whether the fragment is money: a sum of cards or one of their sums.
func (f Fragment) isSum() bool {
	return f.Computed != nil || f.Document != "" && (f.Field == FieldNet || f.Field == FieldVAT || f.Field == FieldTotal)
}

// isValue reports whether spilno puts something in the fragment's place.
func (f Fragment) isValue() bool {
	return f.Slot != "" || f.Meeting != "" || f.Document != "" || f.Computed != nil || f.Share != nil
}

func isSum(field TextField) bool {
	return field == FieldNet || field == FieldVAT || field == FieldTotal
}

type cardRef struct {
	document string // id of the link
	field    TextField
}

// refs are the card values the fragment shows, directly or as terms of a sum.
func (f Fragment) refs() []cardRef {
	if f.Computed != nil {
		out := make([]cardRef, len(f.Computed.Terms))
		for i, t := range f.Computed.Terms {
			out[i] = cardRef{t.Document, t.Field}
		}
		return out
	}
	if f.Document != "" {
		return []cardRef{{f.Document, f.Field}}
	}
	return nil
}

func refersTo(fragments []Fragment, match func(cardRef) bool) bool {
	return slices.ContainsFunc(fragments, func(f Fragment) bool { return slices.ContainsFunc(f.refs(), match) })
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
func CheckWording(subject, description *string, texts Texts, links, slots []string) (*string, *string, Texts, error) {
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

	text := func(pointer string, fragments []Fragment) (out []Fragment) {
		for i, f := range fragments {
			if detail := f.broken(links, slots); detail != "" {
				issues = append(issues, FieldIssue{fmt.Sprintf("%s/%d", pointer, i), detail})
				continue
			}
			f = f.lowered()
			switch {
			case f == Fragment{}:
			case f.Text != "" && len(out) > 0 && out[len(out)-1].Text != "":
				out[len(out)-1].Text += f.Text
			default:
				out = append(out, f)
			}
		}
		return out
	}
	texts = Texts{
		Report: text("/report_fragments", texts.Report), Motion: text("/motion_fragments", texts.Motion),
		Decision: text("/fragments", texts.Decision),
	}
	if len(issues) > 0 {
		return nil, nil, Texts{}, &CodedFieldsError{Fields: issues}
	}
	return subject, description, texts, nil
}

// lowered is f with its ids in lower case, the form they are stored in.
func (f Fragment) lowered() Fragment {
	f.Slot, f.Document = strings.ToLower(f.Slot), strings.ToLower(f.Document)
	if f.Computed != nil {
		c := *f.Computed
		c.Terms = slices.Clone(c.Terms)
		for i := range c.Terms {
			c.Terms[i].Document = strings.ToLower(c.Terms[i].Document)
		}
		f.Computed = &c
	}
	return f
}

// broken says what is wrong with f, "" when nothing is.
func (f Fragment) broken(links, slots []string) string {
	kinds := 0
	for _, v := range []string{f.Text, f.Slot, f.Meeting, f.Document} {
		if v != "" {
			kinds++
		}
	}
	if f.Computed != nil {
		kinds++
	}
	if f.Share != nil {
		kinds++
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
	case f.Document != "" && !slices.Contains([]TextField{FieldNet, FieldVAT, FieldTotal, FieldNumber, FieldDate, FieldCounterparty, FieldCounterpartyCode}, f.Field):
		return "names no field of a document card"
	case f.InWords && f.Computed == nil && (f.Document == "" || !isSum(f.Field)):
		return "only a sum can be in words"
	case f.Computed != nil:
		return f.Computed.broken(func(link string) bool { return has(links, link) })
	case f.Share != nil:
		return f.Share.broken()
	}
	return ""
}

// CardRevision is one saved card of one version of a document.
type CardRevision struct {
	DocumentID [16]byte // the version
	Card       DocumentCard
	At         time.Time
}

// ChangedAmount is a sum of a text that differs from what its author saw; nil Previous means there was none.
type ChangedAmount struct {
	Amount   AmountName
	Previous *int64
}

// ChangedAmounts compares, for each sum the text shows, the current card with the one at savedAt (AC-61).
// revisions are those of all versions of a document, oldest first; with none at savedAt there is nothing to compare.
func ChangedAmounts(revisions []CardRevision, savedAt time.Time, current DocumentCard, shown []AmountName) []ChangedAmount {
	i := len(revisions) - 1
	for i >= 0 && revisions[i].At.After(savedAt) {
		i--
	}
	if i < 0 {
		return nil
	}
	before := revisions[i].Card
	var out []ChangedAmount
	for _, name := range []AmountName{AmountNet, AmountVAT, AmountTotal} {
		if !slices.Contains(shown, name) {
			continue
		}
		was, is := before.amount(name).Kopiyky, current.amount(name).Kopiyky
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
	return refersTo(fragments, func(r cardRef) bool { return strings.EqualFold(r.document, linkID) })
}

// ShownAmounts lists the sums of the linked document the text holds, each once, in the order net, vat, total.
func ShownAmounts(fragments []Fragment, linkID string) []AmountName {
	var out []AmountName
	for _, name := range []AmountName{AmountNet, AmountVAT, AmountTotal} {
		if refersTo(fragments, func(r cardRef) bool {
			return strings.EqualFold(r.document, linkID) && r.field == TextField(name)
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
	case FieldCounterpartyCode:
		return card.CounterpartyCode == nil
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
	Texts     Texts
	Documents []PDFDocument
	Slots     map[string]PDFSlot // by id
}

// PDFSlot is a слот рішення as a text shows it; Words are empty when it has no value that can be printed.
type PDFSlot struct {
	Confirmed bool
	Words     string
}

// PDFDocument is a document of an item.
type PDFDocument struct {
	ID   [16]byte // of the link
	Card DocumentCard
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
		if !slices.ContainsFunc(it.Texts.Decision, Fragment.isValue) && strings.TrimSpace(typedText(it.Texts.Decision)) == "" {
			add(IssueTextMissing, &it.ID, nil)
		}
		fragments := it.Texts.All()
		for _, d := range it.Documents {
			switch d.Card.State {
			case AmountsNoCard:
				add(IssueCardMissing, &it.ID, &d.ID)
			case AmountsNeedsReview:
				add(IssueAmountsUnconfirmed, &it.ID, &d.ID)
			}
			if d.lacksValue(fragments) {
				add(IssueValueMissing, &it.ID, &d.ID)
			}
		}
		// A слот рішення entered earlier is confirmed on the item itself, no document is at fault.
		var unconfirmed, empty bool
		for _, f := range fragments {
			if f.Slot == "" {
				continue
			}
			switch slot := it.Slots[f.Slot]; {
			case slot.Words == "":
				empty = true
			case !slot.Confirmed:
				unconfirmed = true
			}
		}
		if unconfirmed {
			add(IssueAmountsUnconfirmed, &it.ID, nil)
		}
		// A sum whose cards hold every term but that comes to nothing is the item's, no document is at fault.
		if empty || slices.ContainsFunc(fragments, func(f Fragment) bool { return it.noResult(f.Computed) }) {
			add(IssueValueMissing, &it.ID, nil)
		}
		if slices.ContainsFunc([][]Fragment{it.Texts.Report, it.Texts.Motion, it.Texts.Decision}, func(t []Fragment) bool {
			return HasTypedAmount(typedText(t))
		}) {
			add(IssueTypedAmount, &it.ID, nil)
		}
	}
	return out
}

// typedText is what a person typed, with a mark where a value stands so that a digit and «грн» around it do not meet.
func typedText(fragments []Fragment) string {
	var out strings.Builder
	for _, f := range fragments {
		if f.isValue() {
			out.WriteByte('|')
		}
		out.WriteString(f.Text)
	}
	return out.String()
}

func (d PDFDocument) linkID() string {
	return fmt.Sprintf("%x-%x-%x-%x-%x", d.ID[0:4], d.ID[4:6], d.ID[6:8], d.ID[8:10], d.ID[10:])
}

// lacksValue reports whether the text names a value of d that its card does not have.
func (d PDFDocument) lacksValue(fragments []Fragment) bool {
	id := d.linkID()
	return refersTo(fragments, func(r cardRef) bool {
		return strings.EqualFold(r.document, id) && CardValueMissing(d.Card, r.field)
	})
}

// noResult reports a sum with every term on a card and no result: zero or less.
func (it PDFItem) noResult(c *Computed) bool {
	if c == nil {
		return false
	}
	terms := it.terms(c)
	if slices.ContainsFunc(terms, func(t SumTerm) bool { return t.Kopiyky == nil }) {
		return false
	}
	return ComputeSum(terms, c.Share) == nil
}

// terms are the sums the cards hold for c, nil for one no card holds.
func (it PDFItem) terms(c *Computed) []SumTerm {
	terms := make([]SumTerm, len(c.Terms))
	for i, t := range c.Terms {
		terms[i].Sign = t.Sign
		for _, d := range it.Documents {
			if strings.EqualFold(t.Document, d.linkID()) {
				terms[i].Kopiyky = d.Card.amount(AmountName(t.Field)).Kopiyky
			}
		}
	}
	return terms
}
