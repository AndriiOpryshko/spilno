package domain

import (
	"net/mail"
	"strings"
	"unicode"
)

// Requisites are how an association is reached and paid. An empty value is one that is not given.
type Requisites struct {
	Phone    string
	Email    string
	IBAN     string
	BankName string
}

// Normalize trims the values and rewrites the phone as +380XXXXXXXXX and the IBAN without spaces, or reports every
// broken field at once. The details are fixed texts: a value is never part of one.
func (r Requisites) Normalize() (Requisites, error) {
	var issues []FieldIssue
	broken := func(pointer, detail string) { issues = append(issues, FieldIssue{Pointer: pointer, Detail: detail}) }
	r = Requisites{strings.TrimSpace(r.Phone), strings.TrimSpace(r.Email), strings.TrimSpace(r.IBAN), strings.TrimSpace(r.BankName)}
	if r.Phone != "" {
		phone, ok := normalizePhone(r.Phone)
		if !ok {
			broken("/phone", "must be a Ukrainian number: +380 and 9 digits, or 0 and 9 digits")
		}
		r.Phone = phone
	}
	if r.Email != "" {
		if a, err := mail.ParseAddress(r.Email); err != nil || a.Address != r.Email || len(r.Email) > 320 {
			broken("/email", "must be an email address of at most 320 characters")
		}
	}
	if r.IBAN != "" {
		iban, ok := normalizeIBAN(r.IBAN)
		if !ok {
			broken("/iban", "must be a Ukrainian IBAN: UA and 27 digits with a correct check number")
		}
		r.IBAN = iban
	}
	switch {
	// Postgres takes no NUL in a text.
	case strings.ContainsRune(r.BankName, 0):
		broken("/bank_name", "must not contain the NUL character")
	case r.BankName != "" && !runeLenBetween(r.BankName, 1, 200):
		broken("/bank_name", "must be 1 to 200 characters")
	}
	if len(issues) > 0 {
		return Requisites{}, &CodedFieldsError{Code: CodeApplicationInvalid, Fields: issues}
	}
	return r, nil
}

func normalizePhone(s string) (string, bool) {
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' || r == '(' || r == ')' {
			return -1
		}
		return r
	}, s)
	digits := strings.TrimPrefix(s, "+")
	switch {
	case len(digits) == 12 && strings.HasPrefix(digits, "380") && allDigits(digits):
		return "+" + digits, true
	case len(s) == 10 && s[0] == '0' && allDigits(s):
		return "+38" + s, true
	}
	return "", false
}

// normalizeIBAN checks a Ukrainian IBAN by ISO 13616: the first four characters moved to the end, U and A read as
// 30 and 10, leave the remainder 1 when divided by 97.
func normalizeIBAN(s string) (string, bool) {
	s = strings.ToUpper(strings.Join(strings.Fields(s), ""))
	if len(s) != 29 || !strings.HasPrefix(s, "UA") || !allDigits(s[2:]) {
		return "", false
	}
	rem := 0
	for _, c := range s[4:] + "3010" + s[2:4] {
		rem = (rem*10 + int(c-'0')) % 97
	}
	return s, rem == 1
}

func allDigits(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' }) < 0
}
