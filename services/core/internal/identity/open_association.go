package identity

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
)

// NewAssociation is an association set up by hand, «підключено вручну, без витягу» (AC-29).
type NewAssociation struct{ Name, Edrpou, Address string }

// ErrAssociationExists refuses a second association where one is served.
var ErrAssociationExists = ports.ErrAssociationExists

// OpenAssociation creates a connected association without a заявка and runs seat on the same transaction, which may
// put its first голова on the roster. The server's operator command calls it, and so does the admin's openAssociation
// where one association is served; where many are, no HTTP operation reaches it, so the refusal to decide one's own
// заявка (ADR-0009) stays as it is. Not hosted, it answers ErrAssociationExists once there is an association. record,
// when not nil, writes the values to the history after seat, so that the голова it seated is named.
func OpenAssociation(ctx context.Context, pool *pgxpool.Pool, a NewAssociation, operatorEmail string, hosted bool, seat func(ctx context.Context, association uuid.UUID) error, record RecordChange) (uuid.UUID, error) {
	var sole *uuid.UUID
	if !hosted {
		// Sees the seeded row's board members, which the check under the lock cannot.
		_, found, err := SoleAssociation(ctx, pool)
		if err != nil {
			return uuid.Nil, err
		}
		if found {
			return uuid.Nil, ErrAssociationExists
		}
		sole = &seededAssociation
	}
	a.Name, a.Edrpou, a.Address = strings.TrimSpace(a.Name), strings.TrimSpace(a.Edrpou), strings.TrimSpace(a.Address)
	if err := domain.ValidateAssociation(a.Name, a.Edrpou, a.Address); err != nil {
		return uuid.Nil, err
	}
	return postgres.NewAssociations(pool).Open(ctx, a.Name, a.Edrpou, a.Address, operatorEmail, sole, func(ctx context.Context, id uuid.UUID) error {
		if err := seat(ctx, id); err != nil || record == nil {
			return err
		}
		return record(ctx, id, "association", "created", nil, associationValues(a.Name, a.Edrpou, a.Address))
	})
}
