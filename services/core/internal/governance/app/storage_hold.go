package app

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// holdStorage keeps the storage connection as it is until the transaction in ctx ends. Call it before any lock of a
// document or a protocol. With no hold wired there is no account and no move.
func holdStorage(ctx context.Context, hold ports.StorageHold, association uuid.UUID) (account string, moving bool, err error) {
	if hold == nil {
		return "", false, nil
	}
	return hold(ctx, association)
}

// holdWritable and holdSame are the pair every upload takes: the first before the bytes go to the storage, the
// second as the first statement of the transaction that records them.
//
// holdWritable returns the connected account, or storage_moving while the files are being moved.
func holdWritable(ctx context.Context, hold ports.StorageHold, association uuid.UUID) (string, error) {
	account, moving, err := holdStorage(ctx, hold, association)
	if err == nil && moving {
		err = &domain.DomainError{Code: domain.CodeStorageMoving}
	}
	return account, err
}

// holdSame also refuses, as storage_unavailable, an account other than the one that took the bytes.
func holdSame(ctx context.Context, hold ports.StorageHold, association uuid.UUID, account string) error {
	now, err := holdWritable(ctx, hold, association)
	if err == nil && !strings.EqualFold(strings.TrimSpace(now), strings.TrimSpace(account)) {
		err = &domain.DomainError{Code: domain.CodeStorageUnavailable}
	}
	return err
}
