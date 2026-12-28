package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// Settings stores association settings revisions and the protocol register on the transaction in ctx.
type Settings struct{}

var _ ports.SettingsRepository = Settings{}

func NewSettings() Settings { return Settings{} }

func (Settings) Current(ctx context.Context, association uuid.UUID) (ports.SettingsRecord, bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return ports.SettingsRecord{}, false, err
	}
	r, err := q.GetCurrentSettings(ctx, uuidOf(association))
	if errors.Is(err, pgx.ErrNoRows) {
		return ports.SettingsRecord{}, false, nil
	}
	if err != nil {
		return ports.SettingsRecord{}, false, err
	}
	return ports.SettingsRecord{
		ID: uuid.UUID(r.ID.Bytes),
		Settings: domain.AssociationSettings{
			MeetingForm: r.MeetingForm, Signers: r.Signers, RegisterStartNumber: int(r.RegisterStartNumber),
		},
		NextNumber: int(r.NextNumber), CreatedByMemberID: uuid.UUID(r.CreatedByMemberID.Bytes), CreatedAt: r.CreatedAt.Time.UTC(),
	}, true, nil
}

func (Settings) Insert(ctx context.Context, association, id uuid.UUID, s domain.AssociationSettings, by uuid.UUID) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return q.InsertSettings(ctx, sqlcgen.InsertSettingsParams{
		ID: uuidOf(id), AssociationID: uuidOf(association), MeetingForm: s.MeetingForm, Signers: s.Signers,
		RegisterStartNumber: int32(s.RegisterStartNumber), CreatedByMemberID: pgtype.UUID{Bytes: by, Valid: by != uuid.Nil}, // Nil is NULL
	})
}

func (Settings) LockRegister(ctx context.Context, association uuid.UUID, start int) (int, error) {
	q, err := queries(ctx)
	if err != nil {
		return 0, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return 0, err
	}
	if err := q.EnsureProtocolRegister(ctx, sqlcgen.EnsureProtocolRegisterParams{
		ID: uuidOf(id), AssociationID: uuidOf(association), NextNumber: int32(start),
	}); err != nil {
		return 0, err
	}
	n, err := q.LockProtocolRegister(ctx, uuidOf(association))
	return int(n), err
}

func (Settings) SetRegister(ctx context.Context, association uuid.UUID, next int) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	return q.SetProtocolRegister(ctx, sqlcgen.SetProtocolRegisterParams{
		ID: uuidOf(id), AssociationID: uuidOf(association), NextNumber: int32(next),
	})
}

func (Settings) LargestNumber(ctx context.Context, association uuid.UUID) (int, error) {
	q, err := queries(ctx)
	if err != nil {
		return 0, err
	}
	n, err := q.LargestProtocolNumber(ctx, uuidOf(association))
	return int(n), err
}

func (Settings) NumberTaken(ctx context.Context, association, protocol uuid.UUID, number int) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	taken, err := q.ProtocolNumberTaken(ctx, sqlcgen.ProtocolNumberTakenParams{
		AssociationID: uuidOf(association), ProtocolID: uuidOf(protocol), Number: int32(number), //nolint:gosec // the contract caps it
	})
	return taken.Bool, err
}
