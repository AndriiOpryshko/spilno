package governance_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

func (e *caseEnv) libDelete(t *testing.T, id string) caseResp {
	t.Helper()
	return e.json(t, "head", "DELETE", libBase(e.a)+"/"+id, "")
}

// libRows counts A's versions, card revisions and files.
func (e *caseEnv) libRows(t *testing.T) [3]int {
	t.Helper()
	return [3]int{e.rows(t, "case_documents"), e.rows(t, "document_card_revisions"), e.rows(t, "files")}
}

func wantDeleted(t *testing.T, got caseResp) {
	t.Helper()
	if got.status != http.StatusNoContent {
		t.Fatalf("deleteDocument: status = %d, want 204; body %s", got.status, got.body)
	}
}

func TestDeleteDocument(t *testing.T) {
	twoVersions := func(t *testing.T) (*caseEnv, libDoc, libDoc) {
		e := newLibEnv(t)
		v1 := e.libAdd(t, "v1.pdf", "")
		libOK(t, e.libSave(t, v1.ID, 0, fullCard()), 200)
		return e, v1, e.libAdd(t, "v2.pdf", v1.ID)
	}
	for name, older := range map[string]bool{"by the latest version": false, "by an older version": true} {
		t.Run(name, func(t *testing.T) {
			e, v1, v2 := twoVersions(t)
			kept := e.libAdd(t, "kept.pdf", "")
			id := v2.ID
			if older {
				id = v1.ID
			}
			wantDeleted(t, e.libDelete(t, id))
			if got := e.libRows(t); got != [3]int{1, 0, 1} {
				t.Errorf("versions, cards, files = %v, want only the other document", got)
			}
			if ids := libIDs(e.libList(t, "")); !slices.Equal(ids, []string{kept.ID}) {
				t.Errorf("list = %v, want only %s", ids, kept.ID)
			}
			ids := e.files.handedOut()
			want := slices.Sorted(slices.Values([]string{ids[0], ids[2]})) // file ids; the odd ones are revisions
			if len(e.files.trashed) != 1 || len(e.files.trashed[0].Path) != 0 ||
				!slices.Equal(slices.Sorted(slices.Values(e.files.trashed[0].Files)), want) || len(e.files.removed) != 0 {
				t.Errorf("trashed = %+v removed = %v, want the two files trashed and nothing removed", e.files.trashed, e.files.removed)
			}
			wantProblem(t, "again", e.libDelete(t, id), 404, "")
		})
	}
	t.Run("a storage failure still deletes and logs ids only", func(t *testing.T) {
		e, v1, _ := twoVersions(t)
		logs := captureLog(t)
		e.files.trashErr = &domain.DomainError{Code: domain.CodeStorageUnavailable}
		wantDeleted(t, e.libDelete(t, v1.ID))
		if got := e.libRows(t); got != [3]int{} {
			t.Errorf("versions, cards, files = %v, want none", got)
		}
		if out := logs.String(); !strings.Contains(out, v1.ID) || strings.Contains(out, "v1.pdf") || strings.Contains(out, libSupplier) {
			t.Errorf("log = %s, want the ids and no names", out)
		}
	})
	t.Run("another association's document is not found", func(t *testing.T) {
		e := newLibEnv(t)
		wantProblem(t, "foreign", e.libDelete(t, e.foreignDoc.String()), 404, "")
		wantProblem(t, "unknown", e.libDelete(t, uuid.NewString()), 404, "")
		if n := e.count(t, e.b, "case_documents"); n != 1 {
			t.Errorf("B's documents = %d, want 1", n)
		}
	})
	t.Run("a person who is not a member is refused", func(t *testing.T) {
		e, v1, _ := twoVersions(t)
		if got := e.json(t, "bhead", "DELETE", libBase(e.a)+"/"+v1.ID, ""); got.status != http.StatusForbidden {
			t.Errorf("status = %d, want 403; body %s", got.status, got.body)
		}
		if got := e.libRows(t); got != [3]int{2, 2, 2} {
			t.Errorf("versions, cards, files = %v, want everything kept", got)
		}
	})
}

func TestDeleteDocumentRefusesADocumentInUse(t *testing.T) {
	refused := func(t *testing.T, e *caseEnv, id string) {
		t.Helper()
		before := e.libRows(t)
		wantProblem(t, "delete", e.libDelete(t, id), 409, "governance.document_in_use")
		if got := e.libRows(t); got != before || len(e.files.trashed) != 0 || len(e.files.removed) != 0 {
			t.Errorf("versions, cards, files = %v (was %v), trashed = %+v, want nothing touched", got, before, e.files.trashed)
		}
	}
	t.Run("linked to an agenda item, until unlinked", func(t *testing.T) {
		e := newPageEnv(t)
		v1 := e.libAdd(t, "v1.pdf", "")
		p := e.addPageItem(t, e.newProtocol(t))
		p = wantPage(t, e.link(t, p, 0, v1.ID), http.StatusOK)
		v2 := e.libAdd(t, "v2.pdf", v1.ID)
		refused(t, e, v1.ID)
		refused(t, e, v2.ID)
		e.sql(t, `DELETE FROM agenda_item_documents`)
		wantDeleted(t, e.libDelete(t, v2.ID))
		e.readProtocol(t, p.ID)
	})

	// protocolWithItem seeds a protocol in the state with one item started from the справа, if any.
	protocolWithItem := func(t *testing.T, e *caseEnv, state string, caseID any) (protocol, item uuid.UUID) {
		aid := uuid.MustParse(e.a)
		meeting := uuid.Must(uuid.NewV7())
		protocol, item = uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
		e.sql(t, `INSERT INTO meetings (id, association_id, title, held_at) VALUES ($1, $2, 'Засідання', now())`, meeting, aid)
		e.sql(t, `INSERT INTO protocols (id, association_id, meeting_id, state, revision, created_by_member_id) VALUES ($1, $2, $3, $4, 1, $5)`, protocol, aid, meeting, state, e.headA)
		e.sql(t, `INSERT INTO agenda_items (id, association_id, protocol_id, case_id, position) VALUES ($1, $2, $3, $4, 1)`, item, aid, protocol, caseID)
		return protocol, item
	}
	t.Run("the source of a decision value", func(t *testing.T) {
		e := newLibEnv(t)
		d := e.libAdd(t, "a.pdf", "")
		_, item := protocolWithItem(t, e, "draft", nil)
		slot := uuid.Must(uuid.NewV7())
		e.sql(t, `INSERT INTO decision_slots (id, association_id, agenda_item_id, kind, status) VALUES ($1, $2, $3, 'amount', 'unconfirmed')`, slot, e.a, item)
		e.sql(t, `INSERT INTO slot_values (id, association_id, slot_id, origin, source_document_id) VALUES ($1, $2, $3, 'human', $4)`, uuid.Must(uuid.NewV7()), e.a, slot, d.ID)
		refused(t, e, d.ID)
	})
	t.Run("attached to an assistant turn", func(t *testing.T) {
		e := newLibEnv(t)
		d := e.libAdd(t, "a.pdf", "")
		protocol, _ := protocolWithItem(t, e, "draft", nil)
		turn := uuid.Must(uuid.NewV7())
		e.sql(t, `INSERT INTO assistant_turns (id, association_id, protocol_id, role, message, protocol_revision) VALUES ($1, $2, $3, 'user', 'x', 1)`, turn, e.a, protocol)
		e.sql(t, `INSERT INTO assistant_turn_documents (assistant_turn_id, case_document_id, association_id) VALUES ($1, $2, $3)`, turn, d.ID, e.a)
		refused(t, e, d.ID)
	})
	for state, inUse := range map[string]bool{"draft": false, "withdrawn": true, "signed": true} {
		t.Run("of a справа behind a "+state+" protocol", func(t *testing.T) {
			e := newLibEnv(t)
			c := e.mustCreate(t, "head", e.a, caseTitle1)
			d := decodeCase[caseDoc](t, e.upload(t, "head", e.a, c.ID, "a.pdf", "application/pdf", casePDF, nil))
			protocolWithItem(t, e, state, c.ID)
			if inUse {
				refused(t, e, d.ID)
				return
			}
			wantDeleted(t, e.libDelete(t, d.ID))
		})
	}
}

// Whichever of the two wins, the other is refused cleanly and nothing is half done.
func TestConcurrentDeleteAndLink(t *testing.T) {
	e := newPageEnv(t)
	p := e.addPageItem(t, e.newProtocol(t))
	for range 10 {
		d := e.libAdd(t, "a.pdf", "")
		p = e.readProtocol(t, p.ID)
		var del, link caseResp
		both2(func() { del = e.libDelete(t, d.ID) }, func() { link = e.link(t, p, 0, d.ID) })
		switch {
		case del.status == 204 && link.status == 422:
		case del.status == 409 && link.status == 200:
			e.sql(t, `DELETE FROM agenda_item_documents`)
		default:
			t.Fatalf("delete = %d %s, link = %d %s", del.status, del.body, link.status, link.body)
		}
	}
}

// A version uploaded meanwhile is deleted with the rest, or finds nothing to replace.
func TestConcurrentDeleteAndNewVersion(t *testing.T) {
	e := newLibEnv(t)
	for range 10 {
		d := e.libAdd(t, "a.pdf", "")
		var del, up caseResp
		both2(func() { del = e.libDelete(t, d.ID) }, func() { up = e.libUpload(t, "head", e.a, "b.pdf", casePDF, d.ID) })
		if del.status != 204 || (up.status != 201 && up.status != 422) {
			t.Fatalf("delete = %d %s, upload = %d %s", del.status, del.body, up.status, up.body)
		}
		if got := e.libRows(t); got != [3]int{} {
			t.Fatalf("versions, cards, files = %v, want none", got)
		}
	}
}

// A new version of a справа's document that the deletion overtakes is told so, not that the справа is gone.
func TestDeleteDocumentOvertakesACaseUpload(t *testing.T) {
	e := newLibEnv(t)
	c := e.mustCreate(t, "head", e.a, caseTitle1)
	d := decodeCase[caseDoc](t, e.upload(t, "head", e.a, c.ID, "a.pdf", "application/pdf", casePDF, nil))
	e.files.onUpload = func() {
		if got := e.libDelete(t, d.ID); got.status != http.StatusNoContent {
			t.Errorf("deleteDocument: status = %d, want 204; body %s", got.status, got.body)
		}
	}
	got := e.upload(t, "head", e.a, c.ID, "b.pdf", "application/pdf", casePDF, map[string]string{"previous_version_id": d.ID})
	wantProblem(t, "upload", got, 422, "", "/previous_version_id")
	if len(e.files.removed) != 1 {
		t.Errorf("removed = %v, want the uploaded file gone from the storage", e.files.removed)
	}
}

// The whole tree goes, a branch of older data included.
func TestDeleteDocumentWithABranch(t *testing.T) {
	e := newLibEnv(t)
	v1 := e.libAdd(t, "v1.pdf", "")
	v2 := e.libAdd(t, "v2.pdf", v1.ID)
	other := e.libAdd(t, "branch.pdf", "")
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		if _, err := tx.Exec(ctx, `UPDATE case_documents SET previous_version_id = $1 WHERE id = $2`, v1.ID, other.ID); err != nil {
			t.Fatal(err)
		}
	})
	wantDeleted(t, e.libDelete(t, v2.ID))
	if got := e.libRows(t); got != [3]int{} {
		t.Errorf("versions, cards, files = %v, want none", got)
	}
}

func TestConfirmAllDocumentAmounts(t *testing.T) {
	e := newLibEnv(t)
	d := e.libAdd(t, "a.pdf", "")
	libOK(t, e.libSave(t, d.ID, 0, fullCard()), 200)
	c := libOK(t, e.libConfirm(t, d.ID, 1, "all"), 200).Card
	if c.Revision != 2 || c.State != "confirmed" || c.Net.By == nil || c.VAT.By == nil || c.Total.By == nil {
		t.Errorf("after all = %+v", c)
	}
	if again := libOK(t, e.libConfirm(t, d.ID, 2, "all"), 200).Card; again.Revision != 2 {
		t.Errorf("revision = %d, want 2: nothing left to confirm", again.Revision)
	}
	libOK(t, e.libSave(t, d.ID, 2, map[string]any{}), 200)
	wantProblem(t, "no amounts", e.libConfirm(t, d.ID, 3, "all"), 422, "", "/amount")
}

func both2(a, b func()) {
	start := make(chan struct{})
	done := make(chan struct{})
	for _, f := range []func(){a, b} {
		go func() {
			defer func() { done <- struct{}{} }()
			<-start
			f()
		}()
	}
	close(start)
	<-done
	<-done
}
