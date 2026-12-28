package ports

import (
	"context"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// TemplateRepository stores decision templates on the transaction in ctx (db.InAssociation); every query
// filters by the association (ADR-0015).
type TemplateRepository interface {
	// List returns every template of the association, oldest first.
	List(ctx context.Context, association uuid.UUID) ([]domain.DecisionTemplate, error)
	// Get returns one template; false when the association has none with the id.
	Get(ctx context.Context, association, id uuid.UUID) (domain.DecisionTemplate, bool, error)
	// LockAndCount makes creations of the association wait for each other until the transaction ends and
	// returns how many templates it has.
	LockAndCount(ctx context.Context, association uuid.UUID) (int, error)
	Insert(ctx context.Context, association uuid.UUID, t domain.DecisionTemplate) error
	// Update stores t as the next revision; false when the stored one is no longer t.Revision.
	Update(ctx context.Context, association uuid.UUID, t domain.DecisionTemplate) (bool, error)
	// Hold keeps the template from being deleted until the transaction ends and returns its name; false when the
	// association has none with the id.
	Hold(ctx context.Context, association, id uuid.UUID) (string, bool, error)
	// Delete removes the template; false when the stored revision is no longer revision.
	Delete(ctx context.Context, association, id uuid.UUID, revision int) (bool, error)
}
