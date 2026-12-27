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
	FieldCompanyManagesFund    = "company_manages_fund"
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
	// HasManagingCompany and CompanyManagesFund say which of the company's values may be given.
	HasManagingCompany bool
	CompanyManagesFund bool
	Name               string
	IBAN               string
	BankName           string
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
	f.refuseRuledOut(v)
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
	if f.HasManagingCompany && f.ManagingCompanyName == "" {
		v.Add(FieldManagingCompanyName, "is required with a managing company")
	}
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
	return f, v
}

// refuseRuledOut reports every value the flags rule out and drops it, so it gets no second error and a document
// that must not be there is not looked up.
func (f *Fund) refuseRuledOut(v *ValidationError) {
	text := func(s *string, field, detail string) {
		if !isBlank(strings.TrimSpace(*s)) {
			v.Add(field, detail)
		}
		*s = ""
	}
	if !f.HasManagingCompany {
		const detail = "must be empty without a managing company"
		if f.CompanyManagesFund {
			v.Add(FieldCompanyManagesFund, "must be false without a managing company")
			f.CompanyManagesFund = false
		}
		text(&f.ManagingCompanyName, FieldManagingCompanyName, detail)
		text(&f.ManagingCompanyEDRPOU, FieldManagingCompanyEDRPOU, detail)
		refuse(v, &f.ContractDocumentID, FieldContractDocument, detail)
	}
	if !f.CompanyManagesFund {
		const detail = "must be empty unless the managing company manages the fund"
		refuse(v, &f.AgreementDocumentID, FieldAgreementDocument, detail)
		refuse(v, &f.AgreementSignedOn, FieldAgreementSignedOn, detail)
		refuse(v, &f.ServiceFeeKopiyky, FieldServiceFee, detail)
	}
}

func refuse[T any](v *ValidationError, p **T, field, detail string) {
	if *p != nil {
		v.Add(field, detail)
		*p = nil
	}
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
