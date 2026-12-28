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

// Templates stores decision templates on the transaction in ctx.
type Templates struct{}

var _ ports.TemplateRepository = Templates{}

func NewTemplates() Templates { return Templates{} }

func (Templates) List(ctx context.Context, association uuid.UUID) ([]domain.DecisionTemplate, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListDecisionTemplates(ctx, uuidOf(association))
	if err != nil {
		return nil, err
	}
	out := make([]domain.DecisionTemplate, len(rows))
	for i, r := range rows {
		out[i] = templateOf(r)
	}
	return out, nil
}

func (Templates) Get(ctx context.Context, association, id uuid.UUID) (domain.DecisionTemplate, bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return domain.DecisionTemplate{}, false, err
	}
	r, err := q.GetDecisionTemplate(ctx, sqlcgen.GetDecisionTemplateParams{AssociationID: uuidOf(association), ID: uuidOf(id)})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.DecisionTemplate{}, false, nil
	}
	if err != nil {
		return domain.DecisionTemplate{}, false, err
	}
	return templateOf(sqlcgen.ListDecisionTemplatesRow(r)), true, nil
}

func (Templates) LockAndCount(ctx context.Context, association uuid.UUID) (int, error) {
	q, err := queries(ctx)
	if err != nil {
		return 0, err
	}
	if err := q.LockDecisionTemplateCount(ctx, uuidOf(association)); err != nil {
		return 0, err
	}
	n, err := q.CountDecisionTemplates(ctx, uuidOf(association))
	return int(n), err
}

func (Templates) Insert(ctx context.Context, association uuid.UUID, t domain.DecisionTemplate) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return q.InsertDecisionTemplate(ctx, sqlcgen.InsertDecisionTemplateParams{
		ID: uuidOf(t.ID), AssociationID: uuidOf(association), Revision: int32(t.Revision), //nolint:gosec // 1 on insert
		Name: t.Name, Context: t.Context, Report: sampleTextOf(t.Report), Motion: sampleTextOf(t.Motion), Decision: sampleTextOf(t.Decision),
		SharePart: int8Of(t.SharePart), ShareWhole: int8Of(t.ShareWhole),
		BasisDocumentID: chairOf(t.BasisDocumentID), ChangedByMemberID: uuidOf(t.ChangedByMemberID),
	})
}

func (Templates) Update(ctx context.Context, association uuid.UUID, t domain.DecisionTemplate) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	n, err := q.UpdateDecisionTemplate(ctx, sqlcgen.UpdateDecisionTemplateParams{
		ID: uuidOf(t.ID), AssociationID: uuidOf(association), Revision: int32(t.Revision), //nolint:gosec // the stored int4
		Name: t.Name, Context: t.Context, Report: sampleTextOf(t.Report), Motion: sampleTextOf(t.Motion), Decision: sampleTextOf(t.Decision),
		SharePart: int8Of(t.SharePart), ShareWhole: int8Of(t.ShareWhole),
		BasisDocumentID: chairOf(t.BasisDocumentID), ChangedByMemberID: uuidOf(t.ChangedByMemberID),
	})
	return n == 1, err
}

func (Templates) Hold(ctx context.Context, association, id uuid.UUID) (string, bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return "", false, err
	}
	name, err := q.HoldDecisionTemplate(ctx, sqlcgen.HoldDecisionTemplateParams{AssociationID: uuidOf(association), ID: uuidOf(id)})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return name, err == nil, err
}

func (Templates) Delete(ctx context.Context, association, id uuid.UUID, revision int) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	n, err := q.DeleteDecisionTemplate(ctx, sqlcgen.DeleteDecisionTemplateParams{
		AssociationID: uuidOf(association), ID: uuidOf(id), Revision: int32(revision), //nolint:gosec // the stored int4
	})
	return n == 1, err
}

func templateOf(r sqlcgen.ListDecisionTemplatesRow) domain.DecisionTemplate {
	return domain.DecisionTemplate{
		ID: r.ID.Bytes, Revision: int(r.Revision), Name: r.Name, Context: r.Context,
		Report: r.Report.String, Motion: r.Motion.String, Decision: r.Decision.String,
		SharePart: int8Ptr(r.SharePart), ShareWhole: int8Ptr(r.ShareWhole),
		BasisDocumentID: chairPtr(r.BasisDocumentID), ChangedByMemberID: r.ChangedByMemberID.Bytes,
	}
}

// sampleTextOf is a text of a sample as it is stored: NULL for none.
func sampleTextOf(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
