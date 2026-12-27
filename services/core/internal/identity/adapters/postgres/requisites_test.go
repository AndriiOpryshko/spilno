package postgres_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
)

// One association never reads or writes another's requisites, even asking by its id.
func TestRequisitesAreScopedToTheirAssociation(t *testing.T) {
	pool, a, b := testdb.NewTwoAssociations(t)
	aid, bid := uuid.MustParse(a), uuid.MustParse(b)
	var repo postgres.Requisites
	mine := domain.Requisites{Phone: "+380000000001", BankName: "Test Bank"}
	in := func(assoc uuid.UUID, fn func(ctx context.Context) error) error {
		return db.InAssociation(t.Context(), pool, assoc, "", fn)
	}
	if err := in(aid, func(ctx context.Context) error { return repo.SaveRequisites(ctx, aid, mine) }); err != nil {
		t.Fatal(err)
	}
	for assoc, want := range map[uuid.UUID]domain.Requisites{aid: mine, bid: {}} {
		if err := in(assoc, func(ctx context.Context) error {
			got, err := repo.Requisites(ctx, aid)
			if got != want {
				t.Errorf("A's requisites as %s = %+v, want %+v", assoc, got, want)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := in(bid, func(ctx context.Context) error { return repo.SaveRequisites(ctx, aid, domain.Requisites{}) }); err == nil {
		t.Error("B wrote A's requisites")
	}
}
