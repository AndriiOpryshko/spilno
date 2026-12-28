package ports

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// LibraryDocument is one version of a document with its latest card.
type LibraryDocument struct {
	ID                uuid.UUID
	CaseID            *uuid.UUID // nil for a document uploaded to the library
	DocumentDate      *time.Time // of the version itself; the card may say another
	File              StoredDocumentFile
	Card              domain.DocumentCard
	CreatedByMemberID uuid.UUID
	CreatedAt         time.Time
	UsedIn            []DocumentUse // newest meeting first; filled by the use cases
}

// DocumentUse is a protocol with an item that rests on the document in any version.
type DocumentUse struct {
	ProtocolID uuid.UUID
	HeldAt     time.Time // of its meeting
	State      string
}

// DocumentVersion is one version in the history of a document.
type DocumentVersion struct {
	ID                uuid.UUID
	PreviousVersionID *uuid.UUID
	CreatedAt         time.Time
}

// DocumentFilter narrows the library; a zero field is off.
type DocumentFilter struct {
	Query       string // part of the file name, number or counterparty
	Kind        string
	Unconfirmed bool
}

// DocumentReading is a successful reading of one version: what the model proposed, never what the card holds.
type DocumentReading struct {
	ID uuid.UUID
	domain.ReadingProposal
	// Parts are two or more documents found in the file, in page order; the proposal above is then empty.
	Parts []domain.ReadingPart
	// PageCount is set only with Parts, and only for a PDF whose pages could be counted.
	PageCount  *int
	Unsaved    bool // no card revision was created since it finished
	FinishedAt time.Time
}

// NewReading is a reading about to be asked for.
type NewReading struct {
	ID, DocumentID, ByMemberID uuid.UUID
	Model                      string
}

// ReadingOutcome ends a reading: with an empty ErrorClass it succeeded, and Proposal is what it read of the one
// document or Parts of several.
type ReadingOutcome struct {
	Proposal                  domain.ReadingProposal
	Parts                     []domain.ReadingPart
	PageCount                 int // 0 when not known
	ErrorClass                ReadErrorClass
	InputTokens, OutputTokens int32
	Duration                  time.Duration
}

// DocumentRepository stores the library on the transaction in ctx (db.InAssociation).
type DocumentRepository interface {
	// List returns up to limit latest versions, newest first, strictly after the key (from the top when nil).
	List(ctx context.Context, association uuid.UUID, filter DocumentFilter, after *MeetingKey, limit int) ([]LibraryDocument, error)
	// Get returns false when the association has no document version with the id.
	Get(ctx context.Context, association, id uuid.UUID) (LibraryDocument, bool, error)
	// Lock holds the version's row until the transaction ends; false when the association has none.
	Lock(ctx context.Context, association, id uuid.UUID) (bool, error)
	// Superseded reports whether a newer version replaced this one.
	Superseded(ctx context.Context, association, id uuid.UUID) (bool, error)
	// Versions returns the ancestors and descendants of the version and itself, oldest first.
	Versions(ctx context.Context, association, id uuid.UUID) ([]DocumentVersion, error)
	// Reading returns the successful reading of the version with the id, or its latest one when id is nil.
	Reading(ctx context.Context, association, document uuid.UUID, id *uuid.UUID) (DocumentReading, bool, error)
	// ReadingRunning reports whether a reading of the version was started less than two minutes ago and not ended.
	ReadingRunning(ctx context.Context, association, document uuid.UUID) (bool, error)
	// LockAndCountReadings holds the association's reading count until the transaction ends and returns the
	// readings of the last 24 hours, failed ones included.
	LockAndCountReadings(ctx context.Context, association uuid.UUID) (int, error)
	// StartComposition records a composition of samples as started; it counts towards the same limit (AC-125).
	StartComposition(ctx context.Context, association uuid.UUID, c NewComposition) error
	// FinishComposition records how a started one ended.
	FinishComposition(ctx context.Context, association, id uuid.UUID, o CompositionOutcome) error
	StartReading(ctx context.Context, association uuid.UUID, r NewReading) error
	// FinishReading records the outcome of a started reading; false when there is none any more.
	FinishReading(ctx context.Context, association, id uuid.UUID, o ReadingOutcome) (bool, error)
	// Delete removes every version connected to the one with the id, with its cards and files rows, and returns
	// the storage ids of the files. An unknown id is domain.ErrDocumentNotFound; a document something rests on is
	// *domain.DomainError{Code: CodeDocumentInUse}, the transaction is then lost.
	Delete(ctx context.Context, association, id uuid.UUID, forget Forget) ([]string, error)
	// AddCard appends a card revision. A revision that exists is
	// *domain.DomainError{Code: CodeDocumentCardConflict}; the transaction is then lost.
	AddCard(ctx context.Context, association, document uuid.UUID, card domain.DocumentCard, by uuid.UUID) error
	// LockLinkingProtocols holds, in id order, every protocol with an item linked to the version until the
	// transaction ends, and returns their ids.
	LockLinkingProtocols(ctx context.Context, association, document uuid.UUID) ([]uuid.UUID, error)
	// Held reports whether something rests on the version that a split cannot move: a decision value, an assistant
	// turn, or a protocol of its справа out of draft. Links are not counted.
	Held(ctx context.Context, association, document uuid.UUID) (bool, error)
	// CopyReading stores p as a finished successful reading r, with the model of the reading source.
	CopyReading(ctx context.Context, association, source uuid.UUID, r NewReading, p domain.ReadingProposal) error
	// Cards returns every card revision of the documents, oldest first.
	Cards(ctx context.Context, association uuid.UUID, documents []uuid.UUID) ([]domain.CardRevision, error)
	// Uses returns, per document, the protocols that are not withdrawn and rest on any version of it.
	Uses(ctx context.Context, association uuid.UUID, documents []uuid.UUID) (map[uuid.UUID][]DocumentUse, error)
}

// LinkedDocuments reports whether another context links any of the association's documents, on the transaction in
// ctx. It is asked after the documents are locked, so a link being written has committed by then. Nil links nothing.
type LinkedDocuments func(ctx context.Context, association uuid.UUID, documents []uuid.UUID) (bool, error)

// NewComposition is a composition of samples as it starts.
type NewComposition struct {
	ID         uuid.UUID
	Model      string
	ByMemberID uuid.UUID
}

// CompositionOutcome is how a composition ended; an empty ErrorClass is success.
type CompositionOutcome struct {
	ErrorClass                ReadErrorClass
	InputTokens, OutputTokens int32
	Duration                  time.Duration
}
