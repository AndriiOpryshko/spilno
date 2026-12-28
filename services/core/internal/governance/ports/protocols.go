package ports

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// ProtocolRecord is the stored protocol aggregate (ADR-0009): the protocols row, its transitions
// and its agenda. Every row has an app-generated id; a row once stored is never changed, except the
// root's state, revision and number and a slot's status.
type ProtocolRecord struct {
	ID, MeetingID        uuid.UUID
	State                string
	Revision             int
	Number               *int // given when the vote is finished, nil before (ADR-0024)
	CopiedFromProtocolID *uuid.UUID
	CreatedByMemberID    uuid.UUID
	CreatedAt            time.Time
	Transitions          []TransitionRecord // oldest first
	Items                []AgendaItemRecord // by position
	PollRounds           []PollRoundRecord  // oldest first
	PrintCopies          []PrintCopyRecord  // oldest first
}

// PollRoundRecord is one round of the vote with every cast in it, oldest first.
type PollRoundRecord struct {
	ID               uuid.UUID
	Number, Revision int
	OpenedByMemberID uuid.UUID
	OpenedAt         time.Time
	ClosedByMemberID *uuid.UUID
	ClosedAt         *time.Time // nil while the round is open
	Votes            []domain.PollVote
}

// PrintCopyRecord is one PDF made of a protocol.
type PrintCopyRecord struct {
	ID                  uuid.UUID
	Revision            int
	Number              *int // nil for the preview the board votes on
	File                StoredDocumentFile
	RequestedByMemberID uuid.UUID
	CreatedAt           time.Time
	VoidedAt            *time.Time
}

// NewPrintCopy is a PDF just stored: the files and print_copies rows. A nil Number is a preview.
type NewPrintCopy struct {
	ProtocolID     uuid.UUID
	Revision       int
	Number         *int
	CopyID, FileID uuid.UUID
	ByMemberID     uuid.UUID
	Stored         StoredFile
	FileName       string
}

// NewPollRound is a preview just stored and the round it opens.
type NewPollRound struct {
	Copy    NewPrintCopy
	RoundID uuid.UUID
	Frozen  json.RawMessage // the domain.Printed the PDF was laid out from
}

// NumberedProtocol is a protocol holding a number, with what the renumbering orders it by.
type NumberedProtocol struct {
	ID          uuid.UUID
	State       string
	Revision    int
	Number      int
	PaperNumber *int      // on the signed paper, nil before signing
	HeldAt      time.Time // of the meeting
	NumberedAt  time.Time // the last transition to ready for signing
}

// TransitionRecord is one state change of a protocol; From is nil for its creation.
type TransitionRecord struct {
	ID            uuid.UUID
	From          *string
	To            string
	Revision      int
	ActorMemberID *uuid.UUID // nil when the worker made the change
	At            time.Time
}

// AgendaItemRecord is one справа on a protocol with its wordings and слоти рішення.
type AgendaItemRecord struct {
	ID                uuid.UUID
	CaseID            *uuid.UUID
	Position          int
	CreatedByMemberID *uuid.UUID                // nil when the помічник протоколу added it
	Versions          []AgendaItemVersionRecord // oldest first; the last one is current (AC-29)
	Slots             []SlotRecord              // oldest first
	Links             []ItemDocumentRecord      // in the order they were made
}

// ItemDocumentRecord rests an agenda item on a document (ADR-0020); DocumentID is the version that was picked.
type ItemDocumentRecord struct {
	ID, DocumentID    uuid.UUID
	CreatedByMemberID uuid.UUID
}

// AgendaItemVersionRecord is one wording of an agenda item with its author and time (AC-29).
type AgendaItemVersionRecord struct {
	ID               uuid.UUID
	ProtocolRevision int
	Subject          *string
	Description      *string         // «Ваш опис», never printed
	Fragments        json.RawMessage // «Вирішили»: the ADR-0011 fragment list, stored whole
	Report, Motion   json.RawMessage // «Розгляд» and «Запропонував»; empty when never written
	ProposalID       *uuid.UUID      // the proposal the wording was started from
	AuthorMemberID   *uuid.UUID      // nil for the помічник протоколу
	At               time.Time
}

// SlotRecord is one слот рішення with every value and confirmation it had.
type SlotRecord struct {
	ID            uuid.UUID
	Kind, Status  string
	Values        []SlotValueRecord        // oldest first
	Confirmations []SlotConfirmationRecord // oldest first
}

// SlotValueRecord is one value of a slot; only the fields of the slot's kind are set.
type SlotValueRecord struct {
	ID               uuid.UUID
	Origin           string
	AmountKopiyky    *int64
	Currency         *string
	Text             *string
	Date, DateEnd    *time.Time // calendar dates
	PersonMemberID   *uuid.UUID
	SourceDocumentID *uuid.UUID // the case_documents version the value was taken from
	SourceFragment   *string
	AssistantTurnID  *uuid.UUID
	AuthorMemberID   *uuid.UUID
	At               time.Time
}

// SlotConfirmationRecord is one confirmation of a slot value by a член правління.
type SlotConfirmationRecord struct {
	ID, SlotValueID     uuid.UUID
	ProtocolRevision    int
	ConfirmedByMemberID uuid.UUID
	At                  time.Time
}

// NewSignedSnapshot is one signed protocol_snapshots row with what is written beside it (ADR-0026).
type NewSignedSnapshot struct {
	ID, ProtocolID uuid.UUID
	Replaces       *uuid.UUID // the version this one corrects, nil for the first
	Number         int        // on the signed paper
	MeetingDate    time.Time  // a calendar date
	Payload        []byte     // a domain.SignedPayload
	Fingerprint    []byte
	ByMemberID     uuid.UUID
	Scan           *domain.SignedFile // its files row, nil when a correction keeps the earlier scan
	Entries        []NewRegistryEntry // of the first version only
}

// NewRegistryEntry is the decision of one item in the реєстр протоколів.
type NewRegistryEntry struct {
	AgendaItemID  uuid.UUID
	Subject       string
	Counterparty  *string
	AmountKopiyky *int64
}

// ProtocolSummary is one protocol in the newest-first listing.
type ProtocolSummary struct {
	ID, MeetingID uuid.UUID
	MeetingHeldAt time.Time
	State         string
	Revision      int
	Number        *int
	PaperNumber   *int // on the signed paper, nil before signing
	CreatedAt     time.Time
	CaseTitles    []string // of the справи on the agenda, in agenda order; never nil
	// AgendaSubjects are the current subjects of the items that have one, in agenda order; never nil.
	AgendaSubjects []string
}

// ProtocolRepository stores protocol aggregates on the transaction in ctx (db.InAssociation). Every
// query also filters by the association explicitly (ADR-0015).
type ProtocolRepository interface {
	// Create stores a new protocol and every row it holds.
	Create(ctx context.Context, association uuid.UUID, p ProtocolRecord) error
	// Get returns false when the association has no protocol with the id.
	Get(ctx context.Context, association, id uuid.UUID) (ProtocolRecord, bool, error)
	// List returns up to limit protocols, newest first, strictly after the key (from the top when nil);
	// a non-nil state keeps the protocols in that state, a set filter those it finds (its Amount is not applied).
	List(ctx context.Context, association uuid.UUID, state *string, f RegistryFilter, after *MeetingKey, limit int) ([]ProtocolSummary, error)
	// OpenForMeeting returns the meeting's protocol that is not withdrawn (AC-03c); false when none. It first
	// takes the meeting's row lock until the transaction ends, so two requests for one meeting open one draft.
	OpenForMeeting(ctx context.Context, association, meeting uuid.UUID) (ProtocolRecord, bool, error)
	// LockMeeting takes the meeting's row lock of OpenForMeeting alone: a writer of both takes it first.
	LockMeeting(ctx context.Context, association, meeting uuid.UUID) error
	// Save writes p over the stored чернетка last read at expectedRevision. When the stored revision
	// differs, or the protocol left чернетка, it writes nothing and returns a domain error governance.draft_revision_conflict (ADR-0009).
	// Otherwise it updates state, revision and number, adds the rows of p not stored yet and the
	// current status of every slot.
	Save(ctx context.Context, association uuid.UUID, p ProtocolRecord, expectedRevision int) error
	// Lock takes the protocol's row lock; a revision other than the one given is a domain error
	// governance.draft_revision_conflict.
	Lock(ctx context.Context, association, id uuid.UUID, revision int) error
	// Numbered are the association's protocols that hold a number.
	Numbered(ctx context.Context, association uuid.UUID) ([]NumberedProtocol, error)
	// ClearNumbers takes the numbers of the protocols away, so that they can swap them in one transaction.
	ClearNumbers(ctx context.Context, association uuid.UUID, protocols []uuid.UUID) error
	// Frozen is the content of the protocol's last round as it was voted on.
	Frozen(ctx context.Context, association, protocol uuid.UUID) (json.RawMessage, error)
	// AddFinalCopy writes p over the protocol in state from, as Save does, closes the open round in the name of the
	// copy's member, voids the current PDF and stores the copy.
	AddFinalCopy(ctx context.Context, association uuid.UUID, p ProtocolRecord, expectedRevision int, from string,
		copy NewPrintCopy) error
	// Write writes p over the protocol in state from, as Save does.
	Write(ctx context.Context, association uuid.UUID, p ProtocolRecord, expectedRevision int, from string) error
	// SignedFiles are the files of the ids as a signed snapshot pins them, by id.
	SignedFiles(ctx context.Context, association uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]domain.SignedFile, error)
	// AddSignedSnapshot stores the snapshot, its scan and its registry entries. A second first version is a domain
	// error governance.protocol_locked, a second replacement of one version governance.signed_copy_changed.
	AddSignedSnapshot(ctx context.Context, association uuid.UUID, s NewSignedSnapshot) error
	// StartCheck records that a model is asked about a signed scan, never what it answers.
	StartCheck(ctx context.Context, association, id, protocol uuid.UUID, model string, by uuid.UUID) error
	// FinishCheck records how it ended and what it cost; an empty class is a success.
	FinishCheck(ctx context.Context, association, id uuid.UUID, o ReadingOutcome) error
	// Hold keeps the protocol's state until the transaction ends; false when there is no such protocol.
	Hold(ctx context.Context, association, id uuid.UUID) (bool, error)
	// AddPollRound stores the rows of a new round. A second PDF of one revision or a second round of one number
	// is a domain error governance.draft_revision_conflict.
	AddPollRound(ctx context.Context, association uuid.UUID, r NewPollRound) error
	// AddVote appends a cast.
	AddVote(ctx context.Context, association, round, item, member uuid.UUID, choice domain.VoteChoice) error
	// ReturnToDraft writes p over the protocol in state from, as Save does, then closes the open round in the name
	// of by and voids the current PDF, as eff says.
	ReturnToDraft(ctx context.Context, association uuid.UUID, p ProtocolRecord, expectedRevision int, from string,
		eff domain.Effects, by uuid.UUID) error
	// HasProposal reports whether the agenda item has a proposal with the id.
	HasProposal(ctx context.Context, association, item, proposal uuid.UUID) (bool, error)
	// ProposalRunning reports whether a proposal of the agenda item is being made.
	ProposalRunning(ctx context.Context, association, item uuid.UUID) (bool, error)
	// StartProposal records a proposal as started.
	StartProposal(ctx context.Context, association uuid.UUID, p NewProposal) error
	// FinishProposal records the outcome of a started proposal and returns when, with the template it now refers to:
	// none when that one was deleted meanwhile. False when the row is gone, deleted with its item.
	FinishProposal(ctx context.Context, association, id uuid.UUID, o ProposalOutcome) (time.Time, *uuid.UUID, bool, error)
	// OfferedProposals are the latest succeeded proposals of the protocol's items, by item, that were neither rejected
	// nor followed by a wording. Whether their documents are still linked is the caller's to check.
	OfferedProposals(ctx context.Context, association, protocol uuid.UUID) (map[uuid.UUID]ItemProposal, error)
	// RejectProposal marks the proposal rejected; false when the item has none with the id.
	RejectProposal(ctx context.Context, association, item, proposal uuid.UUID) (bool, error)
	// MakeRoom locks the protocol at revision and moves the items after position down by n; a changed protocol is a
	// domain error governance.draft_revision_conflict and nothing moves.
	MakeRoom(ctx context.Context, association, protocol uuid.UUID, revision, position, n int) error
	// Unlink removes the link from the agenda item.
	Unlink(ctx context.Context, association, item, link uuid.UUID) error
	// DeleteItem removes the agenda item with every row it holds; domain.ErrAgendaItemVoted when a poll vote is on
	// it, the transaction is then lost.
	DeleteItem(ctx context.Context, association, protocol, item uuid.UUID) error
	// DeleteDraft removes the protocol last read at expectedRevision with every row a draft holds. A changed one
	// is a domain error governance.draft_revision_conflict, one with a poll round or another record that must
	// stay governance.protocol_not_deletable; the transaction is then lost.
	DeleteDraft(ctx context.Context, association, id uuid.UUID, expectedRevision int) error
}

// NewProposal is a request to a model as it starts.
type NewProposal struct {
	ID, ItemID uuid.UUID
	TemplateID *uuid.UUID // the one the person picked
	Model      string
	Rounds     []domain.PersonRound // what the person wrote to refine; never logged
	ByMemberID uuid.UUID
}

// ProposalOutcome is how a proposal ended; a failed one has a class and no answer.
type ProposalOutcome struct {
	ErrorClass                ReadErrorClass
	TemplateID                *uuid.UUID // the one used
	Questions                 []domain.ProposedQuestion
	Clarifications            []string
	InputTokens, OutputTokens int32
	Duration                  time.Duration
}

// ItemProposal is a succeeded proposal of the texts of an item (ADR-0023).
type ItemProposal struct {
	ID             uuid.UUID
	TemplateID     *uuid.UUID
	Questions      []domain.ProposedQuestion
	Clarifications []string
	Rounds         []domain.PersonRound
	FinishedAt     time.Time
}
