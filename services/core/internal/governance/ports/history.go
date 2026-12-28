package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// ChangeRecord is one row of the history of changes; values are strings, a missing key is «not given».
type ChangeRecord struct {
	ID              uuid.UUID
	At              time.Time // zero on insert means now
	Section, Action string
	Subject         *string
	ByName, ByEmail *string // both nil: the admin off the board
	Before, After   map[string]string
	Recorded        bool // a change_records row, which holds changed fields only
}

// DeletedLine is a document that is being deleted, as its newest version has it.
type DeletedLine struct {
	FileName string
	Card     map[string]string
}

// Forget stores what the history must keep of document versions about to be deleted. A repository that deletes
// documents calls it after its refusal checks and before the first row goes.
type Forget func(ctx context.Context, documents []uuid.UUID) error

// HistoryRepository reads and writes the history of changes on the transaction in ctx (db.InAssociation).
type HistoryRepository interface {
	// List returns up to limit entries, newest first, strictly after the key (from the top when nil), none older
	// than 3 years.
	List(ctx context.Context, association uuid.UUID, after *MeetingKey, limit int) ([]ChangeRecord, error)
	// OfDocuments returns every entry that is read from the rows of the document versions.
	OfDocuments(ctx context.Context, association uuid.UUID, documents []uuid.UUID) ([]ChangeRecord, error)
	DeletedLines(ctx context.Context, association uuid.UUID, documents []uuid.UUID) ([]DeletedLine, error)
	Insert(ctx context.Context, association uuid.UUID, r ChangeRecord) error
	// Actor is the sign-in address of the transaction and the name on that person's roster entry on date; either
	// is empty when there is none.
	Actor(ctx context.Context, association uuid.UUID, date time.Time) (name, email string, err error)
	// DocumentName is the file name of the document version; false when the association has no such version.
	DocumentName(ctx context.Context, association, document uuid.UUID) (string, bool, error)
	// Purge deletes the association's records older than 3 years.
	Purge(ctx context.Context, association uuid.UUID) error
}
