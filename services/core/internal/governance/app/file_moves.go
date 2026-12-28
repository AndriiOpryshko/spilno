package app

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/drivemove"
)

// Why CopyFiles stopped before everything readable was copied; the contract's StorageMoveProblem.
const (
	MoveSourceAccessLost   = "source_access_lost"
	MoveTargetAccessLost   = "target_access_lost"
	MoveTargetFull         = "target_full"
	MoveStorageUnavailable = "storage_unavailable"
)

// Why one file cannot be copied; the reason of UnreadableFile.
const (
	fileMissing = "missing"
	fileChanged = "changed"
	fileRefused = "refused" // the storage does not let it be downloaded
)

// copyRounds bounds how often CopyFiles copies again what did not check out before it backs off.
const copyRounds = 3

// MoveError is why a move cannot go on now; trying again later may help. Log Code and FileID only.
type MoveError struct {
	Code   string
	FileID uuid.UUID // the file being copied; zero when none
	cause  error
}

func (e *MoveError) Error() string { return "governance: move stopped: " + e.Code }

func (e *MoveError) Unwrap() error { return e.cause }

// stoppedError carries the caller's own refusal out of a transaction.
type stoppedError struct{ err error }

func (e stoppedError) Error() string { return e.err.Error() }

// errAgain sends a file to the next round.
var errAgain = errors.New("copy again")

// FileMoveService copies the association's files to another storage (repo ADR 0011). Every method but CopyFiles
// runs on the transaction in ctx.
type FileMoveService struct{ repo ports.FileMoveRepository }

func NewFileMoveService(repo ports.FileMoveRepository) *FileMoveService {
	return &FileMoveService{repo: repo}
}

// Total is the number and size of the association's files, without those left behind.
func (s *FileMoveService) Total(ctx context.Context, association uuid.UUID) (int, int64, error) {
	return s.repo.Total(ctx, association)
}

func (s *FileMoveService) Progress(ctx context.Context, association uuid.UUID) (p drivemove.Progress, err error) {
	if p.CopiedFiles, p.CopiedBytes, err = s.repo.Copied(ctx, association); err != nil {
		return p, err
	}
	all, err := s.repo.Problems(ctx, association)
	p.Unreadable = slices.DeleteFunc(all, func(f drivemove.File) bool { return f.Account != "" })
	return p, err
}

// Clear forgets the state of every file, or only of those with a problem so that they are tried again.
func (s *FileMoveService) Clear(ctx context.Context, association uuid.UUID, current string, problemsOnly bool) error {
	return s.repo.Clear(ctx, association, current, problemsOnly)
}

// Left are the files left behind.
func (s *FileMoveService) Left(ctx context.Context, association uuid.UUID) ([]drivemove.File, error) {
	all, err := s.repo.Problems(ctx, association)
	return slices.DeleteFunc(all, func(f drivemove.File) bool { return f.Account == "" }), err
}

// Leave accepts that files with a problem stay behind in account.
func (s *FileMoveService) Leave(ctx context.Context, association uuid.UUID, files []uuid.UUID, account string) error {
	return s.repo.Leave(ctx, association, files, account)
}

// Switch points the files at their copies, moving from one account to another, and returns how many stay left in
// from; files left in to are its own again. A file with neither a copy nor that mark is drivemove.ErrFilesNotMoved
// and nothing changes. The caller holds the lock that keeps uploads out.
func (s *FileMoveService) Switch(ctx context.Context, association uuid.UUID, from, to string) (left int, err error) {
	n, err := s.repo.NotMoved(ctx, association)
	if err != nil {
		return 0, err
	}
	if n > 0 {
		return 0, drivemove.ErrFilesNotMoved
	}
	all, err := s.repo.Problems(ctx, association)
	if err != nil {
		return 0, err
	}
	for _, f := range all {
		if strings.EqualFold(f.Account, from) {
			left++
		}
	}
	return left, s.repo.Switch(ctx, association, to)
}

// CopyFiles copies from source to target every file that has no copy yet, then checks every copy. It opens its own
// transactions (db.InScope), and each that writes calls still first, which takes the share lock and refuses when
// this move is no longer running. nil means nothing is left to copy, though some files may have a problem.
// Otherwise it returns ctx's error, still's error as it is, or a *MoveError.
func (s *FileMoveService) CopyFiles(ctx context.Context, association uuid.UUID, source, target ports.Files,
	still func(context.Context) error,
) error {
	err := s.copyFiles(ctx, association, source, target, still)
	var (
		stopped stoppedError
		move    *MoveError
	)
	switch {
	case err == nil:
		return nil
	case errors.As(err, &stopped):
		return stopped.err
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.As(err, &move):
		return move
	}
	return &MoveError{Code: MoveStorageUnavailable, cause: err} // the database
}

func (s *FileMoveService) copyFiles(ctx context.Context, association uuid.UUID, source, target ports.Files,
	still func(context.Context) error,
) error {
	// A root that is deleted or in the trash is renewed by connecting the account again.
	err := target.CheckRoot(ctx)
	if errors.Is(err, ports.ErrFileNotFound) {
		return &MoveError{Code: MoveTargetAccessLost, cause: err}
	}
	if err != nil {
		return moveError(err, MoveTargetAccessLost)
	}
	for range copyRounds {
		var pending []ports.FileToMove
		err := db.InScope(ctx, func(ctx context.Context) (err error) {
			pending, err = s.repo.Pending(ctx, association)
			return err
		})
		if err != nil {
			return err
		}
		again := false
		for _, f := range pending {
			err := s.copyFile(ctx, association, source, target, still, f)
			if errors.Is(err, errAgain) {
				again = true
				continue
			}
			if move, ok := errors.AsType[*MoveError](err); ok {
				move.FileID = f.ID
			}
			if err != nil {
				return err
			}
		}
		lost, err := s.verify(ctx, association, target, still)
		if err != nil {
			return err
		}
		if !again && !lost {
			return nil
		}
	}
	return &MoveError{Code: MoveStorageUnavailable}
}

// copyFile copies one file. The new id is recorded before the upload, so a retry after a crash finds the first
// attempt instead of making a second file.
func (s *FileMoveService) copyFile(ctx context.Context, association uuid.UUID, source, target ports.Files,
	still func(context.Context) error, f ports.FileToMove,
) error {
	save := func(m ports.FileMove) error {
		m.FileID = f.ID
		return s.write(ctx, still, func(ctx context.Context) error { return s.repo.Save(ctx, association, m) })
	}
	problem := func(reason string) error {
		slog.WarnContext(ctx, "a file cannot be moved", "association_id", association, "file_id", f.ID, "reason", reason)
		return save(ports.FileMove{Problem: reason})
	}
	fromSource := func(err error) error {
		if errors.Is(err, ports.ErrFileNotFound) {
			return problem(fileMissing)
		}
		if errors.Is(err, ports.ErrFileRefused) {
			return problem(fileRefused)
		}
		return moveError(err, MoveSourceAccessLost)
	}
	fromTarget := func(err error) error { return moveError(err, MoveTargetAccessLost) }

	name, path, err := source.Locate(ctx, f.DriveFileID)
	if err != nil {
		return fromSource(err)
	}
	old, err := source.Stat(ctx, f.DriveFileID)
	if err != nil {
		return fromSource(err)
	}
	// No checksum is no evidence; the copy is checked against the record anyway.
	if old.SHA256 != "" && (old.SHA256 != f.SHA256 || old.Size != f.Size) {
		return problem(fileChanged)
	}
	id := f.ReservedID
	if id == "" {
		if id, err = target.ReserveID(ctx); err != nil {
			return fromTarget(err)
		}
	}
	// Written before every upload, so a move that was cancelled meanwhile stops here.
	if err := save(ports.FileMove{DriveFileID: id}); err != nil {
		return err
	}
	body, err := source.Open(ctx, f.DriveFileID)
	if err != nil {
		return fromSource(err)
	}
	defer body.Close()
	forget := func() error {
		return s.write(ctx, still, func(ctx context.Context) error { return s.repo.Delete(ctx, association, f.ID) })
	}
	stored, err := target.UploadAs(ctx, id, path, name, f.MediaType, body)
	switch {
	case errors.Is(err, ports.ErrFileExists):
		// An earlier attempt got there. A copy that is not right goes, and the next round takes a new id.
		st, err := target.Stat(ctx, id)
		if err != nil && !errors.Is(err, ports.ErrFileNotFound) {
			return fromTarget(err)
		}
		if err != nil || st.Trashed || st.SHA256 != f.SHA256 || st.Size != f.Size {
			if err := target.Remove(ctx, id); err != nil {
				return fromTarget(err)
			}
			if err := forget(); err != nil {
				return err
			}
			return errAgain
		}
		stored = st.StoredFile
	case errors.Is(err, ports.ErrChecksumMismatch):
		// The reserved id stays: the removal of what was stored may have failed, and the retry finds it then.
		return &MoveError{Code: MoveStorageUnavailable, cause: err}
	case err != nil:
		return fromTarget(err)
	}
	if stored.SHA256 != f.SHA256 || stored.Size != f.Size {
		if err := target.Remove(ctx, id); err != nil {
			return fromTarget(err)
		}
		return problem(fileChanged)
	}
	if old.ReadOnly {
		if err := target.SetReadOnly(ctx, id); err != nil {
			return fromTarget(err)
		}
	}
	return save(ports.FileMove{DriveFileID: id, DriveRevisionID: stored.Revision})
}

// verify looks at every copy in the new storage and forgets those that are not there as recorded; lost says there
// were some.
func (s *FileMoveService) verify(ctx context.Context, association uuid.UUID, target ports.Files,
	still func(context.Context) error,
) (lost bool, err error) {
	var copies []ports.FileCopy
	err = db.InScope(ctx, func(ctx context.Context) (err error) {
		copies, err = s.repo.Copies(ctx, association)
		return err
	})
	if err != nil {
		return false, err
	}
	for _, c := range copies {
		st, err := target.Stat(ctx, c.DriveFileID)
		if err != nil && !errors.Is(err, ports.ErrFileNotFound) {
			return false, moveError(err, MoveTargetAccessLost)
		}
		if err == nil && !st.Trashed && st.SHA256 == c.SHA256 && st.Size == c.Size {
			continue
		}
		lost = true
		if err := s.write(ctx, still, func(ctx context.Context) error { return s.repo.Delete(ctx, association, c.ID) }); err != nil {
			return false, err
		}
	}
	return lost, nil
}

// write runs fn in a transaction that still let through.
func (s *FileMoveService) write(ctx context.Context, still, fn func(context.Context) error) error {
	return db.InScope(ctx, func(ctx context.Context) error {
		if err := still(ctx); err != nil {
			return stoppedError{err}
		}
		return fn(ctx)
	})
}

// moveError names the cause of a failed storage call; lost is the code of that side's lost access.
func moveError(err error, lost string) error {
	code := MoveStorageUnavailable
	switch {
	case errors.Is(err, ports.ErrAccessLost):
		code = lost
	case errors.Is(err, ports.ErrStorageFull):
		code = MoveTargetFull
	}
	return &MoveError{Code: code, cause: err}
}
