package governance_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
)

// The number of a protocol over HTTP (board-protocol T49: AC-100, AC-101, AC-44, AC-106). The settings of
// newPageEnv start the register at 31.

type numbered struct {
	ID       string `json:"id"`
	Revision int    `json:"revision"`
	Number   *int   `json:"number"`
}

func (p numbered) number() int {
	if p.Number == nil {
		return 0
	}
	return *p.Number
}

func (e *caseEnv) newNumbered(t *testing.T) numbered {
	t.Helper()
	got := e.call(t, "head", "POST", protocolsPath(e.a), map[string]any{"meeting_date": pageDay(1, 12)})
	wantProblem(t, "create", got, http.StatusCreated, "")
	return decodeCase[numbered](t, got)
}

func (e *caseEnv) setNumber(t *testing.T, as string, p numbered, number int) caseResp {
	t.Helper()
	return e.call(t, as, "PUT", e.protocolPath(p.ID)+"/number", map[string]any{"protocol_revision": p.Revision, "number": number})
}

func (e *caseEnv) renumber(t *testing.T, p numbered, number int) numbered {
	t.Helper()
	got := e.setNumber(t, "head", p, number)
	if got.status != http.StatusOK {
		t.Fatalf("set number %d: %d %s", number, got.status, got.body)
	}
	out := decodeCase[numbered](t, got)
	if out.number() != number {
		t.Fatalf("number = %d, want %d", out.number(), number)
	}
	return out
}

func (e *caseEnv) deleteDraft(t *testing.T, p numbered) {
	t.Helper()
	got := e.call(t, "head", "DELETE", fmt.Sprintf("%s?protocol_revision=%d", e.protocolPath(p.ID), p.Revision), nil)
	if got.status != http.StatusNoContent {
		t.Fatalf("delete: %d %s", got.status, got.body)
	}
}

// addPrintCopy inserts a void PDF of the protocol carrying number; no operation makes one yet.
func addPrintCopy(t *testing.T, exec func(*testing.T, string, ...any), assoc, protocol, member string, number int) {
	t.Helper()
	file := uuid.Must(uuid.NewV7())
	exec(t, `INSERT INTO files (id, association_id, drive_file_id, drive_revision_id, sha256, size_bytes, media_type, original_name)
		VALUES ($1, $2, $3, 'r1', '\x00', 1, 'application/pdf', 'p.pdf')`, file, assoc, "drive-"+file.String())
	exec(t, `INSERT INTO print_copies (id, association_id, protocol_id, protocol_revision, number, file_id, requested_by_member_id, voided_at)
		VALUES ($1, $2, $3, 1, $4, $5, $6, now())`, uuid.Must(uuid.NewV7()), assoc, protocol, number, file, member)
}

func (e *draftEnv) addPrintCopy(t *testing.T, protocol string, number int) {
	t.Helper()
	addPrintCopy(t, e.exec, e.a, protocol, e.headID, number)
}

// AC-100: both ways of opening a draft take the next number; adding a справа to the draft takes none.
func TestProtocolNumberAtCreation(t *testing.T) {
	e := newDraftEnv(t, true)
	status, raw := e.call(t, "head", "POST", protocolsPath(e.a), map[string]any{"meeting_date": rosterDay(0)})
	if status != http.StatusCreated || decodeProtocol(t, raw).Number == nil || *decodeProtocol(t, raw).Number != 31 {
		t.Fatalf("from the page: %d %s, want number 31", status, raw)
	}
	for _, c := range []string{e.roof, e.lift} {
		status, raw = e.addItem(t, e.meeting, c)
		if p := decodeProtocol(t, raw); status != http.StatusCreated || p.Number == nil || *p.Number != 32 {
			t.Fatalf("from a справа: %d %s, want number 32", status, raw)
		}
	}
}

func TestProtocolNumbersOfConcurrentCreations(t *testing.T) {
	e := newPageEnv(t)
	got := make(chan caseResp, 5)
	for range cap(got) {
		go func() {
			got <- e.call(t, "head", "POST", protocolsPath(e.a), map[string]any{"meeting_date": pageDay(1, 12)})
		}()
	}
	var numbers []int
	for range cap(got) {
		r := <-got
		if r.status != http.StatusCreated {
			t.Fatalf("create: %d %s", r.status, r.body)
		}
		numbers = append(numbers, decodeCase[numbered](t, r).number())
	}
	slices.Sort(numbers)
	if want := []int{31, 32, 33, 34, 35}; !slices.Equal(numbers, want) {
		t.Errorf("numbers = %v, want %v", numbers, want)
	}
}

// AC-44, AC-100: deleting the last number gives it back, any other stays a gap.
func TestDeletingAProtocolGivesBackTheLastNumber(t *testing.T) {
	e := newPageEnv(t)
	_, middle, last := e.newNumbered(t), e.newNumbered(t), e.newNumbered(t)
	e.deleteDraft(t, middle)
	if n := e.newNumbered(t); n.number() != 34 {
		t.Errorf("after deleting a middle one = %d, want 34", n.number())
	} else {
		e.deleteDraft(t, n)
	}
	e.deleteDraft(t, last)
	if n := e.newNumbered(t).number(); n != 33 {
		t.Errorf("after deleting the last two = %d, want 33", n)
	}
}

// AC-101
func TestSetProtocolNumber(t *testing.T) {
	e := newPageEnv(t)
	first, second := e.newNumbered(t), e.newNumbered(t) // 31, 32
	addPrintCopy(t, e.sql, e.a, first.ID, e.headA.String(), 77)

	wantProblem(t, "another protocol's", e.setNumber(t, "head", second, 31), 409, "governance.protocol_number_taken")
	wantProblem(t, "on another's void PDF", e.setNumber(t, "head", second, 77), 409, "governance.protocol_number_taken")
	wantProblem(t, "zero", e.setNumber(t, "head", second, 0), 422, "")
	if same := e.renumber(t, second, 32); same.Revision != second.Revision {
		t.Errorf("the same number raised the revision to %d", same.Revision)
	}
	stale := second
	second = e.renumber(t, second, 3400)
	if second.Revision != stale.Revision+1 {
		t.Errorf("revision = %d, want %d", second.Revision, stale.Revision+1)
	}
	wantProblem(t, "stale", e.setNumber(t, "head", stale, 40), 409, "governance.draft_revision_conflict")

	first = e.renumber(t, first, 77) // its own PDF carries it; the register stays past 3400
	if n := e.newNumbered(t).number(); n != 3401 {
		t.Errorf("after a change of an earlier one = %d, want 3401", n)
	}
}

func TestSetProtocolNumberNumberingGoesOnFromTheLargestUsed(t *testing.T) {
	e := newPageEnv(t)
	first := e.newNumbered(t) // 31
	typo := e.renumber(t, e.newNumbered(t), 3400)
	typo = e.renumber(t, typo, 34)
	if n := e.newNumbered(t).number(); n != 35 {
		t.Errorf("after the typo is put right = %d, want 35", n)
	}
	e.renumber(t, first, 33) // not the last one: the register does not move back
	if n := e.newNumbered(t).number(); n != 36 {
		t.Errorf("after an earlier one moved = %d, want 36", n)
	}
	e.renumber(t, typo, 40)
	if n := e.newNumbered(t).number(); n != 41 {
		t.Errorf("after a jump forward = %d, want 41", n)
	}
}

func TestSetProtocolNumberOutOfDraft(t *testing.T) {
	e := newPageEnv(t)
	p := e.newNumbered(t)
	e.sql(t, `UPDATE protocols SET state = 'ready_for_vote' WHERE id = $1`, p.ID)
	wantProblem(t, "ready for vote", e.setNumber(t, "head", p, 40), 409, "governance.transition_not_allowed")
	e.sql(t, `UPDATE protocols SET state = 'signed' WHERE id = $1`, p.ID)
	wantProblem(t, "signed", e.setNumber(t, "head", p, 40), 409, "governance.protocol_locked")
}

// A draft made before numbers were given at creation keeps none until it is given one.
func TestSetProtocolNumberOfADraftWithoutOne(t *testing.T) {
	e := newPageEnv(t)
	p := e.newNumbered(t)
	e.sql(t, `UPDATE protocols SET number = NULL WHERE id = $1`, p.ID)
	got := e.call(t, "head", "POST", e.protocolPath(p.ID)+"/agenda-items", map[string]any{"protocol_revision": p.Revision})
	wantProblem(t, "another change", got, http.StatusCreated, "")
	p = decodeCase[numbered](t, got)
	if p.Number != nil {
		t.Fatalf("number = %d, want none", *p.Number)
	}
	e.renumber(t, p, 12)
	if n := e.newNumbered(t).number(); n != 32 {
		t.Errorf("next = %d, want 32", n)
	}
}

// AC-106: the ревізор is refused; another association neither sees the protocol nor shares its numbers.
func TestSetProtocolNumberAuthorization(t *testing.T) {
	e := newPageEnv(t)
	p := e.newNumbered(t)
	for _, as := range []string{"auditor", "operator"} {
		if got := e.setNumber(t, as, p, 40); got.status != http.StatusForbidden {
			t.Errorf("%s: %d %s, want 403", as, got.status, got.body)
		}
	}
	if got := e.call(t, "bhead", "PUT", settingsPath(e.b), validSettings(31)); got.status != http.StatusOK {
		t.Fatalf("save B's settings: %d %s", got.status, got.body)
	}
	got := e.call(t, "bhead", "PUT", protocolsPath(e.b)+"/"+p.ID+"/number", map[string]any{"protocol_revision": 1, "number": 40})
	wantProblem(t, "another association's protocol", got, http.StatusNotFound, "")
	got = e.call(t, "bhead", "POST", protocolsPath(e.b), map[string]any{"meeting_date": pageDay(1, 12)})
	if got.status != http.StatusCreated || decodeCase[numbered](t, got).number() != 31 {
		t.Errorf("B's first protocol: %d %s, want number 31", got.status, got.body)
	}
}

func TestRegisterStartIsLockedWhileANumberIsInUse(t *testing.T) {
	e := newPageEnv(t)
	save := func(start int) caseResp { return e.call(t, "head", "PUT", settingsPath(e.a), validSettings(start)) }
	p := e.newNumbered(t)
	wantProblem(t, "after the first protocol", save(50), 409, "governance.register_start_locked")

	p = e.renumber(t, p, 5) // below the start: the register is back at it
	wantProblem(t, "a number below the start", save(50), 409, "governance.register_start_locked")

	e.deleteDraft(t, p)
	wantProblem(t, "no number left", save(50), http.StatusOK, "")
	if n := e.newNumbered(t).number(); n != 50 {
		t.Errorf("first number = %d, want the new start 50", n)
	}
}

// Two drafts asking for one number at once: the register's lock lets exactly one have it.
func TestConcurrentSetProtocolNumber(t *testing.T) {
	e, hook := newTracedPageEnv(t)
	first, second := e.newNumbered(t), e.newNumbered(t)
	other := make(chan caseResp, 1)
	hook.before("UpdateProtocolAtRevision", func() {
		go func() { other <- e.setNumber(t, "head", second, 40) }()
		time.Sleep(time.Second) // it reaches the lock it waits for
	})
	won := e.setNumber(t, "head", first, 40)
	lost := <-other
	wantProblem(t, "first", won, http.StatusOK, "")
	wantProblem(t, "second", lost, http.StatusConflict, "governance.protocol_number_taken")
}
