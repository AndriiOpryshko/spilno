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
	// A missing register is created at 1; the caller's syncRegister then sets what it should say.
	if err := s.settings.repo.LockRegister(ctx, association, 1); err != nil {
		return 0, err
	}
	// Read under the lock, which saving the settings takes too.
	current, err := s.settings.Current(ctx, association)
	return current.Settings.RegisterStartNumber, err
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
