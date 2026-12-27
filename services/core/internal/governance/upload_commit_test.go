package governance_test

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// lostAnswer is a connection that, once armed, sends the next COMMIT to Postgres, waits for the answer and drops
// it: the transaction is committed, the client never learns that.
type lostAnswer struct {
	net.Conn
	armed *atomic.Bool
	lost  bool
}

func (c *lostAnswer) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte("commit\x00")) && c.armed.CompareAndSwap(true, false) {
		c.lost = true
	}
	return c.Conn.Write(p)
}

func (c *lostAnswer) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if c.lost {
		_ = c.Close()
		return 0, io.ErrUnexpectedEOF
	}
	return n, err
}

// losingCommit makes the pool lose the answer to the first COMMIT after armed is set.
func losingCommit(armed *atomic.Bool) func(*pgxpool.Config) {
	return func(cfg *pgxpool.Config) {
		dial := cfg.ConnConfig.DialFunc
		cfg.ConnConfig.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
			conn, err := dial(ctx, network, addr)
			if err != nil {
				return nil, err
			}
			return &lostAnswer{Conn: conn, armed: armed}, nil
		}
	}
}

// A recorded document keeps its file when the answer to COMMIT is lost, on both upload paths; a write that
// definitely failed still removes it.
func TestUploadKeepsTheFileWhenTheCommitOutcomeIsUnknown(t *testing.T) {
	paths := map[string]func(t *testing.T, e *caseEnv, caseID, name string) caseResp{
		"library": func(t *testing.T, e *caseEnv, _, name string) caseResp {
			return e.libUpload(t, "head", e.a, name, casePDF, "")
		},
		"case": func(t *testing.T, e *caseEnv, caseID, name string) caseResp {
			return e.upload(t, "head", e.a, caseID, name, "application/pdf", casePDF, nil)
		},
	}
	for path, upload := range paths {
		t.Run(path, func(t *testing.T) {
			var armed atomic.Bool
			e := newCaseEnv(t, losingCommit(&armed))
			c := e.mustCreate(t, "head", e.a, caseTitle1)
			e.connectStorage(t, uuid.MustParse(e.a))
			logs := captureLog(t)

			// Armed while the storage holds the bytes: the next COMMIT is the one of the write.
			e.files.onUpload = func() { armed.Store(true) }
			got := upload(t, e, c.ID, "secret-kosztorys.pdf")
			if got.status != http.StatusInternalServerError || armed.Load() {
				t.Fatalf("upload with a lost COMMIT answer: status = %d, still armed = %t; body %s", got.status, armed.Load(), got.body)
			}
			if n := e.count(t, e.a, "case_documents"); n != 1 {
				t.Fatalf("case_documents rows = %d, want 1: the write was committed", n)
			}
			if n := e.files.stored(); n != 1 || len(e.files.removed) != 0 {
				t.Errorf("files in the storage = %d, removals = %v, want the file kept", n, e.files.removed)
			}
			log, id := logs.String(), e.files.handedOut()[0]
			if !strings.Contains(log, "level=ERROR") || !strings.Contains(log, id) || strings.Contains(log, "secret-kosztorys") {
				t.Errorf("log %q, want an error with the storage id %q and no file name", log, id)
			}

			e.files.onUpload, e.files.badRevision = nil, true
			if got := upload(t, e, c.ID, "b.pdf"); got.status != http.StatusInternalServerError {
				t.Fatalf("upload whose insert fails: status = %d; body %s", got.status, got.body)
			}
			if n := e.files.stored(); n != 1 {
				t.Errorf("files in the storage after a failed write = %d, want 1 (the new one removed)", n)
			}
		})
	}
}
