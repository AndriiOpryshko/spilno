package identity

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
)

// NewAssociation is an association set up by hand, «підключено вручну, без витягу» (AC-29).
type NewAssociation struct{ Name, Edrpou, Address string }

// ErrAssociationConnected is returned when an association with the code is already connected.
var ErrAssociationConnected = errors.New("identity: an association with this ЄДРПОУ code is already connected")

// OpenAssociation creates a connected association without a заявка and runs seat on the same transaction, which puts
// its first голова on the roster. For the server's operator command only: no HTTP operation reaches it, so the
// refusal to decide one's own заявка (ADR-0009) stays as it is.
func OpenAssociation(ctx context.Context, pool *pgxpool.Pool, a NewAssociation, operatorEmail string, seat func(ctx context.Context, association uuid.UUID) error) (uuid.UUID, error) {
	if err := domain.ValidateAssociation(a.Name, a.Edrpou, a.Address); err != nil {
		return uuid.Nil, err
	}
	id, err := postgres.NewAssociations(pool).Open(ctx, a.Name, a.Edrpou, a.Address, operatorEmail, seat)
	if errors.Is(err, ports.ErrAssociationConnected) {
		return uuid.Nil, ErrAssociationConnected
	}
	return id, err
}
