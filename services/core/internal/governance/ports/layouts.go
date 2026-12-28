package ports

import (
	"context"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// Layout is a kept layout with the number of чернетки that picked it (AC-129).
type Layout struct {
	domain.ProtocolLayout
	UsedByDrafts int
	// Example is the original it was made from; the repository leaves it nil (see ExampleFiles).
	Example *StoredDocumentFile
}

// LayoutRepository stores layouts on the transaction in ctx (db.InAssociation); every query filters by the
// association (ADR-0015).
type LayoutRepository interface {
	// List returns every layout of the association, oldest first.
	List(ctx context.Context, association uuid.UUID) ([]Layout, error)
	// Get returns one layout; false when the association has none with the id.
	Get(ctx context.Context, association, id uuid.UUID) (domain.ProtocolLayout, bool, error)
	// Default returns the default layout; false when the standard one is.
	Default(ctx context.Context, association uuid.UUID) (domain.ProtocolLayout, bool, error)
	// Hold keeps the layout from being deleted until the transaction ends; false when there is none.
	Hold(ctx context.Context, association, id uuid.UUID) (bool, error)
	// Lock makes the writers of the association's layouts wait for each other until the transaction ends.
	Lock(ctx context.Context, association uuid.UUID) error
	Count(ctx context.Context, association uuid.UUID) (int, error)
	Insert(ctx context.Context, association uuid.UUID, l domain.ProtocolLayout) error
	// Update stores l as the next revision; false when the stored one is no longer l.Revision.
	Update(ctx context.Context, association uuid.UUID, l domain.ProtocolLayout) (bool, error)
	// UnsetDefault leaves the association without a default; the one that was gets the next revision.
	UnsetDefault(ctx context.Context, association, by uuid.UUID) error
	// Delete removes the layout; false when the stored revision is no longer revision.
	Delete(ctx context.Context, association, id uuid.UUID, revision int) (bool, error)
}
