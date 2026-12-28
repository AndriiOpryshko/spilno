package governance_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// The number, date and final PDF of a protocol over HTTP (board-protocol T49: AC-100, AC-101, AC-103, AC-104,
// AC-106, AC-115 to AC-118). The settings of newPollEnv start the register at 31.

// addPrintCopy inserts a void preview of the protocol, as one deleted long ago would leave.
func (e *draftEnv) addPrintCopy(t *testing.T, protocol string) {
	t.Helper()
	file := uuid.Must(uuid.NewV7())
	e.exec(t, `INSERT INTO files (id, association_id, drive_file_id, drive_revision_id, sha256, size_bytes, media_type, original_name)
		VALUES ($1, $2, $3, 'r1', '\x00', 1, 'application/pdf', 'p.pdf')`, file, e.a, "drive-"+file.String())
	e.exec(t, `INSERT INTO print_copies (id, association_id, protocol_id, protocol_revision, file_id, requested_by_member_id, voided_at)
		VALUES ($1, $2, $3, 1, $4, $5, now())`, uuid.Must(uuid.NewV7()), e.a, protocol, file, e.headID)
}

func (e *caseEnv) get(t *testing.T, id string) voted {
	t.Helper()
	return wantVoted(t, e.call(t, "head", "GET", e.protocolPath(id), nil), http.StatusOK)
}

// inVote is a protocol of a meeting on date whose vote is open.
func (e *caseEnv) inVote(t *testing.T, date string) voted {
	t.Helper()
	p, _ := e.readyToVote(t)
	if date != "" {
		p = wantVoted(t, e.call(t, "head", "PUT", e.protocolPath(p.ID)+"/meeting",
			map[string]any{"protocol_revision": p.Revision, "meeting_date": date, "chair_board_member_id": e.headA}), 200)
	}
	return wantVoted(t, e.startPoll(t, p), http.StatusCreated)
}

func (e *caseEnv) finishPoll(t *testing.T, as string, p voted, round int) caseResp {
	t.Helper()
	return e.call(t, as, "POST", fmt.Sprintf("%s/poll-rounds/%d/finish", e.protocolPath(p.ID), round),
		map[string]any{"protocol_revision": p.Revision})
}

func (e *caseEnv) finished(t *testing.T, date string) voted {
	t.Helper()
	p := e.inVote(t, date)
	return wantVoted(t, e.finishPoll(t, "head", p, 1), http.StatusOK)
}

func (e *caseEnv) setNumber(t *testing.T, as string, p voted, number int) caseResp {
	t.Helper()
	return e.call(t, as, "PUT", e.protocolPath(p.ID)+"/number", map[string]any{"protocol_revision": p.Revision, "number": number})
}

func (e *caseEnv) setDate(t *testing.T, as string, p voted, date string) caseResp {
	t.Helper()
	return e.call(t, as, "PUT", e.protocolPath(p.ID)+"/date", map[string]any{"protocol_revision": p.Revision, "meeting_date": date})
}

type renumberLine struct {
	ID       string `json:"protocol_id"`
	Revision int    `json:"protocol_revision"`
	Date     string `json:"meeting_date"`
	Old      int    `json:"old_number"`
	New      int    `json:"new_number"`
	Signed   bool   `json:"signed"`
	Paper    *int   `json:"paper_number"`
}

type renumbering struct {
	Items      []renumberLine `json:"items"`
	OutOfOrder *bool          `json:"out_of_order"`
}

func (e *caseEnv) outOfOrder(t *testing.T) bool {
	t.Helper()
	got := e.call(t, "head", "GET", e.renumberingPath(), nil)
	wantProblem(t, "renumbering list", got, http.StatusOK, "")
	r := decodeCase[renumbering](t, got)
	if r.OutOfOrder == nil {
		t.Fatalf("no out_of_order: %s", got.body)
	}
	return *r.OutOfOrder
}

// AC-117: a gap alone is something to renumber, not a wrong order.
func TestRenumberingOutOfOrder(t *testing.T) {
	e := newPollEnv(t)
	march, may := e.finished(t, pageDay(3, 3)), e.finished(t, pageDay(5, 5))
	e.finished(t, pageDay(5, 5)) // the same date, whatever its number, is in order
	may = wantVoted(t, e.setNumber(t, "head", may, 40), 200)
	if len(e.renumberingList(t)) == 0 || e.outOfOrder(t) {
		t.Errorf("a gap only: list %v, out_of_order %v", e.renumberingList(t), e.outOfOrder(t))
	}
	march = wantVoted(t, e.setNumber(t, "head", march, 41), 200)
	if !e.outOfOrder(t) {
		t.Error("a later date with a smaller number is in order")
	}
	e.sql(t, `UPDATE protocols SET state = 'withdrawn' WHERE id = $1`, march.ID)
	if !e.outOfOrder(t) {
		t.Error("a withdrawn one does not count")
	}
	got := e.accept(t, "head", e.renumberingList(t))
	wantProblem(t, "accept", got, http.StatusOK, "")
	if r := decodeCase[renumbering](t, got); r.OutOfOrder == nil || !*r.OutOfOrder {
		t.Errorf("after the renumbering the withdrawn 41 is still before May: %s", got.body)
	}
	if e.get(t, may.ID).Number == nil {
		t.Error("May lost its number")
	}
}

func (e *caseEnv) renumberingPath() string { return protocolsPath(e.a) + "/renumbering" }

func (e *caseEnv) renumberingList(t *testing.T) []renumberLine {
	t.Helper()
	got := e.call(t, "head", "GET", e.renumberingPath(), nil)
	wantProblem(t, "renumbering list", got, http.StatusOK, "")
	return decodeCase[renumbering](t, got).Items
}

func (e *caseEnv) accept(t *testing.T, as string, items []renumberLine) caseResp {
	t.Helper()
	body := []any{}
	for _, it := range items {
		body = append(body, map[string]any{"protocol_id": it.ID, "protocol_revision": it.Revision, "new_number": it.New})
	}
	return e.call(t, as, "POST", e.renumberingPath(), map[string]any{"items": body})
}

// current is the one PDF of p that is not void.
func current(t *testing.T, p voted) (number int, file caseFile) {
	t.Helper()
	n := 0
	for _, c := range p.Copies {
		if c.VoidedAt == nil {
			n++
			if c.Number != nil {
				number = *c.Number
			}
			file = c.File
		}
	}
	if n != 1 {
		t.Fatalf("%d current PDFs: %+v", n, p.Copies)
	}
	return number, file
}

// wantNumber fails unless p holds number and its one current PDF prints it.
func (e *caseEnv) wantNumber(t *testing.T, p voted, number int) string {
	t.Helper()
	got, file := current(t, p)
	if p.Number == nil || *p.Number != number || got != number {
		t.Fatalf("number %v, PDF %d, want %d", p.Number, got, number)
	}
	all, _ := e.pdfText(t, file.ID)
	want := fmt.Sprintf("Протокол № %d від %s.pdf", number, dotted(t, p.Meeting.Date))
	if file.Name != want || !strings.Contains(all, fmt.Sprintf("ПРОТОКОЛ № %d ", number)) || strings.Contains(all, "ПРОЄКТ ДЛЯ") {
		t.Fatalf("PDF %q (want %q): %s", file.Name, want, all)
	}
	return all
}

func (e *caseEnv) next(t *testing.T) int {
	t.Helper()
	var n int
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		if err := tx.QueryRow(ctx, `SELECT next_number FROM protocol_registers WHERE association_id = $1`, e.a).Scan(&n); err != nil {
			t.Fatal(err)
		}
	})
	return n
}

// state is everything an action may change: the protocols as read, the meetings, the rows and the files kept.
func (e *caseEnv) state(t *testing.T, ps ...voted) string {
	t.Helper()
	out := fmt.Sprintf("files %d, stored %d, copies %d, next %d\n", e.rows(t, "files"), e.files.stored(), e.rows(t, "print_copies"), e.next(t))
	for _, p := range ps {
		out += string(e.call(t, "head", "GET", e.protocolPath(p.ID), nil).body) + "\n"
	}
	return out
}

// AC-100, AC-115: a draft and a vote have no number; the finish gives the next one and makes the final PDF.
func TestFinishPollRound(t *testing.T) {
	e := newPollEnv(t)
	var second uuid.UUID
	aid := uuid.MustParse(e.a)
	e.seed(t, aid, func(ctx context.Context, tx db.DBTX) {
		governancetest.Member(t, tx, aid, caseAuditorEmail, "auditor")
		governancetest.Member(t, tx, aid, "second@example.test", "member")
		if err := tx.QueryRow(ctx, `SELECT board_member_id FROM board_member_revisions WHERE sign_in_email = 'second@example.test'`).Scan(&second); err != nil {
			t.Fatal(err)
		}
	})
	p, _ := e.readyToVote(t)
	page := e.addPageItem(t, p.pageProtocol)
	wantPage(t, e.word(t, page, 1, "Друге питання", text("Друге рішення.")), 200)
	p = wantVoted(t, e.startPoll(t, e.get(t, p.ID)), http.StatusCreated)
	if p.Number != nil || *p.Rounds[0].NotVoted != 2 {
		t.Fatalf("in voting: number %v, not voted %v", p.Number, p.Rounds[0].NotVoted)
	}
	got := e.vote(t, "head", p, 1, p.Items[0].ID, e.headA, "for")
	if n := decodeCase[voteRound](t, got).NotVoted; *n != 2 {
		t.Errorf("one item of two voted: %d have not voted, want 2", *n)
	}
	got = e.vote(t, "head", p, 1, p.Items[1].ID, e.headA, "for")
	if n := decodeCase[voteRound](t, got).NotVoted; *n != 1 || *e.get(t, p.ID).Rounds[0].NotVoted != 1 {
		t.Errorf("both items voted: %d have not voted, want 1", *n)
	}
	e.seed(t, aid, func(ctx context.Context, tx db.DBTX) { // second votes against on the first item only
		if _, err := tx.Exec(ctx, `INSERT INTO poll_votes (id, association_id, poll_round_id, agenda_item_id, board_member_id, choice)
			SELECT $1, $2, id, $3, $4, 'against' FROM poll_rounds WHERE protocol_id = $5`,
			uuid.Must(uuid.NewV7()), aid, p.Items[0].ID, second, p.ID); err != nil {
			t.Fatal(err)
		}
	})
	frozen := e.frozen(t)

	var held int32
	e.files.onUpload = func() { held = e.pool.Stat().AcquiredConns() }
	wantProblem(t, "no such round", e.finishPoll(t, "head", p, 2), 404, "")
	done := wantVoted(t, e.finishPoll(t, "second", p, 1), http.StatusOK) // head opened it
	e.files.onUpload = nil
	round := done.Rounds[0]
	if held != 0 || done.State != "ready_for_signing" || done.Revision != p.Revision+1 || round.ClosedAt == nil ||
		*round.ClosedBy != second.String() || round.NotVoted != nil || round.Revision != p.Revision ||
		done.Copies[1].VoidedAt == nil || done.Copies[1].Number != nil || e.frozen(t) != frozen {
		t.Fatalf("held %d; finished = %+v", held, done)
	}
	// AC-115: the finished round's votes are the counted ones.
	wantTally(t, "after the finish", done, 1, 1, 2)
	wantTally(t, "on a fresh read", e.get(t, p.ID), 1, 1, 2)
	all := e.wantNumber(t, done, 31)
	for _, want := range []string{"Підписи членів правління " + pollAssociation + ":", "Друге рішення.", dotted(t, p.Meeting.Date)} {
		if !strings.Contains(all, want) {
			t.Errorf("the final PDF lacks %q: %s", want, all)
		}
	}
	// AC-115: the results are written by hand, only the blank line of the template names them.
	if strings.Contains(strings.ReplaceAll(all, "____ (прийнято / не прийнято).", ""), "прийнято") {
		t.Errorf("a result is printed: %s", all)
	}
	wantProblem(t, "wording after the finish", e.word(t, done.pageProtocol, 0, "Інша тема", text("Інший текст.")),
		409, "governance.transition_not_allowed")
	up := e.files.uploaded()
	if last := up[len(up)-1]; last.Path[1].Key != p.ID || last.Path[1].Name != "Протокол від "+dotted(t, p.Meeting.Date) {
		t.Errorf("stored in %v", last.Path)
	}
	if e.next(t) != 32 {
		t.Errorf("next = %d, want 32", e.next(t))
	}
	wantProblem(t, "finished twice", e.finishPoll(t, "head", done, 1), 409, "governance.poll_not_open")
	wantProblem(t, "stale finish", e.finishPoll(t, "head", p, 1), 409, "governance.draft_revision_conflict")
	wantProblem(t, "vote after", e.vote(t, "head", done, 1, p.Items[0].ID, e.headA, "against"), 409, "governance.poll_not_open")
	draft := e.draft(t)
	returned := wantVoted(t, e.returnPoll(t, done), http.StatusOK)
	wantTally(t, "after a return", returned, 0, 0, 2) // AC-05d
	done = wantVoted(t, e.finishPoll(t, "head", wantVoted(t, e.startPoll(t, returned), http.StatusCreated), 2), http.StatusOK)
	wantTally(t, "the returned round after another finish", done, 0, 0, 2)
	// The contract: rounds and PDFs newest first.
	if done.Rounds[0].Number != 2 || done.Rounds[1].Number != 1 || done.Copies[0].VoidedAt != nil ||
		done.Copies[0].Revision < done.Copies[len(done.Copies)-1].Revision {
		t.Errorf("not newest first: %+v %+v", done.Rounds, done.Copies)
	}
	wantProblem(t, "number of a чернетка", e.setNumber(t, "head", draft, 40), 409, "governance.transition_not_allowed")
	wantProblem(t, "date of a чернетка", e.setDate(t, "head", draft, pageDay(3, 3)), 409, "governance.transition_not_allowed")
	voting := e.inVote(t, "")
	wantProblem(t, "number while voting", e.setNumber(t, "head", voting, 40), 409, "governance.transition_not_allowed")
	wantProblem(t, "date while voting", e.setDate(t, "head", voting, pageDay(3, 3)), 409, "governance.transition_not_allowed")
	wantProblem(t, "date change while voting", e.call(t, "head", "GET", e.protocolPath(voting.ID)+"/date-change?meeting_date="+pageDay(3, 3), nil),
		409, "governance.transition_not_allowed")
	e.sql(t, `UPDATE protocols SET state = 'withdrawn' WHERE id = $1`, voting.ID)
	wantProblem(t, "withdrawn", e.finishPoll(t, "head", voting, 1), 409, "governance.transition_not_allowed")
	e.sql(t, `UPDATE protocols SET state = 'signed' WHERE id = $1`, done.ID)
	wantProblem(t, "signed finish", e.finishPoll(t, "head", done, 1), 409, "governance.protocol_locked")
	wantProblem(t, "signed number", e.setNumber(t, "head", done, 40), 409, "governance.protocol_locked")
	wantProblem(t, "signed date", e.setDate(t, "head", done, pageDay(3, 3)), 409, "governance.protocol_locked")
}

// leaveDuringUpload sends the request and goes away while its first upload is under way; meanwhile, when given, runs
// before that upload ends.
// formBody is a body that is not JSON.
type formBody struct {
	r           io.Reader
	contentType string
}

func (e *caseEnv) leaveDuringUpload(t *testing.T, method, path string, body any, meanwhile ...func()) {
	t.Helper()
	uploading, release := make(chan struct{}), make(chan struct{})
	e.onUploadOnce(func() { close(uploading); <-release })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	form, multipart := body.(formBody)
	if !multipart {
		form = formBody{strings.NewReader(libMarshal(t, body)), "application/json"}
	}
	req, err := http.NewRequestWithContext(ctx, method, e.srv.URL+path, form.r)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", form.contentType)
	req.AddCookie(e.cookies["head"])
	gone := make(chan error, 1)
	go func() {
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			resp.Body.Close()
		}
		gone <- err
	}()
	<-uploading
	cancel()
	if err := <-gone; !errors.Is(err, context.Canceled) {
		t.Fatalf("request: %v", err)
	}
	time.Sleep(100 * time.Millisecond) // the server notices the closed connection
	for _, f := range meanwhile {
		f()
	}
	close(release)
}

// until reads the protocol until it is in state.
func (e *caseEnv) until(t *testing.T, id, state string) voted {
	t.Helper()
	var p voted
	for range 100 {
		if p = e.get(t, id); p.State == state {
			return p
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("still %s, want %s", p.State, state)
	return p
}

// A closed page lets the action finish: no file the storage kept is left without its record.
func TestPDFOutlivesTheClient(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	stored, files := e.files.stored(), e.rows(t, "files")
	kept := func(what string, made int) {
		t.Helper()
		if s, r := e.files.stored()-stored, e.rows(t, "files")-files; s != made || r != made {
			t.Errorf("%s: %d files stored, %d recorded, want %d of each", what, s, r, made)
		}
	}
	e.leaveDuringUpload(t, "POST", e.protocolPath(p.ID)+"/poll-rounds", map[string]any{"protocol_revision": p.Revision})
	p = e.until(t, p.ID, "ready_for_vote")
	kept("preview", 1)
	e.leaveDuringUpload(t, "POST", e.protocolPath(p.ID)+"/poll-rounds/1/finish", map[string]any{"protocol_revision": p.Revision})
	e.wantNumber(t, e.until(t, p.ID, "ready_for_signing"), 31)
	kept("final", 2)
}

// A closed page does not stop the second try either: the first number is changed between the layout of the final PDF and
// its record, so the finish lays out again with the new one and keeps only that file.
func TestFinishTriesAgainWithoutTheClient(t *testing.T) {
	e := newPollEnv(t)
	p := e.inVote(t, "")
	stored, files := e.files.stored(), e.rows(t, "files")
	e.leaveDuringUpload(t, "POST", e.protocolPath(p.ID)+"/poll-rounds/1/finish", map[string]any{"protocol_revision": p.Revision}, func() {
		wantProblem(t, "new first number", e.call(t, "head", "PUT", settingsPath(e.a), validSettings(50)), http.StatusOK, "")
	})
	e.wantNumber(t, e.until(t, p.ID, "ready_for_signing"), 50)
	if s, r := e.files.stored()-stored, e.rows(t, "files")-files; s != 1 || r != 1 || e.next(t) != 51 {
		t.Errorf("%d files stored, %d recorded, next %d, want 1, 1 and 51", s, r, e.next(t))
	}
}

// wantTally fails unless the first item of the first round, with votes casts, counts them as given.
func wantTally(t *testing.T, what string, p voted, inFavour, against, casts int) {
	t.Helper()
	item := p.Rounds[len(p.Rounds)-1].Items[0] // rounds are newest first
	if tally := item.Tally; tally.For != inFavour || tally.Against != against || tally.Abstain != 0 || len(item.Votes) != casts {
		t.Errorf("%s: tally %+v, %d votes", what, tally, len(item.Votes))
	}
}

// AC-100: two votes finished at once take different numbers: the one that laid out a taken number starts over.
func TestFinishTwoAtOnce(t *testing.T) {
	e := newPollEnv(t)
	polls := [2]voted{e.inVote(t, ""), e.inVote(t, "")}
	stored := e.files.stored()
	var waiting sync.WaitGroup
	waiting.Add(2)
	var mu sync.Mutex
	uploads := 0
	e.files.onUpload = func() {
		mu.Lock()
		uploads++
		first := uploads <= 2
		mu.Unlock()
		if first { // both laid out the same number before either records it
			waiting.Done()
			waiting.Wait()
		}
	}
	var got [2]caseResp
	var wg sync.WaitGroup
	for i := range polls {
		wg.Go(func() { got[i] = e.finishPoll(t, "head", polls[i], 1) })
	}
	wg.Wait()
	var numbers []int
	for _, r := range got {
		p := wantVoted(t, r, http.StatusOK)
		numbers = append(numbers, *p.Number)
		e.wantNumber(t, p, *p.Number)
	}
	slices.Sort(numbers)
	if !slices.Equal(numbers, []int{31, 32}) || e.files.stored() != stored+2 || e.next(t) != 33 || uploads != 3 {
		t.Errorf("numbers %v, %d files (want %d), next %d, %d uploads", numbers, e.files.stored(), stored+2, e.next(t), uploads)
	}
}

// One protocol finished twice at once closes once.
func TestFinishOneProtocolTwiceAtOnce(t *testing.T) {
	e := newPollEnv(t)
	p := e.inVote(t, "")
	stored := e.files.stored()
	var waiting sync.WaitGroup
	waiting.Add(2)
	e.files.onUpload = func() { waiting.Done(); waiting.Wait() }
	got := both(func() caseResp { return e.finishPoll(t, "head", p, 1) })
	if got[0].status != 200 {
		got[0], got[1] = got[1], got[0]
	}
	e.files.onUpload = nil
	if got[0].status != 200 || got[1].status != 409 || got[1].code() != "governance.poll_not_open" &&
		got[1].code() != "governance.draft_revision_conflict" {
		t.Fatalf("%d %s / %d %s", got[0].status, got[0].body, got[1].status, got[1].body)
	}
	done := e.get(t, p.ID)
	e.wantNumber(t, done, 31)
	if len(done.Copies) != 2 || e.files.stored() != stored+1 {
		t.Errorf("%d copies, %d files (want %d)", len(done.Copies), e.files.stored(), stored+1)
	}
}

// A vote cast while the finish records is counted before the round closes, or refused.
func TestVoteWhileFinishing(t *testing.T) {
	hook := &onQuery{}
	e := newPollEnv(t, func(cfg *pgxpool.Config) { cfg.ConnConfig.Tracer = hook })
	during := func(query string, f func() caseResp) chan caseResp {
		out := make(chan caseResp, 1)
		hook.before(query, func() {
			go func() { out <- f() }()
			time.Sleep(time.Second) // the other request reaches the lock it waits for
		})
		return out
	}

	p := e.inVote(t, "")
	finish := during("InsertPollVote", func() caseResp { return e.finishPoll(t, "head", p, 1) })
	cast := e.vote(t, "head", p, 1, p.Items[0].ID, e.headA, "for")
	r := <-finish
	if cast.status != 200 || r.status != 200 || len(decodeCase[voted](t, r).Rounds[0].Items[0].Votes) != 1 {
		t.Fatalf("vote first: %d %s / %d %s", cast.status, cast.body, r.status, r.body)
	}

	p = e.inVote(t, "")
	late := during("ClosePollRound", func() caseResp { return e.vote(t, "head", p, 1, p.Items[0].ID, e.headA, "for") })
	r = e.finishPoll(t, "head", p, 1)
	if cast := <-late; r.status != 200 || cast.status != 409 || cast.code() != "governance.poll_not_open" || e.rows(t, "poll_votes") != 1 {
		t.Fatalf("finish first: %d %s / %d %s, %d casts", r.status, r.body, cast.status, cast.body, e.rows(t, "poll_votes"))
	}
}

// AC-101
func TestSetProtocolNumber(t *testing.T) {
	e := newPollEnv(t)
	first, second := e.finished(t, ""), e.finished(t, "") // 31, 32

	wantProblem(t, "another protocol's", e.setNumber(t, "head", second, 31), 409, "governance.protocol_number_taken")
	wantProblem(t, "zero", e.setNumber(t, "head", second, 0), 422, "")
	uploads := len(e.files.uploaded())
	same := wantVoted(t, e.setNumber(t, "head", second, 32), 200)
	if same.Revision != second.Revision || len(e.files.uploaded()) != uploads || len(same.Copies) != len(second.Copies) {
		t.Errorf("the same number: revision %d, %d uploads", same.Revision, len(e.files.uploaded())-uploads)
	}
	stale := second
	second = wantVoted(t, e.setNumber(t, "head", second, 5), 200) // below the settings' first number
	e.wantNumber(t, second, 5)
	if second.Revision != stale.Revision+1 || second.State != "ready_for_signing" || e.next(t) != 32 {
		t.Errorf("revision %d, state %s, next %d", second.Revision, second.State, e.next(t))
	}
	wantProblem(t, "stale", e.setNumber(t, "head", stale, 40), 409, "governance.draft_revision_conflict")
	// A void PDF holds no number: 32 is free again.
	first = wantVoted(t, e.setNumber(t, "head", first, 32), 200)
	e.wantNumber(t, first, 32)
	if e.next(t) != 33 {
		t.Errorf("next = %d, want 33", e.next(t))
	}
}

// Two protocols asking for one number at once: the register's lock lets exactly one have it.
func TestConcurrentSetProtocolNumber(t *testing.T) {
	e := newPollEnv(t)
	first, second := e.finished(t, ""), e.finished(t, "")
	stored := e.files.stored()
	var waiting sync.WaitGroup
	waiting.Add(2)
	e.files.onUpload = func() { waiting.Done(); waiting.Wait() }
	drafts := [2]voted{first, second}
	var got [2]caseResp
	var wg sync.WaitGroup
	for i := range drafts {
		wg.Go(func() { got[i] = e.setNumber(t, "head", drafts[i], 40) })
	}
	wg.Wait()
	if got[0].status != 200 {
		got[0], got[1] = got[1], got[0]
	}
	wantProblem(t, "one", got[0], 200, "")
	wantProblem(t, "the other", got[1], 409, "governance.protocol_number_taken")
	if e.files.stored() != stored+1 {
		t.Errorf("%d files, want %d", e.files.stored(), stored+1)
	}
}

// AC-103: the return of a protocol готовий до підпису releases the number and voids every PDF.
func TestReturnReleasesTheNumber(t *testing.T) {
	e := newPollEnv(t)
	first, second := e.finished(t, ""), e.finished(t, "")
	back := wantVoted(t, e.returnPoll(t, first), http.StatusOK)
	if back.State != "draft" || back.Number != nil || back.Revision != first.Revision+1 || e.next(t) != 33 ||
		slices.ContainsFunc(back.Copies, func(c struct {
			Number   *int     `json:"number"`
			Revision int      `json:"protocol_revision"`
			File     caseFile `json:"file"`
			VoidedAt *string  `json:"voided_at"`
		}) bool {
			return c.VoidedAt == nil
		}) {
		t.Fatalf("returned = %+v, next %d", back, e.next(t))
	}
	wantVoted(t, e.returnPoll(t, second), http.StatusOK)
	if e.next(t) != 31 {
		t.Errorf("next = %d, want the first number again", e.next(t))
	}
}

// AC-100: the first number is locked while, and only while, a protocol holds a number.
func TestRegisterStartIsLockedWhileANumberIsHeld(t *testing.T) {
	e := newPollEnv(t)
	save := func(start int) caseResp { return e.call(t, "head", "PUT", settingsPath(e.a), validSettings(start)) }
	voting := e.inVote(t, "")
	wantProblem(t, "nothing held", save(50), http.StatusOK, "")
	done := wantVoted(t, e.finishPoll(t, "head", voting, 1), http.StatusOK)
	e.wantNumber(t, done, 50)
	wantProblem(t, "held", save(60), 409, "governance.register_start_locked")
	done = wantVoted(t, e.setNumber(t, "head", done, 5), 200)
	wantProblem(t, "held below the start", save(60), 409, "governance.register_start_locked")
	wantVoted(t, e.returnPoll(t, done), http.StatusOK)
	wantProblem(t, "released", save(60), http.StatusOK, "")
	e.wantNumber(t, e.finished(t, ""), 60)
}

// AC-104: whatever fails, finish, number, date and renumbering change nothing and keep no file.
func TestFinalPDFAllOrNothing(t *testing.T) {
	e := newPollEnv(t)
	early, late := e.finished(t, pageDay(5, 5)), e.finished(t, pageDay(2, 2)) // 31 is the later date: they swap
	voting := e.inVote(t, "")
	lines := e.renumberingList(t)
	// In this order each one, repeated after its failures, still has something to change.
	actions := []struct {
		name string
		act  func() caseResp
	}{
		{"renumber", func() caseResp { return e.accept(t, "head", lines) }},
		{"number", func() caseResp { return e.setNumber(t, "head", early, 40) }},
		{"date", func() caseResp { return e.setDate(t, "head", early, pageDay(6, 6)) }},
		{"finish", func() caseResp { return e.finishPoll(t, "head", voting, 1) }},
	}
	faults := map[string]struct {
		break_, mend func()
		status       int
		code         string
	}{
		"storage down": {func() { e.files.unavailable = true }, func() { e.files.unavailable = false }, 503, "governance.storage_unavailable"},
		"checksum":     {func() { e.files.wrongSHA = true }, func() { e.files.wrongSHA = false }, 503, "governance.storage_unavailable"},
		"transaction":  {func() { e.files.badRevision = true }, func() { e.files.badRevision = false }, 500, ""},
	}
	before := e.state(t, early, late, voting)
	e.sql(t, `DELETE FROM google_connections WHERE association_id = $1`, e.a)
	for _, a := range actions {
		wantProblem(t, a.name+" not connected", a.act(), 409, "governance.drive_not_connected")
	}
	if after := e.state(t, early, late, voting); after != before {
		t.Fatalf("changed without a storage:\n%s\n%s", before, after)
	}
	e.connectStorage(t, uuid.MustParse(e.a))
	for _, a := range actions {
		early, late = e.get(t, early.ID), e.get(t, late.ID)
		before = e.state(t, early, late, voting)
		for fault, f := range faults {
			f.break_()
			got := a.act()
			f.mend()
			if got.status != f.status || got.code() != f.code {
				t.Errorf("%s, %s: %d %s", a.name, fault, got.status, got.body)
			}
			if after := e.state(t, early, late, voting); after != before {
				t.Fatalf("%s, %s changed something:\n%s\n%s", a.name, fault, before, after)
			}
		}
		wantProblem(t, a.name+" repeated", a.act(), http.StatusOK, "")
		if e.state(t, early, late, voting) == before {
			t.Errorf("%s repeated changed nothing", a.name)
		}
	}
}

// AC-117: the numbers follow the dates, then when they were given; a withdrawn one keeps its own and is skipped.
func TestRenumbering(t *testing.T) {
	e := newPollEnv(t)
	if got := e.renumberingList(t); got == nil || len(got) != 0 {
		t.Fatalf("nothing numbered: %v", got)
	}
	e.sql(t, `DELETE FROM google_connections WHERE association_id = $1`, e.a)
	wantProblem(t, "an empty list without Drive", e.accept(t, "head", nil), http.StatusOK, "")
	e.connectStorage(t, uuid.MustParse(e.a))

	march, may, april, mayToo := e.finished(t, pageDay(3, 3)), e.finished(t, pageDay(5, 5)), e.finished(t, pageDay(4, 4)), e.finished(t, pageDay(5, 5))
	// 31 March, 32 May, 33 April, 34 May: April comes before both of May, which keep the order they were given in.
	withdrawn := e.finished(t, pageDay(1, 1)) // 35, moved to 32 and withdrawn: nobody takes 32
	withdrawn = wantVoted(t, e.setNumber(t, "head", withdrawn, 40), 200)
	may = wantVoted(t, e.setNumber(t, "head", may, 36), 200)
	withdrawn = wantVoted(t, e.setNumber(t, "head", withdrawn, 32), 200)
	e.sql(t, `UPDATE protocols SET state = 'withdrawn' WHERE id = $1`, withdrawn.ID)
	draft := e.draft(t)

	lines := e.renumberingList(t)
	want := []renumberLine{
		{ID: april.ID, Revision: april.Revision, Date: april.Meeting.Date, Old: 33, New: 33},
		{ID: may.ID, Revision: may.Revision, Date: may.Meeting.Date, Old: 36, New: 34},
		{ID: mayToo.ID, Revision: mayToo.Revision, Date: mayToo.Meeting.Date, Old: 34, New: 35},
	}
	want = want[1:] // April already has the number after March and the withdrawn one
	if !slices.Equal(lines, want) {
		t.Fatalf("list = %+v, want %+v", lines, want)
	}
	frozen := e.frozen(t)
	got := e.accept(t, "head", []renumberLine{lines[1], lines[0]}) // the order of the accepted list does not matter
	wantProblem(t, "accept", got, http.StatusOK, "")
	for _, field := range []string{`"signed":false`, `"paper_number":null`} {
		if !strings.Contains(string(got.body), field) {
			t.Errorf("renumbering of unsigned protocols lacks %s: %s", field, got.body)
		}
	}
	if applied := decodeCase[renumbering](t, got).Items; !slices.Equal(applied, want) {
		t.Errorf("applied = %+v", applied)
	}
	for p, number := range map[string]int{march.ID: 31, april.ID: 33, may.ID: 34, mayToo.ID: 35} {
		after := e.get(t, p)
		e.wantNumber(t, after, number)
		if p == march.ID && after.Revision != march.Revision || p == may.ID && after.Revision != may.Revision+1 {
			t.Errorf("revision of %d = %d", number, after.Revision)
		}
	}
	// A withdrawn one is shown without its number, which stays on the row.
	var kept int
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		if err := tx.QueryRow(ctx, `SELECT number FROM protocols WHERE id = $1`, withdrawn.ID).Scan(&kept); err != nil {
			t.Fatal(err)
		}
	})
	if kept != 32 {
		t.Errorf("withdrawn holds %d, want 32", kept)
	}
	if e.get(t, draft.ID).Number != nil || e.frozen(t) != frozen || e.next(t) != 36 || len(e.renumberingList(t)) != 0 {
		t.Errorf("after: next %d, list %v", e.next(t), e.renumberingList(t))
	}
	wantProblem(t, "accepted again", e.accept(t, "head", lines), 409, "governance.renumbering_changed")
}

// AC-117, AC-118: two numbers swap; a list that no longer holds is refused and changes nothing.
func TestRenumberingSwapAndChangedList(t *testing.T) {
	e := newPollEnv(t)
	later, earlier := e.finished(t, pageDay(5, 5)), e.finished(t, pageDay(2, 2))
	lines := e.renumberingList(t)
	if len(lines) != 2 || lines[0].ID != earlier.ID || lines[0].New != 31 || lines[1].ID != later.ID || lines[1].New != 32 {
		t.Fatalf("list = %+v", lines)
	}
	before := e.state(t, later, earlier)
	uploads := len(e.files.uploaded())
	wrong := slices.Clone(lines)
	wrong[0].New = 33
	stale := slices.Clone(lines)
	stale[0].Revision++
	for name, l := range map[string][]renumberLine{
		"empty": nil, "one of two": lines[:1], "another number": wrong, "another revision": stale,
		"one twice": {lines[0], lines[0]}, "a third": append(slices.Clone(lines), renumberLine{ID: uuid.NewString(), Revision: 1, New: 9}),
	} {
		wantProblem(t, name, e.accept(t, "head", l), 409, "governance.renumbering_changed")
	}
	if after := e.state(t, later, earlier); after != before || len(e.files.uploaded()) != uploads {
		t.Fatalf("a refused list changed something:\n%s\n%s", before, after)
	}

	// A change made while the PDFs are uploaded: another protocol is finished, or one is returned.
	voting := e.inVote(t, pageDay(1, 1))
	for _, c := range []struct {
		name   string
		change func()
	}{
		{"finished", func() { wantVoted(t, e.finishPoll(t, "head", voting, 1), 200) }},
		{"returned", func() { wantVoted(t, e.returnPoll(t, e.get(t, voting.ID)), 200) }},
	} {
		name := c.name
		var armed atomic.Bool
		e.files.onUpload = func() {
			if armed.CompareAndSwap(false, true) {
				c.change()
			}
		}
		lines = e.renumberingList(t)
		stored := e.files.stored()
		wantProblem(t, name+" meanwhile", e.accept(t, "head", lines), 409, "governance.renumbering_changed")
		e.files.onUpload = nil
		extra := 0
		if name == "finished" {
			extra = 1 // the PDF of the finish itself
		}
		if e.files.stored() != stored+extra {
			t.Errorf("%s: %d files, want %d", name, e.files.stored(), stored+extra)
		}
		for _, p := range []voted{later, earlier} {
			if got := e.get(t, p.ID); *got.Number != *p.Number || got.Revision != p.Revision {
				t.Errorf("%s: number %d revision %d", name, *got.Number, got.Revision)
			}
		}
	}

	lines = e.renumberingList(t)
	wantProblem(t, "swap", e.accept(t, "head", lines), http.StatusOK, "")
	e.wantNumber(t, e.get(t, earlier.ID), 31)
	e.wantNumber(t, e.get(t, later.ID), 32)
}

// AC-104: the third of three PDFs failing changes nothing and the two uploaded are removed.
func TestRenumberingThirdUploadFails(t *testing.T) {
	e := newPollEnv(t)
	a, b, c := e.finished(t, pageDay(5, 5)), e.finished(t, pageDay(4, 4)), e.finished(t, pageDay(3, 3))
	d := e.finished(t, pageDay(2, 2))
	lines := e.renumberingList(t)
	if len(lines) != 4 {
		t.Fatalf("list = %+v", lines)
	}
	before := e.state(t, a, b, c, d)
	uploads := len(e.files.uploaded())
	e.files.failName = fmt.Sprintf("№ %d від", lines[2].New)
	wantProblem(t, "third fails", e.accept(t, "head", lines), 503, "governance.storage_unavailable")
	e.files.failName = ""
	if after := e.state(t, a, b, c, d); after != before {
		t.Fatalf("changed:\n%s\n%s", before, after)
	}
	if len(e.files.uploaded()) == uploads {
		t.Error("nothing was uploaded, so nothing was there to remove")
	}
}

// The register is each association's own.
func TestNumbersAreEachAssociationsOwn(t *testing.T) {
	e := newPollEnv(t)
	bid := uuid.MustParse(e.b)
	first := e.finished(t, "")
	e.finished(t, "")
	if got := e.call(t, "bhead", "PUT", settingsPath(e.b), validSettings(31)); got.status != http.StatusOK {
		t.Fatalf("save B's settings: %d %s", got.status, got.body)
	}
	e.seed(t, bid, func(ctx context.Context, tx db.DBTX) {
		if _, err := tx.Exec(ctx, `UPDATE associations SET name = 'ОСББ «Тест»', edrpou = '00000001', address = 'вул. Тестова, 2' WHERE id = $1`, bid); err != nil {
			t.Fatal(err)
		}
	})
	p := wantVoted(t, e.call(t, "bhead", "POST", protocolsPath(e.b), map[string]any{"meeting_date": pageDay(1, 12)}), http.StatusCreated)
	base := protocolsPath(e.b) + "/" + p.ID
	p = wantVoted(t, e.call(t, "bhead", "PUT", base+"/meeting",
		map[string]any{"protocol_revision": p.Revision, "meeting_date": pageDay(1, 12), "chair_board_member_id": e.headB}), http.StatusOK)
	p = wantVoted(t, e.call(t, "bhead", "PUT", base+"/agenda-items/"+p.Items[0].ID+"/wording", map[string]any{
		"protocol_revision": p.Revision, "subject": "Про двір", "description": nil, "proposal_id": nil,
		"report_fragments": []any{text("Двір потребує прибирання.")}, "motion_fragments": []any{text("Прибрати.")},
		"fragments": []any{text("Прибрати двір.")},
	}), http.StatusOK)
	p = wantVoted(t, e.call(t, "bhead", "GET", base, nil), http.StatusOK)
	p = wantVoted(t, e.call(t, "bhead", "POST", base+"/poll-rounds", map[string]any{"protocol_revision": p.Revision}), http.StatusCreated)
	p = wantVoted(t, e.call(t, "bhead", "POST", base+"/poll-rounds/1/finish", map[string]any{"protocol_revision": p.Revision}), http.StatusOK)
	if p.Number == nil || *p.Number != *first.Number {
		t.Errorf("B's number = %v, want the %d A holds too", p.Number, *first.Number)
	}
	if n := e.next(t); n != 33 {
		t.Errorf("A's next = %d, want 33", n)
	}
}

// AC-116: a new date keeps the time of day and the voted content; only the heading and inserted dates follow.
func TestSetProtocolDate(t *testing.T) {
	e := newPollEnv(t)
	aid := uuid.MustParse(e.a)
	p, _ := e.readyToVote(t)
	old, newDate := p.Meeting.Date, pageDay(6, 6)
	got := e.call(t, "head", "PUT", e.itemPath(p.pageProtocol, 0)+"/wording", map[string]any{
		"protocol_revision": p.Revision, "subject": pollSubject, "description": nil, "proposal_id": nil,
		"report_fragments": []any{text("Засідання скликане на " + dotted(t, old) + " року.")},
		"motion_fragments": []any{},
		"fragments":        []any{text("Почати роботи з "), map[string]any{"meeting": "date"}},
	})
	wantPage(t, got, 200)
	p = wantVoted(t, e.startPoll(t, e.get(t, p.ID)), http.StatusCreated)
	done := wantVoted(t, e.finishPoll(t, "head", p, 1), 200)
	frozen := e.frozen(t)

	change := func(date string) (out struct {
		Board bool `json:"board_differs"`
		Texts bool `json:"date_in_texts"`
		Typed bool `json:"typed_date_in_texts"`
	}) {
		t.Helper()
		r := e.call(t, "head", "GET", e.protocolPath(done.ID)+"/date-change?meeting_date="+date, nil)
		wantProblem(t, "date change", r, 200, "")
		return decodeCase[struct {
			Board bool `json:"board_differs"`
			Texts bool `json:"date_in_texts"`
			Typed bool `json:"typed_date_in_texts"`
		}](t, r)
	}
	if c := change(newDate); c.Board || !c.Texts || !c.Typed {
		t.Errorf("same board: %+v", c)
	}
	// A member whose term starts before the new date and not before the old one.
	from, err := time.Parse(time.DateOnly, newDate)
	if err != nil {
		t.Fatal(err)
	}
	e.seed(t, aid, func(_ context.Context, tx db.DBTX) {
		governancetest.MemberTerm(t, tx, aid, "later@example.test", "member", from, time.Time{})
	})
	if c := change(newDate); !c.Board {
		t.Errorf("another board: %+v", c)
	}

	var before, after time.Time
	heldAt := func(at *time.Time) {
		e.seed(t, aid, func(ctx context.Context, tx db.DBTX) {
			if err := tx.QueryRow(ctx, `SELECT m.held_at FROM meetings m JOIN protocols p ON p.meeting_id = m.id WHERE p.id = $1`, done.ID).Scan(at); err != nil {
				t.Fatal(err)
			}
		})
	}
	heldAt(&before)
	uploads := len(e.files.uploaded())
	same := wantVoted(t, e.setDate(t, "head", done, old), 200)
	if same.Revision != done.Revision || len(e.files.uploaded()) != uploads {
		t.Errorf("the same date: revision %d", same.Revision)
	}
	moved := wantVoted(t, e.setDate(t, "head", done, newDate), 200)
	heldAt(&after)
	kyiv, err := time.LoadLocation("Europe/Kyiv")
	if err != nil {
		t.Fatal(err)
	}
	if moved.Meeting.Date != newDate || moved.Revision != done.Revision+1 || moved.State != "ready_for_signing" ||
		after.In(kyiv).Format("2006-01-02 15:04") != newDate+" "+before.In(kyiv).Format("15:04") {
		t.Fatalf("moved %s -> %s: %+v", before, after, moved)
	}
	// The page shows the board as voted, not the one of the new date, and keeps its names.
	onPage := func() []string {
		var names []string
		for _, m := range decodeCase[struct {
			Roster []struct {
				ID   string `json:"id"`
				Name string `json:"full_name"`
			} `json:"roster_in_force"`
		}](t, e.call(t, "head", "GET", e.protocolPath(done.ID), nil)).Roster {
			names = append(names, m.ID+" "+m.Name)
		}
		return names
	}
	voted := []string{e.headA.String() + " Test User"}
	if got := onPage(); !slices.Equal(got, voted) {
		t.Errorf("roster_in_force = %v, want the voted %v", got, voted)
	}
	e.sql(t, `UPDATE board_member_revisions SET full_name = 'Інше Імʼя' WHERE board_member_id = $1`, e.headA)
	if got := onPage(); !slices.Equal(got, voted) {
		t.Errorf("after a rename roster_in_force = %v, want %v", got, voted)
	}
	// A second move still warns of the date typed for the voted one.
	done = moved
	if c := change(pageDay(7, 7)); !c.Typed {
		t.Errorf("a second move: %+v", c)
	}
	all := e.wantNumber(t, moved, 31)
	for _, want := range []string{
		"Дата засідання: " + dotted(t, newDate), "Почати роботи з " + dotted(t, newDate),
		"Засідання скликане на " + dotted(t, old) + " року.",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("the PDF lacks %q: %s", want, all)
		}
	}
	// The board as voted: one member, listed, in the table and over one signature line.
	if strings.Count(all, "(підпис)") != 1 {
		t.Errorf("the board changed: %s", all)
	}
	round := moved.Rounds[0]
	if e.frozen(t) != frozen || *round.ClosedBy != e.headA.String() || round.Revision != p.Revision {
		t.Error("the voted content or the vote changed")
	}
	wantProblem(t, "stale", e.setDate(t, "head", same, pageDay(7, 7)), 409, "governance.draft_revision_conflict")
}

// AC-106: the ревізор only reads; another association sees and changes nothing.
func TestFinalPDFAuthorization(t *testing.T) {
	e := newPollEnv(t)
	aid := uuid.MustParse(e.a)
	e.seed(t, aid, func(_ context.Context, tx db.DBTX) { governancetest.Member(t, tx, aid, caseAuditorEmail, "auditor") })
	done, voting := e.finished(t, pageDay(5, 5)), e.inVote(t, "")
	e.finished(t, pageDay(2, 2))
	lines := e.renumberingList(t)
	before := e.state(t, done, voting)
	for _, as := range []string{"auditor", "operator", "bhead"} {
		for name, got := range map[string]caseResp{
			"finish": e.finishPoll(t, as, voting, 1), "number": e.setNumber(t, as, done, 40), "date": e.setDate(t, as, done, pageDay(6, 6)),
			"renumber": e.accept(t, as, lines), "return": e.call(t, as, "POST", e.protocolPath(done.ID)+"/return-to-draft",
				map[string]any{"protocol_revision": done.Revision}),
		} {
			if got.status != 403 {
				t.Errorf("%s %s: %d %s", as, name, got.status, got.body)
			}
		}
	}
	for _, path := range []string{e.renumberingPath(), e.protocolPath(done.ID) + "/date-change?meeting_date=" + pageDay(6, 6)} {
		wantProblem(t, "the ревізор reads "+path, e.call(t, "auditor", "GET", path, nil), 200, "")
	}

	if got := e.call(t, "bhead", "PUT", settingsPath(e.b), validSettings(31)); got.status != http.StatusOK {
		t.Fatalf("save B's settings: %d %s", got.status, got.body)
	}
	base := protocolsPath(e.b) + "/" + done.ID
	rev := done.Revision
	for name, got := range map[string]caseResp{
		"finish": e.call(t, "bhead", "POST", protocolsPath(e.b)+"/"+voting.ID+"/poll-rounds/1/finish", map[string]any{"protocol_revision": voting.Revision}),
		"number": e.call(t, "bhead", "PUT", base+"/number", map[string]any{"protocol_revision": rev, "number": 40}),
		"date":   e.call(t, "bhead", "PUT", base+"/date", map[string]any{"protocol_revision": rev, "meeting_date": pageDay(6, 6)}),
		"change": e.call(t, "bhead", "GET", base+"/date-change?meeting_date="+pageDay(6, 6), nil),
		"return": e.call(t, "bhead", "POST", base+"/return-to-draft", map[string]any{"protocol_revision": rev}),
	} {
		if got.status != 404 {
			t.Errorf("another association %s: %d %s", name, got.status, got.body)
		}
	}
	list := e.call(t, "bhead", "GET", protocolsPath(e.b)+"/renumbering", nil)
	if list.status != 200 || len(decodeCase[renumbering](t, list).Items) != 0 {
		t.Errorf("B's list: %d %s", list.status, list.body)
	}
	body := []any{map[string]any{"protocol_id": lines[0].ID, "protocol_revision": lines[0].Revision, "new_number": lines[0].New}}
	wantProblem(t, "A's list in B", e.call(t, "bhead", "POST", protocolsPath(e.b)+"/renumbering", map[string]any{"items": body}),
		409, "governance.renumbering_changed")
	if after := e.state(t, done, voting); after != before {
		t.Errorf("changed:\n%s\n%s", before, after)
	}
}

// AC-106: in the default installation the admin who is not on the board looks and writes nothing.
func TestAdminOffTheBoardOnlyReadsProtocols(t *testing.T) {
	e := buildCaseEnv(t, nil, true)
	aid := uuid.MustParse(e.a)
	e.connectStorage(t, aid)
	e.pageSettings(t)
	e.requisites(t)
	p := e.draft(t)
	base := e.protocolPath(p.ID)
	rev := map[string]any{"protocol_revision": p.Revision}
	for name, got := range map[string]caseResp{
		"create": e.call(t, "operator", "POST", protocolsPath(e.a), map[string]any{"meeting_date": pageDay(1, 12)}),
		"start":  e.call(t, "operator", "POST", base+"/poll-rounds", rev),
		"finish": e.call(t, "operator", "POST", base+"/poll-rounds/1/finish", rev),
		"vote": e.call(t, "operator", "PUT", base+"/poll-rounds/1/votes",
			map[string]any{"agenda_item_id": p.Items[0].ID, "board_member_id": e.headA, "choice": "for"}),
		"number":   e.call(t, "operator", "PUT", base+"/number", map[string]any{"protocol_revision": p.Revision, "number": 40}),
		"date":     e.call(t, "operator", "PUT", base+"/date", map[string]any{"protocol_revision": p.Revision, "meeting_date": pageDay(6, 6)}),
		"renumber": e.call(t, "operator", "POST", e.renumberingPath(), map[string]any{"items": []any{}}),
		"return":   e.call(t, "operator", "POST", base+"/return-to-draft", rev),
	} {
		if got.status != 403 || got.code() != "identity.board_only" {
			t.Errorf("%s: %d %s", name, got.status, got.body)
		}
	}
	for _, path := range []string{base, e.renumberingPath()} {
		wantProblem(t, "the admin reads "+path, e.call(t, "operator", "GET", path, nil), 200, "")
	}
	wantProblem(t, "the admin reads the date change", e.call(t, "operator", "GET", base+"/date-change?meeting_date="+pageDay(6, 6), nil),
		409, "governance.transition_not_allowed") // let in, and the protocol is a чернетка

	q, _ := e.readyToVote(t)
	q = wantVoted(t, e.startPoll(t, q), http.StatusCreated)
	wantProblem(t, "a vote", e.vote(t, "head", q, 1, q.Items[0].ID, e.headA, "for"), 200, "")
	read := wantVoted(t, e.call(t, "operator", "GET", e.protocolPath(q.ID), nil), 200)
	if len(read.Copies) != 1 || len(read.Rounds) != 1 || len(read.Rounds[0].Items[0].Votes) != 1 {
		t.Errorf("the admin reads %+v %+v", read.Rounds, read.Copies)
	}
}
