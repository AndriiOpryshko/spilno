package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

type StorageMoves struct {
	pool *pgxpool.Pool
}

var _ ports.StorageMoveRepository = (*StorageMoves)(nil)

func NewStorageMoves(pool *pgxpool.Pool) *StorageMoves { return &StorageMoves{pool: pool} }

func (s *StorageMoves) run(ctx context.Context, association uuid.UUID, fn func(ctx context.Context, q *sqlcgen.Queries) error) error {
	return db.InAssociation(ctx, s.pool, association, "", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		return fn(ctx, sqlcgen.New(tx))
	})
}

func (s *StorageMoves) Get(ctx context.Context, association uuid.UUID) (out ports.StorageMove, err error) {
	err = s.run(ctx, association, func(ctx context.Context, q *sqlcgen.Queries) error {
		row, err := q.GetStorageMove(ctx, pgtype.UUID{Bytes: association, Valid: true})
		if errors.Is(err, pgx.ErrNoRows) {
			return ports.ErrStorageMoveNotFound
		}
		if err != nil {
			return err
		}
		out = ports.StorageMove{
			Connection: ports.GoogleConnection{
				ID:                     row.ID.Bytes,
				AssociationID:          row.AssociationID.Bytes,
				AccountEmail:           row.GoogleAccountEmail,
				RefreshTokenCiphertext: row.RefreshTokenCiphertext,
				RefreshTokenNonce:      row.RefreshTokenNonce,
				EncryptionKeyID:        row.EncryptionKeyID,
				Scopes:                 row.Scopes,
				DriveRootFolderID:      row.DriveRootFolderID.String,
				AuthorizedBy:           row.AuthorizedByAccountID.Bytes,
			},
			State: row.State, Problem: row.Problem.String,
		}
		if !row.StartedByAccountID.Valid {
			return nil
		}
		out.StartedBy = row.StartedByAccountID.Bytes
		out.StartedByEmail, err = q.GetAccountEmail(ctx, row.StartedByAccountID)
		return err
	})
	return out, err
}

func (s *StorageMoves) Replace(ctx context.Context, m ports.StorageMove) error {
	c := m.Connection
	return s.run(ctx, c.AssociationID, func(ctx context.Context, q *sqlcgen.Queries) error {
		association := pgtype.UUID{Bytes: c.AssociationID, Valid: true}
		if err := q.DeleteStorageMove(ctx, association); err != nil {
			return err
		}
		if err := q.InsertStorageMove(ctx, sqlcgen.InsertStorageMoveParams{
			ID:                     pgtype.UUID{Bytes: c.ID, Valid: true},
			AssociationID:          association,
			GoogleAccountEmail:     c.AccountEmail,
			RefreshTokenCiphertext: c.RefreshTokenCiphertext,
			RefreshTokenNonce:      c.RefreshTokenNonce,
			EncryptionKeyID:        c.EncryptionKeyID,
			Scopes:                 c.Scopes,
			DriveRootFolderID:      pgtype.Text{String: c.DriveRootFolderID, Valid: c.DriveRootFolderID != ""},
			AuthorizedByAccountID:  pgtype.UUID{Bytes: c.AuthorizedBy, Valid: true},
			State:                  m.State,
		}); err != nil {
			return err
		}
		if m.StartedBy == uuid.Nil {
			return nil
		}
		return q.SetStorageMoveState(ctx, stateParams(c.AssociationID, m.State, m.Problem, m.StartedBy))
	})
}

func stateParams(association uuid.UUID, state, problem string, startedBy uuid.UUID) sqlcgen.SetStorageMoveStateParams {
	return sqlcgen.SetStorageMoveStateParams{
		AssociationID:      pgtype.UUID{Bytes: association, Valid: true},
		State:              state,
		Problem:            pgtype.Text{String: problem, Valid: problem != ""},
		StartedByAccountID: pgtype.UUID{Bytes: startedBy, Valid: startedBy != uuid.Nil},
	}
}

func (s *StorageMoves) SetState(ctx context.Context, association uuid.UUID, state, problem string, startedBy uuid.UUID) error {
	return s.run(ctx, association, func(ctx context.Context, q *sqlcgen.Queries) error {
		return q.SetStorageMoveState(ctx, stateParams(association, state, problem, startedBy))
	})
}

func (s *StorageMoves) Delete(ctx context.Context, association uuid.UUID) error {
	return s.run(ctx, association, func(ctx context.Context, q *sqlcgen.Queries) error {
		return q.DeleteStorageMove(ctx, pgtype.UUID{Bytes: association, Valid: true})
	})
}
