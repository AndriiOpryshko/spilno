package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// Layouts stores protocol layouts on the transaction in ctx.
type Layouts struct{}

var _ ports.LayoutRepository = Layouts{}

func NewLayouts() Layouts { return Layouts{} }

func (Layouts) List(ctx context.Context, association uuid.UUID) ([]ports.Layout, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListProtocolLayouts(ctx, uuidOf(association))
	if err != nil {
		return nil, err
	}
	out := make([]ports.Layout, len(rows))
	for i, r := range rows {
		out[i] = ports.Layout{
			ProtocolLayout: layoutOf(sqlcgen.GetProtocolLayoutRow{
				ID: r.ID, Revision: r.Revision, Name: r.Name, Body: r.Body, IsDefault: r.IsDefault, ChangedByMemberID: r.ChangedByMemberID,
			}),
			UsedByDrafts: int(r.UsedByDrafts),
		}
	}
	return out, nil
}

func (Layouts) Get(ctx context.Context, association, id uuid.UUID) (domain.ProtocolLayout, bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return domain.ProtocolLayout{}, false, err
	}
	r, err := q.GetProtocolLayout(ctx, sqlcgen.GetProtocolLayoutParams{AssociationID: uuidOf(association), ID: uuidOf(id)})
	return found(r, err)
}

func (Layouts) Default(ctx context.Context, association uuid.UUID) (domain.ProtocolLayout, bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return domain.ProtocolLayout{}, false, err
	}
	r, err := q.GetDefaultProtocolLayout(ctx, uuidOf(association))
	return found(sqlcgen.GetProtocolLayoutRow(r), err)
}

func found(r sqlcgen.GetProtocolLayoutRow, err error) (domain.ProtocolLayout, bool, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ProtocolLayout{}, false, nil
	}
	if err != nil {
		return domain.ProtocolLayout{}, false, err
	}
	return layoutOf(r), true, nil
}

func layoutOf(r sqlcgen.GetProtocolLayoutRow) domain.ProtocolLayout {
	return domain.ProtocolLayout{
		ID: r.ID.Bytes, Revision: int(r.Revision), Name: r.Name, Body: r.Body, IsDefault: r.IsDefault,
		ChangedByMemberID: r.ChangedByMemberID.Bytes,
	}
}

func (Layouts) Hold(ctx context.Context, association, id uuid.UUID) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	_, err = q.HoldProtocolLayout(ctx, sqlcgen.HoldProtocolLayoutParams{AssociationID: uuidOf(association), ID: uuidOf(id)})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (Layouts) Lock(ctx context.Context, association uuid.UUID) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return q.LockProtocolLayouts(ctx, uuidOf(association))
}

func (Layouts) Count(ctx context.Context, association uuid.UUID) (int, error) {
	q, err := queries(ctx)
	if err != nil {
		return 0, err
	}
	n, err := q.CountProtocolLayouts(ctx, uuidOf(association))
	return int(n), err
}

func (Layouts) Insert(ctx context.Context, association uuid.UUID, l domain.ProtocolLayout) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return q.InsertProtocolLayout(ctx, sqlcgen.InsertProtocolLayoutParams{
		ID: uuidOf(l.ID), AssociationID: uuidOf(association), Revision: int32(l.Revision), //nolint:gosec // 1 on insert
		Name: l.Name, Body: l.Body, IsDefault: l.IsDefault, ChangedByMemberID: uuidOf(l.ChangedByMemberID),
	})
}

func (Layouts) Update(ctx context.Context, association uuid.UUID, l domain.ProtocolLayout) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	n, err := q.UpdateProtocolLayout(ctx, sqlcgen.UpdateProtocolLayoutParams{
		AssociationID: uuidOf(association), ID: uuidOf(l.ID), Revision: int32(l.Revision), //nolint:gosec // the stored int4
		Name: l.Name, Body: l.Body, IsDefault: l.IsDefault, ChangedByMemberID: uuidOf(l.ChangedByMemberID),
	})
	return n > 0, err
}

func (Layouts) UnsetDefault(ctx context.Context, association, by uuid.UUID) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	_, err = q.UnsetDefaultProtocolLayout(ctx, sqlcgen.UnsetDefaultProtocolLayoutParams{AssociationID: uuidOf(association), ChangedByMemberID: uuidOf(by)})
	return err
}

func (Layouts) Delete(ctx context.Context, association, id uuid.UUID, revision int) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	n, err := q.DeleteProtocolLayout(ctx, sqlcgen.DeleteProtocolLayoutParams{AssociationID: uuidOf(association), ID: uuidOf(id), Revision: int32(revision)}) //nolint:gosec // the stored int4
	return n > 0, err
}
