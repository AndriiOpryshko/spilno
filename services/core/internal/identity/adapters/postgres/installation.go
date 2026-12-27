package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// SoleAssociationCandidates returns up to two associations of an installation that serves one, on the
// transaction in ctx.
func SoleAssociationCandidates(ctx context.Context, seeded uuid.UUID) ([]uuid.UUID, error) {
	tx, err := db.From(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := sqlcgen.New(tx).SoleAssociationCandidates(ctx, pgUUID(seeded))
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		out[i] = uuid.UUID(r.Bytes)
	}
	return out, nil
}
