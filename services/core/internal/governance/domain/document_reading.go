package domain

import (
	"cmp"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// PrintedDocument is the raw answer of a model: every value as printed, "" when the document lacks it.
type PrintedDocument struct {
	Kind, Number, DocumentDate /* YYYY-MM-DD */, Counterparty, CounterpartyCode, Subject, DueText string
	Net, VAT, Total                                                                               string // digits as printed
	Currency                                                                                      string // ISO code, "" when none is printed
	AmountsIssue                                                                                  string // the model's own doubt: "", several_totals, other_currency, unreadable
}

// MaxDocumentsInFile is the most documents one file is split into (ADR-0022).
const MaxDocumentsInFile = 20

// FoundDocument is one document a model found in a file, with the pages it takes from 1; 0 when it gave none.
type FoundDocument struct {
	FirstPage, LastPage int
	Printed             PrintedDocument
}

// ReadingPart is one of the documents of a file that holds several.
type ReadingPart struct {
	FirstPage, LastPage int
	ReadingProposal
}

// PartsOf checks each found document as a hand-typed card would. One nothing was read of is dropped, unless two or
// more others were read: then it stays with its pages and no values, so that a split does not put them into a
// neighbour (AC-78).
func PartsOf(found []FoundDocument) []ReadingPart {
	var parts []ReadingPart
	read := 0
	for _, f := range found {
		part := ReadingPart{FirstPage: f.FirstPage, LastPage: f.LastPage}
		if proposal := f.Printed.Proposal(); !proposal.Empty() {
			part.ReadingProposal = proposal
			read++
		}
		parts = append(parts, part)
	}
	if read < 2 {
		if parts = slices.DeleteFunc(parts, func(p ReadingPart) bool { return p.Empty() }); len(parts) == 0 {
			return nil
		}
	}
	return parts
}

// PlaceParts makes the pages of each part possible and puts the parts in page order; pageCount is 0 when it is not
// known. An impossible range becomes the whole file, for a person to correct. Overlaps and gaps stay.
func PlaceParts(parts []ReadingPart, pageCount int) {
	for i := range parts {
		p := &parts[i]
		switch {
		case pageCount == 0:
			p.FirstPage = min(max(p.FirstPage, 1), math.MaxInt32)
			p.LastPage = min(max(p.LastPage, p.FirstPage), math.MaxInt32)
		case p.FirstPage < 1 || p.LastPage > pageCount || p.FirstPage > p.LastPage:
			p.FirstPage, p.LastPage = 1, pageCount
		}
	}
	slices.SortStableFunc(parts, func(a, b ReadingPart) int {
		return cmp.Or(cmp.Compare(a.FirstPage, b.FirstPage), cmp.Compare(a.LastPage, b.LastPage))
	})
}

// PageRange is the pages first..last of a file, from 1, both included.
type PageRange struct{ First, Last int }

// CheckPageRanges reports ranges that do not split a file of pageCount pages: a range outside the file is named at its
// index, and every page belongs to at least one range. Two ranges may share a page.
func CheckPageRanges(ranges []PageRange, pageCount int) error {
	var issues []FieldIssue
	for i, r := range ranges {
		if r.First < 1 || r.Last < r.First || r.Last > pageCount {
			issues = append(issues, FieldIssue{fmt.Sprintf("/parts/%d", i), "is not a range of pages of this file"})
		}
	}
	if len(issues) == 0 {
		covered := 0 // every page up to here is in a range
		for _, r := range slices.SortedFunc(slices.Values(ranges), func(a, b PageRange) int { return cmp.Compare(a.First, b.First) }) {
			if r.First > covered+1 {
				break
			}
			covered = max(covered, r.Last)
		}
		if covered < pageCount {
			issues = []FieldIssue{{"/parts", "leave a page of the file in no document"}}
		}
	}
	if issues != nil {
		return &CodedFieldsError{Fields: issues}
	}
	return nil
}

// ProposedFor is, per range, the values of the proposed part with the same pages, nil for a range a person moved or
// a part nothing was read of.
// Identical ranges take identical parts in order.
func ProposedFor(ranges []PageRange, parts []ReadingPart) []*ReadingProposal {
	out := make([]*ReadingProposal, len(ranges))
	taken := make([]bool, len(parts))
	for i, r := range ranges {
		for n, p := range parts {
			if !taken[n] && p.FirstPage == r.First && p.LastPage == r.Last {
				taken[n] = true
				if !p.Empty() {
					out[i] = &parts[n].ReadingProposal
				}
				break
			}
		}
	}
	return out
}

// Why the amounts of a document that has some are not proposed (AC-73).
const (
	IssueSeveralTotals = "several_totals"
	IssueOtherCurrency = "other_currency"
	IssueUnreadable    = "unreadable"
)

// ReadingProposal is what of a model's answer passed the checks; nil means not proposed.
type ReadingProposal struct {
	Kind, Number, Counterparty, Subject, DueText *string
	CounterpartyCode                             *string
	DocumentDate                                 *time.Time // a calendar date
	NetKopiyky, VATKopiyky, TotalKopiyky         *int64
	AmountsIssue                                 *string
}

// Proposal checks every value as a hand-typed card would: one that fails is dropped, never cut. The amounts are
// one group, and nothing is computed or corrected.
func (p PrintedDocument) Proposal() ReadingProposal {
	printed := func(v string) *string { return &v }
	card := DocumentCard{
		Number: printed(p.Number), Counterparty: printed(p.Counterparty), Subject: printed(p.Subject), DueText: printed(p.DueText),
	}
	for _, f := range card.textFields() {
		if f.clean() != "" {
			*f.value = nil
		}
	}
	out := ReadingProposal{Number: card.Number, Counterparty: card.Counterparty, Subject: card.Subject, DueText: card.DueText}
	if code := strings.TrimSpace(p.CounterpartyCode); companyCode.MatchString(code) {
		out.CounterpartyCode = &code // any other form, a person's ten digits among them, is dropped (AC-96)
	}
	switch p.Kind {
	case "estimate", "invoice", "contract", "act", "other":
		out.Kind = &p.Kind
	}
	if d, err := time.Parse(time.DateOnly, strings.TrimSpace(p.DocumentDate)); err == nil && d.Year() > 0 {
		out.DocumentDate = &d
	}

	issue := p.AmountsIssue
	switch issue {
	case "", IssueSeveralTotals, IssueOtherCurrency, IssueUnreadable:
	default:
		issue = IssueUnreadable
	}
	if currency := strings.TrimSpace(p.Currency); issue == "" && currency != "" && !strings.EqualFold(currency, "UAH") {
		issue = IssueOtherCurrency
	}
	var amounts [3]*int64
	for i, v := range []string{p.Net, p.VAT, p.Total} {
		if issue != "" || strings.TrimSpace(v) == "" {
			continue
		}
		if kopiyky, ok := ParsePrintedAmount(v); ok {
			amounts[i] = &kopiyky
		} else {
			issue = IssueUnreadable
		}
	}
	if issue != "" {
		out.AmountsIssue = &issue
		return out
	}
	out.NetKopiyky, out.VATKopiyky, out.TotalKopiyky = amounts[0], amounts[1], amounts[2]
	return out
}

// Empty reports that nothing was read: «other» or unreadable sums alone say nothing about the document.
func (r ReadingProposal) Empty() bool {
	return (r.Kind == nil || *r.Kind == "other") &&
		r.Number == nil && r.Counterparty == nil && r.CounterpartyCode == nil && r.Subject == nil && r.DueText == nil && r.DocumentDate == nil &&
		r.NetKopiyky == nil && r.VATKopiyky == nil && r.TotalKopiyky == nil &&
		(r.AmountsIssue == nil || *r.AmountsIssue == IssueUnreadable)
}

// The accepted ways to print a sum: digits, grouped by spaces or apostrophes or not at all, with up to two
// decimals; or grouped by commas before a decimal point, or by points before a decimal comma. A lone «1.234» or
// «1,234» cannot tell thousands from decimals and matches none.
var printedAmounts = []*regexp.Regexp{
	regexp.MustCompile(`^(\d+|\d{1,3}(?:[ '’]\d{3})+)(?:[.,](\d{1,2}))?$`),
	regexp.MustCompile(`^(\d{1,3}(?:,\d{3})+)\.(\d{1,2})$`),
	regexp.MustCompile(`^(\d{1,3}(?:\.\d{3})+),(\d{1,2})$`),
}

// ParsePrintedAmount reads a printed sum in hryvnias into kopiyky; false when it cannot be read without guessing.
func ParsePrintedAmount(s string) (int64, bool) {
	// Non-breaking, narrow and thin spaces become plain ones.
	s = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Zs, r) {
			return ' '
		}
		return r
	}, strings.TrimSpace(s))
	for _, form := range printedAmounts {
		m := form.FindStringSubmatch(s)
		if m == nil {
			continue
		}
		whole := strings.NewReplacer(" ", "", "'", "", "’", "", ",", "", ".", "").Replace(m[1])
		hryvnias, err := strconv.ParseInt(whole, 10, 64)
		if err != nil || hryvnias > MaxAmountKopiyky/100 {
			return 0, false
		}
		kopiyky, err := strconv.ParseInt((m[2] + "00")[:2], 10, 64)
		if err != nil {
			return 0, false
		}
		total := hryvnias*100 + kopiyky
		return total, total <= MaxAmountKopiyky
	}
	return 0, false
}
