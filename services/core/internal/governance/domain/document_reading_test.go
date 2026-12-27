package domain

import (
	"strings"
	"testing"
)

// AC-73: a printed sum is read exactly or not at all.
func TestParsePrintedAmount(t *testing.T) {
	for in, want := range map[string]int64{
		"51 300,00": 5130000, "51300.00": 5130000, "51,300.00": 5130000, "51.300,00": 5130000,
		"51\u00a0300,00": 5130000, "51\u202f300,00": 5130000, "51\u2009300,00": 5130000, "51'300.00": 5130000, "51’300": 5130000,
		"51300": 5130000, "51300,5": 5130050, " 0 ": 0, "1 234 567,89": 123456789, "1,234,567.8": 123456780,
		"999999999999,99": MaxAmountKopiyky,
	} {
		if got, ok := ParsePrintedAmount(in); !ok || got != want {
			t.Errorf("ParsePrintedAmount(%q) = %d %v, want %d", in, got, ok, want)
		}
	}
	for _, in := range []string{
		"", "  ", "1.234", "1,234", "1.234.567", "1,234,567", "5 13 00", "1234 567", "51,30.00", "51300 грн", "5l300", "-1", "+1",
		"1,234.567", "51300.000", "51300.", ",50", "1000000000000", "999999999999999999999999",
		"92233720368547758,08", "١٢",
	} {
		if got, ok := ParsePrintedAmount(in); ok {
			t.Errorf("ParsePrintedAmount(%q) = %d, want refused", in, got)
		}
	}
}

// AC-73, AC-77: the amounts are one group, a value that would be refused from a person is dropped, nothing computed.
func TestProposal(t *testing.T) {
	full := PrintedDocument{
		Kind: "estimate", Number: " 14 ", DocumentDate: "2026-12-01", Counterparty: "ТОВ", Subject: "Насос", DueText: "10 днів",
		Net: "100,00", VAT: "7,00", Total: "999,00", Currency: "UAH",
	}
	r := full.Proposal()
	if r.Empty() || *r.Kind != "estimate" || *r.Number != "14" || r.DocumentDate.Format("2006-01-02") != "2026-12-01" ||
		*r.NetKopiyky != 10000 || *r.VATKopiyky != 700 || *r.TotalKopiyky != 99900 || r.AmountsIssue != nil {
		t.Errorf("proposal = %+v, want the values as printed", r)
	}

	bad := full
	bad.Kind, bad.DocumentDate, bad.Number = "permit", "01.12.2026", strings.Repeat("1", 101)
	bad.Counterparty, bad.Subject, bad.DueText = "a\x00b", "\xff", "   "
	r = bad.Proposal()
	if r.Kind != nil || r.DocumentDate != nil || r.Number != nil || r.Counterparty != nil || r.Subject != nil || r.DueText != nil {
		t.Errorf("proposal = %+v, want the broken values dropped", r)
	}

	for name, tc := range map[string]struct {
		change func(*PrintedDocument)
		want   string
	}{
		"several totals":        {func(p *PrintedDocument) { p.AmountsIssue = IssueSeveralTotals }, IssueSeveralTotals},
		"the model's own doubt": {func(p *PrintedDocument) { p.AmountsIssue = IssueUnreadable }, IssueUnreadable},
		"an unknown word":       {func(p *PrintedDocument) { p.AmountsIssue = "blurry" }, IssueUnreadable},
		"another currency":      {func(p *PrintedDocument) { p.Currency = "EUR" }, IssueOtherCurrency},
		"one unreadable sum":    {func(p *PrintedDocument) { p.VAT = "1.234" }, IssueUnreadable},
	} {
		p := full
		tc.change(&p)
		r := p.Proposal()
		if r.NetKopiyky != nil || r.VATKopiyky != nil || r.TotalKopiyky != nil || r.AmountsIssue == nil || *r.AmountsIssue != tc.want {
			t.Errorf("%s: proposal = %+v, want no amounts and %s", name, r, tc.want)
		}
	}

	for name, tc := range map[string]struct {
		p     PrintedDocument
		empty bool
	}{
		"nothing":          {PrintedDocument{}, true},
		"other alone":      {PrintedDocument{Kind: "other"}, true},
		"unreadable alone": {PrintedDocument{Kind: "other", AmountsIssue: IssueUnreadable}, true},
		"several totals":   {PrintedDocument{AmountsIssue: IssueSeveralTotals}, false},
		"other currency":   {PrintedDocument{Currency: "USD"}, false},
		"a kind":           {PrintedDocument{Kind: "act"}, false},
		"a zero sum":       {PrintedDocument{Total: "0"}, false},
	} {
		if got := tc.p.Proposal().Empty(); got != tc.empty {
			t.Errorf("%s: Empty() = %v, want %v", name, got, tc.empty)
		}
	}
}

// AC-72: the reading stays with a save and a confirmation and is not carried to a new version.
func TestDocumentCardKeepsItsReading(t *testing.T) {
	id := [16]byte{7}
	in := amounts(nil, nil, kop(1))
	in.ReadingID = &id
	card, err := DocumentCard{}.Save(in)
	if err != nil {
		t.Fatal(err)
	}
	confirmed, _, err := card.Confirm(AmountTotal, cardMember, cardTime)
	if err != nil || confirmed.ReadingID == nil || *confirmed.ReadingID != id {
		t.Errorf("confirmed reading = %v (%v), want kept", confirmed.ReadingID, err)
	}
	if next := confirmed.NewVersion(nil); next.ReadingID != nil {
		t.Errorf("new version reading = %v, want none", next.ReadingID)
	}
}

// AC-96: a model's value of another form is dropped, a person's tax number among them.
func TestProposalCounterpartyCode(t *testing.T) {
	if got := (PrintedDocument{CounterpartyCode: " 12345678 "}).Proposal(); got.CounterpartyCode == nil || *got.CounterpartyCode != "12345678" || got.Empty() {
		t.Errorf("got %v", got.CounterpartyCode)
	}
	for _, v := range []string{"1234567890", "1234567", "ЄДРПОУ 12345678", ""} {
		if got := (PrintedDocument{CounterpartyCode: v}).Proposal(); got.CounterpartyCode != nil {
			t.Errorf("%q kept", v)
		}
	}
}
