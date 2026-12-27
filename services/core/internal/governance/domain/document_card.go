package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrDocumentNotFound is returned when the association has no document version with the id.
var ErrDocumentNotFound = errors.New("document not found")

// MaxAmountKopiyky is the largest amount a card may carry.
const MaxAmountKopiyky = 99999999999999

// AmountsState says how far the amounts of a card can be trusted (AC-50).
type AmountsState string

const (
	AmountsNoCard      AmountsState = "no_card" // nobody has saved the card
	AmountsNone        AmountsState = "no_amounts"
	AmountsNeedsReview AmountsState = "needs_review"
	AmountsConfirmed   AmountsState = "confirmed"
)

// AmountName names one of the three amounts of a card.
type AmountName string

const (
	AmountNet   AmountName = "net"
	AmountVAT   AmountName = "vat"
	AmountTotal AmountName = "total"
	AmountAll   AmountName = "all" // every filled amount
)

// Amount is one amount of a card; ConfirmedBy and ConfirmedAt are set together or not at all.
type Amount struct {
	Kopiyky     *int64
	ConfirmedBy *[16]byte // board member
	ConfirmedAt *time.Time
}

// DocumentCard is one revision of the card of a document version. Revision 0 means none is stored.
type DocumentCard struct {
	Revision         int
	Kind             *string
	Number           *string
	Counterparty     *string
	CounterpartyCode *string // ЄДРПОУ
	Subject          *string
	DueText          *string
	Description      *string
	DocumentDate     *time.Time // a calendar date
	Net, VAT, Total  Amount
	State            AmountsState
	ReadingID        *[16]byte // the model's reading the person started from (AC-72)
}

type textField struct {
	pointer string
	value   **string
	max     int
}

// textFields are the free texts of a card with their limits, for a typed card and a model's proposal alike.
func (c *DocumentCard) textFields() []textField {
	return []textField{
		{"/number", &c.Number, 100},
		{"/counterparty", &c.Counterparty, 200},
		{"/subject", &c.Subject, 500},
		{"/due_text", &c.DueText, 200},
		{"/description", &c.Description, 2000},
	}
}

// clean trims the value, nil when nothing is left, and says why it cannot be stored.
func (f textField) clean() string {
	if *f.value == nil {
		return ""
	}
	v := strings.TrimSpace(**f.value)
	if v == "" {
		*f.value = nil
		return ""
	}
	*f.value = &v
	switch {
	case !utf8.ValidString(v):
		return "must be valid UTF-8"
	case strings.ContainsRune(v, 0):
		return "must not contain the NUL character"
	case utf8.RuneCountInString(v) > f.max:
		return fmt.Sprintf("must be at most %d characters", f.max)
	}
	return ""
}

var (
	companyCode = regexp.MustCompile(`^[0-9]{8}$`) // ЄДРПОУ
	taxNumber   = regexp.MustCompile(`^[0-9]{10}$`)
)

// cleanCode trims the ЄДРПОУ and says why it is not one, never repeating it: a ten-digit number is a person's (AC-96).
func cleanCode(code **string) string {
	problem := textField{value: code, max: 10}.clean() // trims; the form is checked below
	switch v := *code; {
	case v == nil, companyCode.MatchString(*v):
		return problem
	case taxNumber.MatchString(*v):
		return "must be exactly 8 digits; a person's tax number (10 digits) is not entered"
	}
	return "must be exactly 8 digits"
}

// Save is the next revision with the fields of in; in's confirmations, revision and state are ignored. An amount
// that is unchanged keeps its confirmation. Broken fields are all named in one *CodedFieldsError without a code.
func (c DocumentCard) Save(in DocumentCard) (DocumentCard, error) {
	var issues []FieldIssue
	for _, f := range in.textFields() {
		if problem := f.clean(); problem != "" {
			issues = append(issues, FieldIssue{f.pointer, problem})
		}
	}
	if problem := cleanCode(&in.CounterpartyCode); problem != "" {
		issues = append(issues, FieldIssue{"/counterparty_code", problem})
	}
	for _, a := range []struct {
		pointer   string
		next      *Amount
		unchanged Amount
	}{
		{"/net_kopiyky", &in.Net, c.Net},
		{"/vat_kopiyky", &in.VAT, c.VAT},
		{"/total_kopiyky", &in.Total, c.Total},
	} {
		v := a.next.Kopiyky
		if v != nil && (*v < 0 || *v > MaxAmountKopiyky) {
			issues = append(issues, FieldIssue{a.pointer, fmt.Sprintf("must be from 0 to %d", int64(MaxAmountKopiyky))})
		}
		if old := a.unchanged; v != nil && old.Kopiyky != nil && *v == *old.Kopiyky {
			*a.next = old
		} else {
			*a.next = Amount{Kopiyky: v}
		}
	}
	if len(issues) > 0 {
		return DocumentCard{}, &CodedFieldsError{Fields: issues}
	}
	in.Revision = c.Revision + 1
	in.State = in.amountsState()
	return in, nil
}

// Confirm is the next revision with the named amount, or with AmountAll every filled one, confirmed. An amount
// already confirmed keeps who and when; with nothing left to confirm changed is false. No filled amount to confirm
// is a *CodedFieldsError at /amount.
func (c DocumentCard) Confirm(name AmountName, by [16]byte, at time.Time) (next DocumentCard, changed bool, err error) {
	next = c
	filled := false
	for _, a := range []struct {
		name   AmountName
		amount *Amount
	}{{AmountNet, &next.Net}, {AmountVAT, &next.VAT}, {AmountTotal, &next.Total}} {
		if (name != a.name && name != AmountAll) || a.amount.Kopiyky == nil {
			continue
		}
		filled = true
		if a.amount.ConfirmedBy == nil {
			a.amount.ConfirmedBy, a.amount.ConfirmedAt = &by, &at
			changed = true
		}
	}
	if !filled {
		return DocumentCard{}, false, &CodedFieldsError{Fields: []FieldIssue{{"/amount", "is empty, there is nothing to confirm"}}}
	}
	if changed {
		next.Revision++
		next.State = next.amountsState()
	}
	return next, changed, nil
}

// NewVersion is the card a new version of the document starts with (AC-47): no amounts, date only if given.
func (c DocumentCard) NewVersion(date *time.Time) DocumentCard {
	return DocumentCard{
		Revision: 1, Kind: c.Kind, Number: c.Number, Counterparty: c.Counterparty,
		CounterpartyCode: c.CounterpartyCode, Subject: c.Subject,
		DueText: c.DueText, Description: c.Description, DocumentDate: date, State: AmountsNoCard,
	}
}

// amountsState is the state of a card a person saved.
func (c DocumentCard) amountsState() AmountsState {
	present, confirmed := 0, 0
	for _, a := range []Amount{c.Net, c.VAT, c.Total} {
		if a.Kopiyky != nil {
			present++
			if a.ConfirmedBy != nil {
				confirmed++
			}
		}
	}
	switch {
	case present == 0:
		return AmountsNone
	case confirmed < present, present == 3 && *c.Net.Kopiyky+*c.VAT.Kopiyky != *c.Total.Kopiyky:
		return AmountsNeedsReview
	}
	return AmountsConfirmed
}
