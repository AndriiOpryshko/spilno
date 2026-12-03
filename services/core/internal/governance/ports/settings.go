package ports

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// SettingsRecord is the current revision of an association's settings with its register's next number.
type SettingsRecord struct {
	ID                uuid.UUID
	Settings          domain.AssociationSettings
	NextNumber        int // the number the next first print takes (ADR-0017)
	CreatedByMemberID uuid.UUID
	CreatedAt         time.Time
}

// SettingsRepository stores settings revisions and the protocol register on the transaction in ctx
// (db.InAssociation); every query filters by the association (ADR-0015).
type SettingsRepository interface {
	// Current returns the latest revision; false when nothing was saved.
	Current(ctx context.Context, association uuid.UUID) (SettingsRecord, bool, error)
	// Insert stores a new revision authored by the member; call it under the register lock.
	Insert(ctx context.Context, association, id uuid.UUID, s domain.AssociationSettings, by uuid.UUID) error
	// LockRegister takes the register's row lock until the transaction ends and returns its next number,
	// creating the register at start when the association has none.
	LockRegister(ctx context.Context, association uuid.UUID, start int) (int, error)
	// SetRegister sets the register's next number, creating the register when missing.
	SetRegister(ctx context.Context, association uuid.UUID, next int) error
}
