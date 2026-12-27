package identity_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// Contract this test pins for the wiring (next to SeatHead): the end of the previous голова's
// entry is a second function, run in the same transaction; cmd/api passes governance.Module.EndTerm.
//
//	type ApprovalConfig struct {
//		SeatHead func(...)
//		EndTerm  func(ctx context.Context, association, memberID uuid.UUID, date time.Time, decisionID uuid.UUID) error
//	}

const transferApprovalHandAssoc = "00000000-0000-7000-8000-0000000000a1"

func transferApprovalDay(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return d
}

// transferApprovalSeedHead connects the standard code through an approved заявка by "first", so
// "first" is the голова confirmed by an approval; returns the association and the decision ids.
func transferApprovalSeedHead(t *testing.T, e *reviewEnv) (assoc, decision string) {
	t.Helper()
	f := approvalFile(t, e, "first")
	approvalGoodCheck(t, e, f)
	status, body := approvalApprove(e, t, "operator", f, "")
	if status != http.StatusOK {
		t.Fatalf("seeding approval = %d: %s", status, body)
	}
	assoc = approvalScalar[string](t, e, `SELECT association_id::text FROM applications WHERE id = $1`, f.app)
	decision = approvalScalar[string](t, e, `SELECT id::text FROM application_decisions WHERE filing_id = $1`, f.filing)
	return assoc, decision
}

// transferApprovalFile files a запит на передачу as `as` with the term start; assoc "" files by code.
func transferApprovalFile(t *testing.T, e *reviewEnv, as, code, assoc, termStart string) approvalFiled {
	t.Helper()
	fields := transferFields(code)
	fields["term_start"] = termStart
	if assoc != "" {
		fields["association_id"] = assoc
	}
	id := e.fileAs(t, as, fields, fileAppPDF(256))
	return approvalFiled{app: id, filing: e.review(t, id).Filings[0].ID}
}

func transferApprovalDecision(t *testing.T, e *reviewEnv, f approvalFiled) string {
	t.Helper()
	return approvalScalar[string](t, e, `SELECT id::text FROM application_decisions WHERE filing_id = $1`, f.filing)
}

// transferApprovalInRoster runs q on the roster of the association (row-level security).
func transferApprovalInRoster(t *testing.T, e *reviewEnv, assoc string, q func(ctx context.Context, tx db.DBTX)) {
	t.Helper()
	err := db.InAssociation(context.Background(), e.pool, uuid.MustParse(assoc), "test@example.test", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		q(ctx, tx)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func transferApprovalSeedMember(t *testing.T, e *reviewEnv, assoc, email, position string) {
	t.Helper()
	transferApprovalInRoster(t, e, assoc, func(_ context.Context, tx db.DBTX) {
		governancetest.Member(t, tx, uuid.MustParse(assoc), email, position)
	})
}

type transferApprovalRevision struct {
	Position string
	Decision *uuid.UUID
	TermEnd  *time.Time
	Entries  int
}

// transferApprovalLatest reads the latest revision of the person's roster entry and the number of entries.
func transferApprovalLatest(t *testing.T, e *reviewEnv, assoc, email string) transferApprovalRevision {
	t.Helper()
	var r transferApprovalRevision
	transferApprovalInRoster(t, e, assoc, func(ctx context.Context, tx db.DBTX) {
		err := tx.QueryRow(ctx, `SELECT position, decision_id, term_end FROM board_member_revisions
			WHERE association_id = $1 AND sign_in_email = $2 ORDER BY id DESC LIMIT 1`, assoc, email).Scan(&r.Position, &r.Decision, &r.TermEnd)
		if err != nil {
			t.Errorf("latest revision of %s: %v", email, err)
		}
		if err := tx.QueryRow(ctx, `SELECT count(DISTINCT board_member_id) FROM board_member_revisions WHERE association_id = $1 AND sign_in_email = $2`, assoc, email).Scan(&r.Entries); err != nil {
			t.Errorf("entries of %s: %v", email, err)
		}
	})
	return r
}

func transferApprovalProbe(e *reviewEnv, t *testing.T, as, assoc string) (int, []byte) {
	t.Helper()
	status, _, body := e.do(t, as, http.MethodGet, "/probe/associations/"+assoc, "")
	return status, body
}

func transferApprovalSameDay(a *time.Time, want string) bool {
	return a != nil && a.Format("2006-01-02") == want
}

// AC-19, AC-20: term start 2026-11-05: the new голова is current from that day, the previous entry
// ends the day before, the other entries are unchanged, both revisions carry the decision, and the
// previous голова's session opened before the approval is refused at its next request.
func TestApprovalTransfer_SeatsTheNewHeadAndEndsThePreviousEntry(t *testing.T) {
	e := newApprovalEnv(t, nil)
	assoc, firstDecision := transferApprovalSeedHead(t, e)
	transferApprovalSeedMember(t, e, assoc, "other@example.test", "member")
	if status, body := transferApprovalProbe(e, t, "first", assoc); status != http.StatusOK {
		t.Fatalf("previous head before the approval = %d %s, want 200", status, body)
	}
	f := transferApprovalFile(t, e, "second", fileAppEdrpou, "", "2026-11-05")
	approvalRecordCheck(t, e, f, true, fileAppEdrpou, "Test User")

	status, body := approvalApprove(e, t, "operator", f, "")
	if status != http.StatusOK {
		t.Fatalf("approveApplication (transfer) = %d, want 200: %s", status, body)
	}
	dec := transferApprovalDecision(t, e, f)
	if dec == firstDecision {
		t.Fatal("the transfer reused the first decision")
	}
	if got := approvalState(t, e, f.app); got != "approved" {
		t.Errorf("application state = %q, want approved", got)
	}

	if m, ok := approvalMember(t, e, assoc, "second@example.test", transferApprovalDay("2026-11-05")); !ok || m.Position != "head" {
		t.Errorf("new head on 2026-11-05 = %+v ok=%v, want head", m, ok)
	}
	if _, ok := approvalMember(t, e, assoc, "second@example.test", transferApprovalDay("2026-11-04")); ok {
		t.Error("new head is a member before the term start")
	}
	if _, ok := approvalMember(t, e, assoc, "first@example.test", transferApprovalDay("2026-11-04")); !ok {
		t.Error("previous head is not a member on 2026-11-04, the last day of the term")
	}
	if _, ok := approvalMember(t, e, assoc, "first@example.test", transferApprovalDay("2026-11-05")); ok {
		t.Error("previous head is still a member on the new term start")
	}
	prev := transferApprovalLatest(t, e, assoc, "first@example.test")
	if !transferApprovalSameDay(prev.TermEnd, "2026-11-04") || prev.Decision == nil || prev.Decision.String() != dec {
		t.Errorf("previous revision = %+v, want ended 2026-11-04 under decision %s", prev, dec)
	}
	next := transferApprovalLatest(t, e, assoc, "second@example.test")
	if next.Position != "head" || next.Decision == nil || next.Decision.String() != dec {
		t.Errorf("new revision = %+v, want head under decision %s", next, dec)
	}
	if other := transferApprovalLatest(t, e, assoc, "other@example.test"); other.Position != "member" || other.TermEnd != nil || other.Decision != nil {
		t.Errorf("other member's entry = %+v, want untouched", other)
	}

	status, body = transferApprovalProbe(e, t, "first", assoc)
	if status != http.StatusForbidden || assocStateProblemCode(body) != "identity.not_current_member" {
		t.Errorf("previous head's next request = %d %s, want 403 identity.not_current_member", status, body)
	}
	if status, body := transferApprovalProbe(e, t, "second", assoc); status != http.StatusOK {
		t.Errorf("new head's request = %d %s, want 200", status, body)
	}
}

// AC-19: an applicant who is already on the roster gets no second entry, the entry becomes head.
func TestApprovalTransfer_AnApplicantOnTheRosterIsReseatedWithoutASecondEntry(t *testing.T) {
	e := newApprovalEnv(t, nil)
	assoc, _ := transferApprovalSeedHead(t, e)
	transferApprovalSeedMember(t, e, assoc, "second@example.test", "member")
	f := transferApprovalFile(t, e, "second", fileAppEdrpou, "", "2026-11-05")
	approvalRecordCheck(t, e, f, true, fileAppEdrpou, "Test User")
	if status, body := approvalApprove(e, t, "operator", f, ""); status != http.StatusOK {
		t.Fatalf("approveApplication (transfer) = %d, want 200: %s", status, body)
	}
	got := transferApprovalLatest(t, e, assoc, "second@example.test")
	if got.Entries != 1 || got.Position != "head" || got.TermEnd != nil || got.Decision == nil || got.Decision.String() != transferApprovalDecision(t, e, f) {
		t.Errorf("applicant's entry = %+v, want one open head entry under the decision", got)
	}
	if _, ok := approvalMember(t, e, assoc, "first@example.test", approvalNow()); ok {
		t.Error("previous head is still current")
	}
}

// AC-19b: two запити pending; approving one leaves the other pending; approving it later ends the
// entry of the голова confirmed by the first approval.
func TestApprovalTransfer_TheCompetingRequestStaysPendingAndEndsTheFirstFaction(t *testing.T) {
	e := newApprovalEnv(t, nil)
	assoc, _ := transferApprovalSeedHead(t, e)
	one := transferApprovalFile(t, e, "second", fileAppEdrpou, "", "2026-11-05")
	two := transferApprovalFile(t, e, "head", fileAppEdrpou, "", "2026-11-08")
	approvalRecordCheck(t, e, one, true, fileAppEdrpou, "Test User")
	approvalRecordCheck(t, e, two, true, fileAppEdrpou, "Test User")

	if status, body := approvalApprove(e, t, "operator", one, ""); status != http.StatusOK {
		t.Fatalf("first transfer = %d: %s", status, body)
	}
	if got := approvalState(t, e, two.app); got != "pending" {
		t.Fatalf("competing application state = %q, want pending", got)
	}
	if status, body := approvalApprove(e, t, "operator", two, ""); status != http.StatusOK {
		t.Fatalf("competing transfer = %d, want 200: %s", status, body)
	}
	prev := transferApprovalLatest(t, e, assoc, "second@example.test")
	if !transferApprovalSameDay(prev.TermEnd, "2026-11-07") {
		t.Errorf("first transfer's head entry = %+v, want ended 2026-11-07", prev)
	}
	if m, ok := approvalMember(t, e, assoc, "head@example.test", transferApprovalDay("2026-11-08")); !ok || m.Position != "head" {
		t.Errorf("competing head on 2026-11-08 = %+v ok=%v, want head", m, ok)
	}
}

// AC-19b edge: a term start on or before the previous entry's first day never ends it before that day.
func TestApprovalTransfer_ThePreviousEntryNeverEndsBeforeItsFirstDay(t *testing.T) {
	e := newApprovalEnv(t, nil)
	assoc, _ := transferApprovalSeedHead(t, e)
	one := transferApprovalFile(t, e, "second", fileAppEdrpou, "", "2026-11-05")
	two := transferApprovalFile(t, e, "head", fileAppEdrpou, "", "2026-11-05")
	approvalRecordCheck(t, e, one, true, fileAppEdrpou, "Test User")
	approvalRecordCheck(t, e, two, true, fileAppEdrpou, "Test User")
	for _, f := range []approvalFiled{one, two} {
		if status, body := approvalApprove(e, t, "operator", f, ""); status != http.StatusOK {
			t.Fatalf("transfer = %d, want 200: %s", status, body)
		}
	}
	prev := transferApprovalLatest(t, e, assoc, "second@example.test")
	if !transferApprovalSameDay(prev.TermEnd, "2026-11-05") {
		t.Errorf("entry that began 2026-11-05 = %+v, want ended 2026-11-05 (its first day)", prev)
	}
}

// AC-19c: the hand-made association gets its code, the member's entry gets head, no term ends.
func TestApprovalTransfer_AHandMadeAssociationGetsItsCodeAndItsHead(t *testing.T) {
	e := newApprovalEnv(t, nil)
	transferApprovalSeedMember(t, e, transferApprovalHandAssoc, "first@example.test", "member")
	transferApprovalSeedMember(t, e, transferApprovalHandAssoc, "other@example.test", "member")
	f := transferApprovalFile(t, e, "first", "55667788", transferApprovalHandAssoc, "2026-11-05")
	approvalRecordCheck(t, e, f, true, "55667788", "Test User")

	if status, body := approvalApprove(e, t, "operator", f, ""); status != http.StatusOK {
		t.Fatalf("approveApplication (hand-made) = %d, want 200: %s", status, body)
	}
	var code string
	var confirmed *uuid.UUID
	if err := e.pool.QueryRow(context.Background(), `SELECT coalesce(edrpou, ''), confirmed_by_decision_id FROM associations WHERE id = $1`, transferApprovalHandAssoc).Scan(&code, &confirmed); err != nil {
		t.Fatal(err)
	}
	if code != "55667788" || confirmed == nil || confirmed.String() != transferApprovalDecision(t, e, f) {
		t.Errorf("association = code %q confirmed by %v, want 55667788 confirmed by the decision", code, confirmed)
	}
	if got := transferApprovalLatest(t, e, transferApprovalHandAssoc, "first@example.test"); got.Position != "head" || got.Entries != 1 || got.TermEnd != nil {
		t.Errorf("member's entry = %+v, want one open head entry", got)
	}
	if n := approvalScalar[int](t, e, `SELECT count(*) FROM applications WHERE id = $1 AND association_id = $2`, f.app, transferApprovalHandAssoc); n != 1 {
		t.Error("application is not attached to the hand-made association")
	}
	var ended int
	transferApprovalInRoster(t, e, transferApprovalHandAssoc, func(ctx context.Context, tx db.DBTX) {
		_ = tx.QueryRow(ctx, `SELECT count(*) FROM board_member_revisions WHERE association_id = $1 AND term_end IS NOT NULL`, transferApprovalHandAssoc).Scan(&ended)
	})
	if ended != 0 {
		t.Errorf("%d entries ended, want none", ended)
	}
}

// AC-19, repo ADR 0006: no decision seated the голова of an association opened on the server; a transfer still ends
// that term.
func TestApprovalTransfer_EndsAHeadThatNoDecisionSeated(t *testing.T) {
	e := newApprovalEnv(t, nil)
	transferApprovalSeedMember(t, e, transferApprovalHandAssoc, "first@example.test", "head")
	transferApprovalSeedMember(t, e, transferApprovalHandAssoc, "other@example.test", "member")
	if _, err := e.pool.Exec(t.Context(), `UPDATE associations SET edrpou = '55667788' WHERE id = $1`, transferApprovalHandAssoc); err != nil {
		t.Fatal(err)
	}
	f := transferApprovalFile(t, e, "second", "55667788", "", "2026-11-05")
	approvalRecordCheck(t, e, f, true, "55667788", "Test User")
	if status, body := approvalApprove(e, t, "operator", f, ""); status != http.StatusOK {
		t.Fatalf("approveApplication = %d, want 200: %s", status, body)
	}
	if prev := transferApprovalLatest(t, e, transferApprovalHandAssoc, "first@example.test"); !transferApprovalSameDay(prev.TermEnd, "2026-11-04") {
		t.Errorf("previous head = %+v, want ended 2026-11-04", prev)
	}
	if other := transferApprovalLatest(t, e, transferApprovalHandAssoc, "other@example.test"); other.TermEnd != nil {
		t.Errorf("other member's entry = %+v, want untouched", other)
	}
}

// AC-19c, AC-16c: while the голова of the hand-made association is the оператор, it is refused.
func TestApprovalTransfer_AnOperatorHeadOfAHandMadeAssociationCannotBeDecided(t *testing.T) {
	e := newApprovalEnv(t, nil)
	transferApprovalSeedMember(t, e, transferApprovalHandAssoc, guardOperatorEmail, "member")
	f := transferApprovalFile(t, e, "operator", "55667788", transferApprovalHandAssoc, "2026-11-05")
	approvalRecordCheck(t, e, f, true, "55667788", "Test User")
	assocs, decisions := approvalAssociations(t, e), approvalDecisions(t, e)
	status, body := approvalApprove(e, t, "operator", f, "")
	approvalRefused(t, e, f, status, body, http.StatusConflict, "identity.operator_own_application", assocs, decisions)
	if got := approvalScalar[string](t, e, `SELECT coalesce(edrpou, '') FROM associations WHERE id = $1`, transferApprovalHandAssoc); got != "" {
		t.Errorf("association code = %q, want none", got)
	}
}

// AC-18b: no check, or an extract of another code, is refused and the roster stays as it was.
func TestApprovalTransfer_RefusesWithoutAMatchingCheckAndLeavesTheRoster(t *testing.T) {
	e := newApprovalEnv(t, nil)
	assoc, _ := transferApprovalSeedHead(t, e)
	assocs, decisions := approvalAssociations(t, e), approvalDecisions(t, e)
	for _, c := range []struct {
		name, code string
		check      bool
		want       string
	}{
		{"no check", fileAppEdrpou, false, "identity.signature_not_checked"},
		{"another code", fileAppEdrpou, true, "identity.extract_code_mismatch"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := transferApprovalFile(t, e, "second", c.code, "", "2026-11-05")
			defer func() {
				if _, err := e.pool.Exec(context.Background(), `UPDATE applications SET state = 'rejected' WHERE id = $1`, f.app); err != nil {
					t.Error(err)
				}
			}()
			if c.check {
				approvalRecordCheck(t, e, f, true, "87654321", "Test User")
			}
			status, body := approvalApprove(e, t, "operator", f, "")
			approvalRefused(t, e, f, status, body, http.StatusConflict, c.want, assocs, decisions)
			if _, ok := approvalMember(t, e, assoc, "second@example.test", approvalNow()); ok {
				t.Error("applicant was seated by a refused approval")
			}
			if m, ok := approvalMember(t, e, assoc, "first@example.test", approvalNow()); !ok || m.Position != "head" {
				t.Errorf("previous head = %+v ok=%v after a refusal, want unchanged", m, ok)
			}
		})
	}
}

// AC-24b: the association stays disabled.
func TestApprovalTransfer_ADisabledAssociationStaysDisabled(t *testing.T) {
	e := newApprovalEnv(t, nil)
	assoc, _ := transferApprovalSeedHead(t, e)
	transferApprovalInRoster(t, e, assoc, func(ctx context.Context, tx db.DBTX) {
		if _, err := tx.Exec(ctx, `UPDATE associations SET state = 'disabled' WHERE id = $1`, assoc); err != nil {
			t.Fatal(err)
		}
	})
	f := transferApprovalFile(t, e, "second", fileAppEdrpou, "", "2026-11-05")
	approvalRecordCheck(t, e, f, true, fileAppEdrpou, "Test User")
	if status, body := approvalApprove(e, t, "operator", f, ""); status != http.StatusOK {
		t.Fatalf("approveApplication (disabled) = %d, want 200: %s", status, body)
	}
	if got := approvalScalar[string](t, e, `SELECT state FROM associations WHERE id = $1`, assoc); got != "disabled" {
		t.Errorf("association state = %q, want disabled", got)
	}
	if m, ok := approvalMember(t, e, assoc, "second@example.test", transferApprovalDay("2026-11-05")); !ok || m.Position != "head" {
		t.Errorf("new head = %+v ok=%v, want head", m, ok)
	}
}

// A failing end-of-term step undoes everything, including the decision.
func TestApprovalTransfer_AFailingRosterStepRollsBackEverything(t *testing.T) {
	failEnd := false
	e := newApprovalEnvWith(t, nil, func(ctx context.Context, assoc, member uuid.UUID, date time.Time, decision uuid.UUID) error {
		if failEnd {
			return errors.New("roster unavailable")
		}
		return errors.New("unexpected end of a term")
	})
	assoc, _ := transferApprovalSeedHead(t, e)
	failEnd = true
	f := transferApprovalFile(t, e, "second", fileAppEdrpou, "", "2026-11-05")
	approvalRecordCheck(t, e, f, true, fileAppEdrpou, "Test User")
	assocs, decisions := approvalAssociations(t, e), approvalDecisions(t, e)

	status, body := approvalApprove(e, t, "operator", f, "")
	approvalRefused(t, e, f, status, body, http.StatusInternalServerError, "", assocs, decisions)
	if _, ok := approvalMember(t, e, assoc, "second@example.test", approvalNow()); ok {
		t.Error("applicant stayed seated after the rollback")
	}
	if m, ok := approvalMember(t, e, assoc, "first@example.test", approvalNow()); !ok || m.Position != "head" {
		t.Errorf("previous head = %+v ok=%v after the rollback, want unchanged", m, ok)
	}
}

// transferApprovalSeedHeadUntil is transferApprovalSeedHead for a заявка that names a term end.
func transferApprovalSeedHeadUntil(t *testing.T, e *reviewEnv, termEnd string) (assoc string) {
	t.Helper()
	fields := fileAppFields()
	fields["term_end"] = termEnd
	id := e.fileAs(t, "first", fields, fileAppPDF(512))
	f := approvalFiled{app: id, filing: e.review(t, id).Filings[0].ID}
	approvalGoodCheck(t, e, f)
	if status, body := approvalApprove(e, t, "operator", f, ""); status != http.StatusOK {
		t.Fatalf("seeding approval = %d: %s", status, body)
	}
	return approvalScalar[string](t, e, `SELECT association_id::text FROM applications WHERE id = $1`, f.app)
}

// AC-08: the term end filed with the заявка lands on the roster entry of the new голова.
func TestApproval_TheFiledTermEndIsStoredOnTheRosterEntry(t *testing.T) {
	e := newApprovalEnv(t, nil)
	assoc := transferApprovalSeedHeadUntil(t, e, approvalTermEnd())
	got := transferApprovalLatest(t, e, assoc, "first@example.test")
	if got.Position != "head" || !transferApprovalSameDay(got.TermEnd, approvalTermEnd()) {
		t.Errorf("head's entry = %+v, want head with term end %s", got, approvalTermEnd())
	}
	if _, ok := approvalMember(t, e, assoc, "first@example.test", transferApprovalDay(approvalTermEnd())); !ok {
		t.Error("head is not a member on the last day of the term")
	}
	if _, ok := approvalMember(t, e, assoc, "first@example.test", transferApprovalDay(approvalTermEnd()).AddDate(0, 0, 1)); ok {
		t.Error("head is a member after the filed term end")
	}
}

// AC-19, AC-30: the previous голова's entry already has a future term end; the transfer still ends
// it the day before the new term, seats the applicant, and leaves exactly one current head.
func TestApprovalTransfer_EndsAPreviousHeadWhoseEntryHasAFutureTermEnd(t *testing.T) {
	e := newApprovalEnv(t, nil)
	assoc := transferApprovalSeedHeadUntil(t, e, approvalTermEnd())
	if status, body := transferApprovalProbe(e, t, "first", assoc); status != http.StatusOK {
		t.Fatalf("previous head before the transfer = %d %s, want 200", status, body)
	}
	f := transferApprovalFile(t, e, "second", fileAppEdrpou, "", "2026-11-05")
	approvalRecordCheck(t, e, f, true, fileAppEdrpou, "Test User")
	if status, body := approvalApprove(e, t, "operator", f, ""); status != http.StatusOK {
		t.Fatalf("approveApplication (transfer) = %d, want 200: %s", status, body)
	}
	dec := transferApprovalDecision(t, e, f)

	prev := transferApprovalLatest(t, e, assoc, "first@example.test")
	if !transferApprovalSameDay(prev.TermEnd, "2026-11-04") || prev.Decision == nil || prev.Decision.String() != dec {
		t.Errorf("previous revision = %+v, want ended 2026-11-04 under decision %s", prev, dec)
	}
	if _, ok := approvalMember(t, e, assoc, "first@example.test", transferApprovalDay("2026-11-16")); ok {
		t.Error("previous head is still current")
	}
	if m, ok := approvalMember(t, e, assoc, "second@example.test", transferApprovalDay("2026-11-16")); !ok || m.Position != "head" {
		t.Errorf("new head = %+v ok=%v, want head", m, ok)
	}
	if status, body := transferApprovalProbe(e, t, "first", assoc); status != http.StatusForbidden || assocStateProblemCode(body) != "identity.not_current_member" {
		t.Errorf("previous head's next request = %d %s, want 403 identity.not_current_member", status, body)
	}
	if status, body := transferApprovalProbe(e, t, "second", assoc); status != http.StatusOK {
		t.Errorf("new head's request = %d %s, want 200", status, body)
	}
}

// AC-19: a previous голова whose term end is already earlier than the day before the new term keeps it.
func TestApprovalTransfer_APreviousHeadKeepsAnEarlierTermEnd(t *testing.T) {
	e := newApprovalEnv(t, nil)
	assoc := transferApprovalSeedHeadUntil(t, e, approvalTermEnd())
	transferApprovalInRoster(t, e, assoc, func(ctx context.Context, tx db.DBTX) {
		tag, err := tx.Exec(ctx, `UPDATE board_member_revisions SET term_end = '2026-11-10' WHERE association_id = $1 AND sign_in_email = 'first@example.test'`, assoc)
		if err != nil || tag.RowsAffected() != 1 {
			t.Fatalf("shorten the term: rows=%d err=%v", tag.RowsAffected(), err)
		}
	})
	f := transferApprovalFile(t, e, "second", fileAppEdrpou, "", "2026-11-15")
	approvalRecordCheck(t, e, f, true, fileAppEdrpou, "Test User")
	if status, body := approvalApprove(e, t, "operator", f, ""); status != http.StatusOK {
		t.Fatalf("approveApplication (transfer) = %d, want 200: %s", status, body)
	}
	prev := transferApprovalLatest(t, e, assoc, "first@example.test")
	if !transferApprovalSameDay(prev.TermEnd, "2026-11-10") {
		t.Errorf("previous revision = %+v, want its own end 2026-11-10 kept", prev)
	}
	if m, ok := approvalMember(t, e, assoc, "second@example.test", transferApprovalDay("2026-11-16")); !ok || m.Position != "head" {
		t.Errorf("new head = %+v ok=%v, want head", m, ok)
	}
}

// AC-19c: the hand-made association's member, re-seated from an entry that has a term end, stays one
// entry, becomes head and keeps that end.
func TestApprovalTransfer_AHandMadeHeadWithATermEndKeepsItsEntryAndEnd(t *testing.T) {
	e := newApprovalEnv(t, nil)
	assoc := transferApprovalHandAssoc
	transferApprovalInRoster(t, e, assoc, func(_ context.Context, tx db.DBTX) {
		governancetest.MemberTerm(t, tx, uuid.MustParse(assoc), "first@example.test", "member", transferApprovalDay("2026-01-01"), transferApprovalDay(approvalTermEnd()))
	})
	f := transferApprovalFile(t, e, "first", "55667788", assoc, "2026-11-05")
	approvalRecordCheck(t, e, f, true, "55667788", "Test User")
	if status, body := approvalApprove(e, t, "operator", f, ""); status != http.StatusOK {
		t.Fatalf("approveApplication (hand-made) = %d, want 200: %s", status, body)
	}
	got := transferApprovalLatest(t, e, assoc, "first@example.test")
	if got.Entries != 1 || got.Position != "head" || !transferApprovalSameDay(got.TermEnd, approvalTermEnd()) {
		t.Errorf("member's entry = %+v, want one head entry ending %s", got, approvalTermEnd())
	}
}

// transferApprovalEditEntry is what updateBoardMember does to an entry: a new revision with a fixed name
// that keeps the position and the decision of the latest one (ChangeMember copies the decision forward).
func transferApprovalEditEntry(t *testing.T, e *reviewEnv, assoc, email, name string) {
	t.Helper()
	transferApprovalInRoster(t, e, assoc, func(ctx context.Context, tx db.DBTX) {
		_, err := tx.Exec(ctx, `INSERT INTO board_member_revisions
			(id, association_id, board_member_id, full_name, sign_in_email, term_start, term_end, position, decision_id)
			SELECT $3, association_id, board_member_id, $4, sign_in_email, term_start, term_end, position, decision_id
			FROM board_member_revisions WHERE association_id = $1 AND sign_in_email = $2 ORDER BY id DESC LIMIT 1`,
			assoc, email, uuid.Must(uuid.NewV7()), name)
		if err != nil {
			t.Fatalf("edit entry of %s: %v", email, err)
		}
	})
}

// AC-19b: a later transfer ends the term of the голова confirmed by the first approval. An edit of the
// previous голова's entry (it carries the first transfer's decision too) turns neither answer around:
// the second transfer ends the голова the first transfer seated.
func TestApprovalTransfer_AnEditOfThePreviousHeadDoesNotTurnTheNextTransferAround(t *testing.T) {
	e := newApprovalEnv(t, nil)
	assoc, _ := transferApprovalSeedHead(t, e)

	f1 := transferApprovalFile(t, e, "second", fileAppEdrpou, "", "2026-11-05")
	approvalRecordCheck(t, e, f1, true, fileAppEdrpou, "Test User")
	if status, body := approvalApprove(e, t, "operator", f1, ""); status != http.StatusOK {
		t.Fatalf("first transfer = %d: %s", status, body)
	}
	transferApprovalEditEntry(t, e, assoc, "first@example.test", "Test User Fixed")

	f2 := transferApprovalFile(t, e, "head", fileAppEdrpou, "", "2026-11-10")
	approvalRecordCheck(t, e, f2, true, fileAppEdrpou, "Test User")
	if status, body := approvalApprove(e, t, "operator", f2, ""); status != http.StatusOK {
		t.Fatalf("second transfer = %d: %s", status, body)
	}

	if _, ok := approvalMember(t, e, assoc, "second@example.test", transferApprovalDay("2026-11-10")); ok {
		t.Error("the голова the first transfer seated is still current on the second term start")
	}
	if _, ok := approvalMember(t, e, assoc, "second@example.test", transferApprovalDay("2026-11-09")); !ok {
		t.Error("the голова the first transfer seated is not a member on 2026-11-09, the last day of the term")
	}
	status, body := transferApprovalProbe(e, t, "second", assoc)
	if status != http.StatusForbidden || assocStateProblemCode(body) != "identity.not_current_member" {
		t.Errorf("first transfer's голова next request = %d %s, want 403 identity.not_current_member", status, body)
	}
	if status, body := transferApprovalProbe(e, t, "head", assoc); status != http.StatusOK {
		t.Errorf("second transfer's голова request = %d %s, want 200", status, body)
	}
}

type transferApprovalListed struct {
	SignInEmail    string  `json:"sign_in_email"`
	Position       string  `json:"position"`
	DecisionID     *string `json:"decision_id"`
	DecisionEffect *string `json:"decision_effect"`
}

// transferApprovalRoster reads listBoardMembers over the API as `as` and returns the entries by e-mail.
func transferApprovalRoster(t *testing.T, e *reviewEnv, as, assoc string) map[string][]transferApprovalListed {
	t.Helper()
	status, _, body := e.do(t, as, http.MethodGet, "/governance/associations/"+assoc+"/board-members", "")
	if status != http.StatusOK {
		t.Fatalf("listBoardMembers = %d: %s", status, body)
	}
	var page struct {
		Items      []transferApprovalListed `json:"items"`
		NextCursor *string                  `json:"next_cursor"`
	}
	if err := json.Unmarshal(body, &page); err != nil {
		t.Fatal(err)
	}
	if page.NextCursor != nil {
		t.Fatalf("roster spans more than one page: %s", body)
	}
	by := map[string][]transferApprovalListed{}
	for _, it := range page.Items {
		by[it.SignInEmail] = append(by[it.SignInEmail], it)
	}
	return by
}

func transferApprovalWantEntry(t *testing.T, by map[string][]transferApprovalListed, email, effect, decision string) {
	t.Helper()
	items := by[email]
	if len(items) != 1 {
		t.Errorf("%s has %d entries on the roster, want 1", email, len(items))
		return
	}
	it := items[0]
	if it.DecisionEffect == nil || *it.DecisionEffect != effect || it.DecisionID == nil || *it.DecisionID != decision {
		t.Errorf("%s entry = effect %q decision %q, want %s under decision %s", email, deref(it.DecisionEffect), deref(it.DecisionID), effect, decision)
	}
}

// AC-19b, AC-20: a connection and two approved transfers in a row; the roster read through the API
// reports the first голова ended by the first transfer, the second ended by the second, the third
// seated by the second, each entry with the decision that did it.
func TestApprovalTransfer_TheRosterReportsEachEntrysDecisionEffectAfterTwoTransfers(t *testing.T) {
	e := newApprovalEnv(t, nil)
	assoc, _ := transferApprovalSeedHead(t, e)

	f1 := transferApprovalFile(t, e, "second", fileAppEdrpou, "", "2026-11-05")
	approvalRecordCheck(t, e, f1, true, fileAppEdrpou, "Test User")
	if status, body := approvalApprove(e, t, "operator", f1, ""); status != http.StatusOK {
		t.Fatalf("first transfer = %d: %s", status, body)
	}
	f2 := transferApprovalFile(t, e, "head", fileAppEdrpou, "", "2026-11-10")
	approvalRecordCheck(t, e, f2, true, fileAppEdrpou, "Test User")
	if status, body := approvalApprove(e, t, "operator", f2, ""); status != http.StatusOK {
		t.Fatalf("second transfer = %d: %s", status, body)
	}
	d1, d2 := transferApprovalDecision(t, e, f1), transferApprovalDecision(t, e, f2)
	if d1 == d2 {
		t.Fatal("the two transfers share a decision")
	}

	by := transferApprovalRoster(t, e, "head", assoc)
	if len(by) != 3 {
		t.Errorf("roster has %d people, want 3: %+v", len(by), by)
	}
	transferApprovalWantEntry(t, by, "first@example.test", "ended", d1)
	transferApprovalWantEntry(t, by, "second@example.test", "ended", d2)
	transferApprovalWantEntry(t, by, "head@example.test", "seated", d2)
}

// AC-19, AC-20: an applicant already on the roster is re-seated on the existing entry, which the
// roster reports once, seated, under the transfer's decision; the previous голова is ended by it.
func TestApprovalTransfer_AReseatedApplicantHasOneEntryReportedSeated(t *testing.T) {
	e := newApprovalEnv(t, nil)
	assoc, _ := transferApprovalSeedHead(t, e)
	transferApprovalSeedMember(t, e, assoc, "second@example.test", "member")
	f := transferApprovalFile(t, e, "second", fileAppEdrpou, "", "2026-11-05")
	approvalRecordCheck(t, e, f, true, fileAppEdrpou, "Test User")
	if status, body := approvalApprove(e, t, "operator", f, ""); status != http.StatusOK {
		t.Fatalf("transfer = %d: %s", status, body)
	}
	dec := transferApprovalDecision(t, e, f)

	by := transferApprovalRoster(t, e, "second", assoc)
	if len(by) != 2 {
		t.Errorf("roster has %d people, want 2: %+v", len(by), by)
	}
	transferApprovalWantEntry(t, by, "second@example.test", "seated", dec)
	if got := by["second@example.test"]; len(got) == 1 && got[0].Position != "head" {
		t.Errorf("re-seated applicant position = %q, want head", got[0].Position)
	}
	transferApprovalWantEntry(t, by, "first@example.test", "ended", dec)
}

func deref(s *string) string {
	if s == nil {
		return "<null>"
	}
	return *s
}
