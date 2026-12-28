package ports

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// ErrFileNotFound means no stored file has the id.
var ErrFileNotFound = errors.New("governance: file not found")

// ErrChecksumMismatch means the storage reports a sha256 other than the one
// computed while streaming the upload (ADR-0005); nothing is kept.
var ErrChecksumMismatch = errors.New("governance: storage sha256 differs from the uploaded bytes")

// ErrStorageFull and ErrAccessLost are the two causes of an unavailable storage a person has to act on: no
// space left, and a consent that no longer works. They come from Unavailable.
var (
	ErrStorageFull = errors.New("governance: the storage is full")
	ErrAccessLost  = errors.New("governance: access to the storage is lost")
)

// ErrFileExists means UploadAs was given an id a stored file already has.
var ErrFileExists = errors.New("governance: a file with this id already exists")

// ErrFileRefused means the storage will never let this file be downloaded. It comes from Unavailable.
var ErrFileRefused = errors.New("governance: the storage refuses to download the file")

// Unavailable is storage_unavailable that also answers errors.Is(err, cause).
func Unavailable(cause error) error {
	return fmt.Errorf("%w: %w", cause, &domain.DomainError{Code: domain.CodeStorageUnavailable})
}

// StorageHold takes, on the transaction in ctx, a share lock that keeps the association's storage connection and
// its move as they are until the transaction ends. It returns the connected account and whether files are being
// moved to another one.
type StorageHold func(ctx context.Context, association uuid.UUID) (account string, moving bool, err error)

// StoredFile is a file as the storage holds it after an upload.
type StoredFile struct {
	ID        string // storage file id, never empty
	Revision  string // storage revision id, never empty
	SHA256    string // lowercase hex of the uploaded bytes
	Size      int64
	MediaType string
}

// FileStatus is a stored file plus the state the storage reports for it.
type FileStatus struct {
	StoredFile
	Trashed  bool
	ReadOnly bool
}

// Folder is one folder on the way to a stored file. Key finds it again whatever a person renamed it to;
// Name is what a new one is called.
type Folder struct {
	Key  string
	Name string
}

// FilesResolver yields the storage of one association. A nil Files with a nil error means the
// association has no storage.
type FilesResolver func(ctx context.Context, association uuid.UUID) (Files, error)

// Files is the association-owned file storage (ADR-0005). An unavailable
// storage answers *domain.DomainError{Code: domain.CodeStorageUnavailable}
// from every method and changes nothing.
type Files interface {
	// Upload streams body to the storage, computing its sha256 on the way,
	// and fails with ErrChecksumMismatch when the storage reports another one.
	// The file goes to the folder at the end of path, outermost first; what is
	// missing on the way is created. An empty path is the storage's root.
	Upload(ctx context.Context, path []Folder, name, mediaType string, body io.Reader) (StoredFile, error)
	// ReserveID returns a new file id for UploadAs.
	ReserveID(ctx context.Context) (string, error)
	// UploadAs is Upload under an id from ReserveID; ErrFileExists when a file has it already.
	UploadAs(ctx context.Context, id string, path []Folder, name, mediaType string, body io.Reader) (StoredFile, error)
	// Locate reports the file's name and the folders it lies in below the storage's root, outermost first, as
	// the storage has them now. A folder spilno did not make ends the path.
	Locate(ctx context.Context, id string) (name string, path []Folder, err error)
	// Open streams back the stored bytes; the caller closes the reader.
	Open(ctx context.Context, id string) (io.ReadCloser, error)
	// Stat reports the file as the storage sees it now.
	Stat(ctx context.Context, id string) (FileStatus, error)
	// SetReadOnly forbids changing the file's content; idempotent.
	SetReadOnly(ctx context.Context, id string) error
	// Untrash restores a trashed file; a no-op on a file that is not trashed.
	Untrash(ctx context.Context, id string) error
	// CheckRoot answers ErrFileNotFound when the storage's root folder is gone or in the trash.
	CheckRoot(ctx context.Context) error
	// Remove deletes the file; idempotent, a file that is not there is not an error.
	Remove(ctx context.Context, id string) error
	// TrashFolder moves the folder at the end of path to the storage's trash with everything in it, and
	// those of the files that lie elsewhere. What is not there is not an error; nothing is created.
	TrashFolder(ctx context.Context, path []Folder, files []string) error
}
