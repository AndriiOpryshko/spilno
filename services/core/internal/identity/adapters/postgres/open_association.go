package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// openingLock is the advisory lock key that orders the openings of an installation that serves one association.
const openingLock int64 = 0x7370696c6e6f // «spilno»

// ErrHasAssociation is returned by Open when sole is given and an association exists already.
var ErrHasAssociation = errors.New("identity: an association exists")

// Open creates a connected association that no decision confirmed and runs seat on the same transaction. A sole
// that is not nil is the seeded row of an installation that serves one: openings queue on openingLock and only the
// first finds no association.
func (s *Associations) Open(ctx context.Context, name, edrpou, address, operatorEmail string, sole *uuid.UUID, seat func(ctx context.Context, association uuid.UUID) error) (uuid.UUID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, err
	}
	err = db.InAssociation(ctx, s.pool, id, operatorEmail, func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		q := sqlcgen.New(tx)
		if sole != nil {
			if err := q.LockOpening(ctx, openingLock); err != nil {
				return err
			}
			// A statement of its own, after the lock: it sees what the previous holder committed.
			exists, err := q.AssociationExists(ctx, pgUUID(*sole))
			if err != nil {
				return err
			}
			if exists {
				return ErrHasAssociation
			}
		}
		if err := q.CreateAssociation(ctx, sqlcgen.CreateAssociationParams{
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

// Update rewrites the three values on the transaction in ctx. The table has no policy: the id is the only guard.
func (s *Associations) Update(ctx context.Context, id uuid.UUID, name, edrpou, address string) error {
	tx, err := db.From(ctx)
	if err != nil {
		return err
	}
	err = sqlcgen.New(tx).UpdateAssociation(ctx, sqlcgen.UpdateAssociationParams{
		ID: pgUUID(id), Name: name, Edrpou: pgtype.Text{String: edrpou, Valid: true}, Address: pgtype.Text{String: address, Valid: true},
	})
	if isUniqueViolation(err) {
		return ports.ErrAssociationConnected
	}
	return err
}
