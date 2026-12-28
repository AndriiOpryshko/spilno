package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// SignedSchemaVersion is the schema_version of a signed snapshot.
const SignedSchemaVersion = 1

// SignedPayload is the payload of a signed snapshot, the single source of the signed page (ADR-0026). Its keys are
// the contract's, so a read drops what the contract does not name: the storage ids never leave the API. Lists are
// empty, never nil. Printed carries the number and date on the paper.
type SignedPayload struct {
	Printed      Printed           `json:"printed"`
	Documents    []SignedDocument  `json:"documents"` // the cited versions
	PrintCopy    SignedPrintCopy   `json:"print_copy"`
	MeetingFacts SignedFacts       `json:"meeting_facts"`
	Reason       *string           `json:"reason"` // of a correction; nil in the first version
	PollHistory  []SignedPollRound `json:"poll_history"`
}

// SignedFile is a stored file as a snapshot pins it (ADR-0005, ADR-0007).
type SignedFile struct {
	ID                 uuid.UUID  `json:"id"`
	OriginalName       string     `json:"original_name"`
	MediaType          string     `json:"media_type"`
	SizeBytes          int64      `json:"size_bytes"`
	SHA256             string     `json:"sha256"` // hex
	UploadedByMemberID *uuid.UUID `json:"uploaded_by_member_id"`
	CreatedAt          time.Time  `json:"created_at"`
	DriveFileID        string     `json:"drive_file_id"`
	DriveRevisionID    string     `json:"drive_revision_id"`
}

// SignedDocument is a cited document version.
type SignedDocument struct {
	ID   uuid.UUID  `json:"id"`
	File SignedFile `json:"file"`
}

// SignedPrintCopy is the final PDF that was signed.
type SignedPrintCopy struct {
	ID                  uuid.UUID  `json:"id"`
	ProtocolRevision    int        `json:"protocol_revision"`
	Number              int        `json:"number"`
	File                SignedFile `json:"file"`
	RequestedByMemberID uuid.UUID  `json:"requested_by_member_id"`
	CreatedAt           time.Time  `json:"created_at"`
	VoidedAt            *time.Time `json:"voided_at"`
}

// SignedFacts is the signed scan with what a person read on it (AC-14).
type SignedFacts struct {
	SignedScan                SignedFile        `json:"signed_scan"`
	PresentMemberIDs          []uuid.UUID       `json:"present_member_ids"`
	ItemVotes                 []SignedItemVotes `json:"item_votes"`
	HasHandwrittenCorrections bool              `json:"has_handwritten_corrections"`
	CorrectionsNote           *string           `json:"corrections_note"`
	EnteredByMemberID         uuid.UUID         `json:"entered_by_member_id"`
	EnteredAt                 time.Time         `json:"entered_at"`
}

// SignedItemVotes is the tally written on the paper for one agenda item.
type SignedItemVotes struct {
	AgendaItemID   uuid.UUID `json:"agenda_item_id"`
	VotesFor       int       `json:"votes_for"`
	VotesAgainst   int       `json:"votes_against"`
	VotesAbstained int       `json:"votes_abstained"`
}

// SignedPollRound is a round of the informal poll, kept as history (AC-41).
type SignedPollRound struct {
	ID               uuid.UUID        `json:"id"`
	RoundNumber      int              `json:"round_number"`
	ProtocolRevision int              `json:"protocol_revision"`
	Label            string           `json:"label"`
	OpenedByMemberID uuid.UUID        `json:"opened_by_member_id"`
	CreatedAt        time.Time        `json:"created_at"`
	ClosedAt         *time.Time       `json:"closed_at"`
	ClosedByMemberID *uuid.UUID       `json:"closed_by_member_id"`
	Items            []SignedPollItem `json:"items"`
}

// SignedPollItem is what a round said about one agenda item.
type SignedPollItem struct {
	AgendaItemID uuid.UUID        `json:"agenda_item_id"`
	Tally        SignedPollTally  `json:"tally"`
	Votes        []SignedPollVote `json:"votes"`
}

// SignedPollTally counts the latest vote of each member.
type SignedPollTally struct {
	For     int `json:"for"`
	Against int `json:"against"`
	Abstain int `json:"abstain"`
}

// SignedPollVote is one member's latest vote.
type SignedPollVote struct {
	BoardMemberID uuid.UUID  `json:"board_member_id"`
	Choice        VoteChoice `json:"choice"`
	CreatedAt     time.Time  `json:"created_at"`
}

// PrintedText is one printed text of an item as it reads on paper.
func PrintedText(pieces []PrintedPiece) string {
	var b strings.Builder
	for _, p := range pieces {
		b.WriteString(p.Text)
	}
	return b.String()
}
