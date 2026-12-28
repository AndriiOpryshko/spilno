package governance_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// onQuery runs the armed function once, in the request's goroutine, before the query with the sqlc name is sent.
type onQuery struct{ armed atomic.Pointer[armedQuery] }

type armedQuery struct {
	name string
	run  func()
}

func (q *onQuery) before(name string, run func()) { q.armed.Store(&armedQuery{name, run}) }

func (q *onQuery) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if a := q.armed.Load(); a != nil && strings.HasPrefix(data.SQL, "-- name: "+a.name+" ") && q.armed.CompareAndSwap(a, nil) {
		a.run()
	}
	return ctx
}

func (*onQuery) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func (q *onQuery) fired() bool { return q.armed.Load() == nil }

// newTracedPageEnv is newPageEnv with a hook on the queries.
func newTracedPageEnv(t *testing.T) (*caseEnv, *onQuery) {
	t.Helper()
	hook := &onQuery{}
	e := newCaseEnv(t, func(cfg *pgxpool.Config) { cfg.ConnConfig.Tracer = hook })
	e.connectStorage(t, uuid.MustParse(e.a))
	e.pageSettings(t)
	return e, hook
}

// A write committed between the statements of a read gives a whole protocol, never a 500.
func TestProtocolReadWhileItChanges(t *testing.T) {
	e, hook := newTracedPageEnv(t)
	during := func(t *testing.T, p pageProtocol, query string, write func() caseResp) caseResp {
		t.Helper()
		var wrote caseResp
		hook.before(query, func() { wrote = write() })
		got := e.call(t, "head", "GET", e.protocolPath(p.ID), nil)
		if !hook.fired() || wrote.status >= 300 {
			t.Fatalf("the write before %s: fired %t, %d %s", query, hook.fired(), wrote.status, wrote.body)
		}
		return got
	}
	add := func(p pageProtocol) func() caseResp {
		return func() caseResp {
			return e.call(t, "head", "POST", e.protocolPath(p.ID)+"/agenda-items", map[string]any{"protocol_revision": p.Revision, "template_ids": []any{}})
		}
	}

	p := e.newProtocol(t)
	got := wantPage(t, during(t, p, "ListAgendaItemVersions", add(p)), 200)
	if len(got.Items) != 2 || got.Revision != p.Revision+1 {
		t.Errorf("item added meanwhile: %v at %d", got.positions(), got.Revision)
	}

	p = got
	got = wantPage(t, during(t, p, "ListAgendaItemVersions", func() caseResp {
		return e.call(t, "head", "DELETE", fmt.Sprintf("%s?protocol_revision=%d", e.itemPath(p, 1), p.Revision), nil)
	}), 200)
	if len(got.Items) != 1 || got.Revision != p.Revision+1 {
		t.Errorf("item deleted meanwhile: %v at %d", got.positions(), got.Revision)
	}

	p = got
	got = wantPage(t, during(t, p, "ListSlotValues", func() caseResp {
		return e.call(t, "head", "POST", e.itemPath(p, 0)+"/slots", map[string]any{
			"protocol_revision": p.Revision, "kind": "amount", "value": map[string]any{"amount_kopiyky": 1, "currency": "UAH"}})
	}), 200)
	if len(got.Items[0].Slots) != 1 || got.Revision != p.Revision+1 {
		t.Errorf("slot added meanwhile: %d slots at %d", len(got.Items[0].Slots), got.Revision)
	}

	p = got
	if r := during(t, p, "ListAgendaItems", func() caseResp {
		return e.call(t, "head", "DELETE", fmt.Sprintf("%s?protocol_revision=%d", e.protocolPath(p.ID), p.Revision), nil)
	}); r.status != http.StatusNotFound {
		t.Errorf("protocol deleted meanwhile: %d %s, want 404", r.status, r.body)
	}
}

// Changing the meeting while a справа is added to it: both wait for the meeting's lock, neither deadlocks.
func TestUpdateProtocolMeetingWhileACaseIsAdded(t *testing.T) {
	e, hook := newTracedPageEnv(t)
	p := e.newProtocol(t)
	c := e.mustCreate(t, "head", e.a, caseTitle1)
	added := make(chan caseResp, 1)
	hook.before("UpdateMeeting", func() {
		go func() {
			added <- e.call(t, "head", "POST", "/governance/associations/"+e.a+"/meetings/"+p.Meeting.ID+"/agenda-items",
				map[string]any{"case_id": c.ID})
		}()
		time.Sleep(time.Second) // the addition reaches the lock it waits for
	})
	got := e.call(t, "head", "PUT", e.protocolPath(p.ID)+"/meeting",
		map[string]any{"protocol_revision": p.Revision, "meeting_date": pageDay(2, 1), "chair_board_member_id": nil})
	add := <-added
	if got.status != http.StatusOK || add.status >= 300 {
		t.Errorf("update = %d %s; add = %d %s", got.status, got.body, add.status, add.body)
	}
}

// A deletion whose COMMIT answer is lost leaves the files in the storage and their ids in the log.
func TestDeleteWithAnUnknownCommitOutcomeLogsTheStorageIDs(t *testing.T) {
	for _, path := range []string{"document", "case"} {
		t.Run(path, func(t *testing.T) {
			var armed atomic.Bool
			hook := &onQuery{}
			e := newCaseEnv(t, func(cfg *pgxpool.Config) {
				cfg.ConnConfig.Tracer = hook
				dial := cfg.ConnConfig.DialFunc
				cfg.ConnConfig.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
					conn, err := dial(ctx, network, addr)
					if err != nil {
						return nil, err
					}
					return &lostAnswer{Conn: conn, armed: &armed}, nil
				}
			})
			e.connectStorage(t, uuid.MustParse(e.a))
			var target, id string
			if path == "document" {
				id = e.libAdd(t, "secret-kosztorys.pdf", "").ID
				target = libBase(e.a) + "/" + id
			} else {
				id = e.mustCreate(t, "head", e.a, caseTitle1).ID
				if got := e.upload(t, "head", e.a, id, "secret-kosztorys.pdf", "application/pdf", casePDF, nil); got.status != 201 {
					t.Fatalf("upload: %d %s", got.status, got.body)
				}
				target = caseBase(e.a) + "/" + id
			}
			logs := captureLog(t)

			hook.before("DeleteFiles", func() { armed.Store(true) })
			got := e.call(t, "head", "DELETE", target, nil)
			if got.status != http.StatusInternalServerError || armed.Load() || !hook.fired() {
				t.Fatalf("delete with a lost COMMIT answer: %d %s, still armed = %t", got.status, got.body, armed.Load())
			}
			if len(e.files.trashed) != 0 {
				t.Errorf("trashed = %v, want nothing", e.files.trashed)
			}
			log, stored := logs.String(), e.files.handedOut()[0]
			if !strings.Contains(log, stored) || !strings.Contains(log, id) || strings.Contains(log, "secret-kosztorys") {
				t.Errorf("log %q, want the ids %q and %q and no file name", log, id, stored)
			}
		})
	}
}

// AC-64: a chair whose term no longer covers the meeting date is reported as missing.
func TestBeforePDFReportsAChairOffTheRoster(t *testing.T) {
	e := newPageEnv(t)
	p := e.newProtocol(t)
	e.sql(t, `UPDATE meetings SET held_at = now() - interval '3 years' WHERE id = $1`, p.Meeting.ID)
	if got := e.readProtocol(t, p.ID); got.Meeting.Chair == nil || len(got.kinds()) == 0 || got.kinds()[0] != "chair_missing" {
		t.Errorf("chair %v, before_pdf %v, want chair_missing", got.Meeting.Chair, got.kinds())
	}
}
