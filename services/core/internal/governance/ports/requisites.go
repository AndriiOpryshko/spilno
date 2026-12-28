package ports

import (
	"context"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// AssociationRequisites yields what a PDF prints of the association, on the transaction in ctx. Another context
// keeps them; the contacts and the account are empty when not given.
type AssociationRequisites func(ctx context.Context, association uuid.UUID) (domain.PrintedAssociation, error)
