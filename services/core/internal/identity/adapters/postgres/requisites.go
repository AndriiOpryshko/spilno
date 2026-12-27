package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// Requisites implements ports.RequisitesRepository.
type Requisites struct{}

var _ ports.RequisitesRepository = Requisites{}

func (Requisites) Requisites(ctx context.Context, association uuid.UUID) (domain.Requisites, error) {
	tx, err := db.From(ctx)
	if err != nil {
		return domain.Requisites{}, err
	}
	r, err := sqlcgen.New(tx).GetRequisites(ctx, pgtype.UUID{Bytes: association, Valid: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Requisites{}, nil
	}
	return domain.Requisites{Phone: r.Phone.String, Email: r.Email.String, IBAN: r.Iban.String, BankName: r.BankName.String}, err
}

func (Requisites) SaveRequisites(ctx context.Context, association uuid.UUID, r domain.Requisites) error {
	tx, err := db.From(ctx)
	if err != nil {
		return err
	}
	text := func(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
	return sqlcgen.New(tx).SaveRequisites(ctx, sqlcgen.SaveRequisitesParams{
		AssociationID: pgtype.UUID{Bytes: association, Valid: true},
		Phone:         text(r.Phone), Email: text(r.Email), Iban: text(r.IBAN), BankName: text(r.BankName),
	})
}
