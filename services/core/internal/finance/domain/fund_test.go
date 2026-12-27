package domain

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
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

	f, v := Fund{Name: "  Test fund ", BankName: "\t", IBAN: "ua98 3000 0000 0000 0000 0000 0000 1", HasManagingCompany: true,
		ManagingCompanyName: "Test company", ManagingCompanyEDRPOU: " 12345678 "}.Normalize()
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
		_, v := Fund{HasManagingCompany: true, ManagingCompanyName: "Test company", ManagingCompanyEDRPOU: edrpou}.Normalize()
		if !slices.Equal(fieldsOf(v), []string{FieldManagingCompanyEDRPOU}) || strings.Contains(v.Error(), edrpou) {
			t.Errorf("edrpou %q: %v", edrpou, v.Fields)
		}
	}
	long := strings.Repeat("я", 201)
	_, v = Fund{HasManagingCompany: true, CompanyManagesFund: true, Name: long, BankName: long, ManagingCompanyName: long, ContributionKopiyky: &zero, ServiceFeeKopiyky: &zero}.Normalize()
	want := []string{FieldName, FieldBankName, FieldManagingCompanyName, FieldContribution, FieldServiceFee, FieldAgreementSignedOn}
	if !slices.Equal(fieldsOf(v), want) || strings.Contains(v.Error(), long) {
		t.Errorf("fields = %v, want %v", fieldsOf(v), want)
	}
	tooMuch, most := int64(100000000000000), int64(99999999999999)
	for name, c := range map[string]struct {
		f    Fund
		want []string
	}{
		"fee alone":  {Fund{HasManagingCompany: true, CompanyManagesFund: true, ServiceFeeKopiyky: &fee}, []string{FieldManagingCompanyName, FieldAgreementSignedOn}},
		"date alone": {Fund{HasManagingCompany: true, CompanyManagesFund: true, AgreementSignedOn: &day}, []string{FieldManagingCompanyName, FieldServiceFee}},
		"both":       {Fund{HasManagingCompany: true, CompanyManagesFund: true, ServiceFeeKopiyky: &fee, AgreementSignedOn: &day, ManagingCompanyName: "Test company"}, nil},
		"neither":    {Fund{}, nil},
		"at most":    {Fund{ContributionKopiyky: &most}, nil},
		"too much": {Fund{HasManagingCompany: true, CompanyManagesFund: true, ContributionKopiyky: &tooMuch, ServiceFeeKopiyky: &tooMuch, AgreementSignedOn: &day, ManagingCompanyName: "Test company"},
			[]string{FieldContribution, FieldServiceFee}},
		"NUL": {Fund{HasManagingCompany: true, Name: "a\x00", BankName: "\x00", ManagingCompanyName: "a\x00b"},
			[]string{FieldName, FieldBankName, FieldManagingCompanyName}},
	} {
		if _, v := c.f.Normalize(); !slices.Equal(fieldsOf(v), c.want) {
			t.Errorf("%s: fields = %v, want %v", name, fieldsOf(v), c.want)
		}
	}
}

func TestFundNormalizeByFlags(t *testing.T) {
	fee := int64(50000)
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	document := uuid.New()
	// Every value of the company, the broken ones included: a ruled out field gets no second error.
	filled := func(company, manages bool) Fund {
		return Fund{HasManagingCompany: company, CompanyManagesFund: manages, ManagingCompanyName: strings.Repeat("x", 201),
			ManagingCompanyEDRPOU: "1", ContractDocumentID: &document, AgreementDocumentID: &document,
			AgreementSignedOn: &day, ServiceFeeKopiyky: new(int64)}
	}
	agreement := []string{FieldAgreementDocument, FieldAgreementSignedOn, FieldServiceFee}
	company := []string{FieldManagingCompanyName, FieldManagingCompanyEDRPOU, FieldContractDocument}
	for name, c := range map[string]struct {
		f    Fund
		want []string
	}{
		"no company, all filled":      {filled(false, false), slices.Concat(company, agreement)},
		"managed without a company":   {filled(false, true), slices.Concat([]string{FieldCompanyManagesFund}, company, agreement)},
		"company not managing":        {filled(true, false), slices.Concat(agreement, []string{FieldManagingCompanyName, FieldManagingCompanyEDRPOU})},
		"company managing, as broken": {filled(true, true), []string{FieldManagingCompanyName, FieldManagingCompanyEDRPOU, FieldServiceFee}},
		"company without a name":      {Fund{HasManagingCompany: true}, []string{FieldManagingCompanyName}},
		"managing without the fee":    {Fund{HasManagingCompany: true, CompanyManagesFund: true, ManagingCompanyName: "Test company"}, nil},
		"the fund's own, no company": {Fund{Name: "Test fund", IBAN: testIBAN, BankName: "Test Bank", ContributionKopiyky: &fee,
			ManagingCompanyName: " \t", ManagingCompanyEDRPOU: " "}, nil},
		"the fund's own, not managed": {Fund{HasManagingCompany: true, ManagingCompanyName: "Test company", ContractDocumentID: &document,
			Name: "Test fund", IBAN: testIBAN, ContributionKopiyky: &fee}, nil},
	} {
		if _, v := c.f.Normalize(); !slices.Equal(fieldsOf(v), c.want) {
			t.Errorf("%s: fields = %v, want %v", name, fieldsOf(v), c.want)
		}
	}
}
