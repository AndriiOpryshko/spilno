package app

import (
	"context"

	"github.com/google/uuid"
)

// The number of a protocol (AC-100, ADR-0024). protocols.number is its only holder. The register's row is the lock of
// everything that changes or orders numbers, taken after the meeting's row and before the protocols'; its next_number
// is kept equal to what nextNumber says.

// lockRegister takes the register's lock and returns the first number of the settings.
func (s *DraftService) lockRegister(ctx context.Context, association uuid.UUID) (int, error) {
	current, err := s.settings.Current(ctx, association)
	if err != nil {
		return 0, err
	}
	start := current.Settings.RegisterStartNumber
	_, err = s.settings.repo.LockRegister(ctx, association, start)
	return start, err
}

// nextNumber is the number the next protocol takes: the first of the settings, or one past the largest held.
func (s *DraftService) nextNumber(ctx context.Context, association uuid.UUID, start int) (int, error) {
	largest, err := s.settings.repo.LargestNumber(ctx, association)
	return max(start, largest+1), err
}

func (s *DraftService) syncRegister(ctx context.Context, association uuid.UUID, start int) error {
	next, err := s.nextNumber(ctx, association, start)
	if err != nil {
		return err
	}
	return s.settings.repo.SetRegister(ctx, association, next)
}
