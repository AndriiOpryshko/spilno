// Package postgres implements the finance context's ports on Postgres.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// Contracts reads and writes contracts on the transaction in ctx (db.InAssociation).
type Contracts struct{}

var _ ports.ContractRepository = (*Contracts)(nil)

func NewContracts() *Contracts { return &Contracts{} }

func queries(ctx context.Context) (*sqlcgen.Queries, error) {
	tx, err := db.From(ctx)
	if err != nil {
		return nil, err
	}
	return sqlcgen.New(tx), nil
}

func (c *Contracts) Create(ctx context.Context, t domain.ContractTerms, eq *domain.UAHEquivalent) (domain.Contract, error) {
	q, err := queries(ctx)
	if err != nil {
		return domain.Contract{}, err
	}
	amount, rate := eqColumns(eq)
	row, err := q.CreateContract(ctx, sqlcgen.CreateContractParams{
		Counterparty:  t.Counterparty,
		AmountCents:   t.AmountCents,
		Currency:      string(t.Currency),
		SignedAt:      pgtype.Date{Time: t.SignedAt, Valid: true},
		EndsAt:        toDate(t.EndsAt),
		AssociationID: associationID(ctx),

		UahAmountKopiyky: amount,
		UahRateMicros:    rate,
		AmountPeriod:     optText(string(t.AmountPeriod)),
	})
	if err != nil {
		return domain.Contract{}, err
	}
	return toDomain(row), nil
}

func (c *Contracts) SetUAHEquivalent(ctx context.Context, id uuid.UUID, eq domain.UAHEquivalent) (domain.Contract, bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return domain.Contract{}, false, err
	}
	amount, rate := eqColumns(&eq)
	row, err := q.SetContractUAHEquivalent(ctx, sqlcgen.SetContractUAHEquivalentParams{
		ID:               pgtype.UUID{Bytes: id, Valid: true},
		AssociationID:    associationID(ctx),
		UahAmountKopiyky: amount,
		UahRateMicros:    rate,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Contract{}, false, nil
	}
	if err != nil {
		return domain.Contract{}, false, err
	}
	return toDomain(row), true, nil
}

func eqColumns(eq *domain.UAHEquivalent) (amount, rate pgtype.Int8) {
	if eq == nil {
		return pgtype.Int8{}, pgtype.Int8{}
	}
	return pgtype.Int8{Int64: eq.AmountKopiyky, Valid: true}, pgtype.Int8{Int64: eq.Rate.Micros, Valid: true}
}

func (c *Contracts) Get(ctx context.Context, id uuid.UUID) (domain.Contract, error) {
	q, err := queries(ctx)
	if err != nil {
		return domain.Contract{}, err
	}
	row, err := q.GetContract(ctx, sqlcgen.GetContractParams{
		ID:            pgtype.UUID{Bytes: id, Valid: true},
		AssociationID: associationID(ctx),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Contract{}, domain.ErrContractNotFound
	}
	if err != nil {
		return domain.Contract{}, err
	}
	return toDomain(row), nil
}

func (c *Contracts) List(ctx context.Context, filter ports.ContractFilter, after *ports.ContractKey, limit int) ([]domain.Contract, error) {
	// limit is bounded by app.MaxPageSize, so it fits int32.
	arg := sqlcgen.ListContractsParams{
		RowLimit:             int32(limit),
		AssociationID:        associationID(ctx),
		MissingUahEquivalent: filter.MissingUAHEquivalent,
	}
	if after != nil {
		arg.AfterCreatedAt = pgtype.Timestamptz{Time: after.CreatedAt, Valid: true}
		arg.AfterID = pgtype.UUID{Bytes: after.ID, Valid: true}
	}
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListContracts(ctx, arg)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Contract, len(rows))
	for i, r := range rows {
		out[i] = toDomain(r)
	}
	return out, nil
}

func toDate(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}

func toDomain(r sqlcgen.Contract) domain.Contract {
	c := domain.Contract{
		ID: r.ID.Bytes,
		ContractTerms: domain.ContractTerms{
			Counterparty: r.Counterparty,
			AmountCents:  r.AmountCents,
			Currency:     domain.Currency(r.Currency),
			SignedAt:     r.SignedAt.Time,
			AmountPeriod: domain.AmountPeriod(r.AmountPeriod.String),
		},
		CreatedAt: r.CreatedAt.Time,
		UpdatedAt: r.UpdatedAt.Time,
	}
	if r.EndsAt.Valid {
		end := r.EndsAt.Time
		c.EndsAt = &end
	}
	if r.UahAmountKopiyky.Valid && r.UahRateMicros.Valid {
		c.UAHEquivalent = &domain.UAHEquivalent{
			AmountKopiyky: r.UahAmountKopiyky.Int64,
			Rate: domain.Rate{
				Currency: c.Currency,
				Day:      c.SignedAt,
				Micros:   r.UahRateMicros.Int64,
			},
		}
	}
	return c
}

// associationID is the association the repository call is scoped to.
func associationID(ctx context.Context) pgtype.UUID {
	return pgtype.UUID{Bytes: ports.AssociationFrom(ctx), Valid: true}
}
