package domain

import (
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Printed is everything the PDF of a protocol holds (ADR-0024). It is also kept as poll_rounds.frozen, so a later
// change of a card, the requisites, the settings or the board alters nothing that was printed. Number is 0 in the
// preview the board votes on, and so in the frozen content, which claims none.
type Printed struct {
	Number      int                `json:"number,omitempty"`
	MeetingDate string             `json:"meeting_date"` // YYYY-MM-DD
	MeetingForm string             `json:"meeting_form"`
	Association PrintedAssociation `json:"association"`
	Chair       PrintedMember      `json:"chair"`
	Board       []PrintedMember    `json:"board"`
	Items       []PrintedItem      `json:"items"`
	// Layout is the text the protocol is printed by; see LayoutOrDefault.
	Layout     string `json:"layout,omitempty"`
	MarkLayout bool   `json:"-"` // the preview's: mark the facts typed in the layout
}

// Mark says why the preview colours a place (ADR-0025). Marks add no word, so lines and pages break as without them;
// they are never frozen. Of two reasons for one place the greater one is shown.
type Mark uint8

// The marks of the preview.
const (
	MarkNone     Mark = iota
	MarkProposal      // a text of an offered proposal
	MarkUnsure        // an unconfirmed or missing value, «___», an empty text
	MarkFact          // a fact typed as text that may be an old one
)

// PrintedAssociation is the requisites in the head of the protocol.
type PrintedAssociation struct {
	Name    string `json:"name"`
	Code    string `json:"code"`
	Address string `json:"address"`
	Phone   string `json:"phone,omitempty"`
	Email   string `json:"email,omitempty"`
	IBAN    string `json:"iban,omitempty"`
	Bank    string `json:"bank,omitempty"`
}

// PrintedMember is a board member as named on paper.
type PrintedMember struct {
	ID       uuid.UUID `json:"id"`
	FullName string    `json:"full_name"`
	Mark     Mark      `json:"-"` // of the name under «Головуючий»
}

// PrintedItem is one agenda item with its three texts and the card revisions behind their values.
type PrintedItem struct {
	ID       uuid.UUID      `json:"id"`
	Subject  string         `json:"subject"`
	Report   []PrintedPiece `json:"report"`
	Motion   []PrintedPiece `json:"motion"`
	Decision []PrintedPiece `json:"decision"`
	Cards    []PrintedCard  `json:"cards"`
	// SubjectPieces, when set, is Subject cut where its marks change; the preview's only.
	SubjectPieces []PrintedPiece `json:"-"`
	Proposed      bool           `json:"-"` // the texts are of a proposal: «пропозиція» stands in the margin
}

// PrintedPiece is Text as printed and the fragment it came from; Value is nil for typed text.
type PrintedPiece struct {
	Text  string    `json:"text"`
	Value *Fragment `json:"value,omitempty"`
	Mark  Mark      `json:"-"`
}

// PrintedCard is the revision of a document's card a value was taken from.
type PrintedCard struct {
	ItemDocumentID uuid.UUID `json:"item_document_id"`
	DocumentID     uuid.UUID `json:"document_id"`
	Revision       int       `json:"revision"`
}

// Finalize makes the voted content that of the final PDF: the number, the meeting's date and that date again wherever
// a text inserts it (AC-115, AC-116). The board, the головуючий and typed text stay as voted.
func (p *Printed) Finalize(number int, date time.Time) {
	p.Number, p.MeetingDate = number, date.Format(time.DateOnly)
	for _, it := range p.Items {
		for _, pieces := range it.texts() {
			for i := range pieces {
				if pieces[i].insertsDate() {
					pieces[i].Text = date.Format(printedDate)
				}
			}
		}
	}
}

// InsertsDate reports whether a voted text inserts the meeting's date.
func (p Printed) InsertsDate() bool {
	return slices.ContainsFunc(p.Items, func(it PrintedItem) bool {
		return slices.ContainsFunc(it.texts(), func(pieces []PrintedPiece) bool {
			return slices.ContainsFunc(pieces, PrintedPiece.insertsDate)
		})
	})
}

// TypesDate reports whether typed voted text holds date as DD.MM.YYYY.
func (p Printed) TypesDate(date time.Time) bool {
	want := date.Format(printedDate)
	return slices.ContainsFunc(p.Items, func(it PrintedItem) bool {
		return strings.Contains(it.Subject, want) || slices.ContainsFunc(it.texts(), func(pieces []PrintedPiece) bool {
			return slices.ContainsFunc(pieces, func(piece PrintedPiece) bool {
				return piece.Value == nil && strings.Contains(piece.Text, want)
			})
		})
	})
}

func (it PrintedItem) texts() [][]PrintedPiece {
	return [][]PrintedPiece{it.Report, it.Motion, it.Decision}
}

func (p PrintedPiece) insertsDate() bool { return p.Value != nil && p.Value.Meeting == "date" }
