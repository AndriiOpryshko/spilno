package ports

import (
	"context"
	"time"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// DecisionWriter asks a model for the texts of an agenda item (ADR-0023). Every failure is a *ReadError.
type DecisionWriter interface {
	Write(ctx context.Context, request WriteRequest) (Written, error)
	Model() string
}

// WriteRequest is everything a model is given. Of its documents and templates only the labels and values are sent:
// no id, file name or confirmation leaves.
type WriteRequest struct {
	Files     []WriteFile
	Documents []domain.LabelledDocument
	// Name, Comment and the three texts are the item's present ones; see domain.PiecesOf.
	Name, Comment            string
	Report, Motion, Decision []domain.Piece
	MeetingDate              *time.Time
	Templates                []domain.LabelledTemplate
	// Earlier is the proposal being refined, nil for a first one; Rounds is what the person wrote, this round last.
	Earlier *EarlierProposal
	Rounds  []domain.PersonRound
}

// WriteFile is the file of the document with the label.
type WriteFile struct {
	Label, MediaType string
	Data             []byte
}

// EarlierProposal is what a refinement starts from.
type EarlierProposal struct {
	// Template is the label of the template the proposal used, "" when it used none or it is not sent.
	Template       string
	Questions      []domain.RawQuestion
	Clarifications []string
}

// Written is one answer of a model, not yet checked (domain.CheckAnswer), and what it cost.
type Written struct {
	Answer                    domain.RawAnswer
	InputTokens, OutputTokens int
}
