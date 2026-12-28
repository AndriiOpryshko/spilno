package identity

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
)

// RecordChange writes what changed between before and after to the history of changes, under the signed-in person,
// on the transaction in ctx. cmd/api passes it from governance; nil (a module built alone, as tests do) records
// nothing.
type RecordChange = func(ctx context.Context, association uuid.UUID, section, action string, before, after map[string]any) error

// RecordChanges wires the history of changes.
func (m *Module) RecordChanges(record RecordChange) { m.record = record }

func (m *Module) recordChange(ctx context.Context, association uuid.UUID, section, action string, before, after map[string]any) error {
	if m.record == nil {
		return nil
	}
	return m.record(ctx, association, section, action, before, after)
}

// AssociationIDs lists every association; the table has no policy.
func AssociationIDs(ctx context.Context, pool *pgxpool.Pool) ([]uuid.UUID, error) {
	return postgres.NewAssociations(pool).IDs(ctx)
}

func associationValues(name, edrpou, address string) map[string]any {
	return map[string]any{"association_name": name, "edrpou": edrpou, "address": address}
}

// updateAssociation runs on the transaction in ctx; the row is locked first, so the old values are the replaced ones.
func (m *Module) updateAssociation(ctx context.Context, id uuid.UUID, name, edrpou, address string) error {
	repo := postgres.NewAssociations(m.pool)
	oldName, oldEdrpou, oldAddress, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if err := repo.Update(ctx, id, name, edrpou, address); err != nil {
		return err
	}
	return m.recordChange(ctx, id, "association", "changed",
		associationValues(oldName, oldEdrpou, oldAddress), associationValues(name, edrpou, address))
}

// recordedRequisites records every save of the requisites.
type recordedRequisites struct {
	repo postgres.Requisites
	m    *Module
}

var _ ports.RequisitesRepository = recordedRequisites{}

func requisitesValues(r domain.Requisites) map[string]any {
	return map[string]any{"phone": r.Phone, "email": r.Email, "iban": r.IBAN, "bank_name": r.BankName}
}

func (s recordedRequisites) Requisites(ctx context.Context, association uuid.UUID) (domain.Requisites, error) {
	return s.repo.Requisites(ctx, association)
}

// SaveRequisites holds the association's row first, so two first saves cannot both read «empty».
func (s recordedRequisites) SaveRequisites(ctx context.Context, association uuid.UUID, r domain.Requisites) error {
	if _, _, _, err := postgres.NewAssociations(s.m.pool).Lock(ctx, association); err != nil {
		return err
	}
	old, err := s.repo.Requisites(ctx, association)
	if err != nil {
		return err
	}
	if err := s.repo.SaveRequisites(ctx, association, r); err != nil {
		return err
	}
	return s.m.recordChange(ctx, association, "requisites", "changed", requisitesValues(old), requisitesValues(r))
}

// lockAssociation holds the association's row until the transaction in ctx ends.
func (m *Module) lockAssociation(ctx context.Context, association uuid.UUID) error {
	_, _, _, err := postgres.NewAssociations(m.pool).Lock(ctx, association)
	return err
}
