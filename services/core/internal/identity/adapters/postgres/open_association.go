package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// Open creates a connected association that no decision confirmed and runs seat on the same transaction.
func (s *Associations) Open(ctx context.Context, name, edrpou, address, operatorEmail string, seat func(ctx context.Context, association uuid.UUID) error) (uuid.UUID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, err
	}
	err = db.InAssociation(ctx, s.pool, id, operatorEmail, func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		if err := sqlcgen.New(tx).CreateAssociation(ctx, sqlcgen.CreateAssociationParams{
			ID: pgUUID(id), Name: name, Edrpou: pgtype.Text{String: edrpou, Valid: true}, Address: pgtype.Text{String: address, Valid: true},
		}); err != nil {
			if isUniqueViolation(err) {
				return ports.ErrAssociationConnected
			}
			return err
		}
		return seat(ctx, id)
	})
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}
