package app

import (
	"context"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// The number of a protocol (AC-100, AC-101, ADR-0024). Every change of a number holds the register's row lock, taken
// after the meeting's row and before the protocol's.

// lockRegister takes the register's lock and returns the first number of the settings with the register's next one.
func (s *DraftService) lockRegister(ctx context.Context, association uuid.UUID) (start, next int, err error) {
	current, err := s.settings.Current(ctx, association)
	if err != nil {
		return 0, 0, err
	}
	start = current.Settings.RegisterStartNumber
	next, err = s.settings.repo.LockRegister(ctx, association, start)
	return start, next, err
}

// takeNumber gives out the next free number: for a new draft, or for an old one without a number.
func (s *DraftService) takeNumber(ctx context.Context, association uuid.UUID) (int, error) {
	_, next, err := s.lockRegister(ctx, association)
	if err != nil {
		return 0, err
	}
	largest, err := s.settings.repo.LargestNumber(ctx, association)
	if err != nil {
		return 0, err
	}
	number := max(next, largest+1)
	return number, s.settings.repo.SetRegister(ctx, association, number+1)
}

// SetNumber gives the чернетка another number (AC-101). *domain.DomainError governance.protocol_number_taken for one
// another protocol has or another protocol's PDF carries; otherwise the errors of every change of a draft.
func (s *DraftService) SetNumber(ctx context.Context, association, protocolID uuid.UUID, number, revision int) (ProtocolView, error) {
	rec, err := s.record(ctx, association, protocolID)
	if err != nil {
		return ProtocolView{}, err
	}
	old := rec.Number
	var start, next int
	return s.change(ctx, association, &rec, revision,
		func(draftChange) error {
			if old != nil && *old == number {
				return errUnchanged
			}
			var err error
			if start, next, err = s.lockRegister(ctx, association); err != nil {
				return err
			}
			taken, err := s.settings.repo.NumberTaken(ctx, association, protocolID, number)
			if err != nil {
				return err
			}
			if taken {
				return &domain.DomainError{Code: domain.CodeProtocolNumberTaken}
			}
			rec.Number = &number
			return nil
		},
		// Numbering goes on from the largest number used: when the last one is given up (a typo put right), it is
		// counted anew, otherwise it only moves forward and a gap stays a gap.
		func() error {
			following := max(next, number+1)
			if old != nil && *old == next-1 {
				largest, err := s.settings.repo.LargestNumber(ctx, association)
				if err != nil {
					return err
				}
				following = max(start, largest+1)
			}
			return s.settings.repo.SetRegister(ctx, association, following)
		})
}
