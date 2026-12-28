package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// Registry reads the реєстр протоколів on the transaction in ctx.
type Registry struct{}

var _ ports.RegistryReader = Registry{}

func NewRegistry() Registry { return Registry{} }

func int8Of(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func optDateOf(v *time.Time) pgtype.Date {
	if v == nil {
		return pgtype.Date{}
	}
	return dateOf(*v)
}

func (Registry) Search(ctx context.Context, association uuid.UUID, f ports.RegistryFilter, after *ports.RegistryKey, limit int) ([]ports.RegistryDecision, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	// limit is bounded by app.MaxPageSize, so it fits int32.
	arg := sqlcgen.SearchRegistryDecisionsParams{
		AssociationID: uuidOf(association),
		Counterparty:  textOf(f.Counterparty), Subject: textOf(f.Subject),
		Amount: int8Of(f.Amount), AmountFrom: int8Of(f.AmountFrom), AmountTo: int8Of(f.AmountTo),
		DateFrom: optDateOf(f.DateFrom), DateTo: optDateOf(f.DateTo),
		RowLimit: int32(limit),
	}
	if after != nil {
		arg.AfterDate, arg.AfterID = dateOf(after.MeetingDate), uuidOf(after.ID)
	}
	rows, err := q.SearchRegistryDecisions(ctx, arg)
	if err != nil {
		return nil, err
	}
	out := make([]ports.RegistryDecision, len(rows))
	for i, r := range rows {
		d := ports.RegistryDecision{
			Key:        ports.RegistryKey{MeetingDate: r.MeetingDate.Time, ID: uuid.UUID(r.ID.Bytes)},
			ProtocolID: uuid.UUID(r.ProtocolID.Bytes), AgendaItemID: uuid.UUID(r.AgendaItemID.Bytes),
			Number: int(r.Number), PaperNumber: int(r.PaperNumber), Subject: r.Subject,
			Counterparty: textPtr(r.Counterparty), Currency: textPtr(r.Currency),
		}
		if r.AmountKopiyky.Valid {
			d.AmountKopiyky = &r.AmountKopiyky.Int64
		}
		out[i] = d
	}
	return out, nil
}

func (Registry) SignedProtocol(ctx context.Context, association, protocol uuid.UUID) (ports.SignedProtocol, bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return ports.SignedProtocol{}, false, err
	}
	rows, err := q.ListSignedSnapshots(ctx, sqlcgen.ListSignedSnapshotsParams{AssociationID: uuidOf(association), ProtocolID: uuidOf(protocol)})
	if err != nil || len(rows) == 0 {
		return ports.SignedProtocol{}, false, err
	}
	out := ports.SignedProtocol{ProtocolID: protocol, Number: int(rows[0].Number), Versions: make([]ports.SignedSnapshot, len(rows))}
	for i, r := range rows {
		out.Versions[i] = ports.SignedSnapshot{
			ID: uuid.UUID(r.ID.Bytes), PaperNumber: int(r.PaperNumber), MeetingDate: r.MeetingDate.Time, Payload: r.Snapshot,
		}
	}
	return out, true, nil
}
