package identity

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
)

// NewAssociation is an association set up by hand, «підключено вручну, без витягу» (AC-29).
type NewAssociation struct{ Name, Edrpou, Address string }

// ErrAssociationExists refuses a second association where one is served; its text is what whoever runs the
// installation reads.
var ErrAssociationExists = errors.New("this installation already has its association; set SPILNO_HOSTED=true to serve many; nothing was changed")

// OpenAssociation creates a connected association without a заявка and runs seat on the same transaction, which may
// put its first голова on the roster. The server's operator command calls it, and so does the admin's openAssociation
// where one association is served; where many are, no HTTP operation reaches it, so the refusal to decide one's own
// заявка (ADR-0009) stays as it is. Not hosted, it answers ErrAssociationExists once there is an association.
func OpenAssociation(ctx context.Context, pool *pgxpool.Pool, a NewAssociation, operatorEmail string, hosted bool, seat func(ctx context.Context, association uuid.UUID) error) (uuid.UUID, error) {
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
	id, err := postgres.NewAssociations(pool).Open(ctx, a.Name, a.Edrpou, a.Address, operatorEmail, sole, seat)
	if errors.Is(err, postgres.ErrHasAssociation) {
		return uuid.Nil, ErrAssociationExists
	}
	return id, err
}
