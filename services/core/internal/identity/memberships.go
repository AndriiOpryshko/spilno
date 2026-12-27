package identity

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// RosterSeat is one roster entry of a person, as listMemberships needs it.
type RosterSeat struct {
	AssociationID uuid.UUID
	Position      string // "head" | "member" | "auditor"
}

// MembershipsConfig is what listMemberships needs from the roster (cmd/api passes the governance reads).
type MembershipsConfig struct {
	MembershipsOf   func(ctx context.Context, email string, date time.Time) ([]RosterSeat, error)
	CurrentMemberID func(ctx context.Context, association uuid.UUID, email string, date time.Time) (uuid.UUID, bool, error)
}

// EnableMemberships turns listMemberships on.
func (m *Module) EnableMemberships(cfg MembershipsConfig) {
	m.memberships = app.NewMemberships(scopedRoster{m.pool, cfg}, postgres.NewCards(m.pool))
	m.memberships.SetClock(m.now)
	m.memberships.SetAdmin(func(ctx context.Context, email string) (uuid.UUID, bool, error) {
		if m.hosted || !domain.IsOperator(email, m.admin) {
			return uuid.Nil, false, nil
		}
		return SoleAssociation(ctx, m.pool)
	})
	m.handler.EnableMemberships(m.memberships)
}

// scopedRoster runs the roster reads in a transaction: the person's own entries in every
// association need the actor's address set, one entry's id needs its association.
type scopedRoster struct {
	pool *pgxpool.Pool
	cfg  MembershipsConfig
}

// MembershipsOf finds the associations by the person's address, then reads each again scoped to it: by address
// alone RLS hides a later revision that changed the address, and the old one would still look current.
func (s scopedRoster) MembershipsOf(ctx context.Context, email string, date time.Time) (out []app.MembershipSeat, err error) {
	read := func(association uuid.UUID, actor string) (seats []RosterSeat, err error) {
		err = db.InAssociation(ctx, s.pool, association, actor, func(ctx context.Context) (e error) {
			seats, e = s.cfg.MembershipsOf(ctx, email, date)
			return e
		})
		return seats, err
	}
	candidates, err := read(uuid.Nil, email)
	if err != nil {
		return nil, err
	}
	for _, c := range candidates {
		seats, err := read(c.AssociationID, "")
		if err != nil {
			return nil, err
		}
		for _, st := range seats {
			if st.AssociationID == c.AssociationID {
				out = append(out, app.MembershipSeat{AssociationID: st.AssociationID, Position: st.Position})
			}
		}
	}
	return out, nil
}

func (s scopedRoster) CurrentMemberID(ctx context.Context, association uuid.UUID, email string, date time.Time) (id uuid.UUID, ok bool, err error) {
	err = db.InAssociation(ctx, s.pool, association, "", func(ctx context.Context) (e error) {
		id, ok, e = s.cfg.CurrentMemberID(ctx, association, email, date)
		return e
	})
	return id, ok, err
}
