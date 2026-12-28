package ports

import (
	"context"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/drivemove"
)

// FileToMove is a file with no copy and no problem yet.
type FileToMove struct {
	ID          uuid.UUID
	DriveFileID string
	SHA256      string // lowercase hex
	Size        int64
	MediaType   string
	ReservedID  string // of an upload already tried; "" before the first
}

// FileCopy is a file copied to the new account.
type FileCopy struct {
	ID          uuid.UUID
	DriveFileID string // in the new account
	SHA256      string
	Size        int64
}

// FileMove is the state of one file in a move; an empty string is not set.
type FileMove struct {
	FileID                                uuid.UUID
	DriveFileID, DriveRevisionID, Problem string
}

// FileMoveRepository keeps the copies of a move on the transaction in ctx. A file left behind in an earlier account
// stays recorded and takes no part in any method but Problems, Clear and Switch.
type FileMoveRepository interface {
	// Total is the number and size of the association's files, Copied of those copied.
	Total(ctx context.Context, association uuid.UUID) (files int, bytes int64, err error)
	Copied(ctx context.Context, association uuid.UUID) (files int, bytes int64, err error)
	// Problems are the files with a problem; Account is set on those left behind.
	Problems(ctx context.Context, association uuid.UUID) ([]drivemove.File, error)
	Pending(ctx context.Context, association uuid.UUID) ([]FileToMove, error)
	Copies(ctx context.Context, association uuid.UUID) ([]FileCopy, error)
	Save(ctx context.Context, association uuid.UUID, m FileMove) error
	Delete(ctx context.Context, association, file uuid.UUID) error
	// Clear forgets every file's state, or only that of the files with a problem, the files left in current
	// among them; those left in other accounts stay.
	Clear(ctx context.Context, association uuid.UUID, current string, problemsOnly bool) error
	// NotMoved counts the files with neither a copy nor a problem they are left behind with.
	NotMoved(ctx context.Context, association uuid.UUID) (int, error)
	// Leave marks those of files that have a problem as left in account.
	Leave(ctx context.Context, association uuid.UUID, files []uuid.UUID, account string) error
	// Switch forgets the files left in to, points every copied file at its copy and forgets those rows.
	Switch(ctx context.Context, association uuid.UUID, to string) error
}
