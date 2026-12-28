package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
)

// SettingsService reads and saves association settings (AC-42, sad Flow 12); every call runs on the
// transaction in ctx.
type SettingsService struct {
	repo   ports.SettingsRepository
	roster ports.RosterWriter
	now    func() time.Time
}

func NewSettingsService(repo ports.SettingsRepository, roster ports.RosterWriter) *SettingsService {
	return &SettingsService{repo: repo, roster: roster, now: time.Now}
}

// Current returns the current settings, or *domain.CodedFieldsError governance.settings_missing naming
// every setting when nothing was saved.
func (s *SettingsService) Current(ctx context.Context, association uuid.UUID) (ports.SettingsRecord, error) {
	rec, ok, err := s.repo.Current(ctx, association)
	if err != nil {
		return ports.SettingsRecord{}, err
	}
	if !ok {
		return ports.SettingsRecord{}, domain.AssociationSettings{}.CheckComplete()
	}
	return rec, nil
}

// Save stores in as the new current revision, authored by the signed-in member; by no one when the admin off the
// board saves. Every invalid or missing
// setting comes back at once as *domain.CodedFieldsError governance.settings_invalid; a new start number
// while a protocol or a PDF has a number, or the register moved past the start, is *domain.DomainError governance.register_start_locked
// (ADR-0017). Either refusal saves nothing.
func (s *SettingsService) Save(ctx context.Context, association uuid.UUID, in domain.AssociationSettings) (ports.SettingsRecord, error) {
	if err := in.Validate(); err != nil {
		return ports.SettingsRecord{}, err
	}
	// The register's row lock orders this save after a concurrent numbering, which moves next_number.
	// The first save creates the register, so concurrent first saves queue on its lock too.
	next, err := s.repo.LockRegister(ctx, association, in.RegisterStartNumber)
	if err != nil {
		return ports.SettingsRecord{}, err
	}
	current, hasCurrent, err := s.repo.Current(ctx, association)
	if err != nil {
		return ports.SettingsRecord{}, err
	}
	largest, err := s.repo.LargestNumber(ctx, association)
	if err != nil {
		return ports.SettingsRecord{}, err
	}
	issued := hasCurrent && (largest > 0 || next != current.Settings.RegisterStartNumber)
	switch {
	case issued && in.RegisterStartNumber != current.Settings.RegisterStartNumber:
		return ports.SettingsRecord{}, &domain.DomainError{Code: domain.CodeRegisterStartLocked}
	case !issued:
		if err := s.repo.SetRegister(ctx, association, in.RegisterStartNumber); err != nil {
			return ports.SettingsRecord{}, err
		}
	}
	// uuid.Nil without a board entry, as for a roster revision; the guard let nobody else write.
	by, _, err := s.roster.ActorEntryID(ctx, association, kyivday.Today(s.now()))
	if err != nil {
		return ports.SettingsRecord{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return ports.SettingsRecord{}, err
	}
	if err := s.repo.Insert(ctx, association, id, in, by); err != nil {
		return ports.SettingsRecord{}, err
	}
	return s.Current(ctx, association)
}
