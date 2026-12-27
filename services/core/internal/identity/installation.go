package identity

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// seededAssociation is the «Test Association» row of migration 00004.
var seededAssociation = uuid.MustParse("00000000-0000-7000-8000-000000000001")

// ErrManyAssociations is returned by SoleAssociation; its text is what whoever runs the installation reads.
var ErrManyAssociations = errors.New("identity: this database holds more than one association and this installation serves one; " +
	"set SPILNO_HOSTED=true to serve many; nothing was changed")

// SoleAssociation is the one association of an installation that is not hosted; false when there is none yet.
// The seeded row does not count while it has no ЄДРПОУ code and no board members. A database without the tables
// has none. It is read every time: the browser or `api open-association` adds it while the API runs.
func SoleAssociation(ctx context.Context, pool *pgxpool.Pool) (uuid.UUID, bool, error) {
	var ids []uuid.UUID
	// Scoped to the seeded row, so that RLS shows its board members.
	err := db.InAssociation(ctx, pool, seededAssociation, "", func(ctx context.Context) (err error) {
		ids, err = postgres.SoleAssociationCandidates(ctx, seededAssociation)
		return err
	})
	const undefinedTable = "42P01"
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == undefinedTable {
		return uuid.Nil, false, nil
	}
	switch {
	case err != nil:
		return uuid.Nil, false, err
	case len(ids) > 1:
		return uuid.Nil, false, ErrManyAssociations
	case len(ids) == 0:
		return uuid.Nil, false, nil
	}
	return ids[0], true, nil
}
