package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Field names of a Fund reported in a ValidationError.
const (
	FieldName                  = "name"
	FieldIBAN                  = "iban"
	FieldBankName              = "bank_name"
	FieldContribution          = "contribution_kopiyky"
	FieldServiceFee            = "service_fee_kopiyky"
	FieldAgreementSignedOn     = "agreement_signed_on"
	FieldManagingCompanyName   = "managing_company_name"
	FieldManagingCompanyEDRPOU = "managing_company_edrpou"
	FieldContractDocument      = "contract_document_id"
	FieldAgreementDocument     = "agreement_document_id"
	FieldAmountPeriod          = "amount_period"
)

// maxAmountKopiyky is the bound the sums of the documents have.
const maxAmountKopiyky int64 = 99999999999999

// Fund is an association's fund, the company that manages the building and the agreement with it. An empty or nil
// value is one that is not given.
type Fund struct {
	Name     string
	IBAN     string
	BankName string
	// ContributionKopiyky is per square metre a month.
	ContributionKopiyky *int64
	// ServiceFeeKopiyky is a month. With AgreementSignedOn it is a contract, not a part of the fund's own record.
	ServiceFeeKopiyky     *int64
	AgreementSignedOn     *time.Time
	ManagingCompanyName   string
	ManagingCompanyEDRPOU string
	ContractDocumentID    *uuid.UUID
	AgreementDocumentID   *uuid.UUID
	// ContractID is that contract; the store sets it.
	ContractID *uuid.UUID
}

// Normalize trims the texts, blank ones to empty, and rewrites the IBAN without spaces, and reports every broken
// field at once. The details are fixed texts: a value is never part of one.
func (f Fund) Normalize() (Fund, *ValidationError) {
	v := &ValidationError{}
	text := func(s *string, field string) {
		*s = strings.TrimSpace(*s)
		// Postgres takes no NUL in a text.
		if strings.ContainsRune(*s, 0) {
			v.Add(field, "must not contain the NUL character")
			return
		}
		if isBlank(*s) {
			*s = ""
		}
		if utf8.RuneCountInString(*s) > MaxCounterpartyLen {
			v.Add(field, fmt.Sprintf("must be 1 to %d characters", MaxCounterpartyLen))
		}
	}
	text(&f.Name, FieldName)
	text(&f.BankName, FieldBankName)
	text(&f.ManagingCompanyName, FieldManagingCompanyName)
	if f.IBAN = strings.TrimSpace(f.IBAN); f.IBAN != "" {
		iban, ok := normalizeIBAN(f.IBAN)
		if !ok {
			v.Add(FieldIBAN, "must be a Ukrainian IBAN: UA and 27 digits with a correct check number")
		}
		f.IBAN = iban
	}
	if f.ManagingCompanyEDRPOU = strings.TrimSpace(f.ManagingCompanyEDRPOU); f.ManagingCompanyEDRPOU != "" &&
		(len(f.ManagingCompanyEDRPOU) != 8 || !digitsOnly(f.ManagingCompanyEDRPOU)) {
		v.Add(FieldManagingCompanyEDRPOU, "must be 8 digits")
	}
	amount := func(a *int64, field string) {
		switch {
		case a == nil:
		case *a <= 0:
			v.Add(field, "must be greater than 0")
		case *a > maxAmountKopiyky:
			v.Add(field, fmt.Sprintf("must be at most %d", maxAmountKopiyky))
		}
	}
	amount(f.ContributionKopiyky, FieldContribution)
	amount(f.ServiceFeeKopiyky, FieldServiceFee)
	switch {
	case f.ServiceFeeKopiyky == nil && f.AgreementSignedOn == nil:
		return f, v
	case f.ServiceFeeKopiyky == nil:
		v.Add(FieldServiceFee, "is required with agreement_signed_on")
	case f.AgreementSignedOn == nil:
		v.Add(FieldAgreementSignedOn, "is required with service_fee_kopiyky")
	}
	if f.ManagingCompanyName == "" {
		v.Add(FieldManagingCompanyName, "is required with the service fee")
	}
	return f, v
}

// ServiceContract is what the fee, its date and the company amount to; only for a normalized fund with a fee.
func (f Fund) ServiceContract() ContractTerms {
	return ContractTerms{
		Counterparty: f.ManagingCompanyName,
		AmountCents:  *f.ServiceFeeKopiyky,
		Currency:     CurrencyUAH,
		SignedAt:     *f.AgreementSignedOn,
		AmountPeriod: AmountMonth,
	}
}

// normalizeIBAN is identity's rule (contexts share no domain code): ISO 13616, where U and A read as 30 and 10.
func normalizeIBAN(s string) (string, bool) {
	s = strings.ToUpper(strings.Join(strings.Fields(s), ""))
	if len(s) != 29 || !strings.HasPrefix(s, "UA") || !digitsOnly(s[2:]) {
		return "", false
	}
	rem := 0
	for _, c := range s[4:] + "3010" + s[2:4] {
		rem = (rem*10 + int(c-'0')) % 97
	}
	return s, rem == 1
}
