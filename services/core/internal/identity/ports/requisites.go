package ports

import (
	"context"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
)

// RequisitesRepository stores the requisites of an association on the transaction in ctx (db.InAssociation).
type RequisitesRepository interface {
	// Requisites returns the zero value when nothing was saved.
	Requisites(ctx context.Context, association uuid.UUID) (domain.Requisites, error)
	// SaveRequisites replaces all of them.
	SaveRequisites(ctx context.Context, association uuid.UUID, r domain.Requisites) error
}
