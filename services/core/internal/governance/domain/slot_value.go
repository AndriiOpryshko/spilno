package domain

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// maxSlotTextLen is the longest text value of a слот рішення, in characters.
const maxSlotTextLen = 500

// SlotValueInput is a value a person enters for a слот рішення, as a request
// carries it; nil means the field is not set.
type SlotValueInput struct {
	AmountKopiyky    *int64
	Currency         *string
	Text             *string
	Date, DateEnd    *time.Time // calendar dates
	PersonMemberID   *string
	SourceDocumentID *string
}

// CheckSlotValue reports every field of v that does not fit kind at once, as a
// *CodedFieldsError with CodeSlotValueInvalid. Pointers address the request
// body: /value/<field>, or /kind for an unknown kind. It does not check that
// SourceDocumentID and PersonMemberID exist: that needs storage.
func CheckSlotValue(kind SlotKind, v SlotValueInput) error {
	var fields []FieldIssue
	broken := func(name, detail string) {
		fields = append(fields, FieldIssue{Pointer: "/value/" + name, Detail: detail})
	}

	var allowed []string
	switch kind {
	case SlotKindAmount:
		allowed = []string{"amount_kopiyky", "currency"}
	case SlotKindCounterparty, SlotKindFundingSource, SlotKindDocumentRef, SlotKindVotes, SlotKindNonParticipation:
		allowed = []string{"text_value"}
	case SlotKindDate:
		allowed = []string{"date_value"}
	case SlotKindTerm:
		allowed = []string{"date_value", "date_end_value"}
	case SlotKindPerson:
		allowed = []string{"person_member_id"}
	default:
		return &CodedFieldsError{Code: CodeSlotValueInvalid, Fields: []FieldIssue{{Pointer: "/kind", Detail: "unknown slot kind"}}}
	}

	// Walked in the order of the request schema, so the pointers come in a stable order.
	for _, f := range []struct {
		name string
		set  bool
		// check returns why a set or missing value of an allowed field is wrong, "" when it is right.
		check func() string
	}{
		{"amount_kopiyky", v.AmountKopiyky != nil, func() string {
			if v.AmountKopiyky == nil || *v.AmountKopiyky <= 0 {
				return "must be above 0"
			}
			return ""
		}},
		{"currency", v.Currency != nil, func() string {
			if v.Currency == nil || !slices.Contains([]string{"UAH", "EUR", "USD"}, *v.Currency) {
				return "must be UAH, EUR or USD"
			}
			return ""
		}},
		{"text_value", v.Text != nil, func() string {
			if v.Text == nil || strings.TrimSpace(*v.Text) == "" || utf8.RuneCountInString(*v.Text) > maxSlotTextLen {
				return "must be 1-500 characters, not only spaces"
			}
			return ""
		}},
		{"date_value", v.Date != nil, func() string {
			if v.Date == nil {
				return "required"
			}
			return ""
		}},
		{"date_end_value", v.DateEnd != nil, func() string {
			switch {
			case v.DateEnd == nil:
				return "required"
			case v.Date != nil && v.DateEnd.Before(*v.Date):
				return "before date_value"
			}
			return ""
		}},
		{"person_member_id", v.PersonMemberID != nil, func() string {
			if v.PersonMemberID == nil || *v.PersonMemberID == "" {
				return "required"
			}
			return ""
		}},
	} {
		switch {
		case slices.Contains(allowed, f.name):
			if detail := f.check(); detail != "" {
				broken(f.name, detail)
			}
		case f.set:
			broken(f.name, "not a field of this slot kind")
		}
	}

	if len(fields) > 0 {
		return &CodedFieldsError{Code: CodeSlotValueInvalid, Fields: fields}
	}
	return nil
}
