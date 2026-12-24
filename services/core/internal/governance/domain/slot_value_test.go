package domain

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCheckSlotValue(t *testing.T) {
	amount, zero, negative := int64(150_000), int64(0), int64(-1)
	uah, gbp := "UAH", "GBP"
	text, blank, empty := "Ремонтний фонд", "  \t ", ""
	longest, tooLong := strings.Repeat("ї", 500), strings.Repeat("ї", 501)
	id := "0192f6a0-0000-7000-8000-000000000d01"
	d1 := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	d2 := d1.AddDate(0, 1, 0)

	tests := []struct {
		name string
		kind SlotKind
		in   SlotValueInput
		want []string // broken pointers, nil when the value is accepted
	}{
		{"amount", SlotKindAmount, SlotValueInput{AmountKopiyky: &amount, Currency: &uah, SourceDocumentID: &id}, nil},
		{"amount empty", SlotKindAmount, SlotValueInput{}, []string{"/value/amount_kopiyky", "/value/currency"}},
		{"amount zero", SlotKindAmount, SlotValueInput{AmountKopiyky: &zero, Currency: &uah}, []string{"/value/amount_kopiyky"}},
		{"amount negative, unknown currency", SlotKindAmount, SlotValueInput{AmountKopiyky: &negative, Currency: &gbp}, []string{"/value/amount_kopiyky", "/value/currency"}},
		{"amount with foreign fields", SlotKindAmount, SlotValueInput{AmountKopiyky: &amount, Currency: &uah, Text: &text, Date: &d1, DateEnd: &d2, PersonMemberID: &id},
			[]string{"/value/text_value", "/value/date_value", "/value/date_end_value", "/value/person_member_id"}},

		{"counterparty", SlotKindCounterparty, SlotValueInput{Text: &text}, nil},
		{"funding source", SlotKindFundingSource, SlotValueInput{Text: &text, SourceDocumentID: &id}, nil},
		{"document ref", SlotKindDocumentRef, SlotValueInput{Text: &text}, nil},
		{"votes", SlotKindVotes, SlotValueInput{Text: &text}, nil},
		{"non participation", SlotKindNonParticipation, SlotValueInput{Text: &text}, nil},
		{"text of 500 characters", SlotKindCounterparty, SlotValueInput{Text: &longest}, nil},
		{"text of 501 characters", SlotKindCounterparty, SlotValueInput{Text: &tooLong}, []string{"/value/text_value"}},
		{"text missing", SlotKindCounterparty, SlotValueInput{}, []string{"/value/text_value"}},
		{"text empty", SlotKindVotes, SlotValueInput{Text: &empty}, []string{"/value/text_value"}},
		{"text of spaces", SlotKindDocumentRef, SlotValueInput{Text: &blank}, []string{"/value/text_value"}},
		{"text with amount", SlotKindFundingSource, SlotValueInput{Text: &text, AmountKopiyky: &amount, Currency: &uah},
			[]string{"/value/amount_kopiyky", "/value/currency"}},

		{"date", SlotKindDate, SlotValueInput{Date: &d1, SourceDocumentID: &id}, nil},
		{"date missing", SlotKindDate, SlotValueInput{}, []string{"/value/date_value"}},
		{"date with end", SlotKindDate, SlotValueInput{Date: &d1, DateEnd: &d2}, []string{"/value/date_end_value"}},

		{"term", SlotKindTerm, SlotValueInput{Date: &d1, DateEnd: &d2}, nil},
		{"term of one day", SlotKindTerm, SlotValueInput{Date: &d1, DateEnd: &d1}, nil},
		{"term empty", SlotKindTerm, SlotValueInput{}, []string{"/value/date_value", "/value/date_end_value"}},
		{"term ends before it starts", SlotKindTerm, SlotValueInput{Date: &d2, DateEnd: &d1}, []string{"/value/date_end_value"}},

		{"person", SlotKindPerson, SlotValueInput{PersonMemberID: &id, SourceDocumentID: &id}, nil},
		{"person missing, text set", SlotKindPerson, SlotValueInput{Text: &text}, []string{"/value/text_value", "/value/person_member_id"}},

		{"unknown kind", SlotKind("colour"), SlotValueInput{Text: &text}, []string{"/kind"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckSlotValue(tt.kind, tt.in)
			if tt.want == nil {
				if err != nil {
					t.Fatalf("CheckSlotValue = %v, want nil", err)
				}
				return
			}
			got := codedPointers(t, err, CodeSlotValueInvalid)
			if !slices.Equal(got, tt.want) {
				t.Errorf("pointers = %v, want %v", got, tt.want)
			}
			var ce *CodedFieldsError
			errors.As(err, &ce)
			for _, f := range ce.Fields {
				if f.Detail == "" {
					t.Errorf("%s has no detail", f.Pointer)
				}
			}
		})
	}
}

func TestErrorRegistry_SlotValueInvalid(t *testing.T) {
	if CodeSlotValueInvalid != "governance.slot_value_invalid" {
		t.Fatalf("CodeSlotValueInvalid = %q", CodeSlotValueInvalid)
	}
	if !slices.Contains(ErrorRegistry, ErrorDef{CodeSlotValueInvalid, http.StatusUnprocessableEntity}) {
		t.Errorf("registry lacks %s with 422", CodeSlotValueInvalid)
	}
}
