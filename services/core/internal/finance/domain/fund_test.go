package domain

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// Synthetic: zeros as the account, with the check number computed for them.
const testIBAN = "UA983000000000000000000000001"

func fieldsOf(v *ValidationError) (out []string) {
	for _, f := range v.Fields {
		out = append(out, f.Field)
	}
	return out
}

func TestFundNormalize(t *testing.T) {
	fee, zero := int64(50000), int64(0)
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	f, v := Fund{Name: "  Test fund ", BankName: "\t", IBAN: "ua98 3000 0000 0000 0000 0000 0000 1", ManagingCompanyEDRPOU: " 12345678 "}.Normalize()
	if len(v.Fields) != 0 || f.Name != "Test fund" || f.BankName != "" || f.IBAN != testIBAN || f.ManagingCompanyEDRPOU != "12345678" {
		t.Errorf("normalized = %+v, %v", f, v.Fields)
	}

	for _, iban := range []string{"UA983000000000000000000000002", "PL983000000000000000000000001", testIBAN[:28], testIBAN + "0"} {
		_, v := Fund{IBAN: iban}.Normalize()
		if !slices.Equal(fieldsOf(v), []string{FieldIBAN}) || strings.Contains(v.Error(), iban) {
			t.Errorf("iban %q: %v", iban, v.Fields)
		}
	}
	for _, edrpou := range []string{"1234567", "123456789", "1234567a"} {
		_, v := Fund{ManagingCompanyEDRPOU: edrpou}.Normalize()
		if !slices.Equal(fieldsOf(v), []string{FieldManagingCompanyEDRPOU}) || strings.Contains(v.Error(), edrpou) {
			t.Errorf("edrpou %q: %v", edrpou, v.Fields)
		}
	}
	long := strings.Repeat("я", 201)
	_, v = Fund{Name: long, BankName: long, ManagingCompanyName: long, ContributionKopiyky: &zero, ServiceFeeKopiyky: &zero}.Normalize()
	want := []string{FieldName, FieldBankName, FieldManagingCompanyName, FieldContribution, FieldServiceFee, FieldAgreementSignedOn}
	if !slices.Equal(fieldsOf(v), want) || strings.Contains(v.Error(), long) {
		t.Errorf("fields = %v, want %v", fieldsOf(v), want)
	}
	tooMuch, most := int64(100000000000000), int64(99999999999999)
	for name, c := range map[string]struct {
		f    Fund
		want []string
	}{
		"fee alone":  {Fund{ServiceFeeKopiyky: &fee}, []string{FieldAgreementSignedOn, FieldManagingCompanyName}},
		"date alone": {Fund{AgreementSignedOn: &day}, []string{FieldServiceFee, FieldManagingCompanyName}},
		"both":       {Fund{ServiceFeeKopiyky: &fee, AgreementSignedOn: &day, ManagingCompanyName: "Test company"}, nil},
		"neither":    {Fund{}, nil},
		"at most":    {Fund{ContributionKopiyky: &most}, nil},
		"too much": {Fund{ContributionKopiyky: &tooMuch, ServiceFeeKopiyky: &tooMuch, AgreementSignedOn: &day, ManagingCompanyName: "Test company"},
			[]string{FieldContribution, FieldServiceFee}},
		"NUL": {Fund{Name: "a\x00", BankName: "\x00", ManagingCompanyName: "a\x00b"},
			[]string{FieldName, FieldBankName, FieldManagingCompanyName}},
	} {
		if _, v := c.f.Normalize(); !slices.Equal(fieldsOf(v), c.want) {
			t.Errorf("%s: fields = %v, want %v", name, fieldsOf(v), c.want)
		}
	}
}
