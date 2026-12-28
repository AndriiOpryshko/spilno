package governance_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// The check of a signed scan by a model over HTTP (AC-142, AC-143, AC-144).

type scanCheck struct {
	Differences []struct {
		Kind     string  `json:"kind"`
		OnScan   *string `json:"on_scan"`
		Expected *string `json:"expected"`
	} `json:"differences"`
	Unreadable []string `json:"unreadable"`
}

// fakeScan is a file the fake reader reads as the lines say.
func fakeScan(lines ...string) []byte {
	return []byte("%PDF-1.7\nspilno-fake:signed\n" + strings.Join(lines, "\n"))
}

// fits are the lines of a scan of p signed under number.
func fits(p voted, number int) []string {
	out := []string{fmt.Sprintf("number=%d", number), "date=" + p.Meeting.Date, "code=" + pollCode}
	for _, it := range p.Items {
		out = append(out, "item="+*it.Subject)
	}
	return out
}

func (e *caseEnv) check(t *testing.T, as, protocol string, scan []byte) caseResp {
	t.Helper()
	f := signedForm(t, nil, scan)
	return e.send(t, as, "POST", e.protocolPath(protocol)+"/signed-copy/check", f.contentType, f.r)
}

func (e *caseEnv) wantCheck(t *testing.T, protocol string, scan []byte, differences, unreadable string) {
	t.Helper()
	got := e.check(t, "head", protocol, scan)
	wantProblem(t, "check", got, http.StatusOK, "")
	c := decodeCase[scanCheck](t, got)
	var kinds []string
	for _, d := range c.Differences {
		kinds = append(kinds, d.Kind)
	}
	if c.Differences == nil || c.Unreadable == nil || strings.Join(kinds, " ") != differences || strings.Join(c.Unreadable, " ") != unreadable {
		t.Errorf("differences %v (want %q), unreadable %v (want %q): %s", kinds, differences, c.Unreadable, unreadable, got.body)
	}
}

// checks are the recorded rows, oldest first.
func (e *caseEnv) checks(t *testing.T) (out []string) {
	t.Helper()
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		rows, err := tx.Query(ctx, `SELECT concat_ws(' ', model, coalesce(error_class, 'ok'), input_tokens, output_tokens,
			(finished_at IS NOT NULL AND duration_ms IS NOT NULL)) FROM signed_copy_checks ORDER BY created_at, id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			out = append(out, s)
		}
	})
	return out
}

// AC-142, AC-143: what fits, what differs with both values, what was not read; nothing changes and no Drive is needed.
func TestCheckSignedCopy(t *testing.T) {
	e := newPollEnv(t)
	p := e.finished(t, "")
	e.sql(t, `DELETE FROM google_connections WHERE association_id = $1`, e.a)
	before := e.ready(t, p)

	e.wantCheck(t, p.ID, fakeScan(fits(p, 31)...), "", "")
	wrong := fakeScan("number=30", "date=2000-01-01", "code=11111111", "item=Зовсім інше питання", "draft", "nosignatures")
	e.wantCheck(t, p.ID, wrong, "number meeting_date association items draft_mark signatures", "")
	got := e.check(t, "head", p.ID, wrong)
	c := decodeCase[scanCheck](t, got)
	if *c.Differences[0].OnScan != "30" || *c.Differences[0].Expected != "31" ||
		*c.Differences[3].OnScan != "Зовсім інше питання" || *c.Differences[3].Expected != pollSubject ||
		c.Differences[4].OnScan != nil || c.Differences[4].Expected != nil {
		t.Errorf("values: %s", got.body)
	}
	e.wantCheck(t, p.ID, fakeScan("number=31"), "", "meeting_date association items")
	wantProblem(t, "nothing read", e.check(t, "head", p.ID, []byte("%PDF-1.7\nspilno-fake:empty")), 422, "governance.document_unreadable")

	if after := e.ready(t, p); after != before {
		t.Errorf("changed:\n%s\n%s", before, after)
	}
	want := []string{"spilno-fake ok 1000 100 t", "spilno-fake ok 1000 100 t", "spilno-fake ok 1000 100 t", "spilno-fake ok 1000 100 t",
		"spilno-fake unreadable 1000 100 t"}
	if rows := e.checks(t); !reflect.DeepEqual(rows, want) {
		t.Errorf("rows %q", rows)
	}
}

// AC-142: a signed protocol is compared with what was signed, the paper number after a renumbering too.
func TestCheckSignedCopyOfASignedProtocol(t *testing.T) {
	e := newPollEnv(t)
	may, _ := e.finished(t, pageDay(5, 5)), e.finished(t, pageDay(3, 3))
	e.signed(t, may)
	wantProblem(t, "renumber", e.accept(t, "head", e.renumberingList(t)), 200, "")
	moved := e.get(t, may.ID)
	if *moved.Number != 32 {
		t.Fatalf("number %d", *moved.Number)
	}
	e.wantCheck(t, may.ID, fakeScan(fits(moved, 31)...), "", "")
	e.wantCheck(t, may.ID, fakeScan(fits(moved, 32)...), "number", "")
}

// AC-143, AC-144: every refusal, what is sent to the model, and what is recorded.
func TestCheckSignedCopyRefusals(t *testing.T) {
	e := newPollEnv(t)
	p := e.finished(t, "")
	scan := fakeScan(fits(p, 31)...)
	for name, bad := range map[string][]byte{"empty": {}, "text": []byte("hello")} {
		wantProblem(t, name, e.check(t, "head", p.ID, bad), 422, "governance.file_invalid", "/scan")
	}
	wantProblem(t, "no scan", e.check(t, "head", p.ID, nil), 422, "")
	wantProblem(t, "no protocol", e.check(t, "head", uuid.NewString(), scan), 404, "")
	draft, _ := e.readyToVote(t)
	for name, id := range map[string]string{"draft": draft.ID, "in voting": e.inVote(t, "").ID} {
		wantProblem(t, name, e.check(t, "head", id, scan), 409, "governance.not_ready_for_signing")
	}
	if e.reader.Calls() != 0 || len(e.checks(t)) != 0 {
		t.Fatalf("sent %d, recorded %v", e.reader.Calls(), e.checks(t))
	}

	for scenario, code := range map[string]string{"refused": "governance.reading_refused", "limit": "governance.reading_unavailable"} {
		wantProblem(t, scenario, e.check(t, "head", p.ID, []byte("%PDF-1.7\nspilno-fake:"+scenario)), 503, code)
	}
	for class, code := range map[ports.ReadErrorClass]string{ports.ReadTimeout: "governance.reading_timeout", ports.ReadMalformed: "governance.reading_unavailable"} {
		e.reader.SetSignedHook(func(context.Context, ports.SignedCopyReading) (ports.SignedCopyReading, error) {
			return ports.SignedCopyReading{}, &ports.ReadError{Class: class}
		})
		wantProblem(t, string(class), e.check(t, "head", p.ID, scan), 503, code)
	}
	e.reader.SetSignedHook(func(context.Context, ports.SignedCopyReading) (ports.SignedCopyReading, error) {
		return ports.SignedCopyReading{}, errors.New("SECRETERROR")
	})
	wantProblem(t, "other", e.check(t, "head", p.ID, scan), 503, "governance.reading_unavailable")

	e.gov.WithReader(nil)
	wantProblem(t, "off", e.check(t, "head", p.ID, scan), 503, "governance.reading_unavailable")
	if n := len(e.checks(t)); n != 5 {
		t.Errorf("%d rows, want one per request sent", n)
	}
}

// A client that leaves stops the request to the model, and the check is still recorded.
func TestCheckSignedCopyClientLeaves(t *testing.T) {
	e := newPollEnv(t)
	p := e.finished(t, "")
	asked := make(chan struct{})
	e.reader.SetSignedHook(func(ctx context.Context, _ ports.SignedCopyReading) (ports.SignedCopyReading, error) {
		close(asked)
		<-ctx.Done()
		return ports.SignedCopyReading{}, &ports.ReadError{Class: ports.ReadTimeout}
	})
	f := signedForm(t, nil, fakeScan())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", e.srv.URL+e.protocolPath(p.ID)+"/signed-copy/check", f.r)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", f.contentType)
	req.AddCookie(e.cookies["head"])
	go func() { <-asked; cancel() }()
	if res, err := http.DefaultClient.Do(req); err == nil {
		res.Body.Close()
		t.Fatal("answered")
	}
	var rows []string
	for range 100 {
		if rows = e.checks(t); len(rows) == 1 && strings.HasSuffix(rows[0], " t") {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !reflect.DeepEqual(rows, []string{"spilno-fake timeout 0 0 t"}) {
		t.Errorf("rows %q", rows)
	}
}

// AC-143: neither the file nor the answer is kept or logged.
func TestCheckSignedCopyKeepsNothing(t *testing.T) {
	e := newPollEnv(t)
	p := e.finished(t, "")
	logs := captureLog(t)
	stored := e.files.stored()
	e.wantCheck(t, p.ID, fakeScan("number=31", "item=SECRETREAD"), "items", "meeting_date association")
	if out := logs.String(); !strings.Contains(out, "signed copy check finished") || strings.Contains(out, "SECRET") {
		t.Errorf("log: %s", out)
	}
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		var tables []byte
		if err := tx.QueryRow(ctx, `SELECT json_agg(relname) FROM pg_class
			WHERE relnamespace = 'public'::regnamespace AND relkind = 'r' AND has_table_privilege(oid, 'SELECT')`).Scan(&tables); err != nil {
			t.Fatal(err)
		}
		var names []string
		if err := json.Unmarshal(tables, &names); err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			var n int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM `+name+` x WHERE x::text LIKE '%SECRET%READ%'`).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != 0 {
				t.Errorf("%s keeps the answer", name)
			}
		}
	})
	if e.files.stored() != stored {
		t.Error("the scan was stored")
	}
}

// AC-92: readings, proposals and checks share one limit of 100 in 24 hours.
func TestCheckSignedCopySharesTheLimit(t *testing.T) {
	e := newPollEnv(t)
	p := e.finished(t, "")
	draft, doc := e.readyToVote(t)
	e.sql(t, `INSERT INTO signed_copy_checks (id, association_id, protocol_id, model, created_by_member_id)
		SELECT uuidv7(), $1, $2, 'm', $3 FROM generate_series(1, 99)`, e.a, p.ID, e.headA)
	scan := fakeScan(fits(p, 31)...)
	e.wantCheck(t, p.ID, scan, "", "")
	wantProblem(t, "the 101st", e.check(t, "head", p.ID, scan), 429, "governance.reading_limit_reached")
	wantProblem(t, "a reading", e.read(t, doc.ID), 429, "governance.reading_limit_reached")
	wantProblem(t, "a proposal", e.propose(t, draft.pageProtocol, 0, nil), 429, "governance.reading_limit_reached")
	e.sql(t, `UPDATE signed_copy_checks SET created_at = now() - interval '25 hours'`)
	e.wantCheck(t, p.ID, scan, "", "")
}

// Who may check: a current член правління of the association alone.
func TestCheckSignedCopyAuthorization(t *testing.T) {
	e := newPollEnv(t)
	aid := uuid.MustParse(e.a)
	e.seed(t, aid, func(_ context.Context, tx db.DBTX) { governancetest.Member(t, tx, aid, caseAuditorEmail, "auditor") })
	p := e.finished(t, "")
	scan := fakeScan(fits(p, 31)...)
	for _, as := range []string{"auditor", "operator", "second", "bhead"} {
		if got := e.check(t, as, p.ID, scan); got.status != 403 {
			t.Errorf("%s: %d %s", as, got.status, got.body)
		}
	}
	f := signedForm(t, nil, scan)
	wantProblem(t, "in B", e.send(t, "bhead", "POST", protocolsPath(e.b)+"/"+p.ID+"/signed-copy/check", f.contentType, f.r), 404, "")
	e.sql(t, `UPDATE associations SET state = 'disabled' WHERE id = $1`, e.a)
	wantProblem(t, "disabled", e.check(t, "head", p.ID, scan), 403, "identity.association_disabled")
	if e.reader.Calls() != 0 {
		t.Errorf("sent %d", e.reader.Calls())
	}
}

// A protocol that was checked went through a vote, so it is never deleted: the checks keep it.
func TestCheckedProtocolReturnedToDraftIsNotDeleted(t *testing.T) {
	e := newPollEnv(t)
	p := e.finished(t, "")
	e.wantCheck(t, p.ID, fakeScan(fits(p, 31)...), "", "")
	back := wantVoted(t, e.returnPoll(t, p), 200)
	got := e.call(t, "head", "DELETE", fmt.Sprintf("%s?protocol_revision=%d", e.protocolPath(p.ID), back.Revision), nil)
	wantProblem(t, "delete", got, 409, "governance.protocol_not_deletable")
	if len(e.checks(t)) != 1 {
		t.Errorf("checks: %q", e.checks(t))
	}
}
