package governance_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// The protocol page over HTTP (board-protocol T46: AC-55 to AC-67), on the environment of the library tests.

type pageDoc struct {
	ID       string `json:"id"`
	Document struct {
		libDoc
		UsedIn []struct {
			ProtocolID  string `json:"protocol_id"`
			MeetingDate string `json:"meeting_date"`
			State       string `json:"state"`
		} `json:"used_in"`
	} `json:"document"`
	Changed []struct {
		Amount   string `json:"amount"`
		Previous *int64 `json:"previous_kopiyky"`
	} `json:"changed_amounts"`
}

type pageItem struct {
	ID          string            `json:"id"`
	Position    int               `json:"position"`
	Subject     *string           `json:"subject"`
	Description *string           `json:"description"`
	Report      []map[string]any  `json:"report_fragments"`
	Motion      []map[string]any  `json:"motion_fragments"`
	Fragments   []map[string]any  `json:"fragments"`
	Slots       []json.RawMessage `json:"slots"`
	Author      *string           `json:"wording_author_member_id"`
	RevisedAt   time.Time         `json:"wording_revised_at"`
	Documents   []pageDoc         `json:"documents"`
}

type pageIssue struct {
	Kind     string  `json:"kind"`
	Blocking bool    `json:"blocking"`
	Item     *string `json:"agenda_item_id"`
	Document *string `json:"item_document_id"`
}

type pageProtocol struct {
	ID       string `json:"id"`
	State    string `json:"state"`
	Revision int    `json:"revision"`
	Meeting  struct {
		ID    string  `json:"id"`
		Date  string  `json:"meeting_date"`
		Chair *string `json:"chair_board_member_id"`
	} `json:"meeting"`
	Roster []struct {
		ID string `json:"id"`
	} `json:"roster_in_force"`
	Items     []pageItem  `json:"agenda_items"`
	BeforePDF []pageIssue `json:"before_pdf"`
}

func (p pageProtocol) kinds() (out []string) {
	for _, i := range p.BeforePDF {
		out = append(out, i.Kind)
	}
	return out
}

func (p pageProtocol) positions() (out []int) {
	for _, it := range p.Items {
		out = append(out, it.Position)
	}
	return out
}

func (it pageItem) documentIDs() (out []string) {
	for _, d := range it.Documents {
		out = append(out, d.Document.ID)
	}
	return out
}

// newPageEnv is the library env with A's settings saved.
func newPageEnv(t *testing.T) *caseEnv {
	t.Helper()
	e := newLibEnv(t)
	e.pageSettings(t)
	return e
}

func (e *caseEnv) pageSettings(t *testing.T) {
	t.Helper()
	if got := e.call(t, "head", "PUT", settingsPath(e.a), validSettings(31)); got.status != http.StatusOK {
		t.Fatalf("save settings: %d %s", got.status, got.body)
	}
}

func (e *caseEnv) call(t *testing.T, as, method, path string, body any) caseResp {
	t.Helper()
	if body == nil {
		return e.json(t, as, method, path, "")
	}
	return e.json(t, as, method, path, libMarshal(t, body))
}

func wantPage(t *testing.T, got caseResp, status int) pageProtocol {
	t.Helper()
	if got.status != status {
		t.Fatalf("status = %d, want %d; body %s", got.status, status, got.body)
	}
	return decodeCase[pageProtocol](t, got)
}

// pageDay is a calendar date of next year, inside the open term of the seeded голова.
func pageDay(month time.Month, day int) string {
	return time.Date(time.Now().Year()+1, month, day, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
}

func (e *caseEnv) protocolPath(id string) string { return protocolsPath(e.a) + "/" + id }

func (e *caseEnv) itemPath(p pageProtocol, i int) string {
	return e.protocolPath(p.ID) + "/agenda-items/" + p.Items[i].ID
}

func (e *caseEnv) newProtocol(t *testing.T) pageProtocol {
	t.Helper()
	return wantPage(t, e.call(t, "head", "POST", protocolsPath(e.a),
		map[string]any{"meeting_date": pageDay(1, 12), "chair_board_member_id": e.headA}), http.StatusCreated)
}

func (e *caseEnv) readProtocol(t *testing.T, id string) pageProtocol {
	t.Helper()
	return wantPage(t, e.call(t, "head", "GET", e.protocolPath(id), nil), http.StatusOK)
}

func (e *caseEnv) addPageItem(t *testing.T, p pageProtocol) pageProtocol {
	t.Helper()
	return wantPage(t, e.call(t, "head", "POST", e.protocolPath(p.ID)+"/agenda-items",
		map[string]any{"protocol_revision": p.Revision, "template_ids": []any{}}), http.StatusCreated)
}

func (e *caseEnv) link(t *testing.T, p pageProtocol, item int, docs ...string) caseResp {
	t.Helper()
	return e.call(t, "head", "POST", e.itemPath(p, item)+"/documents",
		map[string]any{"protocol_revision": p.Revision, "document_ids": docs})
}

func (e *caseEnv) word(t *testing.T, p pageProtocol, item int, subject string, fragments ...map[string]string) caseResp {
	t.Helper()
	if fragments == nil {
		fragments = []map[string]string{}
	}
	return e.call(t, "head", "PUT", e.itemPath(p, item)+"/wording",
		map[string]any{"protocol_revision": p.Revision, "subject": subject, "description": nil, "report_fragments": []any{}, "motion_fragments": []any{}, "proposal_id": nil, "fragments": fragments})
}

func text(s string) map[string]string { return map[string]string{"text": s} }

func value(link, field string) map[string]string {
	return map[string]string{"document": link, "field": field}
}

// confirmedDocument is a library document whose card holds number 14 and a confirmed «Сума до сплати».
func (e *caseEnv) confirmedDocument(t *testing.T, name string, total int64) libDoc {
	t.Helper()
	d := e.libAdd(t, name, "")
	libOK(t, e.libSave(t, d.ID, 0, map[string]any{"number": "14", "counterparty": libSupplier, "total_kopiyky": total}), 200)
	return libOK(t, e.libConfirm(t, d.ID, 1, "total"), 200)
}

func (e *caseEnv) rows(t *testing.T, table string) int {
	t.Helper()
	return e.count(t, e.a, table)
}

func (e *caseEnv) sql(t *testing.T, query string, args ...any) {
	t.Helper()
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		if _, err := tx.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	})
}

// AC-42, AC-55.
func TestCreateProtocol(t *testing.T) {
	e := newLibEnv(t)
	create := func(body map[string]any) caseResp { return e.call(t, "head", "POST", protocolsPath(e.a), body) }

	wantProblem(t, "without settings", create(map[string]any{"meeting_date": pageDay(1, 12)}), 409, "governance.settings_missing",
		"/meeting_form", "/signers", "/register_start_number")
	if e.rows(t, "meetings")+e.rows(t, "protocols") != 0 {
		t.Fatal("a meeting or a protocol was stored without settings")
	}
	e.pageSettings(t)

	if got := create(map[string]any{}); got.status != 422 {
		t.Errorf("without a date: %d %s, want 422", got.status, got.body)
	}
	got := create(map[string]any{"meeting_date": pageDay(1, 12), "chair_board_member_id": e.headB})
	wantProblem(t, "a chair off the board", got, 422, "", "/chair_board_member_id")
	if e.rows(t, "meetings")+e.rows(t, "protocols") != 0 {
		t.Fatal("a refused creation stored rows")
	}

	p := wantPage(t, create(map[string]any{"meeting_date": pageDay(1, 12)}), http.StatusCreated)
	if p.State != "draft" || p.Revision != 1 || p.Meeting.Date != pageDay(1, 12) || p.Meeting.Chair != nil || len(p.Roster) != 1 {
		t.Errorf("protocol = %+v", p)
	}
	if len(p.Items) != 1 || p.Items[0].Position != 1 || p.Items[0].Subject != nil || p.Items[0].Fragments == nil ||
		len(p.Items[0].Fragments) != 0 || p.Items[0].Documents == nil || len(p.Items[0].Documents) != 0 {
		t.Errorf("items = %+v, want one empty item", p.Items)
	}
	if want := []string{"chair_missing", "subject_missing", "text_missing"}; !slices.Equal(p.kinds(), want) {
		t.Errorf("before_pdf = %v, want %v", p.kinds(), want)
	}
	m := decodeCase[struct {
		Title, Kind string
		HeldAt      time.Time `json:"held_at"`
	}](t, e.call(t, "head", "GET", "/governance/associations/"+e.a+"/meetings/"+p.Meeting.ID, nil))
	if m.Title != "Засідання правління" || m.Kind != "REGULAR" || kyivClock(t, m.HeldAt) != pageDay(1, 12)+" 12:00" {
		t.Errorf("meeting = %+v, want «Засідання правління» at noon", m)
	}
}

func kyivClock(t *testing.T, at time.Time) string {
	t.Helper()
	kyiv, err := time.LoadLocation("Europe/Kyiv")
	if err != nil {
		t.Fatal(err)
	}
	return at.In(kyiv).Format("2006-01-02 15:04")
}

// AC-56.
func TestUpdateProtocolMeeting(t *testing.T) {
	e := newPageEnv(t)
	// A member whose term ended two years ago: on the roster of an old date only.
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		governancetest.MemberTerm(t, tx, uuid.MustParse(e.a), "past@example.test", "member",
			time.Now().AddDate(-4, 0, 0), time.Now().AddDate(-2, 0, 0))
	})
	p := e.newProtocol(t) // 12 January
	e.sql(t, `UPDATE meetings SET ends_at = held_at + interval '90 minutes' WHERE id = $1`, p.Meeting.ID)
	put := func(revision int, date string, chair any) caseResp {
		return e.call(t, "head", "PUT", e.protocolPath(p.ID)+"/meeting",
			map[string]any{"protocol_revision": revision, "meeting_date": date, "chair_board_member_id": chair})
	}
	times := func() (held, ends time.Time) {
		e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
			if err := tx.QueryRow(ctx, `SELECT held_at, ends_at FROM meetings WHERE id = $1`, p.Meeting.ID).Scan(&held, &ends); err != nil {
				t.Fatal(err)
			}
		})
		return held, ends
	}

	// Across the spring change of the clocks the wall-clock time stays.
	moved := wantPage(t, put(1, pageDay(4, 20), e.headA), http.StatusOK)
	held, ends := times()
	if moved.Revision != 2 || moved.Meeting.Date != pageDay(4, 20) || kyivClock(t, held) != pageDay(4, 20)+" 12:00" ||
		kyivClock(t, ends) != pageDay(4, 20)+" 13:30" {
		t.Errorf("moved = %+v, meeting %s - %s", moved.Meeting, kyivClock(t, held), kyivClock(t, ends))
	}

	old := time.Now().AddDate(-3, 0, 0).Format(time.DateOnly)
	wantProblem(t, "a chair not seated on the new date", put(2, old, e.headA), 422, "", "/chair_board_member_id")
	if now, _ := times(); !now.Equal(held) || e.readProtocol(t, p.ID).Revision != 2 {
		t.Error("a refused change was written")
	}
	back := wantPage(t, put(2, old, nil), http.StatusOK)
	if back.Meeting.Chair != nil || len(back.Roster) != 1 || back.Roster[0].ID == e.headA.String() {
		t.Errorf("roster = %+v, chair %v; want the roster of %s", back.Roster, back.Meeting.Chair, old)
	}

	wantProblem(t, "stale", put(2, pageDay(5, 1), nil), 409, "governance.draft_revision_conflict")
	held, _ = times()
	for state, code := range map[string]string{"ready_for_vote": "governance.transition_not_allowed", "signed": "governance.protocol_locked"} {
		e.sql(t, `UPDATE protocols SET state = $2 WHERE id = $1`, p.ID, state)
		wantProblem(t, state, put(3, pageDay(5, 1), nil), 409, code)
	}
	if now, _ := times(); !now.Equal(held) {
		t.Error("a refused change moved the meeting")
	}
}

// AC-57.
func TestAgendaItemsAreAddedAndDeleted(t *testing.T) {
	e := newPageEnv(t)
	p := e.addPageItem(t, e.addPageItem(t, e.newProtocol(t)))
	if !slices.Equal(p.positions(), []int{1, 2, 3}) || p.Revision != 3 || p.Items[2].Subject != nil {
		t.Fatalf("items = %+v at revision %d", p.Items, p.Revision)
	}
	doc := e.libAdd(t, "a.pdf", "")
	p = wantPage(t, e.link(t, p, 1, doc.ID), 200)
	p = wantPage(t, e.word(t, p, 1, "Другий пункт", text("Текст")), 200)
	got := e.call(t, "head", "POST", e.itemPath(p, 1)+"/slots", map[string]any{
		"protocol_revision": p.Revision, "kind": "amount", "value": map[string]any{"amount_kopiyky": 1, "currency": "UAH"}})
	p = wantPage(t, got, http.StatusCreated)

	del := func(path string, revision int) caseResp {
		return e.call(t, "head", "DELETE", fmt.Sprintf("%s?protocol_revision=%d", path, revision), nil)
	}
	wantProblem(t, "stale", del(e.itemPath(p, 1), p.Revision-1), 409, "governance.draft_revision_conflict")
	if got := del(e.protocolPath(p.ID)+"/agenda-items/"+uuid.NewString(), p.Revision); got.status != 404 {
		t.Errorf("unknown item: %d %s", got.status, got.body)
	}
	left := wantPage(t, del(e.itemPath(p, 1), p.Revision), 200)
	if !slices.Equal(left.positions(), []int{1, 3}) || left.Revision != p.Revision+1 {
		t.Errorf("after the delete: %v at %d", left.positions(), left.Revision)
	}
	if e.rows(t, "agenda_item_documents")+e.rows(t, "decision_slots")+e.rows(t, "slot_values") != 0 {
		t.Error("rows of the deleted item stayed")
	}
	if ids := libIDs(e.libList(t, "")); !slices.Equal(ids, []string{doc.ID}) {
		t.Errorf("library = %v, want the document kept", ids)
	}

	// A vote on the item keeps it.
	round := uuid.Must(uuid.NewV7())
	e.sql(t, `INSERT INTO poll_rounds (id, association_id, protocol_id, round_number, protocol_revision, frozen, opened_by_member_id)
		VALUES ($1, $2, $3, 1, 1, '{}', $4)`, round, e.a, left.ID, e.headA)
	e.sql(t, `INSERT INTO poll_votes (id, association_id, poll_round_id, agenda_item_id, board_member_id, choice)
		VALUES ($1, $2, $3, $4, $5, 'for')`, uuid.Must(uuid.NewV7()), e.a, round, left.Items[0].ID, e.headA)
	wantProblem(t, "voted item", del(e.itemPath(left, 0), left.Revision), 409, "governance.transition_not_allowed")
	if after := e.readProtocol(t, left.ID); len(after.Items) != 2 || after.Revision != left.Revision {
		t.Errorf("after the refusal: %v at %d", after.positions(), after.Revision)
	}
}

// AC-58.
func TestLinkAgendaItemDocuments(t *testing.T) {
	e := newPageEnv(t)
	v1, other := e.libAdd(t, "v1.pdf", ""), e.libAdd(t, "other.pdf", "")
	v2 := e.libAdd(t, "v2.pdf", v1.ID)
	p := e.addPageItem(t, e.newProtocol(t))

	p = wantPage(t, e.link(t, p, 0, v1.ID, other.ID, v2.ID, other.ID), 200)
	if ids := p.Items[0].documentIDs(); !slices.Equal(ids, []string{v2.ID, other.ID}) || p.Revision != 3 || e.rows(t, "agenda_item_documents") != 2 {
		t.Fatalf("documents = %v at revision %d, want the newest version once, in the order asked", ids, p.Revision)
	}
	same := wantPage(t, e.link(t, p, 0, v2.ID, v1.ID), 200)
	if same.Revision != p.Revision || len(same.Items[0].Documents) != 2 {
		t.Errorf("linking again: revision %d, documents %v", same.Revision, same.Items[0].documentIDs())
	}

	p = wantPage(t, e.link(t, p, 1, other.ID), 200)
	second := e.newProtocol(t)
	second = wantPage(t, e.link(t, second, 0, other.ID), 200)
	v3 := e.libAdd(t, "v3.pdf", v2.ID)
	if ids := e.readProtocol(t, p.ID).Items[0].documentIDs(); !slices.Equal(ids, []string{v3.ID, other.ID}) {
		t.Errorf("documents = %v, want the new version", ids)
	}

	type uses struct {
		ID     string
		UsedIn []struct {
			ProtocolID string `json:"protocol_id"`
			State      string `json:"state"`
		} `json:"used_in"`
	}
	usedIn := func(id string) (out []string) {
		for _, u := range decodeCase[uses](t, e.call(t, "head", "GET", libBase(e.a)+"/"+id, nil)).UsedIn {
			out = append(out, u.ProtocolID)
		}
		slices.Sort(out)
		return out
	}
	both := []string{p.ID, second.ID}
	slices.Sort(both)
	if got := usedIn(other.ID); !slices.Equal(got, both) {
		t.Errorf("used_in = %v, want %v", got, both)
	}
	if got := usedIn(v3.ID); !slices.Equal(got, []string{p.ID}) {
		t.Errorf("used_in of the new version = %v, want the protocol linked to v2", got)
	}
	page := decodeCase[struct{ Items []uses }](t, e.call(t, "head", "GET", libBase(e.a), nil))
	for _, d := range page.Items {
		want := map[string]int{v3.ID: 1, other.ID: 2}[d.ID]
		if len(d.UsedIn) != want {
			t.Errorf("listed %s: used_in = %+v, want %d", d.ID, d.UsedIn, want)
		}
	}
	if got := e.readProtocol(t, p.ID).Items[0].Documents[1].Document.UsedIn; len(got) != 2 {
		t.Errorf("used_in on the page = %+v, want both protocols", got)
	}
	e.sql(t, `UPDATE protocols SET state = 'withdrawn' WHERE id = $1`, second.ID)
	if got := usedIn(other.ID); !slices.Equal(got, []string{p.ID}) {
		t.Errorf("used_in = %v, want the withdrawn protocol left out", got)
	}
}

// AC-58: a document deleted while it is being linked is refused like a missing one.
func TestLinkADocumentDeletedMeanwhile(t *testing.T) {
	e := newPageEnv(t)
	doc := e.libAdd(t, "a.pdf", "")
	p := e.newProtocol(t)
	got := make(chan caseResp, 1)
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		if _, err := tx.Exec(ctx, `DELETE FROM case_documents WHERE id = $1`, doc.ID); err != nil {
			t.Fatal(err)
		}
		go func() { got <- e.link(t, p, 0, doc.ID) }()
		time.Sleep(time.Second) // the link reaches the row and waits for this delete
	})
	wantProblem(t, "deleted meanwhile", <-got, 422, "", "/document_ids/0")
}

// AC-29, AC-59, AC-66.
func TestSaveAgendaItemWording(t *testing.T) {
	e := newPageEnv(t)
	doc := e.confirmedDocument(t, "a.pdf", 4860000)
	p := e.addPageItem(t, e.newProtocol(t))
	p = wantPage(t, e.link(t, p, 0, doc.ID), 200)
	p = wantPage(t, e.link(t, p, 1, doc.ID), 200)
	got := e.call(t, "head", "POST", e.itemPath(p, 0)+"/slots", map[string]any{
		"protocol_revision": p.Revision, "kind": "amount", "value": map[string]any{"amount_kopiyky": 1, "currency": "UAH"}})
	p = wantPage(t, got, http.StatusCreated)
	mine, theirs := p.Items[0].Documents[0].ID, p.Items[1].Documents[0].ID

	before := e.rows(t, "agenda_item_versions")
	wantProblem(t, "a document of another item", e.word(t, p, 0, "Тема", text("x"), value(theirs, "total")), 422, "", "/fragments/1")
	wantProblem(t, "a slot of no item", e.word(t, p, 0, "Тема", map[string]string{"slot": uuid.NewString()}), 422, "", "/fragments/0")
	wantProblem(t, "NUL", e.word(t, p, 0, "a\x00b", text("c\x00")), 422, "", "/subject", "/fragments/0")
	stale := p
	stale.Revision--
	wantProblem(t, "stale", e.word(t, stale, 0, "Тема"), 409, "governance.draft_revision_conflict")
	if e.rows(t, "agenda_item_versions") != before {
		t.Fatal("a refused save wrote a wording")
	}

	start := time.Now().Add(-time.Minute)
	body := map[string]any{"protocol_revision": p.Revision, "subject": " Кошторис ", "description": "Мій опис",
		"report_fragments": []any{}, "motion_fragments": []any{}, "proposal_id": nil,
		"fragments": []map[string]string{text("На суму "), value(mine, "total"), {"meeting": "chair"}, value(mine, "number")}}
	saved := wantPage(t, e.call(t, "head", "PUT", e.itemPath(p, 0)+"/wording", body), 200)
	it := saved.Items[0]
	if saved.Revision != p.Revision+1 || *it.Subject != "Кошторис" || *it.Description != "Мій опис" || len(it.Fragments) != 4 ||
		it.Fragments[1]["document"] != mine || it.Fragments[1]["field"] != "total" {
		t.Errorf("item = %+v at revision %d", it, saved.Revision)
	}
	if it.Author == nil || *it.Author != e.headA.String() || it.RevisedAt.Before(start) {
		t.Errorf("author %v at %s, want the голова now", it.Author, it.RevisedAt)
	}
	if len(it.Slots) != 1 {
		t.Errorf("slots = %d, want the слот kept", len(it.Slots))
	}
	if d := it.Documents[0]; *d.Document.Card.Total.Kopiyky != 4860000 || len(d.Changed) != 0 {
		t.Errorf("document = %+v", d)
	}
	if e.rows(t, "agenda_item_versions") != before+1 {
		t.Error("the earlier wording is not kept beside the new one")
	}
}

// AC-60, AC-61.
func TestAConfirmedSumFollowsIntoEveryDraft(t *testing.T) {
	e := newPageEnv(t)
	v1 := e.confirmedDocument(t, "v1.pdf", 4860000)
	var drafts []pageProtocol
	for range 2 {
		p := e.newProtocol(t)
		p = wantPage(t, e.link(t, p, 0, v1.ID), 200)
		drafts = append(drafts, wantPage(t, e.word(t, p, 0, "Тема", text("На суму "), value(p.Items[0].Documents[0].ID, "total")), 200))
	}

	v2 := e.libAdd(t, "v2.pdf", v1.ID)
	p := e.readProtocol(t, drafts[0].ID)
	d := p.Items[0].Documents[0]
	if d.Document.ID != v2.ID || d.Document.Card.Total.Kopiyky != nil || len(d.Changed) != 1 || !slices.Contains(p.kinds(), "value_missing") {
		t.Fatalf("after a new version: %+v, before_pdf %v", d, p.kinds())
	}

	libOK(t, e.libSave(t, v2.ID, 1, map[string]any{"number": "14", "total_kopiyky": 5130000}), 200)
	p = e.readProtocol(t, drafts[0].ID)
	d = p.Items[0].Documents[0]
	if *d.Document.Card.Total.Kopiyky != 5130000 || len(d.Changed) != 1 || *d.Changed[0].Previous != 4860000 ||
		!slices.Contains(p.kinds(), "amounts_unconfirmed") || slices.Contains(p.kinds(), "value_missing") {
		t.Errorf("unconfirmed sum: %+v, before_pdf %v", d, p.kinds())
	}
	libOK(t, e.libConfirm(t, v2.ID, 2, "total"), 200)
	for _, was := range drafts {
		p := e.readProtocol(t, was.ID)
		d := p.Items[0].Documents[0]
		if p.Revision != was.Revision || *d.Document.Card.Total.Kopiyky != 5130000 || d.Document.ID != v2.ID {
			t.Errorf("revision %d, document %+v", p.Revision, d)
		}
		if len(d.Changed) != 1 || d.Changed[0].Amount != "total" || d.Changed[0].Previous == nil || *d.Changed[0].Previous != 4860000 {
			t.Errorf("changed = %+v, want total was 4860000", d.Changed)
		}
	}

	p = e.readProtocol(t, drafts[0].ID)
	p = wantPage(t, e.word(t, p, 0, "Тема", value(p.Items[0].Documents[0].ID, "total")), 200)
	if c := p.Items[0].Documents[0].Changed; len(c) != 0 {
		t.Errorf("changed after a save = %+v", c)
	}

	libOK(t, e.libSave(t, v2.ID, 3, map[string]any{"number": "14"}), 200)
	p = e.readProtocol(t, drafts[0].ID)
	d = p.Items[0].Documents[0]
	if d.Document.Card.Total.Kopiyky != nil || len(d.Changed) != 1 || !slices.Contains(p.kinds(), "value_missing") {
		t.Errorf("emptied amount: %+v, before_pdf %v", d, p.kinds())
	}
}

// AC-63.
func TestUnlinkAgendaItemDocument(t *testing.T) {
	e := newPageEnv(t)
	doc := e.confirmedDocument(t, "a.pdf", 100)
	p := wantPage(t, e.link(t, e.newProtocol(t), 0, doc.ID), 200)
	link := p.Items[0].Documents[0].ID
	p = wantPage(t, e.word(t, p, 0, "Тема", value(link, "total")), 200)
	unlink := func(id string, revision int) caseResp {
		return e.call(t, "head", "DELETE", fmt.Sprintf("%s/documents/%s?protocol_revision=%d", e.itemPath(p, 0), id, revision), nil)
	}
	wantProblem(t, "in the text", unlink(link, p.Revision), 409, "governance.document_in_text")
	p = wantPage(t, e.word(t, p, 0, "Тема", text("без суми")), 200)
	wantProblem(t, "stale", unlink(link, p.Revision-1), 409, "governance.draft_revision_conflict")
	if got := unlink(uuid.NewString(), p.Revision); got.status != 404 {
		t.Errorf("unknown link: %d %s", got.status, got.body)
	}
	left := wantPage(t, unlink(link, p.Revision), 200)
	if len(left.Items[0].Documents) != 0 || left.Revision != p.Revision+1 {
		t.Errorf("after the unlink: %+v", left.Items[0])
	}
	if ids := libIDs(e.libList(t, "")); !slices.Equal(ids, []string{doc.ID}) {
		t.Errorf("library = %v, want the document kept", ids)
	}
}

// AC-04, AC-64, AC-65.
func TestBeforePDF(t *testing.T) {
	e := newPageEnv(t)
	bare := e.libAdd(t, "bare.pdf", "")
	review := e.libAdd(t, "review.pdf", "")
	libOK(t, e.libSave(t, review.ID, 0, map[string]any{"total_kopiyky": 100}), 200)
	p := wantPage(t, e.link(t, e.newProtocol(t), 0, bare.ID, review.ID), 200)
	p = wantPage(t, e.word(t, p, 0, "Тема", text("Виділити 15 000 грн")), 200)
	if want := []string{"card_missing", "amounts_unconfirmed", "typed_amount"}; !slices.Equal(p.kinds(), want) {
		t.Fatalf("before_pdf = %v, want %v", p.kinds(), want)
	}
	for i, issue := range p.BeforePDF {
		if issue.Blocking != (issue.Kind != "typed_amount") || issue.Item == nil || *issue.Item != p.Items[0].ID {
			t.Errorf("issue %d = %+v", i, issue)
		}
	}
	if d := p.BeforePDF[0].Document; d == nil || *d != p.Items[0].Documents[0].ID {
		t.Errorf("card_missing names %v", d)
	}

	clean := wantPage(t, e.word(t, e.newProtocol(t), 0, "Тема", text("Ухвалити")), 200)
	if clean.BeforePDF == nil || len(clean.BeforePDF) != 0 {
		t.Errorf("before_pdf = %v, want an empty list", clean.BeforePDF)
	}
	e.sql(t, `UPDATE protocols SET state = 'signed' WHERE id = $1`, p.ID)
	if got := e.readProtocol(t, p.ID).BeforePDF; got == nil || len(got) != 0 {
		t.Errorf("out of draft: %v, want an empty list", got)
	}
}

// AC-67: what belongs to A is as missing as an unknown id on B's paths, and A's paths refuse B's голова.
func TestProtocolPageIsIsolatedBetweenAssociations(t *testing.T) {
	e := newPageEnv(t)
	doc := e.confirmedDocument(t, "a.pdf", 100)
	a := wantPage(t, e.link(t, e.newProtocol(t), 0, doc.ID), 200)
	if got := e.call(t, "bhead", "PUT", settingsPath(e.b), validSettings(1)); got.status != 200 {
		t.Fatalf("B's settings: %d %s", got.status, got.body)
	}
	b := wantPage(t, e.call(t, "bhead", "POST", protocolsPath(e.b), map[string]any{"meeting_date": pageDay(1, 12)}), 201)

	ops := func(assoc, protocol, item, link, document string) map[string]func() caseResp {
		base := protocolsPath(assoc) + "/" + protocol
		at := base + "/agenda-items/" + item
		send := func(method, path string, body any) func() caseResp {
			return func() caseResp { return e.call(t, "bhead", method, path, body) }
		}
		return map[string]func() caseResp{
			"open":    send("GET", base, nil),
			"meeting": send("PUT", base+"/meeting", map[string]any{"protocol_revision": 1, "meeting_date": pageDay(1, 1), "chair_board_member_id": nil}),
			"add":     send("POST", base+"/agenda-items", map[string]any{"protocol_revision": 1, "template_ids": []any{}}),
			"delete":  send("DELETE", at+"?protocol_revision=1", nil),
			"link":    send("POST", at+"/documents", map[string]any{"protocol_revision": 1, "document_ids": []string{document}}),
			"unlink":  send("DELETE", at+"/documents/"+link+"?protocol_revision=1", nil),
			"wording": send("PUT", at+"/wording", map[string]any{"protocol_revision": 1, "subject": "x", "description": nil, "report_fragments": []any{}, "motion_fragments": []any{}, "proposal_id": nil, "fragments": []any{}}),
		}
	}
	link := a.Items[0].Documents[0].ID
	for name, call := range ops(e.a, a.ID, a.Items[0].ID, link, doc.ID) {
		wantProblem(t, "A's "+name+" by B's голова", call(), 403, "identity.not_current_member")
	}
	wantProblem(t, "create in A by B's голова", e.call(t, "bhead", "POST", protocolsPath(e.a), map[string]any{"meeting_date": pageDay(1, 1)}),
		403, "identity.not_current_member")

	ids := []string{a.ID, a.Items[0].ID, link}
	missing := []string{uuid.NewString(), uuid.NewString(), uuid.NewString()}
	theirs := ops(e.b, ids[0], ids[1], ids[2], doc.ID)
	unknown := ops(e.b, missing[0], missing[1], missing[2], uuid.NewString())
	for name := range theirs {
		x, y := theirs[name](), unknown[name]()
		normal := func(r caseResp, ids []string) string {
			return strings.NewReplacer(ids[0], "P", ids[1], "I", ids[2], "L").Replace(string(r.body))
		}
		if x.status != 404 || y.status != 404 || normal(x, ids) != normal(y, missing) {
			t.Errorf("%s: A's = %d %s, unknown = %d %s, want the same 404", name, x.status, x.body, y.status, y.body)
		}
	}
	// B's own item does not take A's document.
	bp := protocolsPath(e.b) + "/" + b.ID + "/agenda-items/" + b.Items[0].ID + "/documents"
	x := e.call(t, "bhead", "POST", bp, map[string]any{"protocol_revision": 1, "document_ids": []string{e.foreignDoc.String(), doc.ID}})
	y := e.call(t, "bhead", "POST", bp, map[string]any{"protocol_revision": 1, "document_ids": []string{e.foreignDoc.String(), uuid.NewString()}})
	wantProblem(t, "linking A's document", x, 422, "", "/document_ids/1")
	if x.status != y.status || string(x.body) != string(y.body) {
		t.Errorf("A's document = %s, missing = %s", x.body, y.body)
	}
	// Nor do A's ids work under B's own protocol.
	mine := protocolsPath(e.b) + "/" + b.ID
	item := mine + "/agenda-items/" + b.Items[0].ID
	del := func(path string) caseResp { return e.call(t, "bhead", "DELETE", path+"?protocol_revision=1", nil) }
	if got := del(mine + "/agenda-items/" + a.Items[0].ID); got.status != 404 {
		t.Errorf("A's item under B's protocol: %d %s, want 404", got.status, got.body)
	}
	if got := del(item + "/documents/" + link); got.status != 404 {
		t.Errorf("A's link under B's item: %d %s, want 404", got.status, got.body)
	}
	wantProblem(t, "wording with A's link", e.call(t, "bhead", "PUT", item+"/wording", map[string]any{
		"protocol_revision": 1, "subject": "x", "description": nil, "report_fragments": []any{}, "motion_fragments": []any{}, "proposal_id": nil, "fragments": []any{value(link, "total")}}), 422, "", "/fragments/0")
	wantProblem(t, "A's голова as B's chair", e.call(t, "bhead", "PUT", mine+"/meeting", map[string]any{
		"protocol_revision": 1, "meeting_date": pageDay(1, 12), "chair_board_member_id": e.headA}), 422, "", "/chair_board_member_id")
	if n := e.count(t, e.b, "agenda_item_documents"); n != 0 {
		t.Errorf("B's links = %d, want none", n)
	}
	after := e.readProtocol(t, a.ID)
	if after.Revision != a.Revision || len(after.Items) != 1 || len(after.Items[0].Documents) != 1 {
		t.Errorf("A's protocol changed: %+v", after)
	}
}

// Two changes of one protocol made from the same revision: exactly one is stored.
func TestConcurrentProtocolChanges(t *testing.T) {
	e := newPageEnv(t)
	docs := []string{e.libAdd(t, "a.pdf", "").ID, e.libAdd(t, "b.pdf", "").ID}
	p := e.newProtocol(t)
	changes := []func(p pageProtocol, i int) caseResp{
		func(p pageProtocol, i int) caseResp {
			return e.call(t, "head", "POST", e.protocolPath(p.ID)+"/agenda-items", map[string]any{"protocol_revision": p.Revision, "template_ids": []any{}})
		},
		func(p pageProtocol, i int) caseResp { return e.link(t, p, 0, docs[i]) },
		func(p pageProtocol, i int) caseResp { return e.word(t, p, 0, fmt.Sprint("Тема ", i)) },
	}
	for n, change := range changes {
		next := make(chan int, 2)
		next <- 0
		next <- 1
		got := both(func() caseResp { return change(p, <-next) })
		if got[0].status > got[1].status {
			got[0], got[1] = got[1], got[0]
		}
		if got[0].status >= 300 || got[1].status != 409 || got[1].code() != "governance.draft_revision_conflict" {
			t.Fatalf("change %d: %d %s / %d %s", n, got[0].status, got[0].body, got[1].status, got[1].body)
		}
		p = e.readProtocol(t, p.ID)
		if p.Revision != n+2 {
			t.Fatalf("change %d: revision %d, want %d", n, p.Revision, n+2)
		}
	}
	if len(p.Items) != 2 || len(p.Items[0].Documents) != 1 || e.rows(t, "agenda_item_versions") != 3 {
		t.Errorf("items %d, documents %d, wordings %d; want the loser to write nothing",
			len(p.Items), len(p.Items[0].Documents), e.rows(t, "agenda_item_versions"))
	}
}

func TestProtocolPageLogsNoPersonalData(t *testing.T) {
	e := newPageEnv(t)
	logs := captureLog(t)
	doc := e.libAdd(t, "SECRETNAME.pdf", "")
	libOK(t, e.libSave(t, doc.ID, 0, map[string]any{"number": "SECRETNUM", "counterparty": "SECRETPARTY", "total_kopiyky": 987654321}), 200)
	libOK(t, e.libConfirm(t, doc.ID, 1, "total"), 200)
	p := wantPage(t, e.link(t, e.newProtocol(t), 0, doc.ID), 200)
	link := p.Items[0].Documents[0].ID
	p = wantPage(t, e.word(t, p, 0, "SECRETSUBJECT", text("SECRETTEXT"), value(link, "total")), 200)
	e.word(t, p, 0, "SECRETSUBJECT\x00", text("SECRETTEXT"))
	e.call(t, "head", "DELETE", fmt.Sprintf("%s/documents/%s?protocol_revision=%d", e.itemPath(p, 0), link, p.Revision), nil)
	wantPage(t, e.call(t, "head", "DELETE", fmt.Sprintf("%s?protocol_revision=%d", e.itemPath(p, 0), p.Revision), nil), 200)
	// An unexpected failure is logged; its text must carry none of the data either.
	e.sql(t, `INSERT INTO agenda_items (id, association_id, protocol_id, position) VALUES ($1, $2, $3, 9)`, uuid.Must(uuid.NewV7()), e.a, p.ID)
	if got := e.call(t, "head", "GET", e.protocolPath(p.ID), nil); got.status != 500 {
		t.Fatalf("an item without a wording: %d %s, want 500", got.status, got.body)
	}
	log := logs.String()
	if log == "" {
		t.Fatal("captured no log")
	}
	for _, s := range []string{"SECRET", "987654321", libSupplier} {
		if strings.Contains(log, s) {
			t.Errorf("the log carries %q: %s", s, log)
		}
	}
}
