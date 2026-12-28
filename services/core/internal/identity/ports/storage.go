package ports

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// ErrStorageCodeRefused is returned when the provider does not accept the authorization code.
var ErrStorageCodeRefused = errors.New("identity: storage consent code refused")

// StorageGrant is what a completed storage consent gives.
type StorageGrant struct {
	AccountEmail      string
	RefreshToken      string
	Scopes            []string
	DriveRootFolderID string
}

// StorageConsent is the provider side of connecting the association's document storage.
type StorageConsent interface {
	AuthURL(state string) string
	// Complete returns ErrStorageCodeRefused when the provider refuses the code.
	Complete(ctx context.Context, code string) (StorageGrant, error)
}

// ErrStorageMoveNotFound is returned when the association has no move to another account.
var ErrStorageMoveNotFound = errors.New("identity: no storage move")

// The states of a move (repo ADR 0011); the contract's StorageMoveState.
const (
	MoveProposed  = "proposed"
	MoveRunning   = "running"
	MoveAttention = "attention"
)

// StorageMove is a change of the association's Drive account under way: the new account waits here.
type StorageMove struct {
	Connection     GoogleConnection // of the new account; MovedFrom and CreatedAt are not used
	State          string
	Problem        string // why it does not advance now; "" none
	StartedBy      uuid.UUID
	StartedByEmail string // "" before the start
}

// StorageMoveRepository keeps the move of an association, on the transaction in ctx or one of its own.
type StorageMoveRepository interface {
	// Get returns ErrStorageMoveNotFound when there is none.
	Get(ctx context.Context, association uuid.UUID) (StorageMove, error)
	// Replace stores the move, replacing the one the association had.
	Replace(ctx context.Context, m StorageMove) error
	SetState(ctx context.Context, association uuid.UUID, state, problem string, startedBy uuid.UUID) error
	Delete(ctx context.Context, association uuid.UUID) error
}
