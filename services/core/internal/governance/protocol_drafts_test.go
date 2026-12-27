package governance_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// Handler tests of addAgendaItemFromCase, getProtocol and listProtocols (board-protocol T22: AC-42, AC-03,
// AC-03c, AC-28, AC-29; sad Flow 1), on the roster env: the голова and a член sit on A's board, a previous
// голова's term ended 31 days ago; the оператор sits on B's board.

type protocolResp struct {
	ID       string `json:"id"`
	State    string `json:"state"`
	Revision int    `json:"revision"`
	Number   *int   `json:"number"`
	Meeting  struct {
		ID          string  `json:"id"`
		MeetingDate string  `json:"meeting_date"`
		Chair       *string `json:"chair_board_member_id"`
	} `json:"meeting"`
	CreatedByMemberID string `json:"created_by_member_id"`
	RosterInForce     []struct {
		ID          string  `json:"id"`
		SignInEmail *string `json:"sign_in_email"`
	} `json:"roster_in_force"`
	AgendaItems []struct {
		ID                    string            `json:"id"`
		CaseID                *string           `json:"case_id"`
		Position              int               `json:"position"`
		Subject               *string           `json:"subject"`
		Fragments             []json.RawMessage `json:"fragments"`
		Slots                 []json.RawMessage `json:"slots"`
		WordingAuthorMemberID *string           `json:"wording_author_member_id"`
		WordingRevisedAt      string            `json:"wording_revised_at"`
	} `json:"agenda_items"`
	Documents []struct {
		ID     string `json:"id"`
		CaseID string `json:"case_id"`
	} `json:"documents"`
	PollRounds  []json.RawMessage `json:"poll_rounds"`
	PrintCopies []json.RawMessage `json:"print_copies"`
	Transitions []struct {
		From  *string `json:"from_state"`
		To    string  `json:"to_state"`
		Actor *string `json:"actor_member_id"`
	} `json:"transitions"`
}

type protocolSummaryPage struct {
	Items []struct {
		ID          string   `json:"id"`
		MeetingID   string   `json:"meeting_id"`
		MeetingDate string   `json:"meeting_date"`
		State       string   `json:"state"`
		Revision    int      `json:"revision"`
		CaseTitles  []string `json:"case_titles"`
		Subjects    []string `json:"agenda_subjects"`
	} `json:"items"`
	NextCursor *string `json:"next_cursor"`
}

func protocolsPath(assoc string) string { return "/governance/associations/" + assoc + "/protocols" }

func agendaItemsPath(assoc, meeting string) string {
	return "/governance/associations/" + assoc + "/meetings/" + meeting + "/agenda-items"
}

// draftEnv is the roster env with A's settings saved, a meeting chaired by the голова and two справи.
type draftEnv struct {
	*rosterEnv
	headID, meeting string
	roof, lift      string // case ids
}

func newDraftEnv(t *testing.T, withSettings bool) *draftEnv {
	t.Helper()
	e := &draftEnv{rosterEnv: newRosterEnv(t)}
	if withSettings {
		if status, raw := e.saveSettings(t, "head", e.a, validSettings(31)); status != http.StatusOK {
			t.Fatalf("save settings: %d %s", status, raw)
		}
	}
	head, ok := e.list(t, "head", e.a, "").byEmail(rosterHeadEmail)
	if !ok {
		t.Fatal("no голова on A's roster")
	}
	e.headID = head.ID
	e.meeting = e.newMeeting(t, e.a, &head.ID)
	e.roof = e.newCase(t, "head", e.a, "Ремонт даху")
	e.lift = e.newCase(t, "head", e.a, "Заміна ліфта")
	return e
}

func (e *draftEnv) newMeeting(t *testing.T, assoc string, chair *string) string {
	t.Helper()
	as := "head"
	if assoc == e.b {
		as = "operator"
	}
	status, raw := e.createMeeting(t, as, assoc, chair)
	if status != http.StatusCreated {
		t.Fatalf("create meeting: %d %s", status, raw)
	}
	return decodeChairMeeting(t, raw).ID
}

func (e *draftEnv) newCase(t *testing.T, as, assoc, title string) string {
	t.Helper()
	status, raw := e.call(t, as, "POST", "/governance/associations/"+assoc+"/cases", map[string]any{"title": title})
	if status != http.StatusCreated {
		t.Fatalf("create case: %d %s", status, raw)
	}
	var c struct{ ID string }
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	return c.ID
}

// exec seeds association A's rows that no operation writes yet.
func (e *draftEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	err := db.InAssociation(context.Background(), e.pool, uuid.MustParse(e.a), "seed@example.test", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, sql, args...)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// addDocument stores one document version of the справа the way addCaseDocument does, without a storage.
func (e *draftEnv) addDocument(t *testing.T, caseID string) string {
	t.Helper()
	aid := uuid.MustParse(e.a)
	doc, file := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	err := db.InAssociation(context.Background(), e.pool, aid, "seed@example.test", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO files (id, association_id, drive_file_id, drive_revision_id, sha256, size_bytes,
			media_type, original_name) VALUES ($1, $2, $3, 'r1', '\x00', 1, 'application/pdf', 'kontrakt.pdf')`,
			file, aid, "drive-"+file.String()); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO case_documents (id, association_id, case_id, file_id, created_by_member_id)
			VALUES ($1, $2, $3, $4, $5)`, doc, aid, caseID, file, e.headID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return doc.String()
}

func (e *draftEnv) addItem(t *testing.T, meeting, caseID string) (int, []byte) {
	t.Helper()
	return e.call(t, "head", "POST", agendaItemsPath(e.a, meeting), map[string]any{"case_id": caseID})
}

func decodeProtocol(t *testing.T, raw []byte) protocolResp {
	t.Helper()
	var p protocolResp
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatalf("decode protocol %s: %v", raw, err)
	}
	return p
}

func (e *draftEnv) listProtocols(t *testing.T, as, assoc, query string) protocolSummaryPage {
	t.Helper()
	status, raw := e.call(t, as, "GET", protocolsPath(assoc)+query, nil)
	if status != http.StatusOK {
		t.Fatalf("listProtocols%s: %d %s", query, status, raw)
	}
	var p protocolSummaryPage
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

// AC-42: without settings no draft is opened; every missing setting is named at once.
func TestAddAgendaItemFromCaseRefusesWithoutSettings(t *testing.T) {
	e := newDraftEnv(t, false)
	status, raw := e.addItem(t, e.meeting, e.roof)
	if status != http.StatusConflict {
		t.Fatalf("status = %d, want 409; body %s", status, raw)
	}
	p := rosterProblemOf(t, raw)
	want := []string{"/meeting_form", "/register_start_number", "/signers"}
	if p.Code != "governance.settings_missing" || !slices.Equal(pointers(p), want) {
		t.Errorf("problem = %s %v, want governance.settings_missing %v", p.Code, pointers(p), want)
	}
	if page := e.listProtocols(t, "head", e.a, ""); len(page.Items) != 0 {
		t.Errorf("protocols after the refusal = %d, want 0", len(page.Items))
	}
}

// AC-03, AC-28, AC-29: the opened draft shows the meeting date and its головуючий, the roster in force on
// that date, the справа's documents and an agenda item for the справа; getProtocol reads the same.
func TestAddAgendaItemFromCaseOpensADraft(t *testing.T) {
	e := newDraftEnv(t, true)
	doc := e.addDocument(t, e.roof)
	status, raw := e.addItem(t, e.meeting, e.roof)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body %s", status, raw)
	}
	p := decodeProtocol(t, raw)
	if p.State != "draft" || p.Revision != 1 || p.Number != nil || p.CreatedByMemberID != e.headID {
		t.Errorf("protocol = state %s revision %d number %v by %s, want a draft at revision 1 without a number by the голова",
			p.State, p.Revision, p.Number, p.CreatedByMemberID)
	}
	if p.Meeting.ID != e.meeting || p.Meeting.MeetingDate != rosterDay(0) || p.Meeting.Chair == nil || *p.Meeting.Chair != e.headID {
		t.Errorf("meeting = %+v, want %s on %s chaired by %s", p.Meeting, e.meeting, rosterDay(0), e.headID)
	}
	var emails []string
	for _, m := range p.RosterInForce {
		if m.SignInEmail != nil {
			emails = append(emails, *m.SignInEmail)
		}
	}
	slices.Sort(emails)
	if want := []string{rosterHeadEmail, rosterMemberEmail}; !slices.Equal(emails, want) {
		t.Errorf("roster in force = %v, want %v (the previous голова's term has ended)", emails, want)
	}
	if len(p.Documents) != 1 || p.Documents[0].ID != doc || p.Documents[0].CaseID != e.roof {
		t.Errorf("documents = %+v, want the roof справа's document %s", p.Documents, doc)
	}
	if len(p.AgendaItems) != 1 {
		t.Fatalf("agenda items = %d, want 1", len(p.AgendaItems))
	}
	it := p.AgendaItems[0]
	if it.CaseID == nil || *it.CaseID != e.roof || it.Position != 1 || it.Subject == nil || *it.Subject != "Ремонт даху" ||
		it.WordingAuthorMemberID == nil || *it.WordingAuthorMemberID != e.headID || it.WordingRevisedAt == "" {
		t.Errorf("agenda item = %+v, want the roof справа at position 1 with its title as subject, worded by the голова", it)
	}
	if it.Fragments == nil || it.Slots == nil || p.PollRounds == nil || p.PrintCopies == nil {
		t.Errorf("lists must be present, empty: fragments %v slots %v poll rounds %v print copies %v", it.Fragments, it.Slots, p.PollRounds, p.PrintCopies)
	}
	if len(p.Transitions) != 1 || p.Transitions[0].From != nil || p.Transitions[0].To != "draft" ||
		p.Transitions[0].Actor == nil || *p.Transitions[0].Actor != e.headID {
		t.Errorf("transitions = %+v, want the creation by the голова", p.Transitions)
	}

	status, raw = e.call(t, "head", "GET", protocolsPath(e.a)+"/"+p.ID, nil)
	if status != http.StatusOK {
		t.Fatalf("getProtocol: %d %s", status, raw)
	}
	got := decodeProtocol(t, raw)
	a, _ := json.Marshal(p)
	b, _ := json.Marshal(got)
	if string(a) != string(b) {
		t.Errorf("getProtocol differs from the created draft\ncreated: %s\ngot:     %s", a, b)
	}
}

// AC-03c: a second справа for the same meeting becomes a new item of the existing draft, not a second
// draft; the same справа again changes nothing.
func TestAddAgendaItemFromCaseAddsToTheMeetingsDraft(t *testing.T) {
	e := newDraftEnv(t, true)
	status, raw := e.addItem(t, e.meeting, e.roof)
	if status != http.StatusCreated {
		t.Fatalf("first: %d %s", status, raw)
	}
	first := decodeProtocol(t, raw)

	status, raw = e.addItem(t, e.meeting, e.lift)
	if status != http.StatusCreated {
		t.Fatalf("second: %d %s", status, raw)
	}
	second := decodeProtocol(t, raw)
	if second.ID != first.ID || len(second.AgendaItems) != 2 || second.Revision != 2 {
		t.Fatalf("second = id %s, %d items, revision %d; want %s with 2 items at revision 2", second.ID, len(second.AgendaItems), second.Revision, first.ID)
	}
	if it := second.AgendaItems[1]; it.CaseID == nil || *it.CaseID != e.lift || it.Position != 2 {
		t.Errorf("new item = %+v, want the lift справа at position 2", it)
	}

	status, raw = e.addItem(t, e.meeting, e.lift)
	if status != http.StatusCreated {
		t.Fatalf("repeat: %d %s", status, raw)
	}
	if again := decodeProtocol(t, raw); len(again.AgendaItems) != 2 || again.Revision != 2 {
		t.Errorf("repeat = %d items, revision %d; want 2 and 2 (unchanged)", len(again.AgendaItems), again.Revision)
	}
	if page := e.listProtocols(t, "head", e.a, ""); len(page.Items) != 1 {
		t.Errorf("protocols = %d, want 1", len(page.Items))
	} else if got := page.Items[0].CaseTitles; len(got) != 2 || got[0] != *second.AgendaItems[0].Subject || got[1] != *second.AgendaItems[1].Subject {
		// A new item takes the title of its справа as the subject.
		t.Errorf("case_titles = %q, want both справи in agenda order", got)
	}

	// agenda_subjects shows the current wording of each item and leaves blank ones out; no operation rewords yet.
	reword := func(item, subject string) {
		e.exec(t, `INSERT INTO agenda_item_versions (id, association_id, agenda_item_id, protocol_revision, subject, fragments, created_at)
			VALUES ($1, $2, $3, 2, $4, '[]', now() + interval '1 minute')`, uuid.Must(uuid.NewV7()), e.a, item, subject)
	}
	subjects := func() []string { return e.listProtocols(t, "head", e.a, "").Items[0].Subjects }
	reword(second.AgendaItems[0].ID, "Покрівля")
	if got, want := subjects(), []string{"Покрівля", "Заміна ліфта"}; !slices.Equal(got, want) {
		t.Errorf("agenda_subjects = %q, want %q", got, want)
	}
	reword(second.AgendaItems[1].ID, "  ")
	if got := subjects(); !slices.Equal(got, []string{"Покрівля"}) {
		t.Errorf("agenda_subjects = %q, want the blank one left out", got)
	}
}

// A meeting or a справа the association does not have is not found; nothing is opened.
func TestAddAgendaItemFromCaseHidesWhatTheAssociationLacks(t *testing.T) {
	e := newDraftEnv(t, true)
	bCase := e.newCase(t, "operator", e.b, "Справа B")
	bMeeting := e.newMeeting(t, e.b, nil)
	for name, call := range map[string][2]string{
		"unknown meeting": {uuid.NewString(), e.roof},
		"B's meeting":     {bMeeting, e.roof},
		"unknown справа":  {e.meeting, uuid.NewString()},
		"B's справа":      {e.meeting, bCase},
	} {
		status, raw := e.addItem(t, call[0], call[1])
		if status != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404; body %s", name, status, raw)
		}
	}
	if page := e.listProtocols(t, "head", e.a, ""); len(page.Items) != 0 {
		t.Errorf("protocols = %d, want 0", len(page.Items))
	}
}

// listProtocols pages newest first, filters by state and shows the meeting date; another association's
// protocol is neither listed nor opened.
func TestListAndGetProtocols(t *testing.T) {
	e := newDraftEnv(t, true)
	other := e.newMeeting(t, e.a, nil)
	status, raw := e.addItem(t, e.meeting, e.roof)
	if status != http.StatusCreated {
		t.Fatalf("first: %d %s", status, raw)
	}
	older := decodeProtocol(t, raw)
	status, raw = e.addItem(t, other, e.lift)
	if status != http.StatusCreated {
		t.Fatalf("second: %d %s", status, raw)
	}
	newer := decodeProtocol(t, raw)

	page := e.listProtocols(t, "head", e.a, "?limit=1")
	if len(page.Items) != 1 || page.Items[0].ID != newer.ID || page.NextCursor == nil {
		t.Fatalf("page 1 = %+v, want the newer protocol and a cursor", page)
	}
	if it := page.Items[0]; it.MeetingID != other || it.MeetingDate != rosterDay(0) || it.State != "draft" || it.Revision != 1 {
		t.Errorf("summary = %+v, want meeting %s on %s, draft, revision 1", it, other, rosterDay(0))
	}
	page = e.listProtocols(t, "head", e.a, "?limit=1&cursor="+*page.NextCursor)
	if len(page.Items) != 1 || page.Items[0].ID != older.ID || page.NextCursor != nil {
		t.Errorf("page 2 = %+v, want the older protocol and no cursor", page)
	}
	if page := e.listProtocols(t, "head", e.a, "?state=draft"); len(page.Items) != 2 {
		t.Errorf("state=draft: %d items, want 2", len(page.Items))
	}
	if page := e.listProtocols(t, "head", e.a, "?state=signed"); len(page.Items) != 0 {
		t.Errorf("state=signed: %d items, want 0", len(page.Items))
	}
	if status, raw := e.call(t, "head", "GET", protocolsPath(e.a)+"?cursor=bogus", nil); status != http.StatusUnprocessableEntity {
		t.Errorf("foreign cursor: status = %d, want 422; body %s", status, raw)
	}

	if page := e.listProtocols(t, "operator", e.b, ""); len(page.Items) != 0 {
		t.Errorf("B lists %d protocols, want 0", len(page.Items))
	}
	if status, _ := e.call(t, "operator", "GET", protocolsPath(e.b)+"/"+older.ID, nil); status != http.StatusNotFound {
		t.Errorf("B opening A's protocol: status = %d, want 404", status)
	}
	if status, _ := e.call(t, "head", "GET", protocolsPath(e.a)+"/"+uuid.NewString(), nil); status != http.StatusNotFound {
		t.Errorf("unknown protocol: status = %d, want 404", status)
	}
}

// AC-03c under concurrency: two first requests for one meeting at once still open one draft.
func TestAddAgendaItemFromCaseOpensOneDraftUnderConcurrency(t *testing.T) {
	e := newDraftEnv(t, true)
	type result struct {
		status int
		raw    []byte
	}
	results := make(chan result, 2)
	start := make(chan struct{})
	for _, c := range []string{e.roof, e.lift} {
		go func() {
			<-start
			status, raw := e.addItem(t, e.meeting, c)
			results <- result{status, raw}
		}()
	}
	close(start)
	ids := map[string]bool{}
	for range 2 {
		r := <-results
		if r.status != http.StatusCreated {
			t.Fatalf("status = %d, want 201; body %s", r.status, r.raw)
		}
		ids[decodeProtocol(t, r.raw).ID] = true
	}
	if len(ids) != 1 {
		t.Errorf("drafts opened = %d, want 1", len(ids))
	}
	if page := e.listProtocols(t, "head", e.a, ""); len(page.Items) != 1 {
		t.Errorf("protocols = %d, want 1", len(page.Items))
	}
}

// A protocol out of draft takes no new справа: a signed one is locked, one in ready_for_vote waits for the
// poll round and print copy rules (T26, T28). Each refusal is a 409 with its code, not a server error.
func TestAddAgendaItemFromCaseRefusesAProtocolOutOfDraft(t *testing.T) {
	for state, code := range map[string]string{
		"signed":         "governance.protocol_locked",
		"ready_for_vote": "governance.transition_not_allowed",
	} {
		t.Run(state, func(t *testing.T) {
			e := newDraftEnv(t, true)
			status, raw := e.addItem(t, e.meeting, e.roof)
			if status != http.StatusCreated {
				t.Fatalf("first: %d %s", status, raw)
			}
			id := decodeProtocol(t, raw).ID
			aid := uuid.MustParse(e.a)
			if err := db.InAssociation(context.Background(), e.pool, aid, "seed@example.test", func(ctx context.Context) error {
				tx, err := db.From(ctx)
				if err != nil {
					return err
				}
				_, err = tx.Exec(ctx, `UPDATE protocols SET state = $3 WHERE association_id = $1 AND id = $2`, aid, id, state)
				return err
			}); err != nil {
				t.Fatal(err)
			}
			status, raw = e.addItem(t, e.meeting, e.lift)
			if status != http.StatusConflict {
				t.Fatalf("status = %d, want 409; body %s", status, raw)
			}
			if p := rosterProblemOf(t, raw); p.Code != code {
				t.Errorf("code = %s, want %s", p.Code, code)
			}
		})
	}
}

// AC-03: the roster shown is the one in force on the meeting date, not today: 40 days ago the previous
// голова sat on the board and today's голова (seated 30 days ago) did not.
func TestGetProtocolShowsTheRosterOnTheMeetingDate(t *testing.T) {
	e := newDraftEnv(t, true)
	held := today().AddDate(0, 0, -40).Add(12 * time.Hour).Format(time.RFC3339)
	status, raw := e.call(t, "head", "POST", meetingsPath(e.a), map[string]any{"title": "Засідання правління", "held_at": held})
	if status != http.StatusCreated {
		t.Fatalf("create meeting: %d %s", status, raw)
	}
	status, raw = e.addItem(t, decodeChairMeeting(t, raw).ID, e.roof)
	if status != http.StatusCreated {
		t.Fatalf("add: %d %s", status, raw)
	}
	p := decodeProtocol(t, raw)
	var emails []string
	for _, m := range p.RosterInForce {
		if m.SignInEmail != nil {
			emails = append(emails, *m.SignInEmail)
		}
	}
	if p.Meeting.MeetingDate != rosterDay(-40) || !slices.Contains(emails, rosterPrevEmail) || slices.Contains(emails, rosterHeadEmail) {
		t.Errorf("meeting date %s, roster %v; want %s with the previous голова and without today's", p.Meeting.MeetingDate, emails, rosterDay(-40))
	}
}

// AC-44: a чернетка goes for good with all it holds, its справа can be deleted then, and the meeting takes a new draft.
func TestDeleteProtocolDraft(t *testing.T) {
	open := func(t *testing.T) (*draftEnv, protocolResp, string) {
		e := newDraftEnv(t, true)
		status, raw := e.addItem(t, e.meeting, e.roof)
		if status != http.StatusCreated {
			t.Fatalf("open the draft: %d %s", status, raw)
		}
		p := decodeProtocol(t, raw)
		return e, p, protocolsPath(e.a) + "/" + p.ID
	}

	refused := func(t *testing.T, e *draftEnv, path, code string) {
		t.Helper()
		status, raw := e.call(t, "head", "DELETE", path, nil)
		if status != http.StatusConflict || rosterProblemOf(t, raw).Code != code {
			t.Fatalf("status = %d, want 409 %s; body %s", status, code, raw)
		}
		if page := e.listProtocols(t, "head", e.a, ""); len(page.Items) != 1 {
			t.Errorf("protocols after the refusal = %d, want 1", len(page.Items))
		}
	}

	t.Run("goes with its values and conversation", func(t *testing.T) {
		e, p, path := open(t)
		doc := e.addDocument(t, e.roof)
		status, raw := e.call(t, "head", "POST", path+"/agenda-items/"+p.AgendaItems[0].ID+"/slots",
			map[string]any{"protocol_revision": p.Revision, "kind": "amount", "value": amount(1)})
		if status != http.StatusCreated {
			t.Fatalf("add a value: %d %s", status, raw)
		}
		turn := uuid.Must(uuid.NewV7())
		e.exec(t, `INSERT INTO assistant_turns (id, association_id, protocol_id, role, message, protocol_revision) VALUES ($1, $2, $3, 'member', 'Дах', 1)`, turn, e.a, p.ID)
		e.exec(t, `INSERT INTO assistant_turn_documents (assistant_turn_id, case_document_id, association_id) VALUES ($1, $2, $3)`, turn, doc, e.a)
		e.exec(t, `INSERT INTO agenda_item_documents (id, association_id, agenda_item_id, document_id, created_by_member_id)
			VALUES ($1, $2, $3, $4, $5)`, uuid.Must(uuid.NewV7()), e.a, p.AgendaItems[0].ID, doc, e.headID)
		current := e.listProtocols(t, "head", e.a, "").Items[0].Revision

		if status, raw := e.call(t, "head", "DELETE", fmt.Sprintf("%s?protocol_revision=%d", path, current), nil); status != http.StatusNoContent {
			t.Fatalf("status = %d, want 204; body %s", status, raw)
		}
		if status, _ := e.call(t, "head", "GET", path, nil); status != http.StatusNotFound {
			t.Errorf("the deleted draft: status = %d, want 404", status)
		}
		e.exec(t, `DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM case_documents WHERE id = '`+doc+`') THEN RAISE EXCEPTION 'the document went'; END IF; END $$`)
		if status, raw := e.addItem(t, e.meeting, e.lift); status != http.StatusCreated {
			t.Errorf("a new draft for the same meeting: %d %s", status, raw)
		}
	})
	t.Run("a changed draft is not deleted", func(t *testing.T) {
		e, _, path := open(t)
		refused(t, e, path+"?protocol_revision=99", "governance.draft_revision_conflict")
	})
	t.Run("a protocol past чернетка is not deleted", func(t *testing.T) {
		e, p, path := open(t)
		e.exec(t, `UPDATE protocols SET state = 'ready_for_vote' WHERE id = $1`, p.ID)
		refused(t, e, path+"?protocol_revision=1", "governance.protocol_not_deletable")
	})
	t.Run("a draft with a number is not deleted", func(t *testing.T) {
		e, p, path := open(t)
		e.exec(t, `UPDATE protocols SET number = 14 WHERE id = $1`, p.ID)
		refused(t, e, path+"?protocol_revision=1", "governance.protocol_not_deletable")
	})
	t.Run("a draft that was voted on is not deleted", func(t *testing.T) {
		e, p, path := open(t)
		e.exec(t, `INSERT INTO poll_rounds (id, association_id, protocol_id, round_number, protocol_revision, frozen, opened_by_member_id) VALUES ($1, $2, $3, 1, 1, '{}', $4)`, uuid.Must(uuid.NewV7()), e.a, p.ID, e.headID)
		refused(t, e, path+"?protocol_revision=1", "governance.protocol_not_deletable")
	})
	t.Run("another association does not see it", func(t *testing.T) {
		e, p, _ := open(t)
		if status, raw := e.call(t, "operator", "DELETE", protocolsPath(e.b)+"/"+p.ID+"?protocol_revision=1", nil); status != http.StatusNotFound {
			t.Errorf("status = %d, want 404; body %s", status, raw)
		}
	})
}
