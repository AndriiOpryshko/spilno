package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
)

func newID() uuid.UUID { return uuid.Must(uuid.NewV7()) }

func ptr[T any](v T) *T { return &v }

// at is a fixed time at microsecond precision, the precision Postgres keeps.
func at(minute int) time.Time {
	return time.Date(2026, 11, 2, 10, minute, 0, 0, time.UTC)
}

func newMeeting(t *testing.T, ctx context.Context, tx db.DBTX, association uuid.UUID) uuid.UUID {
	t.Helper()
	id := newID()
	if _, err := tx.Exec(ctx, `INSERT INTO meetings (id, association_id, title, held_at) VALUES ($1, $2, 'Засідання', now())`,
		id, association); err != nil {
		t.Fatal(err)
	}
	return id
}

func newCase(t *testing.T, ctx context.Context, tx db.DBTX, association, by uuid.UUID) uuid.UUID {
	t.Helper()
	id := newID()
	if _, err := tx.Exec(ctx, `INSERT INTO cases (id, association_id, title, created_by_member_id) VALUES ($1, $2, 'Ремонт даху', $3)`,
		id, association, by); err != nil {
		t.Fatal(err)
	}
	return id
}

func newMemberOf(t *testing.T, ctx context.Context, tx db.DBTX, association uuid.UUID) uuid.UUID {
	t.Helper()
	id := newID()
	if _, err := tx.Exec(ctx, `INSERT INTO board_members (id, association_id) VALUES ($1, $2)`, id, association); err != nil {
		t.Fatal(err)
	}
	return id
}

// draftWithItem is a new draft holding one agenda item with a wording and an unconfirmed amount slot.
func draftWithItem(meeting, member, caseID uuid.UUID) ports.ProtocolRecord {
	return ports.ProtocolRecord{
		ID: newID(), MeetingID: meeting, State: "draft", Revision: 1,
		CreatedByMemberID: member, CreatedAt: at(0),
		Transitions: []ports.TransitionRecord{{ID: newID(), To: "draft", Revision: 1, ActorMemberID: &member, At: at(0)}},
		Items: []ports.AgendaItemRecord{{
			ID: newID(), CaseID: &caseID, Position: 1, CreatedByMemberID: &member,
			Versions: []ports.AgendaItemVersionRecord{{
				ID: newID(), ProtocolRevision: 1, Subject: ptr("Про ремонт даху"),
				Fragments: json.RawMessage(`[{"text": "Затвердити кошторис"}]`), AuthorMemberID: &member, At: at(0),
			}},
			Slots: []ports.SlotRecord{{
				ID: newID(), Kind: "amount", Status: "unconfirmed",
				Values: []ports.SlotValueRecord{{
					ID: newID(), Origin: "ai", AmountKopiyky: ptr(int64(1250000)), Currency: ptr("UAH"),
					SourceFragment: ptr("разом 12 500,00 грн"), At: at(0),
				}},
			}},
		}},
	}
}

// sameRecord fails unless got holds exactly what want does.
func sameRecord(t *testing.T, want, got ports.ProtocolRecord) {
	t.Helper()
	w, _ := json.MarshalIndent(normalise(t, want), "", "  ")
	g, _ := json.MarshalIndent(normalise(t, got), "", "  ")
	if string(w) != string(g) {
		t.Errorf("loaded protocol differs\nwant: %s\ngot:  %s", w, g)
	}
}

// normalise makes a loaded record comparable with a written one: JSONB comes back reformatted.
func normalise(t *testing.T, p ports.ProtocolRecord) ports.ProtocolRecord {
	t.Helper()
	for i := range p.Items {
		for j := range p.Items[i].Versions {
			var v any
			if err := json.Unmarshal(p.Items[i].Versions[j].Fragments, &v); err != nil {
				t.Fatal(err)
			}
			b, _ := json.Marshal(v)
			p.Items[i].Versions[j].Fragments = b
		}
	}
	return p
}

func inAssocOn(t *testing.T, pool *pgxpool.Pool, association uuid.UUID, fn func(ctx context.Context, tx db.DBTX) error) error {
	t.Helper()
	return db.InAssociation(context.Background(), pool, association, "actor@example.test", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		return fn(ctx, tx)
	})
}

func TestProtocolRepository(t *testing.T) {
	repo := postgres.NewProtocols()

	t.Run("a created protocol loads back with its items, wordings, slots and values", func(t *testing.T) {
		inAssoc(t, func(ctx context.Context, tx db.DBTX) {
			member := newMember(t, ctx, tx)
			p := draftWithItem(newMeeting(t, ctx, tx, assoc), member, newCase(t, ctx, tx, assoc, member))
			if err := repo.Create(ctx, assoc, p); err != nil {
				t.Fatalf("Create: %v", err)
			}
			got, ok, err := repo.Get(ctx, assoc, p.ID)
			if err != nil || !ok {
				t.Fatalf("Get = ok %v, err %v", ok, err)
			}
			sameRecord(t, p, got)
		})
	})

	t.Run("an item of a справа deleted meanwhile is refused as one that is not there", func(t *testing.T) {
		err := inAssocOn(t, testdb.NewApp(t), assoc, func(ctx context.Context, tx db.DBTX) error {
			member := newMember(t, ctx, tx)
			return repo.Create(ctx, assoc, draftWithItem(newMeeting(t, ctx, tx, assoc), member, newID()))
		})
		if !errors.Is(err, domain.ErrCaseNotFound) {
			t.Fatalf("Create = %v, want ErrCaseNotFound", err)
		}
	})

	t.Run("a save at the stored revision adds a wording, a confirmation and a transition", func(t *testing.T) {
		inAssoc(t, func(ctx context.Context, tx db.DBTX) {
			member := newMember(t, ctx, tx)
			p := draftWithItem(newMeeting(t, ctx, tx, assoc), member, newCase(t, ctx, tx, assoc, member))
			if err := repo.Create(ctx, assoc, p); err != nil {
				t.Fatalf("Create: %v", err)
			}
			item := &p.Items[0]
			item.Versions = append(item.Versions, ports.AgendaItemVersionRecord{
				ID: newID(), ProtocolRevision: 2, Subject: ptr("Про ремонт покрівлі"),
				Fragments: json.RawMessage(`[{"text": "Затвердити"}, {"slot": "amount"}]`), AuthorMemberID: &member, At: at(5),
			})
			slot := &item.Slots[0]
			slot.Status = "confirmed"
			slot.Confirmations = append(slot.Confirmations, ports.SlotConfirmationRecord{
				ID: newID(), SlotValueID: slot.Values[0].ID, ProtocolRevision: 2, ConfirmedByMemberID: member, At: at(5),
			})
			p.Revision = 2
			p.State = "ready_for_vote"
			p.Transitions = append(p.Transitions, ports.TransitionRecord{
				ID: newID(), From: ptr("draft"), To: "ready_for_vote", Revision: 2, ActorMemberID: &member, At: at(6),
			})
			if err := repo.Save(ctx, assoc, p, 1); err != nil {
				t.Fatalf("Save: %v", err)
			}
			got, ok, err := repo.Get(ctx, assoc, p.ID)
			if err != nil || !ok {
				t.Fatalf("Get = ok %v, err %v", ok, err)
			}
			sameRecord(t, p, got)
		})
	})

	t.Run("a save with a stale revision is a revision conflict and writes nothing", func(t *testing.T) {
		inAssoc(t, func(ctx context.Context, tx db.DBTX) {
			member := newMember(t, ctx, tx)
			p := draftWithItem(newMeeting(t, ctx, tx, assoc), member, newCase(t, ctx, tx, assoc, member))
			if err := repo.Create(ctx, assoc, p); err != nil {
				t.Fatalf("Create: %v", err)
			}
			stale := p
			stale.Revision = 3
			stale.Items = append([]ports.AgendaItemRecord(nil), p.Items...)
			stale.Items[0].Versions = append(append([]ports.AgendaItemVersionRecord(nil), p.Items[0].Versions...),
				ports.AgendaItemVersionRecord{ID: newID(), ProtocolRevision: 3, Fragments: json.RawMessage(`[]`), At: at(9)})
			err := repo.Save(ctx, assoc, stale, 2)
			var de *domain.DomainError
			if !errors.As(err, &de) || de.Code != domain.CodeRevisionConflict {
				t.Fatalf("Save with a stale revision = %v, want %s", err, domain.CodeRevisionConflict)
			}
			got, _, err := repo.Get(ctx, assoc, p.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Revision != 1 || len(got.Items[0].Versions) != 1 {
				t.Errorf("after the conflict: revision %d, %d wordings; want 1 and 1", got.Revision, len(got.Items[0].Versions))
			}
		})
	})

	t.Run("the meeting's open protocol is found and a withdrawn one is not", func(t *testing.T) {
		inAssoc(t, func(ctx context.Context, tx db.DBTX) {
			member := newMember(t, ctx, tx)
			meeting := newMeeting(t, ctx, tx, assoc)
			p := draftWithItem(meeting, member, newCase(t, ctx, tx, assoc, member))
			if err := repo.Create(ctx, assoc, p); err != nil {
				t.Fatalf("Create: %v", err)
			}
			got, ok, err := repo.OpenForMeeting(ctx, assoc, meeting)
			if err != nil || !ok || got.ID != p.ID {
				t.Fatalf("OpenForMeeting = %s ok %v err %v, want %s", got.ID, ok, err, p.ID)
			}
			p.State, p.Revision = "withdrawn", 2
			p.Transitions = append(p.Transitions, ports.TransitionRecord{
				ID: newID(), From: ptr("draft"), To: "withdrawn", Revision: 2, ActorMemberID: &member, At: at(7),
			})
			if err := repo.Save(ctx, assoc, p, 1); err != nil {
				t.Fatalf("Save: %v", err)
			}
			if _, ok, err := repo.OpenForMeeting(ctx, assoc, meeting); err != nil || ok {
				t.Errorf("OpenForMeeting after withdrawal = ok %v err %v, want none", ok, err)
			}
		})
	})

	t.Run("another association's protocol is never returned", func(t *testing.T) {
		app, owner, a, b := testdb.NewTwoAssociationsWithOwner(t)
		assocA, assocB := uuid.MustParse(a), uuid.MustParse(b)
		var p ports.ProtocolRecord
		if err := inAssocOn(t, app, assocA, func(ctx context.Context, tx db.DBTX) error {
			member := newMemberOf(t, ctx, tx, assocA)
			p = draftWithItem(newMeeting(t, ctx, tx, assocA), member, newCase(t, ctx, tx, assocA, member))
			return repo.Create(ctx, assocA, p)
		}); err != nil {
			t.Fatalf("create in A: %v", err)
		}
		// The owner is not subject to RLS, so only the explicit association filter (ADR-0015) hides A's rows.
		for name, pool := range map[string]*pgxpool.Pool{"app role": app, "owner": owner} {
			if err := inAssocOn(t, pool, assocB, func(ctx context.Context, _ db.DBTX) error {
				if _, ok, err := repo.Get(ctx, assocB, p.ID); err != nil || ok {
					t.Errorf("%s: Get from B = ok %v err %v, want none", name, ok, err)
				}
				if _, ok, err := repo.OpenForMeeting(ctx, assocB, p.MeetingID); err != nil || ok {
					t.Errorf("%s: OpenForMeeting from B = ok %v err %v, want none", name, ok, err)
				}
				stolen := p
				stolen.Revision = 2
				err := repo.Save(ctx, assocB, stolen, 1)
				var de *domain.DomainError
				if !errors.As(err, &de) || de.Code != domain.CodeRevisionConflict {
					t.Errorf("%s: Save from B = %v, want %s", name, err, domain.CodeRevisionConflict)
				}
				return nil
			}); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
	})
}
