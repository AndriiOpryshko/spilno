package domain

import "github.com/google/uuid"

// Printed is everything the PDF of a protocol holds (ADR-0024). It is also kept as poll_rounds.frozen, so a later
// change of a card, the requisites, the settings or the board alters nothing that was printed.
type Printed struct {
	Number      int                `json:"number"`
	MeetingDate string             `json:"meeting_date"` // YYYY-MM-DD
	MeetingForm string             `json:"meeting_form"`
	Signers     string             `json:"signers"`
	Association PrintedAssociation `json:"association"`
	Chair       PrintedMember      `json:"chair"`
	Board       []PrintedMember    `json:"board"`
	Items       []PrintedItem      `json:"items"`
}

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
}

// PrintedItem is one agenda item with its three texts and the card revisions behind their values.
type PrintedItem struct {
	ID       uuid.UUID      `json:"id"`
	Subject  string         `json:"subject"`
	Report   []PrintedPiece `json:"report"`
	Motion   []PrintedPiece `json:"motion"`
	Decision []PrintedPiece `json:"decision"`
	Cards    []PrintedCard  `json:"cards"`
}

// PrintedPiece is Text as printed and the fragment it came from; Value is nil for typed text.
type PrintedPiece struct {
	Text  string    `json:"text"`
	Value *Fragment `json:"value,omitempty"`
}

// PrintedCard is the revision of a document's card a value was taken from.
type PrintedCard struct {
	ItemDocumentID uuid.UUID `json:"item_document_id"`
	DocumentID     uuid.UUID `json:"document_id"`
	Revision       int       `json:"revision"`
}
