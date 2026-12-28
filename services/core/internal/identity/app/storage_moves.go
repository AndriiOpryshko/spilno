package app

// A change of the Drive account while files exist (repo ADR 0011): what a person does with a move and what the
// runner records of it. Every change takes the association's lock first.

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/drivemove"
)

// ErrMoveStopped is what a running copy is refused with once its move is cancelled, replaced or no longer running.
var ErrMoveStopped = errors.New("identity: the storage move is no longer running")

// StorageStatus is the connection with what is known of a change of its account.
type StorageStatus struct {
	Connection *ports.GoogleConnection // nil while nothing is connected
	HasFiles   bool
	Move       *ports.StorageMove // nil without one; the four below are of it
	FilesTotal int
	BytesTotal int64
	Progress   drivemove.Progress
	Left       []drivemove.File
}

// Status reads the connection, the move and the files left behind.
func (s *StorageConnections) Status(ctx context.Context, association uuid.UUID) (out StorageStatus, err error) {
	err = s.inTx(ctx, func(ctx context.Context) error {
		// The move is read before the connection, so an answer never shows the old account with no move after a
		// switch: each statement sees what is committed by then. A move gone meanwhile is corrected by the next poll.
		m, moveErr := s.moves.Get(ctx, association)
		if moveErr != nil && !errors.Is(moveErr, ports.ErrStorageMoveNotFound) {
			return moveErr
		}
		c, err := s.repo.Get(ctx, association)
		if errors.Is(err, ports.ErrGoogleConnectionNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		out.Connection = &c
		if out.HasFiles, err = s.members.HasFiles(ctx, association); err != nil {
			return err
		}
		if out.Left, err = s.members.LeftFiles(ctx, association); err != nil {
			return err
		}
		if moveErr != nil {
			return nil
		}
		out.Move = &m
		// Left in the connected account: accepted by a completion that has not switched yet, so not left.
		out.Left = slices.DeleteFunc(out.Left, func(f drivemove.File) bool { return sameAccount(f.Account, c.AccountEmail) })
		if out.FilesTotal, out.BytesTotal, err = s.members.StoredFiles(ctx, association); err != nil {
			return err
		}
		out.Progress, err = s.members.MoveProgress(ctx, association)
		return err
	})
	return out, err
}

// lockedMove takes the association's lock and reads the move; identity.storage_move_not_found without one.
func (s *StorageConnections) lockedMove(ctx context.Context, association uuid.UUID) (ports.StorageMove, error) {
	if err := s.lock(ctx, association); err != nil {
		return ports.StorageMove{}, err
	}
	m, err := s.moves.Get(ctx, association)
	if errors.Is(err, ports.ErrStorageMoveNotFound) {
		return m, &domain.CodedError{Code: domain.CodeStorageMoveNotFound}
	}
	return m, err
}

// StartMove starts copying to the proposed account, or tries the unreadable files again, those accepted by a
// completion that has not switched yet among them; on a running move it does nothing. email is the account the
// person confirmed.
func (s *StorageConnections) StartMove(ctx context.Context, account, association uuid.UUID, email string) error {
	err := s.inTx(ctx, func(ctx context.Context) error {
		m, err := s.lockedMove(ctx, association)
		if err != nil {
			return err
		}
		if !sameAccount(m.Connection.AccountEmail, email) {
			return &domain.CodedError{Code: domain.CodeStorageMoveChanged}
		}
		if m.State == ports.MoveRunning {
			return nil
		}
		first := m.State == ports.MoveProposed
		startedBy := m.StartedBy // a check again keeps who started the move
		if first {
			// The roster may have changed since the consent.
			if err := s.refusePersonal(ctx, association, m.Connection.AccountEmail); err != nil {
				return err
			}
			startedBy = account
		}
		if err := s.clearMove(ctx, association, !first); err != nil {
			return err
		}
		if err := s.moves.SetState(ctx, association, ports.MoveRunning, "", startedBy); err != nil {
			return err
		}
		if !first {
			return nil
		}
		return s.record(ctx, association, "storage", "changed", nil,
			map[string]any{"storage_move_to": m.Connection.AccountEmail})
	})
	s.Wake() // also after an error: a commit with an unknown outcome may have landed
	return err
}

// clearMove forgets the copies and problems of the move, or only the problems, and the files a completion accepted.
func (s *StorageConnections) clearMove(ctx context.Context, association uuid.UUID, problemsOnly bool) error {
	current, err := s.repo.Get(ctx, association)
	if err != nil {
		return err
	}
	return s.members.ClearMove(ctx, association, current.AccountEmail, problemsOnly)
}

// CancelMove forgets the new account with its token and the record of the copies; nothing is deleted on any Drive.
func (s *StorageConnections) CancelMove(ctx context.Context, association uuid.UUID) error {
	return s.inTx(ctx, func(ctx context.Context) error {
		m, err := s.lockedMove(ctx, association)
		if err != nil {
			return err
		}
		if err := s.moves.Delete(ctx, association); err != nil {
			return err
		}
		if err := s.clearMove(ctx, association, false); err != nil {
			return err
		}
		if m.State == ports.MoveProposed {
			return nil
		}
		return s.record(ctx, association, "storage", "changed",
			map[string]any{"storage_move_to": m.Connection.AccountEmail}, nil)
	})
}

// CompleteMove accepts the unreadable files of a move that waits on them, files being exactly those the person saw,
// and sends the move back to the runner: the copies were checked long ago, so the switch follows another check.
//
// A file is accepted by marking it left in the account connected now. Such rows exist only between a completion and
// its switch, because a switch frees the rows left in the account it moves to; so whatever else ends or restarts the
// move deletes them (clearMove).
func (s *StorageConnections) CompleteMove(ctx context.Context, account, association uuid.UUID, email string, files []uuid.UUID) error {
	err := s.inTx(ctx, func(ctx context.Context) error {
		m, err := s.lockedMove(ctx, association)
		if err != nil {
			return err
		}
		changed := &domain.CodedError{Code: domain.CodeStorageMoveChanged}
		if m.State != ports.MoveAttention || !sameAccount(m.Connection.AccountEmail, email) {
			return changed
		}
		p, err := s.members.MoveProgress(ctx, association)
		if err != nil {
			return err
		}
		seen := map[uuid.UUID]bool{}
		for _, id := range files {
			seen[id] = true
		}
		if len(seen) != len(files) || len(seen) != len(p.Unreadable) {
			return changed
		}
		for _, f := range p.Unreadable {
			if !seen[f.FileID] {
				return changed
			}
		}
		current, err := s.repo.Get(ctx, association)
		if err != nil {
			return err
		}
		if err := s.members.LeaveFiles(ctx, association, files, current.AccountEmail); err != nil {
			return err
		}
		// The history of the switch is written under whoever accepted the loss.
		return s.moves.SetState(ctx, association, ports.MoveRunning, "", account)
	})
	s.Wake() // also after an error: a commit with an unknown outcome may have landed
	return err
}

// switchTo makes the move's account the connected one, on the transaction in ctx that holds the lock.
func (s *StorageConnections) switchTo(ctx context.Context, m ports.StorageMove) error {
	association := m.Connection.AssociationID
	current, err := s.repo.Get(ctx, association)
	if err != nil {
		return err
	}
	left, err := s.members.SwitchFiles(ctx, association, current.AccountEmail, m.Connection.AccountEmail)
	if err != nil {
		return err
	}
	next := m.Connection
	next.MovedFrom = current.AccountEmail
	if next.ID, err = uuid.NewV7(); err != nil {
		return err
	}
	// The old account's token goes with its row.
	if err := s.repo.Replace(ctx, next); err != nil {
		return err
	}
	if err := s.moves.Delete(ctx, association); err != nil {
		return err
	}
	after := map[string]any{"storage_account": next.AccountEmail}
	if left > 0 {
		after["files_left_behind"] = int64(left)
	}
	return s.record(ctx, association, "storage", "changed", map[string]any{"storage_account": current.AccountEmail}, after)
}

// FinishMove is the end of a copy of the move with this id: the switch, or attention while some files could not be
// read. drivemove.ErrFilesNotMoved means there is more to copy.
func (s *StorageConnections) FinishMove(ctx context.Context, association, move uuid.UUID) error {
	return s.inTx(ctx, func(ctx context.Context) error {
		if err := s.lock(ctx, association); err != nil {
			return err
		}
		m, err := s.Running(ctx, association, move)
		if err != nil {
			return err
		}
		p, err := s.members.MoveProgress(ctx, association)
		if err != nil {
			return err
		}
		if len(p.Unreadable) > 0 {
			return s.moves.SetState(ctx, association, ports.MoveAttention, "", m.StartedBy)
		}
		return s.switchTo(ctx, m)
	})
}

// Running is the move with this id while it is running, else ErrMoveStopped.
func (s *StorageConnections) Running(ctx context.Context, association, move uuid.UUID) (ports.StorageMove, error) {
	m, err := s.moves.Get(ctx, association)
	if errors.Is(err, ports.ErrStorageMoveNotFound) {
		return m, ErrMoveStopped
	}
	if err == nil && (m.Connection.ID != move || m.State != ports.MoveRunning) {
		err = ErrMoveStopped
	}
	return m, err
}

// SetProblem saves why the running move does not advance; nothing when that is saved already. ClearProblem forgets it.
func (s *StorageConnections) SetProblem(ctx context.Context, association, move uuid.UUID, problem string) error {
	return s.inTx(ctx, func(ctx context.Context) error {
		m, err := s.Running(ctx, association, move)
		if err != nil || m.Problem == problem {
			return err
		}
		if err := s.lock(ctx, association); err != nil {
			return err
		}
		// Read again under the lock: a cancel may have won.
		if m, err = s.Running(ctx, association, move); err != nil {
			return err
		}
		return s.moves.SetState(ctx, association, m.State, problem, m.StartedBy)
	})
}

// Wake tells the runner there may be something to do.
func (s *StorageConnections) Wake() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// Woken is what the runner waits on.
func (s *StorageConnections) Woken() <-chan struct{} { return s.wake }

// Move reads the move, on the transaction in ctx; ports.ErrStorageMoveNotFound without one.
func (s *StorageConnections) Move(ctx context.Context, association uuid.UUID) (ports.StorageMove, error) {
	return s.moves.Get(ctx, association)
}

// Progress is how far the move got, on the transaction in ctx.
func (s *StorageConnections) Progress(ctx context.Context, association uuid.UUID) (drivemove.Progress, error) {
	return s.members.MoveProgress(ctx, association)
}

// ClearProblem forgets the problem of m, on the transaction in ctx, which holds the share lock and has seen m running.
func (s *StorageConnections) ClearProblem(ctx context.Context, m ports.StorageMove) error {
	return s.moves.SetState(ctx, m.Connection.AssociationID, m.State, "", m.StartedBy)
}
