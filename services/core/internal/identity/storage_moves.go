package identity

// The part of identity that outlives a request: the lock the storage's users take and the runner that moves the
// files to another account (repo ADR 0011).

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/google/uuid"
	"golang.org/x/oauth2"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/drivemove"
)

// HoldStorage keeps the association's connection and its move as they are until the transaction in ctx ends, and
// returns the connected account, "" without one, and whether the files are being moved. Every user of the storage
// takes it (governance's StorageHold).
func (m *Module) HoldStorage(ctx context.Context, association uuid.UUID) (account string, moving bool, err error) {
	if err := postgres.NewAssociations(m.pool).ShareLock(ctx, association); err != nil {
		return "", false, err
	}
	c, err := postgres.NewGoogleConnections(m.pool).Get(ctx, association)
	if err != nil && !errors.Is(err, ports.ErrGoogleConnectionNotFound) {
		return "", false, err
	}
	move, err := postgres.NewStorageMoves(m.pool).Get(ctx, association)
	if errors.Is(err, ports.ErrStorageMoveNotFound) {
		return c.AccountEmail, false, nil
	}
	return c.AccountEmail, move.State != ports.MoveProposed, err
}

// MoveTarget is the account an association's files are being moved to, read as GoogleStorage reads the connected one.
type MoveTarget struct{ m *Module }

// StorageMoveTarget is the accounts of the moves under way.
func (m *Module) StorageMoveTarget() MoveTarget { return MoveTarget{m} }

// GoogleStorage returns a new token source of the move's account and its folder, ErrGoogleNotConnected without a
// move. The cache of the connected accounts is left alone.
func (t MoveTarget) GoogleStorage(ctx context.Context, association uuid.UUID) (oauth2.TokenSource, string, error) {
	g := t.m.google
	if g == nil {
		return nil, "", ErrGoogleNotConfigured
	}
	move, err := postgres.NewStorageMoves(t.m.pool).Get(ctx, association)
	if errors.Is(err, ports.ErrStorageMoveNotFound) {
		return nil, "", ErrGoogleNotConnected
	}
	if err != nil {
		return nil, "", err
	}
	token, err := g.connections.OpenToken(move.Connection)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrGoogleTokenUnreadable, err)
	}
	tokenCtx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Timeout: tokenEndpointTimeout})
	return g.oauth.TokenSource(tokenCtx, &oauth2.Token{RefreshToken: token}), move.Connection.DriveRootFolderID, nil
}

// CopyFiles copies what is left of the association's files to the move's account. ctx carries db.WithScope; still
// runs first in every transaction that writes and refuses once the move is no longer running. It returns why it
// cannot go on now (the contract's StorageMoveProblem), or still's error.
type CopyFiles = func(ctx context.Context, association uuid.UUID, still func(context.Context) error) (problem string, err error)

const (
	moveRetryFirst = time.Second
	moveRetryMax   = 64 * time.Second
)

type moveRetry struct {
	at    time.Time
	delay time.Duration
}

// RunStorageMoves moves the files of every running move until ctx ends: one association and one file at a time, a
// healthy move to its end, a stuck one again after 1 s, 2 s … 64 s plus up to a second, at once when woken.
// Disabled associations wait. Files copied since the last attempt start the delays over.
// shortcut: one API process is assumed; two at once could leave a spare copy in the new account.
func (m *Module) RunStorageMoves(ctx context.Context, copyFiles CopyFiles) {
	if m.storage == nil {
		return
	}
	retries := map[uuid.UUID]moveRetry{}
	for ctx.Err() == nil {
		var next time.Time // of the earliest retry; zero: sleep until woken
		ids, err := AssociationIDs(ctx, m.pool)
		if err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "storage moves: list associations", "sqlstate", db.SQLState(err))
			next = time.Now().Add(moveRetryMax)
		}
		for _, id := range ids {
			r := retries[id]
			if time.Now().Before(r.at) {
				next = earlier(next, r.at)
				continue
			}
			again, progressed := m.moveOnce(ctx, id, copyFiles)
			if !again {
				delete(retries, id)
				continue
			}
			if progressed {
				r.delay = 0
			}
			r.delay = min(max(2*r.delay, moveRetryFirst), moveRetryMax)
			r.at = time.Now().Add(r.delay + rand.N(time.Second)) //nolint:gosec // jitter
			retries[id] = r
			next = earlier(next, r.at)
		}
		// Never longer than the longest retry: a change whose wake was lost is still seen.
		wait := moveRetryMax
		if !next.IsZero() {
			wait = min(wait, time.Until(next))
		}
		select {
		case <-ctx.Done():
		case <-m.storage.Woken():
			clear(retries)
		case <-time.After(wait):
		}
	}
}

func earlier(a, b time.Time) time.Time {
	if a.IsZero() || b.Before(a) {
		return b
	}
	return a
}

// moveOnce takes the association's running move as far as it goes now; again says to come back after a while,
// progressed that files got through.
func (m *Module) moveOnce(ctx context.Context, association uuid.UUID, copyFiles CopyFiles) (again, progressed bool) {
	// A panic here would end the API with the move half done, and end it again after every start.
	defer func() {
		if recover() != nil {
			// The stack and never the panic value, which may carry what it was working on.
			slog.ErrorContext(ctx, "storage move panicked", "association_id", association, "stack", string(debug.Stack()))
			again = true
		}
	}()
	err := m.move(ctx, association, copyFiles, &again, &progressed)
	switch {
	case err == nil, ctx.Err() != nil:
		return again, progressed
	case errors.Is(err, app.ErrMoveStopped), errors.Is(err, drivemove.ErrFilesNotMoved):
		return true, progressed // whatever changed is read again
	}
	slog.ErrorContext(ctx, "storage move failed", "association_id", association, "sqlstate", db.SQLState(err))
	return true, progressed
}

func (m *Module) move(ctx context.Context, association uuid.UUID, copyFiles CopyFiles, again, progressed *bool) error {
	var (
		move     ports.StorageMove
		disabled bool
		copied   int
	)
	err := db.InAssociation(ctx, m.pool, association, "", func(ctx context.Context) (err error) {
		if move, err = m.storage.Move(ctx, association); err != nil {
			return err
		}
		if disabled, _, err = postgres.DisabledState(ctx, association); err != nil {
			return err
		}
		p, err := m.storage.Progress(ctx, association)
		copied = p.CopiedFiles
		return err
	})
	if errors.Is(err, ports.ErrStorageMoveNotFound) || err == nil && move.State != ports.MoveRunning {
		return nil
	}
	if err != nil {
		return err
	}
	if disabled {
		*again = true
		return nil
	}
	id := move.Connection.ID
	// The history of the automatic switch is written under whoever started the move.
	scoped := db.WithScope(ctx, m.pool, association, move.StartedByEmail)
	stale := move.Problem != ""
	still := func(ctx context.Context) error {
		if err := postgres.NewAssociations(m.pool).ShareLock(ctx, association); err != nil {
			return err
		}
		if _, err := m.storage.Running(ctx, association, id); err != nil {
			return err
		}
		disabled, _, err := postgres.DisabledState(ctx, association)
		if err != nil {
			return err
		}
		if disabled {
			return app.ErrMoveStopped
		}
		if !stale {
			return nil
		}
		// A file got through since the problem: it is over.
		p, err := m.storage.Progress(ctx, association)
		if err != nil || p.CopiedFiles <= copied {
			return err
		}
		stale = false
		return m.storage.ClearProblem(ctx, move)
	}
	problem, err := copyFiles(scoped, association, still)
	if err != nil || problem != "" {
		// Read before the problem is saved; a failure to read only keeps the longer delay.
		_ = db.InAssociation(ctx, m.pool, association, "", func(ctx context.Context) error {
			p, err := m.storage.Progress(ctx, association)
			*progressed = err == nil && p.CopiedFiles > copied
			return err
		})
	}
	if err != nil {
		return err
	}
	if problem != "" {
		*again = true
		slog.WarnContext(ctx, "storage move waits", "association_id", association, "code", problem)
		return m.storage.SetProblem(scoped, association, id, problem)
	}
	// A disabled association is not switched: disabling takes the same lock, so the check holds until the commit.
	err = db.InScope(scoped, func(ctx context.Context) error {
		if err := m.lockAssociation(ctx, association); err != nil {
			return err
		}
		disabled, _, err := postgres.DisabledState(ctx, association)
		if err != nil {
			return err
		}
		if disabled {
			return app.ErrMoveStopped
		}
		return m.storage.FinishMove(ctx, association, id)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "storage move copied", "association_id", association)
	return nil
}
