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
	// Delete removes every version connected to the one with the id, with its cards and files rows, and returns
	// the storage ids of the files. An unknown id is domain.ErrDocumentNotFound; a document something rests on is
	// *domain.DomainError{Code: CodeDocumentInUse}, the transaction is then lost.
	Delete(ctx context.Context, association, id uuid.UUID) ([]string, error)
	// AddCard appends a card revision. A revision that exists is
	// *domain.DomainError{Code: CodeDocumentCardConflict}; the transaction is then lost.
	AddCard(ctx context.Context, association, document uuid.UUID, card domain.DocumentCard, by uuid.UUID) error
	// Cards returns every card revision of the documents, oldest first.
	Cards(ctx context.Context, association uuid.UUID, documents []uuid.UUID) ([]domain.CardRevision, error)
	// Uses returns, per document, the protocols that are not withdrawn and rest on any version of it.
	Uses(ctx context.Context, association uuid.UUID, documents []uuid.UUID) (map[uuid.UUID][]DocumentUse, error)
}
