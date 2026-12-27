package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// Synthetic: zeros as the account, with the check number computed for them.
const testIBAN = "UA983000000000000000000000001"

func TestRequisitesNormalize(t *testing.T) {
	for in, want := range map[string]string{
		"+380000000001": "+380000000001", "380000000001": "+380000000001", "0000000001": "+380000000001",
		" +38 (000) 000-00-01 ": "+380000000001", "": "",
	} {
		if got, err := (Requisites{Phone: in}).Normalize(); err != nil || got.Phone != want {
			t.Errorf("phone %q = %q, %v; want %q", in, got.Phone, err, want)
		}
	}
	got, err := Requisites{Email: " osbb@example.test ", IBAN: "ua98 3000 0000 0000 0000 0000 0000 1", BankName: "  "}.Normalize()
	if err != nil || got != (Requisites{Email: "osbb@example.test", IBAN: testIBAN}) {
		t.Errorf("normalized = %+v, %v", got, err)
	}

	for pointer, values := range map[string][]string{
		"/phone": {"+48000000000", "000000001", "+3800000000012", "0o00000001", "++380000000001", "+0000000001"},
		"/email": {"osbb", "OSBB <osbb@example.test>", "a@example.test, b@example.test", strings.Repeat("a", 310) + "@example.test"},
		// one digit changed, another country, too short, too long, a letter in the account
		"/iban": {"UA983000000000000000000000002", "PL983000000000000000000000001", testIBAN[:28], testIBAN + "0",
			"UA98300000000000000000000000A"},
		"/bank_name": {strings.Repeat("б", 201), "Test\x00Bank", "\x00"},
	} {
		for _, v := range values {
			r := map[string]Requisites{"/phone": {Phone: v}, "/email": {Email: v}, "/iban": {IBAN: v}, "/bank_name": {BankName: v}}[pointer]
			_, err := r.Normalize()
			var fe *CodedFieldsError
			if !errors.As(err, &fe) || !slices.Equal(fe.Pointers(), []string{pointer}) {
				t.Errorf("%s %q: err = %v, want that field", pointer, v, err)
				continue
			}
			if strings.Contains(fe.Fields[0].Detail+fe.Error(), v) {
				t.Errorf("%s: the error holds the value %q", pointer, v)
			}
		}
	}

	_, err = Requisites{Phone: "1", Email: "2", IBAN: "3", BankName: strings.Repeat("x", 201)}.Normalize()
	var fe *CodedFieldsError
	if !errors.As(err, &fe) || !slices.Equal(fe.Pointers(), []string{"/phone", "/email", "/iban", "/bank_name"}) {
		t.Errorf("all broken = %v", err)
	}
}
