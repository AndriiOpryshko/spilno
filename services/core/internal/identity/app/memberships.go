package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
)

// MembershipSeat is one roster entry of a person.
type MembershipSeat struct {
	AssociationID uuid.UUID
	Position      string
}

// RosterReader is what listMemberships needs from the roster.
type RosterReader interface {
	MembershipsOf(ctx context.Context, email string, date time.Time) ([]MembershipSeat, error)
	CurrentMemberID(ctx context.Context, association uuid.UUID, email string, date time.Time) (uuid.UUID, bool, error)
}

// Membership is an association of the person with their position there.
type Membership struct {
	AssociationID   uuid.UUID
	AssociationName string
	State           string
	BoardMemberID   uuid.UUID // uuid.Nil, with Position "", for the admin who is not on the roster
	Position        string
}

// Memberships lists the associations whose roster has the person today.
type Memberships struct {
	roster RosterReader
	repo   ports.CardRepository
	now    func() time.Time
	// adminOf is the installation's association when email is its admin's; nil where there is no admin.
	adminOf func(ctx context.Context, email string) (uuid.UUID, bool, error)
}

// SetAdmin lets the admin see the installation's association without a roster entry.
func (m *Memberships) SetAdmin(adminOf func(ctx context.Context, email string) (uuid.UUID, bool, error)) {
	m.adminOf = adminOf
}

// SetClock replaces the clock «today» is taken from.
func (m *Memberships) SetClock(now func() time.Time) { m.now = now }

func NewMemberships(roster RosterReader, repo ports.CardRepository) *Memberships {
	return &Memberships{roster: roster, repo: repo, now: time.Now}
}

func (m *Memberships) List(ctx context.Context, email string) ([]Membership, error) {
	today := kyivday.Today(m.now())
	seats, err := m.roster.MembershipsOf(ctx, email, today)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(seats))
	for _, s := range seats {
		ids = append(ids, s.AssociationID)
	}
	briefs, err := m.repo.Briefs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Membership, 0, len(seats))
	for _, s := range seats {
		b, ok := briefs[s.AssociationID]
		if !ok {
			continue
		}
		id, ok, err := m.roster.CurrentMemberID(ctx, s.AssociationID, email, today)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		out = append(out, Membership{AssociationID: s.AssociationID, AssociationName: b.Name, State: b.State, BoardMemberID: id, Position: s.Position})
	}
	if len(out) > 0 || m.adminOf == nil {
		return out, nil
	}
	sole, ok, err := m.adminOf(ctx, email)
	if err != nil || !ok {
		return out, err
	}
	if briefs, err = m.repo.Briefs(ctx, []uuid.UUID{sole}); err != nil {
		return nil, err
	}
	if b, ok := briefs[sole]; ok {
		out = append(out, Membership{AssociationID: sole, AssociationName: b.Name, State: b.State})
	}
	return out, nil
}
