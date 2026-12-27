package governance_test

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// A model reads a document (board-protocol T47: AC-69 to AC-77, ADR-0021), against the fake reader.

type readingJSON struct {
	ID           string  `json:"id"`
	Kind         *string `json:"kind"`
	Number       *string `json:"number"`
	Date         *string `json:"document_date"`
	Counterparty *string `json:"counterparty"`
	Code         *string `json:"counterparty_code"`
	Net          *int64  `json:"net_kopiyky"`
	VAT          *int64  `json:"vat_kopiyky"`
	Total        *int64  `json:"total_kopiyky"`
	Issue        *string `json:"amounts_issue"`
	Unsaved      bool    `json:"unsaved"`
}

type readDoc struct {
	ID   string `json:"id"`
	Card struct {
		libCard
		ReadingID *string `json:"reading_id"`
	} `json:"card"`
	Available   bool         `json:"reading_available"`
	Reading     *readingJSON `json:"reading"`
	CardReading *readingJSON `json:"card_reading"`
}

func (e *caseEnv) readPath(assoc, id string) string { return libBase(assoc) + "/" + id + "/readings" }

func (e *caseEnv) read(t *testing.T, id string) caseResp {
	t.Helper()
	return e.json(t, "head", "POST", e.readPath(e.a, id), "")
}

func readOK(t *testing.T, got caseResp) readDoc {
	t.Helper()
	if got.status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", got.status, got.body)
	}
	return decodeCase[readDoc](t, got)
}

func (e *caseEnv) readGet(t *testing.T, id string) readDoc {
	t.Helper()
	return readOK(t, e.json(t, "head", "GET", libBase(e.a)+"/"+id, ""))
}

// scan uploads a document the fake reads by the scenario.
func (e *caseEnv) scan(t *testing.T, scenario string) string {
	t.Helper()
	data := append(slices.Clone(casePDF), "spilno-fake:"+scenario...)
	return libOK(t, e.libUpload(t, "head", e.a, "scan.pdf", data, ""), http.StatusCreated).ID
}

// seedReadings writes n readings of the document, age old, in the state.
func (e *caseEnv) seedReadings(t *testing.T, assoc string, by uuid.UUID, document, state, age string, n int) {
	t.Helper()
	e.seed(t, uuid.MustParse(assoc), func(ctx context.Context, tx db.DBTX) {
		if _, err := tx.Exec(ctx, `INSERT INTO document_readings (id, association_id, document_id, state, model, created_by_member_id, created_at)
			SELECT uuidv7(), $1, $2, $3, 'm', $4, now() - $5::interval FROM generate_series(1, $6)`,
			assoc, document, state, by, age, n); err != nil {
			t.Fatal(err)
		}
	})
}

// held makes every reading wait: started receives once per call, release lets them all go.
func (e *caseEnv) held() (started chan struct{}, release func()) {
	started = make(chan struct{}, 10)
	gate := make(chan struct{})
	e.reader.SetHook(func(_ context.Context, answer ports.Reading) (ports.Reading, error) {
		started <- struct{}{}
		<-gate
		return answer, nil
	})
	return started, func() { close(gate) }
}

// during reads the document in the background, calls change while the model is reading, and returns the answer.
func (e *caseEnv) during(t *testing.T, id string, change func()) caseResp {
	t.Helper()
	started, release := e.held()
	answer := make(chan caseResp, 1)
	go func() { answer <- e.read(t, id) }()
	<-started
	change()
	release()
	e.reader.SetHook(nil)
	return <-answer
}

// AC-69, AC-70, AC-72: nothing is sent without the press, a reading changes no card and no text until a save, and
// the mark of the reading stays with the card.
func TestReadingIsAProposalUntilSaved(t *testing.T) {
	e := newPageEnv(t)
	doc := e.libAdd(t, "a.pdf", "")
	libOK(t, e.libSave(t, doc.ID, 0, map[string]any{"number": "7", "total_kopiyky": 5130000}), 200)
	libOK(t, e.libConfirm(t, doc.ID, 1, "total"), 200)
	p := e.addPageItem(t, e.newProtocol(t))
	p = wantPage(t, e.link(t, p, 0, doc.ID), 200)
	p = wantPage(t, e.word(t, p, 0, "Насос", text("Сума "), value(p.Items[0].Documents[0].ID, "total")), 200)
	v2 := e.libAdd(t, "b.pdf", doc.ID)
	doc = e.libAdd(t, "c.pdf", v2.ID)
	if e.reader.Calls() != 0 {
		t.Fatalf("an upload called the reader %d times", e.reader.Calls())
	}
	before := e.readGet(t, doc.ID)
	page := libMarshal(t, e.readProtocol(t, p.ID))
	if before.Reading != nil || !before.Available || before.Card.ReadingID != nil {
		t.Fatalf("before = %+v, want reading on and nothing read", before)
	}

	read := readOK(t, e.read(t, doc.ID))
	r := read.Reading
	if r == nil || !r.Unsaved || *r.Kind != "estimate" || *r.Number != "14" || *r.Date != "2026-12-01" || *r.Total != 5130000 || *r.VAT != 855000 || r.Net != nil {
		t.Fatalf("reading = %+v, want the fake's estimate offered", r)
	}
	if libMarshal(t, read.Card) != libMarshal(t, before.Card) || libMarshal(t, e.readProtocol(t, p.ID)) != page {
		t.Error("a reading changed the card or a protocol")
	}

	libOK(t, e.libSave(t, doc.ID, before.Card.Revision, map[string]any{"number": "14", "total_kopiyky": 5130000, "reading_id": r.ID}), 200)
	saved := e.readGet(t, doc.ID)
	if saved.Card.Total.By != nil || saved.Card.State != "needs_review" || saved.Card.ReadingID == nil || *saved.Card.ReadingID != r.ID ||
		saved.CardReading == nil || saved.CardReading.ID != r.ID || saved.Reading.Unsaved || saved.CardReading.Unsaved {
		t.Errorf("saved = %+v, want an unconfirmed sum marked with its reading", saved)
	}
	libOK(t, e.libConfirm(t, doc.ID, saved.Card.Revision, "total"), 200)
	confirmed := e.readGet(t, doc.ID)
	if confirmed.Card.ReadingID == nil || confirmed.Card.Total.By == nil {
		t.Errorf("confirmed = %+v, want the reading kept", confirmed.Card)
	}

	// A newer reading that was not saved leaves the card's marks; an unchanged confirmed sum stays confirmed.
	newer := readOK(t, e.read(t, doc.ID))
	if newer.Reading.ID == r.ID || !newer.Reading.Unsaved || newer.CardReading == nil || newer.CardReading.ID != r.ID {
		t.Errorf("after a second reading = %+v", newer)
	}
	kept := libOK(t, e.libSave(t, doc.ID, confirmed.Card.Revision, map[string]any{"total_kopiyky": 5130000, "reading_id": newer.Reading.ID}), 200)
	if kept.Card.Total.By == nil {
		t.Error("an unchanged confirmed sum lost its confirmation")
	}
	if next := e.libAdd(t, "d.pdf", doc.ID); e.readGet(t, next.ID).Card.ReadingID != nil || e.readGet(t, next.ID).Reading != nil {
		t.Error("a new version carries the reading")
	}
	old := e.readGet(t, doc.ID)
	if old.Reading == nil || old.Reading.Unsaved || old.CardReading == nil {
		t.Errorf("replaced version = %+v, want its readings kept and none offered", old)
	}
	if n := e.count(t, e.a, "document_readings"); n != 2 {
		t.Errorf("readings = %d, want both proposals kept", n)
	}
}

// AC-73: what is not unambiguous gives no sum and says why; what is printed stays as printed.
func TestReadingSums(t *testing.T) {
	e := newLibEnv(t)
	for scenario, want := range map[string]struct {
		net, vat, total int64
		issue           string
	}{
		"several_totals": {issue: "several_totals"},
		"other_currency": {issue: "other_currency"},
		"unreadable_sum": {issue: "unreadable"},
		"vat7":           {net: 10000000, vat: 700000, total: 10700000},
		"mismatch":       {net: 4000000, vat: 855000, total: 5130000},
		"total_only":     {total: 5130000},
		// AC-77: the orders of a document pass the checks of a hand-typed card.
		"orders": {issue: "unreadable"},
	} {
		id := e.scan(t, scenario)
		got := readOK(t, e.read(t, id))
		r := got.Reading
		amount := func(v *int64) int64 {
			if v == nil {
				return 0
			}
			return *v
		}
		issue := ""
		if r.Issue != nil {
			issue = *r.Issue
		}
		if amount(r.Net) != want.net || amount(r.VAT) != want.vat || amount(r.Total) != want.total || issue != want.issue || *r.Number != "14" {
			t.Errorf("%s: reading = %+v (%s), want %+v", scenario, r, issue, want)
		}
		if got.Card.Revision != 0 {
			t.Errorf("%s: the card was written", scenario)
		}
		if scenario == "orders" && (r.Kind != nil || r.Counterparty != nil) {
			t.Errorf("orders: reading = %+v, want the broken values dropped", r)
		}
	}
}

// AC-75: one reading of a version at a time; a row a stopped process left does not block for ever.
func TestOneReadingOfAVersionAtATime(t *testing.T) {
	e := newLibEnv(t)
	id := e.scan(t, "")
	var second caseResp
	first := e.during(t, id, func() { second = e.read(t, id) })
	readOK(t, first)
	wantProblem(t, "while one runs", second, 409, "governance.reading_in_progress")
	if e.reader.Calls() != 1 {
		t.Errorf("reader calls = %d, want 1", e.reader.Calls())
	}

	started, release := e.held()
	done := make(chan [2]caseResp, 1)
	go func() { done <- both(func() caseResp { return e.read(t, id) }) }()
	<-started
	time.Sleep(200 * time.Millisecond)
	release()
	got := <-done
	if a, b := got[0].status, got[1].status; a+b != 200+409 || e.reader.Calls() != 2 {
		t.Errorf("at once: statuses %d %d, calls %d, want one reading", a, b, e.reader.Calls())
	}
	e.reader.SetHook(nil)

	e.seedReadings(t, e.a, e.headA, id, "started", "1 minute", 1)
	wantProblem(t, "a minute-old started row", e.read(t, id), 409, "governance.reading_in_progress")
	stale := e.scan(t, "")
	e.seedReadings(t, e.a, e.headA, stale, "started", "3 minutes", 1)
	readOK(t, e.read(t, stale))
}

// AC-75: 100 readings in 24 hours per association, failed ones included, also when two arrive together.
func TestReadingLimit(t *testing.T) {
	e := newLibEnv(t)
	old, first, second := e.scan(t, ""), e.scan(t, ""), e.scan(t, "")
	e.seedReadings(t, e.a, e.headA, old, "succeeded", "25 hours", 50)
	e.seedReadings(t, e.b, e.headB, e.foreignDoc.String(), "succeeded", "1 hour", 100)
	e.seedReadings(t, e.a, e.headA, old, "failed", "1 hour", 99)

	next := make(chan string, 2)
	next <- first
	next <- second
	// The test holds the count's lock: both must wait for it, so neither can count before the other has inserted.
	held, free := make(chan struct{}), make(chan struct{})
	unlock := sync.OnceFunc(func() { close(free) })
	defer unlock()
	go func() {
		err := db.InAssociation(context.Background(), e.pool, uuid.MustParse(e.a), "seed@example.test", func(ctx context.Context) error {
			tx, err := db.From(ctx)
			if err == nil {
				_, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('document_readings:' || $1::uuid::text, 0))`, e.a)
			}
			close(held)
			<-free
			return err
		})
		if err != nil {
			t.Error(err)
		}
	}()
	<-held
	answers := make(chan [2]caseResp, 1)
	go func() { answers <- both(func() caseResp { return e.read(t, <-next) }) }()
	select {
	case got := <-answers:
		t.Fatalf("answered without waiting for the lock: %d %d", got[0].status, got[1].status)
	case <-time.After(500 * time.Millisecond):
	}
	unlock()
	got := <-answers
	if got[0].status > got[1].status {
		got[0], got[1] = got[1], got[0]
	}
	readOK(t, got[0])
	wantProblem(t, "the 101st", got[1], 429, "governance.reading_limit_reached")
	if e.reader.Calls() != 1 {
		t.Errorf("reader calls = %d, want 1", e.reader.Calls())
	}
}

// AC-76: the work goes on without the client, and the result is offered until a card revision follows it.
func TestReadingOutlivesTheClient(t *testing.T) {
	e := newLibEnv(t)
	id := e.scan(t, "")
	started, release := e.held()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, "POST", e.srv.URL+e.readPath(e.a, id), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(e.cookies["head"])
	gone := make(chan error, 1)
	go func() {
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			resp.Body.Close()
		}
		gone <- err
	}()
	<-started
	cancel()
	if err := <-gone; !errors.Is(err, context.Canceled) {
		t.Fatalf("request: %v", err)
	}
	time.Sleep(100 * time.Millisecond) // the server notices the closed connection
	release()
	var got readDoc
	for range 100 {
		if got = e.readGet(t, id); got.Reading != nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if got.Reading == nil || !got.Reading.Unsaved {
		t.Fatalf("reading = %+v, want it kept and offered", got.Reading)
	}
	libOK(t, e.libSave(t, id, 0, map[string]any{"number": "1"}), 200)
	if e.readGet(t, id).Reading.Unsaved {
		t.Error("still offered after a save")
	}
}

// AC-76: a document edited, replaced or deleted while it is being read.
func TestDocumentChangedWhileRead(t *testing.T) {
	e := newLibEnv(t)

	edited := e.scan(t, "")
	got := readOK(t, e.during(t, edited, func() { libOK(t, e.libSave(t, edited, 0, map[string]any{"number": "mine"}), 200) }))
	if got.Card.Revision != 1 || *got.Card.Number != "mine" || got.Card.ReadingID != nil {
		t.Errorf("card saved meanwhile = %+v, want it untouched", got.Card)
	}

	replaced := e.scan(t, "")
	var next libDoc
	wantProblem(t, "replaced", e.during(t, replaced, func() { next = e.libAdd(t, "v2.pdf", replaced) }), 409, "governance.document_superseded")
	if old := e.readGet(t, replaced); old.Reading == nil || old.Reading.Unsaved {
		t.Errorf("replaced version reading = %+v, want recorded and not offered", old.Reading)
	}
	if e.readGet(t, next.ID).Reading != nil {
		t.Error("the new version is offered the old reading")
	}
	wantProblem(t, "reading a replaced version", e.read(t, replaced), 409, "governance.document_superseded")

	deleted := e.scan(t, "")
	before := e.count(t, e.a, "document_readings")
	wantProblem(t, "deleted", e.during(t, deleted, func() { wantDeleted(t, e.libDelete(t, deleted)) }), 404, "")
	if n := e.count(t, e.a, "document_readings"); n != before {
		t.Errorf("readings = %d, want %d: nothing of a deleted document", n, before)
	}

	// Deleting a document that has readings and a card started from one.
	read := readOK(t, e.read(t, edited))
	libOK(t, e.libSave(t, edited, 1, map[string]any{"reading_id": read.Reading.ID}), 200)
	wantDeleted(t, e.libDelete(t, edited))

	c := e.mustCreate(t, "head", e.a, caseTitle1)
	inCase := decodeCase[caseDoc](t, e.upload(t, "head", e.a, c.ID, "k.pdf", "application/pdf", casePDF, nil)).ID
	read = readOK(t, e.read(t, inCase))
	libOK(t, e.libSave(t, inCase, 0, map[string]any{"reading_id": read.Reading.ID}), 200)
	if got := e.json(t, "head", "DELETE", caseBase(e.a)+"/"+c.ID, ""); got.status != http.StatusNoContent {
		t.Errorf("delete the справа = %d %s", got.status, got.body)
	}
}

// AC-77: another association and a former member send nothing; a reading_id must be this version's successful one.
func TestReadingIsScoped(t *testing.T) {
	e := newLibEnv(t)
	mine, other, failed := e.scan(t, ""), e.scan(t, ""), e.scan(t, "limit")
	read := readOK(t, e.read(t, other))
	wantProblem(t, "the limit of the provider", e.read(t, failed), 503, "governance.reading_unavailable")
	var failedID string
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		if err := tx.QueryRow(ctx, `SELECT id::text FROM document_readings WHERE state = 'failed'`).Scan(&failedID); err != nil {
			t.Fatal(err)
		}
	})
	foreign := uuid.NewString()
	e.seed(t, uuid.MustParse(e.b), func(ctx context.Context, tx db.DBTX) {
		if _, err := tx.Exec(ctx, `INSERT INTO document_readings (id, association_id, document_id, state, model, number, created_by_member_id, finished_at)
			VALUES ($1, $2, $3, 'succeeded', 'm', 'theirs', $4, now())`, foreign, e.b, e.foreignDoc, e.headB); err != nil {
			t.Fatal(err)
		}
	})
	calls := e.reader.Calls()

	wantProblem(t, "B's document", e.read(t, e.foreignDoc.String()), 404, "")
	wantProblem(t, "A's document by B's голова", e.json(t, "bhead", "POST", e.readPath(e.a, mine), ""), 403, "identity.not_current_member")
	wantProblem(t, "B's reading", e.json(t, "head", "GET", libBase(e.a)+"/"+e.foreignDoc.String(), ""), 404, "")
	for name, id := range map[string]string{"B's": foreign, "another version's": read.Reading.ID, "a failed one": failedID, "unknown": uuid.NewString()} {
		doc := mine
		if name == "a failed one" {
			doc = failed
		}
		wantProblem(t, name+" reading_id", e.libSave(t, doc, 0, map[string]any{"reading_id": id}), 422, "", "/reading_id")
	}
	wantProblem(t, "with another broken field", e.libSave(t, mine, 0, map[string]any{"reading_id": foreign, "number": "a\x00b"}),
		422, "", "/number", "/reading_id")
	if e.count(t, e.a, "document_card_revisions") != 0 {
		t.Error("a refused save wrote a card")
	}

	e.sql(t, `UPDATE board_member_revisions SET term_start = current_date - 30, term_end = current_date - 1 WHERE board_member_id = $1`, e.headA)
	wantProblem(t, "a former member", e.read(t, mine), 403, "identity.not_current_member")
	if e.reader.Calls() != calls {
		t.Errorf("the reader was called %d more times", e.reader.Calls()-calls)
	}
}

// AC-74: every failure says what happened, is recorded, and leaves the card alone.
func TestReadingFailures(t *testing.T) {
	e := newLibEnv(t)
	id := e.scan(t, "")
	for _, c := range []struct {
		err    error
		status int
		code   string
		class  string
	}{
		{&ports.ReadError{Class: ports.ReadUnreadable}, 422, "governance.document_unreadable", "unreadable"},
		{&ports.ReadError{Class: ports.ReadRefused}, 503, "governance.reading_refused", "refused"},
		{&ports.ReadError{Class: ports.ReadRequest}, 503, "governance.reading_refused", "request"},
		{&ports.ReadError{Class: ports.ReadLimit}, 503, "governance.reading_unavailable", "limit"},
		{&ports.ReadError{Class: ports.ReadProvider}, 503, "governance.reading_unavailable", "provider"},
		{&ports.ReadError{Class: ports.ReadTimeout}, 503, "governance.reading_unavailable", "timeout"},
		{&ports.ReadError{Class: ports.ReadNetwork}, 503, "governance.reading_unavailable", "network"},
		{&ports.ReadError{Class: ports.ReadMalformed}, 503, "governance.reading_unavailable", "malformed"},
		{&ports.ReadError{Class: ports.ReadBlocked}, 503, "governance.reading_unavailable", "blocked"},
		{errors.New("boom"), 503, "governance.reading_unavailable", "provider"},
	} {
		e.reader.SetHook(func(context.Context, ports.Reading) (ports.Reading, error) { return ports.Reading{}, c.err })
		wantProblem(t, c.class, e.read(t, id), c.status, c.code)
		e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
			var state, class string
			if err := tx.QueryRow(ctx, `SELECT state, error_class FROM document_readings ORDER BY created_at DESC, id DESC LIMIT 1`).Scan(&state, &class); err != nil || state != "failed" || class != c.class {
				t.Errorf("%s: row = %s %s (%v)", c.class, state, class, err)
			}
		})
	}
	e.reader.SetHook(nil)
	wantProblem(t, "nothing read", e.read(t, e.scan(t, "empty")), 422, "governance.document_unreadable")

	e.files.unavailable = true
	calls := e.reader.Calls()
	wantProblem(t, "storage down", e.read(t, id), 503, "governance.storage_unavailable")
	e.files.unavailable = false
	for k := range e.files.data {
		e.files.data[k] = []byte("replaced")
	}
	wantProblem(t, "replaced bytes", e.read(t, id), 503, "governance.storage_unavailable")
	clear(e.files.data)
	wantProblem(t, "missing file", e.read(t, id), 503, "governance.storage_unavailable")
	if e.reader.Calls() != calls {
		t.Error("the reader got a file that failed its check")
	}
	if got := e.readGet(t, id); got.Reading != nil || got.Card.Revision != 0 {
		t.Errorf("after failures = %+v", got)
	}

	e.sql(t, `DELETE FROM google_connections WHERE association_id = $1`, e.a)
	wantProblem(t, "no Drive", e.read(t, id), 409, "governance.drive_not_connected")

	off := newCaseEnvReading(t, nil)
	off.connectStorage(t, uuid.MustParse(off.a))
	doc := off.libAdd(t, "a.pdf", "")
	wantProblem(t, "reading off", off.read(t, doc.ID), 503, "governance.reading_unavailable")
	if off.readGet(t, doc.ID).Available || off.count(t, off.a, "document_readings") != 0 {
		t.Error("reading off must say so and record nothing")
	}
}

// PRD §6.1: the log carries ids and classes, never a file name, an answer or a provider's text.
func TestReadingLog(t *testing.T) {
	e := newLibEnv(t)
	d := libOK(t, e.libUpload(t, "head", e.a, "taiemnyi-koshtorys.pdf", casePDF, ""), http.StatusCreated)
	log := captureLog(t)
	ok := readOK(t, e.read(t, d.ID))
	e.reader.SetHook(func(context.Context, ports.Reading) (ports.Reading, error) {
		return ports.Reading{}, errors.New("400 taiemnyi-koshtorys.pdf: ТОВ «Приклад-Сервіс» 51 300,00")
	})
	wantProblem(t, "provider error", e.read(t, d.ID), 503, "governance.reading_unavailable")
	out := log.String()
	for _, secret := range []string{"taiemnyi", "Приклад", "51 300", "5130000", "насоса"} {
		if strings.Contains(out, secret) {
			t.Errorf("log holds %q:\n%s", secret, out)
		}
	}
	for _, want := range []string{ok.Reading.ID, d.ID, e.a, "class=succeeded", "class=provider", "model=spilno-fake", "input_tokens=1000", "duration_ms="} {
		if !strings.Contains(out, want) {
			t.Errorf("log lacks %q:\n%s", want, out)
		}
	}
}
