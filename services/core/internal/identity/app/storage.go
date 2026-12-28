package app

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/drivemove"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
)

// ErrBadStorageState is returned when the state is unknown, foreign, expired or already used.
var ErrBadStorageState = errors.New("identity: storage consent state is not valid")

const storageStateTTL = 15 * time.Minute

// StorageMembers is the roster read the storage connection needs.
type StorageMembers interface {
	MemberSignInAddresses(ctx context.Context, association uuid.UUID) ([]string, error)
	CurrentMemberID(ctx context.Context, association uuid.UUID, email string, date time.Time) (uuid.UUID, bool, error)
	// HasFiles reports whether the association has at least one stored file.
	HasFiles(ctx context.Context, association uuid.UUID) (bool, error)

	// The files of a move to another account (governance), all on the transaction in ctx.
	StoredFiles(ctx context.Context, association uuid.UUID) (files int, bytes int64, err error)
	MoveProgress(ctx context.Context, association uuid.UUID) (drivemove.Progress, error)
	LeftFiles(ctx context.Context, association uuid.UUID) ([]drivemove.File, error)
	LeaveFiles(ctx context.Context, association uuid.UUID, files []uuid.UUID, account string) error
	ClearMove(ctx context.Context, association uuid.UUID, current string, problemsOnly bool) error
	SwitchFiles(ctx context.Context, association uuid.UUID, from, to string) (left int, err error)
}

type storageState struct {
	state       string
	association uuid.UUID
	expires     time.Time
}

// StorageConnections connects the association's document storage on behalf of a member.
type StorageConnections struct {
	consent     ports.StorageConsent
	members     StorageMembers
	connections *GoogleConnections
	repo        ports.GoogleConnectionRepository
	moves       ports.StorageMoveRepository
	personal    string // the one member address that may hold the storage; empty: none
	accountFree bool   // the files do not depend on the account: another one replaces the connection at once
	wake        chan struct{}

	lock   func(ctx context.Context, association uuid.UUID) error
	record func(ctx context.Context, association uuid.UUID, section, action string, before, after map[string]any) error

	now    func() time.Time
	inTx   func(ctx context.Context, fn func(ctx context.Context) error) error
	mu     sync.Mutex
	states map[uuid.UUID]storageState // account -> its one pending consent
}

func NewStorageConnections(consent ports.StorageConsent, members StorageMembers, connections *GoogleConnections,
	repo ports.GoogleConnectionRepository, moves ports.StorageMoveRepository) *StorageConnections {
	return &StorageConnections{consent: consent, members: members, connections: connections, repo: repo, moves: moves,
		wake: make(chan struct{}, 1), states: map[uuid.UUID]storageState{}, now: time.Now,
		inTx: func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) },
		lock: func(context.Context, uuid.UUID) error { return nil },
		record: func(context.Context, uuid.UUID, string, string, map[string]any, map[string]any) error {
			return nil
		}}
}

// SetClock replaces the clock «today» is taken from.
func (s *StorageConnections) SetClock(now func() time.Time) { s.now = now }

// SetTransactor replaces how the write of a completed connection is wrapped in one transaction.
func (s *StorageConnections) SetTransactor(inTx func(ctx context.Context, fn func(ctx context.Context) error) error) {
	s.inTx = inTx
}

// SetHistory wires the history of changes: lock holds the association until the write commits, so that two consents
// completed at once record truthfully, and record writes the entry.
func (s *StorageConnections) SetHistory(lock func(context.Context, uuid.UUID) error,
	record func(context.Context, uuid.UUID, string, string, map[string]any, map[string]any) error) {
	s.lock, s.record = lock, record
}

// AllowPersonal lets the member with this address keep the association's files on their own account.
func (s *StorageConnections) AllowPersonal(email string) { s.personal = strings.TrimSpace(email) }

// ReplaceAtOnce is for a storage whose files do not depend on the account (development's in-memory one).
func (s *StorageConnections) ReplaceAtOnce() { s.accountFree = true }

// Start returns the consent link; its single-use state is bound to the account and the association.
func (s *StorageConnections) Start(account, association uuid.UUID) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	state := base64.RawURLEncoding.EncodeToString(raw)
	now := time.Now()
	s.mu.Lock()
	if _, held := s.states[account]; !held {
		evictToCap(s.states, now, func(v storageState) time.Time { return v.expires })
	}
	s.states[account] = storageState{state: state, association: association, expires: now.Add(storageStateTTL)}
	s.mu.Unlock()
	return s.consent.AuthURL(state), nil
}

func (s *StorageConnections) take(state string, account, association uuid.UUID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.states[account]
	if !ok || st.state != state {
		return false
	}
	delete(s.states, account)
	return st.association == association && time.Now().Before(st.expires)
}

// Complete finishes the consent. It replaces the connection at once, or, for another account while the association
// has files, keeps the new one as a proposed move (repo ADR 0011). It returns ErrBadStorageState, ports.ErrStorageCodeRefused or a *domain.CodedError.
func (s *StorageConnections) Complete(ctx context.Context, account, association uuid.UUID, code, state string) error {
	if !s.take(state, account, association) {
		return ErrBadStorageState
	}
	grant, err := s.consent.Complete(ctx, code)
	if err != nil {
		return err
	}
	if err := s.refusePersonal(ctx, association, grant.AccountEmail); err != nil {
		return err
	}
	err = s.inTx(ctx, func(ctx context.Context) error {
		return s.store(ctx, NewGoogleConnection{
			AssociationID: association, AccountEmail: grant.AccountEmail, RefreshToken: grant.RefreshToken,
			Scopes: grant.Scopes, DriveRootFolderID: grant.DriveRootFolderID, AuthorizedBy: account,
		})
	})
	// A renewed access lets a stuck move go on. Also after an error: a commit with an unknown outcome may have landed.
	s.Wake()
	return err
}

// refusePersonal is identity.storage_account_personal for a member's sign-in address.
func (s *StorageConnections) refusePersonal(ctx context.Context, association uuid.UUID, email string) error {
	email = strings.TrimSpace(email)
	if s.personal != "" && strings.EqualFold(email, s.personal) {
		return nil
	}
	addrs, err := s.members.MemberSignInAddresses(ctx, association)
	if err != nil {
		return err
	}
	for _, a := range addrs {
		if strings.EqualFold(strings.TrimSpace(a), email) {
			return &domain.CodedError{Code: domain.CodeStorageAccountPersonal}
		}
	}
	return nil
}

// store puts a consent where it belongs, on the transaction in ctx.
func (s *StorageConnections) store(ctx context.Context, c NewGoogleConnection) error {
	association := c.AssociationID
	if err := s.lock(ctx, association); err != nil {
		return err
	}
	current, err := s.repo.Get(ctx, association)
	connected := err == nil
	if err != nil && !errors.Is(err, ports.ErrGoogleConnectionNotFound) {
		return err
	}
	move, err := s.moves.Get(ctx, association)
	if err != nil && !errors.Is(err, ports.ErrStorageMoveNotFound) {
		return err
	}
	moving := err == nil && move.State != ports.MoveProposed
	same := connected && sameAccount(current.AccountEmail, c.AccountEmail)

	if moving && !same {
		if !sameAccount(move.Connection.AccountEmail, c.AccountEmail) {
			return &domain.CodedError{Code: domain.CodeStorageMoveRunning}
		}
		// The new account again: its token and folder are renewed, the move goes on.
		row, err := s.connections.seal(c)
		if err != nil {
			return err
		}
		row.ID = move.Connection.ID // the move is the same one for whoever is copying
		move.Connection, move.Problem = row, ""
		return s.moves.Replace(ctx, move)
	}
	if !moving && connected && !same && !s.accountFree {
		has, err := s.members.HasFiles(ctx, association)
		if err != nil {
			return err
		}
		if has {
			row, err := s.connections.seal(c)
			if err != nil {
				return err
			}
			return s.moves.Replace(ctx, ports.StorageMove{Connection: row, State: ports.MoveProposed})
		}
	}
	if same {
		c.MovedFrom = current.MovedFrom
	}
	if !moving {
		if err := s.moves.Delete(ctx, association); err != nil { // a proposal is dropped
			return err
		}
	}
	if err := s.connections.Connect(ctx, c); err != nil {
		return err
	}
	return s.recordConnection(ctx, association, current.AccountEmail, c.AccountEmail)
}

func sameAccount(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// recordConnection records the account alone, never anything of the token or the folder. The same account again is
// an event of its own, who connected and when, so it has no old value to be dropped as unchanged.
func (s *StorageConnections) recordConnection(ctx context.Context, association uuid.UUID, previous, account string) error {
	action, before := "created", map[string]any(nil)
	if previous != "" && !sameAccount(previous, account) {
		action, before = "changed", map[string]any{"storage_account": previous}
	}
	return s.record(ctx, association, "storage", action, before, map[string]any{"storage_account": account})
}

// ConnectedBy returns the board member who connected the storage, or nil when that person
// is no longer on the roster.
func (s *StorageConnections) ConnectedBy(ctx context.Context, c ports.GoogleConnection) (*uuid.UUID, error) {
	if c.AuthorizedByEmail == "" {
		return nil, nil
	}
	id, ok, err := s.members.CurrentMemberID(ctx, c.AssociationID, c.AuthorizedByEmail, kyivday.Today(s.now()))
	if err != nil || !ok {
		return nil, err
	}
	return &id, nil
}
