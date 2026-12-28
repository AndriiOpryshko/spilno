package domain

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// What a model proposes for the texts of an item and the checks of it (ADR-0023). Everything a model answers is
// data: a reference is kept only when the item has what it names.

// PieceKind says what a Piece of a model's text is.
type PieceKind string

// Kinds of pieces.
const (
	PieceText         PieceKind = "text"
	PieceValue        PieceKind = "value"         // a value of a document card
	PieceSum          PieceKind = "sum"           // card sums added or subtracted, and optionally the share
	PieceSharePercent PieceKind = "share_percent" // the percent of the template's areas
	PieceBasisNumber  PieceKind = "basis_number"  // of the template's basis document
	PieceBasisDate    PieceKind = "basis_date"
	PieceMeetingDate  PieceKind = "meeting_date"
	PieceChair        PieceKind = "chair" // of the meeting
	// PieceBroken is a reference that could not be read; Text is what stood there. No item can fill it, so it reads as
	// «___»: its text reaches nothing stored or logged.
	PieceBroken PieceKind = "broken"
)

// Piece is one piece of a text as a model writes and reads it: documents are named D1, D2, never by id.
type Piece struct {
	Kind     PieceKind
	Text     string
	Document string
	Field    string // of a value
	Terms    []PieceTerm
	Share    bool // the sum is multiplied by the template's share
	InWords  bool // of a value or a sum: the sum also in words
}

// PieceTerm is one card sum of a PieceSum.
type PieceTerm struct {
	Document string
	Field    string // net, vat or total
	Sign     string // plus or minus
}

// RawQuestion is one question as a model writes it.
type RawQuestion struct {
	Documents []string
	Name      string
	Report    []Piece
	Motion    []Piece
	Decision  []Piece
}

// RawAnswer is a model's answer, not yet checked.
type RawAnswer struct {
	Template       string // T1, "" for none
	Questions      []RawQuestion
	Clarifications []string
}

// LabelledDocument is a document of the item under the name a model knows it by.
type LabelledDocument struct {
	Label string // D1
	Link  string // id of the link between the item and the document; never sent
	Card  DocumentCard
}

// LabelledTemplate is a decision template under the name a model knows it by.
type LabelledTemplate struct {
	Label    string // T1
	Template DecisionTemplate
	// BasisNumber and BasisDate are of the card of the basis document, nil when there is none.
	BasisNumber *string
	BasisDate   *time.Time
}

func (t LabelledTemplate) share() *Share {
	if t.Template.SharePart == nil || t.Template.ShareWhole == nil {
		return nil
	}
	return &Share{Part: *t.Template.SharePart, Whole: *t.Template.ShareWhole}
}

// ProposalSource is what the item really has, to check an answer against.
type ProposalSource struct {
	Documents []LabelledDocument
	Templates []LabelledTemplate
	HasName   bool
	Comment   string
	Rounds    []PersonRound // of this request and the earlier ones
}

// RemarkKind is where a fact typed as text was found, or that a reference was thrown out.
type RemarkKind string

// Kinds of remarks.
const (
	RemarkInDescription RemarkKind = "in_description"
	RemarkInTemplate    RemarkKind = "in_template"
	RemarkNowhere       RemarkKind = "nowhere"
	RemarkBadReference  RemarkKind = "bad_reference"
)

// The parts of a question a remark can be about.
const (
	PartSubject  = "subject"
	PartReport   = "report"
	PartMotion   = "motion"
	PartDecision = "decision"
)

// Remark is a fact that stands as plain text, or a reference left as «___»; Text is nil for the latter.
type Remark struct {
	Part string     `json:"part"`
	Kind RemarkKind `json:"kind"`
	Text *string    `json:"text"`
}

// ProposedQuestion is one checked question; Documents are link ids.
type ProposedQuestion struct {
	Name      *string  `json:"name"`
	Documents []string `json:"documents"`
	Texts     Texts    `json:"texts"`
	Remarks   []Remark `json:"remarks"`
}

// Proposal is a checked answer. Questions and Clarifications are stored as jsonb; no slice of it is nil.
type Proposal struct {
	TemplateID     *[16]byte // the one used
	Questions      []ProposedQuestion
	Clarifications []string
}

// ErrMalformedAnswer is an answer nothing can be proposed from. It carries none of its content.
var ErrMalformedAnswer = errors.New("malformed answer of the model")

// Unknown stands where a text does not know something.
const Unknown = "___"

const (
	maxQuestions      = 10
	maxClarifications = 3
	maxClarification  = 300
	maxFragments      = 500   // TextFragments of the contract
	maxFragmentText   = 10000 // TextFragment.text of the contract
)

// CheckAnswer turns a model's answer into a proposal that passes CheckWording: a reference the item cannot fill is
// replaced by «___» and reported, and so is every fact typed as text (AC-85, AC-87). The error is ErrMalformedAnswer.
func CheckAnswer(raw RawAnswer, src ProposalSource) (Proposal, error) {
	out := Proposal{Clarifications: []string{}}
	if len(raw.Questions) < 1 || len(raw.Questions) > maxQuestions {
		return Proposal{}, ErrMalformedAnswer
	}
	var used *LabelledTemplate
	for i := range src.Templates {
		if src.Templates[i].Label == raw.Template {
			used = &src.Templates[i]
			id := used.Template.ID
			out.TemplateID = &id
		}
	}
	sources := factSources(src, used)

	for i, q := range raw.Questions {
		pq := ProposedQuestion{Documents: []string{}, Remarks: []Remark{}}
		var docs []LabelledDocument // of this question
		add := func(label string) (LabelledDocument, bool) {
			d, ok := src.document(label)
			if !ok {
				return d, false
			}
			if link := strings.ToLower(d.Link); !slices.Contains(pq.Documents, link) {
				pq.Documents = append(pq.Documents, link)
				docs = append(docs, d)
			}
			return d, true
		}
		for _, label := range q.Documents {
			add(label)
		}
		text := func(part string, pieces []Piece) []Fragment {
			var fragments []Fragment
			bad := false
			pieces = slices.Clone(pieces)
			for i, p := range pieces {
				if p.Kind == PieceText {
					pieces[i].Text = cyrillic(visible(clean(p.Text)))
				}
			}
			if part == PartReport {
				pieces = WithoutOpening(pieces)
			}
			for _, p := range pieces {
				f, ok := fragmentOf(p, used, add)
				if !ok {
					f = Fragment{Text: Unknown}
					if !bad {
						pq.Remarks = append(pq.Remarks, Remark{Part: part, Kind: RemarkBadReference})
						bad = true
					}
				}
				fragments = append(fragments, f)
			}
			fragments = tidy(fragments)
			if part == PartReport {
				fragments = opened(fragments)
			}
			return fragments
		}
		texts := Texts{
			Report: text(PartReport, q.Report), Motion: text(PartMotion, q.Motion), Decision: text(PartDecision, q.Decision),
		}
		var name *string
		if i > 0 || !src.HasName {
			line := cyrillic(strings.Join(strings.Fields(visible(clean(q.Name))), " "))
			if braced.MatchString(line) {
				line = unreferenced(line)
				pq.Remarks = append(pq.Remarks, Remark{Part: PartSubject, Kind: RemarkBadReference})
			}
			name = &line
		}
		name, _, texts, err := CheckWording(name, nil, texts, pq.Documents, nil)
		if err != nil {
			return Proposal{}, ErrMalformedAnswer
		}
		for _, t := range []*[]Fragment{&texts.Report, &texts.Motion, &texts.Decision} {
			if len(*t) > maxFragments || slices.ContainsFunc(*t, func(f Fragment) bool {
				return utf8.RuneCountInString(f.Text) > maxFragmentText
			}) {
				return Proposal{}, ErrMalformedAnswer
			}
			if *t == nil {
				*t = []Fragment{}
			}
		}
		if !slices.ContainsFunc(texts.Decision, Fragment.isValue) && strings.TrimSpace(typedText(texts.Decision)) == "" {
			return Proposal{}, ErrMalformedAnswer
		}
		pq.Name, pq.Texts = name, texts

		vat := slices.ContainsFunc(docs, func(d LabelledDocument) bool {
			return d.Card.VAT.Kopiyky != nil && *d.Card.VAT.Kopiyky > 0
		})
		subject := ""
		if name != nil {
			subject = *name
		}
		for _, p := range []struct{ part, text string }{
			{PartSubject, subject}, {PartReport, markedText(texts.Report)},
			{PartMotion, markedText(texts.Motion)}, {PartDecision, markedText(texts.Decision)},
		} {
			pq.Remarks = append(pq.Remarks, sources.remarks(p.part, p.text, vat)...)
			pq.Remarks = append(pq.Remarks, sources.nameRemarks(p.part, p.text)...)
		}
		out.Questions = append(out.Questions, pq)
	}

	for _, c := range raw.Clarifications {
		if c = unreferenced(cyrillic(strings.TrimSpace(visible(clean(c))))); c != "" && len(out.Clarifications) < maxClarifications {
			out.Clarifications = append(out.Clarifications, cutAtWord(c, maxClarification))
		}
	}
	return out, nil
}

// unreferenced is a name or a clarification, which hold no references, with «___» for a braced one.
func unreferenced(s string) string {
	return underscores.ReplaceAllString(braced.ReplaceAllString(s, Unknown), Unknown)
}

// document is the document of the item with the label.
func (src ProposalSource) document(label string) (LabelledDocument, bool) {
	n := slices.IndexFunc(src.Documents, func(d LabelledDocument) bool { return d.Label == label })
	if n < 0 {
		return LabelledDocument{}, false
	}
	return src.Documents[n], true
}

// fragmentOf is the fragment a piece stands for; false when the item or the template cannot fill it.
func fragmentOf(p Piece, used *LabelledTemplate, document func(string) (LabelledDocument, bool)) (Fragment, bool) {
	var share *Share
	if used != nil {
		share = used.share()
		if share != nil && share.broken() != "" {
			share = nil
		}
	}
	switch p.Kind {
	case PieceText:
		return Fragment{Text: clean(p.Text)}, true
	case PieceValue:
		d, ok := document(p.Document)
		if !ok || CardValueMissing(d.Card, TextField(p.Field)) {
			return Fragment{}, false
		}
		field := TextField(p.Field)
		return Fragment{Document: d.Link, Field: field, InWords: p.InWords && field.isSum()}, true
	case PieceSum:
		if len(p.Terms) < 1 || len(p.Terms) > maxComputedTerms || p.Share && share == nil {
			return Fragment{}, false
		}
		c := Computed{}
		if p.Share {
			copied := *share
			c.Share = &copied
		}
		var terms []SumTerm
		for _, t := range p.Terms {
			d, ok := document(t.Document)
			field := TextField(t.Field)
			if !ok || !field.isSum() || t.Sign != "plus" && t.Sign != "minus" || CardValueMissing(d.Card, field) {
				return Fragment{}, false
			}
			c.Terms = append(c.Terms, ComputedTerm{Document: d.Link, Field: field, Sign: t.Sign})
			terms = append(terms, SumTerm{d.Card.amount(AmountName(field)).Kopiyky, t.Sign})
		}
		if !countsOnce(c.Terms) || ComputeSum(terms, c.Share) == nil {
			return Fragment{}, false
		}
		if len(c.Terms) == 1 && c.Share == nil && c.Terms[0].Sign == "plus" {
			return Fragment{Document: c.Terms[0].Document, Field: c.Terms[0].Field, InWords: p.InWords}, true
		}
		return Fragment{Computed: &c, InWords: p.InWords}, true
	case PieceSharePercent:
		if share == nil {
			return Fragment{}, false
		}
		copied := *share
		return Fragment{Share: &copied}, true
	case PieceBasisNumber:
		if used != nil && used.BasisNumber != nil {
			// It becomes typed text: a value's bar or line break makes no cell or row of a table.
			return Fragment{Text: oneCell.Replace(clean(*used.BasisNumber))}, true
		}
	case PieceBasisDate:
		if used != nil && used.BasisDate != nil {
			return Fragment{Text: used.BasisDate.Format(textDate)}, true
		}
	case PieceMeetingDate:
		return Fragment{Meeting: "date"}, true
	case PieceChair:
		return Fragment{Meeting: "chair"}, true
	}
	return Fragment{}, false
}

// countsOnce reports whether a sum takes each document's money once: its net, its VAT or both, with one sign, and
// no field twice. It binds a model only; a saved text is not looked at.
func countsOnce(terms []ComputedTerm) bool {
	seen := map[cardRef]bool{}
	money := map[string][2]int{} // net and VAT of a document, total is both
	for _, t := range terms {
		ref := cardRef{t.Document, t.Field}
		if seen[ref] {
			return false
		}
		seen[ref] = true
		sign := 1
		if t.Sign == "minus" {
			sign = -1
		}
		m := money[t.Document]
		if t.Field != FieldVAT {
			m[0] += sign
		}
		if t.Field != FieldNet {
			m[1] += sign
		}
		money[t.Document] = m
	}
	for _, m := range money {
		if m == [2]int{} || m[0]*m[1] < 0 || max(m[0], -m[0], m[1], -m[1]) > 1 {
			return false
		}
	}
	return true
}

var oneCell = strings.NewReplacer("|", "/", "\r", " ", "\n", " ")

// textDate is how a date is written in a text.
const textDate = "02.01.2006"

// clean removes what cannot be stored.
func clean(s string) string { return strings.ReplaceAll(strings.ToValidUTF8(s, ""), "\x00", "") }

// cutAtWord shortens s to at most max characters, at a space when there is one.
func cutAtWord(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	cut := string(runes[:max+1])
	if i := strings.LastIndexByte(cut, ' '); i > 0 {
		return strings.TrimSpace(cut[:i])
	}
	return string(runes[:max])
}

// PiecesOf writes a stored text the way a model reads it; labels maps link ids in lower case to D1, D2. What a
// model has no piece for, a slot or the list of those present, reads as «___».
func PiecesOf(fragments []Fragment, labels map[string]string) []Piece {
	out := []Piece{}
	unknown := Piece{Kind: PieceText, Text: Unknown}
	for _, f := range fragments {
		p := unknown
		switch {
		case f.Text != "":
			p = Piece{Kind: PieceText, Text: f.Text}
		case f.Meeting == "date":
			p = Piece{Kind: PieceMeetingDate}
		case f.Meeting == "chair":
			p = Piece{Kind: PieceChair}
		case f.Share != nil:
			p = Piece{Kind: PieceSharePercent}
		case f.Computed != nil:
			p = Piece{Kind: PieceSum, Share: f.Computed.Share != nil}
			for _, t := range f.Computed.Terms {
				label := labels[strings.ToLower(t.Document)]
				if label == "" {
					p = unknown
					break
				}
				p.Terms = append(p.Terms, PieceTerm{Document: label, Field: string(t.Field), Sign: t.Sign})
			}
		case labels[strings.ToLower(f.Document)] != "":
			p = Piece{Kind: PieceValue, Document: labels[strings.ToLower(f.Document)], Field: string(f.Field)}
		}
		p.InWords = f.InWords && (p.Kind == PieceValue || p.Kind == PieceSum)
		out = append(out, p)
	}
	return out
}

// PersonAnswer is an answer to a question of the model (AC-97).
type PersonAnswer struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// PersonRound is what a person wrote for one «Оновити пропозицію».
type PersonRound struct {
	Answers []PersonAnswer `json:"answers,omitempty"`
	Change  string         `json:"change,omitempty"` // «Що змінити»
}

// maxPersonInput is the most characters of all rounds together.
const maxPersonInput = 8000

// AddRound appends next and drops the oldest rounds until all of them fit; the newest always stays, the contract
// keeps one round well under the limit.
func AddRound(rounds []PersonRound, next PersonRound) []PersonRound {
	out := append(slices.Clone(rounds), next)
	size := 0
	for _, r := range out {
		size += r.size()
	}
	for len(out) > 1 && size > maxPersonInput {
		size -= out[0].size()
		out = out[1:]
	}
	return out
}

func (r PersonRound) size() int {
	n := utf8.RuneCountInString(r.Change)
	for _, a := range r.Answers {
		n += utf8.RuneCountInString(a.Question) + utf8.RuneCountInString(a.Answer)
	}
	return n
}
