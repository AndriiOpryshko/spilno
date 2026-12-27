package governance_test

import (
	"context"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// linkTo makes another context link the document with the id.
func (e *caseEnv) linkTo(id string) {
	document := uuid.MustParse(id)
	e.gov.WithDocumentLinks(func(_ context.Context, _ uuid.UUID, ids []uuid.UUID) (bool, error) {
		return slices.Contains(ids, document), nil
	})
}

// Another association's document is not held, under its own id or under the owner's.
func TestHoldDocumentIsScopedToItsAssociation(t *testing.T) {
	e := newLibEnv(t)
	document := uuid.MustParse(e.libAdd(t, "a.pdf", "").ID)
	a, b := uuid.MustParse(e.a), uuid.MustParse(e.b)
	for _, c := range []struct {
		scope, asked uuid.UUID
		want         bool
	}{{a, a, true}, {b, b, false}, {b, a, false}} {
		err := db.InAssociation(t.Context(), e.pool, c.scope, "", func(ctx context.Context) error {
			found, err := e.gov.HoldDocument(ctx, c.asked, document)
			if found != c.want {
				t.Errorf("hold in %s asked for %s = %v, want %v", c.scope, c.asked, found, c.want)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestLinkedDocumentIsNeitherDeletedNorSplit(t *testing.T) {
	t.Run("delete, by any version of the chain", func(t *testing.T) {
		e := newLibEnv(t)
		v1 := e.libAdd(t, "v1.pdf", "")
		v2 := e.libAdd(t, "v2.pdf", v1.ID)
		e.linkTo(v1.ID)
		for _, id := range []string{v1.ID, v2.ID} {
			wantProblem(t, "delete", e.libDelete(t, id), 409, "governance.document_in_use")
		}
		if got := e.libRows(t); got != [3]int{2, 0, 2} || len(e.files.trashed) != 0 {
			t.Errorf("versions, cards, files = %v, trashed = %+v, want nothing touched", got, e.files.trashed)
		}
	})
	t.Run("split", func(t *testing.T) {
		e := newPageEnv(t)
		d := e.twoPages(t)
		e.linkTo(d.id)
		e.refused(t, "linked", func() caseResp { return e.split(t, d) }, 409, "governance.document_in_use")
	})
	t.Run("deleting the справа that holds it", func(t *testing.T) {
		e := newCaseEnv(t)
		e.connectStorage(t, uuid.MustParse(e.a))
		c := e.mustCreate(t, "head", e.a, caseTitle1)
		id := decodeCase[caseDoc](t, e.upload(t, "head", e.a, c.ID, "a.pdf", "application/pdf", casePDF, nil)).ID
		e.linkTo(id)
		wantProblem(t, "delete case", e.json(t, "head", "DELETE", caseBase(e.a)+"/"+c.ID, ""), 409, "governance.case_in_use")
		if n := e.rows(t, "case_documents"); n != 1 {
			t.Errorf("documents = %d, want 1", n)
		}
	})
	// The link is asked after the documents are locked: one added just then was not asked about, so it must stay.
	t.Run("a document added while the справа is deleted", func(t *testing.T) {
		e := newCaseEnv(t)
		e.connectStorage(t, uuid.MustParse(e.a))
		c := e.mustCreate(t, "head", e.a, caseTitle1)
		add := func(name string) {
			if got := e.upload(t, "head", e.a, c.ID, name, "application/pdf", casePDF, nil); got.status != 201 {
				t.Errorf("upload = %d %s", got.status, got.body)
			}
		}
		add("a.pdf")
		e.gov.WithDocumentLinks(func(context.Context, uuid.UUID, []uuid.UUID) (bool, error) {
			add("b.pdf")
			return false, nil
		})
		wantProblem(t, "delete case", e.json(t, "head", "DELETE", caseBase(e.a)+"/"+c.ID, ""), 409, "governance.case_in_use")
		if n := e.rows(t, "case_documents"); n != 2 || len(e.files.trashed) != 0 {
			t.Errorf("documents = %d, want 2; trashed = %+v", n, e.files.trashed)
		}
	})
	// The link is written while the document is held: a delete waits for it and then sees it.
	t.Run("a delete waits for a link being written", func(t *testing.T) {
		e := newLibEnv(t)
		d := e.libAdd(t, "a.pdf", "")
		document, association := uuid.MustParse(d.ID), uuid.MustParse(e.a)
		var linked atomic.Bool
		e.gov.WithDocumentLinks(func(context.Context, uuid.UUID, []uuid.UUID) (bool, error) { return linked.Load(), nil })
		done := make(chan caseResp, 1)
		err := db.InAssociation(t.Context(), e.pool, association, "", func(ctx context.Context) error {
			found, err := e.gov.HoldDocument(ctx, association, document)
			if err != nil || !found {
				t.Fatalf("hold = %v, %v", found, err)
			}
			go func() { done <- e.libDelete(t, d.ID) }()
			select {
			case got := <-done:
				t.Fatalf("delete of a held document did not wait: %d %s", got.status, got.body)
			case <-time.After(500 * time.Millisecond):
			}
			linked.Store(true)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		wantProblem(t, "delete", <-done, 409, "governance.document_in_use")
	})
}
