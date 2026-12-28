package governance_test

// The move of the files to another storage account (repo ADR 0011): copying, the switch and the races with what
// adds or removes a file meanwhile. The hold stands for identity's: the same lock, the state set by the test.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/filesfake"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/drivemove"
)

// movingStore is a fake storage with something to run once after an upload, and uploads that succeed but whose
// answer is lost.
type movingStore struct {
	*filesfake.Fake
	mu          sync.Mutex
	afterUpload func()
	uploads     int    // of UploadAs
	loseAnswer  int    // the UploadAs of this number, from 1, stores and then fails
	refuse      string // the file Drive will never give out
	mismatch    bool   // the next UploadAs finds other bytes stored and removes them
	removed     string // the id of that removal, which stays taken
}

func (s *movingStore) Open(ctx context.Context, id string) (io.ReadCloser, error) {
	if id == s.refuse {
		return nil, ports.Unavailable(ports.ErrFileRefused)
	}
	return s.Fake.Open(ctx, id)
}

func (s *movingStore) after() {
	s.mu.Lock()
	hook := s.afterUpload
	s.afterUpload = nil
	s.mu.Unlock()
	if hook != nil {
		hook()
	}
}

func (s *movingStore) Upload(ctx context.Context, path []ports.Folder, name, mediaType string, body io.Reader) (ports.StoredFile, error) {
	got, err := s.Fake.Upload(ctx, path, name, mediaType, body)
	s.after()
	return got, err
}

func (s *movingStore) UploadAs(ctx context.Context, id string, path []ports.Folder, name, mediaType string, body io.Reader) (ports.StoredFile, error) {
	s.mu.Lock()
	mismatch, taken := s.mismatch, s.removed == id
	if mismatch {
		s.mismatch, s.removed = false, id
	}
	s.mu.Unlock()
	if mismatch {
		return ports.StoredFile{}, ports.ErrChecksumMismatch
	}
	if taken {
		return ports.StoredFile{}, ports.ErrFileExists
	}
	got, err := s.Fake.UploadAs(ctx, id, path, name, mediaType, body)
	s.mu.Lock()
	s.uploads++
	lost := s.uploads == s.loseAnswer
	s.mu.Unlock()
	if err == nil && lost {
		return ports.StoredFile{}, ports.Unavailable(errors.New("the answer was lost"))
	}
	return got, err
}

// moveEnv is a caseEnv whose association A keeps its files on «old» and may move them to «new».
type moveEnv struct {
	*caseEnv
	old, new *movingStore
	aid      uuid.UUID

	mu      sync.Mutex
	current *movingStore // what the resolver answers
	account string
	moving  bool
}

func newMoveEnv(t *testing.T) *moveEnv {
	t.Helper()
	c := newCaseEnv(t)
	e := &moveEnv{
		caseEnv: c, aid: uuid.MustParse(c.a), account: "old@example.test",
		old: &movingStore{Fake: filesfake.New()}, new: &movingStore{Fake: filesfake.New()},
	}
	e.current = e.old
	c.gov.WithFiles(func(context.Context, uuid.UUID) (governance.Files, error) {
		e.mu.Lock()
		defer e.mu.Unlock()
		return e.current, nil
	}).WithStorageHold(func(ctx context.Context, association uuid.UUID) (string, bool, error) {
		if err := shareLock(ctx, association); err != nil {
			return "", false, err
		}
		e.mu.Lock()
		defer e.mu.Unlock()
		return e.account, e.moving, nil
	})
	c.connectStorage(t, e.aid)
	return e
}

func shareLock(ctx context.Context, association uuid.UUID) error {
	tx, err := db.From(ctx)
	if err != nil {
		return err
	}
	var id uuid.UUID
	return tx.QueryRow(ctx, `SELECT id FROM associations WHERE id = $1 FOR SHARE`, association).Scan(&id)
}

func (e *moveEnv) set(moving bool, account string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.moving, e.account = moving, account
}

// tx runs fn in a transaction of association A, as identity does.
func (e *moveEnv) tx(t *testing.T, fn func(ctx context.Context) error) error {
	t.Helper()
	return db.InAssociation(context.Background(), e.pool, e.aid, "", fn)
}

// copyFiles is one run of the runner.
func (e *moveEnv) copyFiles(t *testing.T) error {
	t.Helper()
	ctx := db.WithScope(context.Background(), e.pool, e.aid, "")
	return e.gov.CopyFiles(ctx, e.aid, e.old, e.new, func(ctx context.Context) error { return shareLock(ctx, e.aid) })
}

func (e *moveEnv) mustCopy(t *testing.T) {
	t.Helper()
	if err := e.copyFiles(t); err != nil {
		t.Fatalf("CopyFiles: %v", err)
	}
}

func (e *moveEnv) progress(t *testing.T) (p drivemove.Progress) {
	t.Helper()
	if err := e.tx(t, func(ctx context.Context) (err error) {
		p, err = e.gov.MoveProgress(ctx, e.aid)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return p
}

func (e *moveEnv) switchFiles(t *testing.T, accepted ...uuid.UUID) error {
	t.Helper()
	return e.tx(t, func(ctx context.Context) error {
		if err := e.gov.LeaveFiles(ctx, e.aid, accepted, "old@example.test"); err != nil {
			return err
		}
		_, err := e.gov.SwitchFiles(ctx, e.aid, "old@example.test", "new@example.test")
		return err
	})
}

type storedRow struct {
	id          uuid.UUID
	drive, name string
}

func (e *moveEnv) fileRows(t *testing.T) (out []storedRow) {
	t.Helper()
	e.seed(t, e.aid, func(ctx context.Context, tx db.DBTX) {
		rows, err := tx.Query(ctx, `SELECT id, drive_file_id, original_name FROM files WHERE association_id = $1 ORDER BY created_at, id`, e.aid)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var r storedRow
			if err := rows.Scan(&r.id, &r.drive, &r.name); err != nil {
				t.Fatal(err)
			}
			out = append(out, r)
		}
	})
	return out
}

// copyID is the file's id in the new storage.
func (e *moveEnv) copyID(t *testing.T, file uuid.UUID) (id string) {
	t.Helper()
	e.seed(t, e.aid, func(ctx context.Context, tx db.DBTX) {
		if err := tx.QueryRow(ctx, `SELECT drive_file_id FROM file_moves WHERE file_id = $1`, file).Scan(&id); err != nil {
			t.Fatal(err)
		}
	})
	return id
}

// twoFiles uploads a library document and a document of a справа.
func (e *moveEnv) twoFiles(t *testing.T) []storedRow {
	t.Helper()
	libOK(t, e.libUpload(t, "head", e.a, "ustav.pdf", casePDF, ""), http.StatusCreated)
	c := e.mustCreate(t, "head", e.a, caseTitle1)
	if got := e.upload(t, "head", e.a, c.ID, "foto.png", "image/png", casePNG, nil); got.status != http.StatusCreated {
		t.Fatalf("addCaseDocument: %d %s", got.status, got.body)
	}
	return e.fileRows(t)
}

func (e *moveEnv) download(t *testing.T, file uuid.UUID) caseResp {
	t.Helper()
	return e.send(t, "head", "GET", "/governance/associations/"+e.a+"/files/"+file.String(), "", nil)
}

func TestMoveCopiesEveryFileIntoTheSameFoldersAndSwitches(t *testing.T) {
	e := newMoveEnv(t)
	rows := e.twoFiles(t)
	if err := e.old.SetReadOnly(context.Background(), rows[0].drive); err != nil {
		t.Fatal(err)
	}
	e.set(true, "old@example.test")
	e.mustCopy(t)

	for i, r := range rows {
		copied := e.copyID(t, r.id)
		wantName, wantPath, err := e.old.Locate(context.Background(), r.drive)
		if err != nil {
			t.Fatal(err)
		}
		name, path, err := e.new.Locate(context.Background(), copied)
		if err != nil || name != wantName || !slices.Equal(path, wantPath) || len(path) == 0 {
			t.Errorf("file %d: Locate(copy) = %q %v %v, want %q %v", i, name, path, err, wantName, wantPath)
		}
		st, err := e.new.Stat(context.Background(), copied)
		if err != nil || st.ReadOnly != (i == 0) {
			t.Errorf("file %d: copy read-only = %t %v, want that of the source", i, st.ReadOnly, err)
		}
	}
	var files int
	var size int64
	if err := e.tx(t, func(ctx context.Context) (err error) {
		files, size, err = e.gov.StoredFiles(ctx, e.aid)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	p := e.progress(t)
	if files != 2 || size != int64(len(casePDF)+len(casePNG)) || p.CopiedFiles != files || p.CopiedBytes != size || len(p.Unreadable) != 0 {
		t.Errorf("total = %d/%d, progress = %+v", files, size, p)
	}
	// While moving the old storage still serves.
	if got := e.download(t, rows[0].id); got.status != http.StatusOK || !bytes.Equal(got.body, casePDF) {
		t.Errorf("download during the move: %d", got.status)
	}

	if err := e.switchFiles(t); err != nil {
		t.Fatalf("SwitchFiles: %v", err)
	}
	e.current = e.new
	e.set(false, "new@example.test")
	if n := e.count(t, e.a, "file_moves"); n != 0 {
		t.Errorf("file_moves after the switch = %d, want 0", n)
	}
	for i, r := range e.fileRows(t) {
		if r.drive == rows[i].drive {
			t.Errorf("file %d still points at the old storage", i)
		}
		if got := e.download(t, r.id); got.status != http.StatusOK {
			t.Errorf("download after the switch: %d %s", got.status, got.body)
		}
	}
}

func TestMoveGoesOnAfterAFailureWithoutASecondCopy(t *testing.T) {
	e := newMoveEnv(t)
	rows := e.twoFiles(t)
	e.set(true, "old@example.test")
	// The second upload reaches the storage and its answer is lost: the state a crash before the record leaves too.
	e.new.loseAnswer = 2
	err := e.copyFiles(t)
	var move *governance.MoveError
	if !errors.As(err, &move) || move.Code != governance.MoveStorageUnavailable || move.FileID != rows[1].id {
		t.Fatalf("CopyFiles = %v (%+v), want storage_unavailable on the second file", err, move)
	}
	if p := e.progress(t); p.CopiedFiles != 1 || e.new.Len() != 2 {
		t.Fatalf("after the failure: copied %d, in the new storage %d, want 1 and 2", p.CopiedFiles, e.new.Len())
	}
	reserved := e.copyID(t, rows[1].id)
	e.mustCopy(t)
	if e.new.Len() != 2 || e.copyID(t, rows[1].id) != reserved || e.progress(t).CopiedFiles != 2 {
		t.Errorf("after the retry: %d files in the new storage, want the first upload of the second file kept", e.new.Len())
	}

	// A copy lost before the switch is made again, one in the trash as well.
	gone := e.copyID(t, rows[0].id)
	if err := e.new.Remove(context.Background(), gone); err != nil {
		t.Fatal(err)
	}
	if err := e.new.Trash(reserved); err != nil {
		t.Fatal(err)
	}
	e.mustCopy(t)
	for i, r := range rows {
		st, err := e.new.Stat(context.Background(), e.copyID(t, r.id))
		if err != nil || st.Trashed {
			t.Errorf("file %d has no live copy: %+v %v", i, st, err)
		}
	}
}

func TestMoveNamesAFileTheStorageRefusesAndCopiesTheOthers(t *testing.T) {
	e := newMoveEnv(t)
	rows := e.twoFiles(t)
	e.set(true, "old@example.test")
	e.old.refuse = rows[0].drive
	e.mustCopy(t)
	p := e.progress(t)
	if p.CopiedFiles != 1 || len(p.Unreadable) != 1 || p.Unreadable[0].FileID != rows[0].id || p.Unreadable[0].Reason != "refused" {
		t.Errorf("progress = %+v, want the first file refused and the second copied", p)
	}
}

func TestMoveStopsWhenTheNewRootIsInTheTrash(t *testing.T) {
	e := newMoveEnv(t)
	e.twoFiles(t)
	e.set(true, "old@example.test")
	e.new.TrashRoot(true)
	var move *governance.MoveError
	if err := e.copyFiles(t); !errors.As(err, &move) || move.Code != governance.MoveTargetAccessLost || e.new.uploads != 0 {
		t.Fatalf("CopyFiles = %v with %d uploads, want target_access_lost and none", err, e.new.uploads)
	}
	e.new.TrashRoot(false)
	e.mustCopy(t)
}

// The removal of a copy with other bytes may have failed, so its id is tried again; a removed one stays taken.
func TestMoveKeepsTheReservedIDAfterAChecksumMismatch(t *testing.T) {
	e := newMoveEnv(t)
	rows := e.twoFiles(t)
	e.set(true, "old@example.test")
	e.new.mismatch = true
	var move *governance.MoveError
	if err := e.copyFiles(t); !errors.As(err, &move) || move.Code != governance.MoveStorageUnavailable {
		t.Fatalf("CopyFiles = %v, want storage_unavailable", err)
	}
	reserved := e.copyID(t, rows[0].id)
	if reserved != e.new.removed {
		t.Fatalf("reserved = %q, want %q", reserved, e.new.removed)
	}
	e.mustCopy(t)
	if e.copyID(t, rows[0].id) == reserved || e.progress(t).CopiedFiles != 2 || e.new.Len() != 2 {
		t.Errorf("after the retry: %d files, want two copies, the first under a new id", e.new.Len())
	}
}

func TestMoveNamesWhyItStopped(t *testing.T) {
	e := newMoveEnv(t)
	e.twoFiles(t)
	e.set(true, "old@example.test")
	for want, fault := range map[string]func(bool){
		governance.MoveSourceAccessLost:   e.old.SetAccessLost,
		governance.MoveTargetAccessLost:   e.new.SetAccessLost,
		governance.MoveTargetFull:         e.new.SetFull,
		governance.MoveStorageUnavailable: e.new.SetUnavailable,
	} {
		fault(true)
		var move *governance.MoveError
		if err := e.copyFiles(t); !errors.As(err, &move) || move.Code != want {
			t.Errorf("CopyFiles = %v, want %s", err, want)
		}
		fault(false)
	}

	// The caller's refusal comes back as it is, and nothing is uploaded after it.
	cancelled := errors.New("the move was cancelled")
	before := e.new.Len()
	ctx := db.WithScope(context.Background(), e.pool, e.aid, "")
	if err := e.gov.CopyFiles(ctx, e.aid, e.old, e.new, func(context.Context) error { return cancelled }); err != cancelled {
		t.Errorf("CopyFiles = %v, want the refusal of still", err)
	}
	gone, stop := context.WithCancel(ctx)
	stop()
	if err := e.gov.CopyFiles(gone, e.aid, e.old, e.new, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("CopyFiles(cancelled) = %v, want context.Canceled", err)
	}
	if e.new.Len() != before {
		t.Errorf("uploaded after a refusal: %d files, want %d", e.new.Len(), before)
	}
}

func TestMoveLeavesUnreadableFilesForAPersonToAccept(t *testing.T) {
	e := newMoveEnv(t)
	rows := e.twoFiles(t)
	e.set(true, "old@example.test")
	if err := e.old.Remove(context.Background(), rows[0].drive); err != nil {
		t.Fatal(err)
	}
	if err := e.old.Replace(rows[1].drive, []byte("other bytes")); err != nil {
		t.Fatal(err)
	}
	e.mustCopy(t)

	p := e.progress(t)
	if len(p.Unreadable) != 2 || p.CopiedFiles != 0 || e.new.Len() != 0 {
		t.Fatalf("progress = %+v with %d files in the new storage, want two unreadable and no copy kept", p, e.new.Len())
	}
	if e.new.uploads != 0 {
		t.Errorf("uploads = %d, want a changed source never uploaded", e.new.uploads)
	}
	for i, want := range []string{"missing", "changed"} {
		u := p.Unreadable[i]
		if u.FileID != rows[i].id || u.Reason != want || u.Name != rows[i].name || u.DocumentID == nil {
			t.Errorf("unreadable %d = %+v, want %s %s", i, u, rows[i].name, want)
		}
	}
	if err := e.switchFiles(t, rows[0].id); !errors.Is(err, drivemove.ErrFilesNotMoved) {
		t.Fatalf("switch without one of them = %v, want ErrFilesNotMoved", err)
	}

	// Cleared problems are tried again.
	if err := e.old.Replace(rows[1].drive, casePNG); err != nil {
		t.Fatal(err)
	}
	if err := e.tx(t, func(ctx context.Context) error { return e.gov.ClearMove(ctx, e.aid, "old@example.test", true) }); err != nil {
		t.Fatal(err)
	}
	e.mustCopy(t)
	if p = e.progress(t); len(p.Unreadable) != 1 || p.CopiedFiles != 1 {
		t.Fatalf("after checking again: %+v", p)
	}
	if err := e.switchFiles(t, rows[0].id); err != nil {
		t.Fatal(err)
	}
	after := e.fileRows(t)
	if after[0].drive != rows[0].drive || after[1].drive == rows[1].drive {
		t.Errorf("ids after the switch = %q, %q", after[0].drive, after[1].drive)
	}
	wantLeft := func() {
		t.Helper()
		err := e.tx(t, func(ctx context.Context) error {
			left, err := e.gov.LeftFiles(ctx, e.aid)
			if err != nil || len(left) != 1 || left[0].FileID != rows[0].id || left[0].Account != "old@example.test" || left[0].Reason != "missing" {
				t.Errorf("left files = %+v %v, want the missing one in the old account", left, err)
			}
			files, _, err := e.gov.StoredFiles(ctx, e.aid)
			if err != nil || files != 1 {
				t.Errorf("total = %d %v, want the left file not counted", files, err)
			}
			p, err := e.gov.MoveProgress(ctx, e.aid)
			if err != nil || len(p.Unreadable) != 0 {
				t.Errorf("unreadable = %+v %v, want none", p.Unreadable, err)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	wantLeft()
	// A recheck, a cancel and a move to a third account keep it and do not try it.
	third := &movingStore{Fake: filesfake.New()}
	for _, problemsOnly := range []bool{true, false} {
		if err := e.tx(t, func(ctx context.Context) error { return e.gov.ClearMove(ctx, e.aid, "new@example.test", problemsOnly) }); err != nil {
			t.Fatal(err)
		}
		wantLeft()
	}
	e.old, e.new = e.new, third
	e.mustCopy(t)
	if err := e.tx(t, func(ctx context.Context) error {
		_, err := e.gov.SwitchFiles(ctx, e.aid, "new@example.test", "third@example.test")
		return err
	}); err != nil {
		t.Fatalf("switch of a second move: %v", err)
	}
	wantLeft()
	// Moving back into the account it was left in makes it one of the files again, under its old id.
	e.old, e.new = third, &movingStore{Fake: filesfake.New()}
	e.mustCopy(t)
	if err := e.tx(t, func(ctx context.Context) error {
		_, err := e.gov.SwitchFiles(ctx, e.aid, "third@example.test", "OLD@example.test")
		return err
	}); err != nil {
		t.Fatalf("switch back: %v", err)
	}
	if n := e.count(t, e.a, "file_moves"); n != 0 {
		t.Errorf("file_moves after returning = %d, want 0", n)
	}
	if got := e.fileRows(t)[0].drive; got != rows[0].drive {
		t.Errorf("id of the returned file = %q, want %q", got, rows[0].drive)
	}
}

func TestMoveLeavesSignedProtocolsAsTheyAre(t *testing.T) {
	e := newMoveEnv(t)
	print, scan := []byte("%PDF-1.7 print"), []byte("%PDF-1.7 scan")
	var signed governancetest.Signed
	e.seed(t, e.aid, func(_ context.Context, tx db.DBTX) {
		signed = governancetest.SeedSigned(t, tx, e.aid, governancetest.SignedSpec{
			Number: 1, MeetingDate: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), Subject: "Покрівля",
			LockedBy: e.headA, PrintBytes: print, ScanBytes: scan,
		})
	})
	bytesOf := map[uuid.UUID][]byte{signed.PrintFileID: print, signed.ScanFileID: scan}
	for _, r := range e.fileRows(t) {
		if data := bytesOf[r.id]; data != nil {
			if _, err := e.old.Fake.UploadAs(context.Background(), r.drive, nil, r.name, "application/pdf", bytes.NewReader(data)); err != nil {
				t.Fatal(err)
			}
		}
	}
	fingerprint := func() (out string) {
		e.seed(t, e.aid, func(ctx context.Context, tx db.DBTX) {
			if err := tx.QueryRow(ctx, `SELECT string_agg(s::text, ';' ORDER BY s.id) FROM protocol_snapshots s`).Scan(&out); err != nil {
				t.Fatal(err)
			}
		})
		return out
	}
	before := fingerprint()

	e.set(true, "old@example.test")
	e.mustCopy(t)
	if err := e.switchFiles(t, signed.DocumentFileID); err != nil { // the cited document has no bytes here
		t.Fatal(err)
	}
	e.current = e.new
	e.set(false, "new@example.test")

	if after := fingerprint(); after != before {
		t.Errorf("the snapshot changed:\n%s\n%s", before, after)
	}
	for id, want := range bytesOf {
		if got := e.download(t, id); got.status != http.StatusOK || !bytes.Equal(got.body, want) {
			t.Errorf("download after the switch: %d %s", got.status, got.body)
		}
	}
}

func TestMoveRowsAreInvisibleToAnotherAssociation(t *testing.T) {
	e := newMoveEnv(t)
	rows := e.twoFiles(t)
	e.set(true, "old@example.test")
	e.mustCopy(t)

	bid := uuid.MustParse(e.b)
	err := db.InAssociation(context.Background(), e.pool, bid, "", func(ctx context.Context) error {
		p, err := e.gov.MoveProgress(ctx, e.aid)
		if err != nil || p.CopiedFiles != 0 {
			t.Errorf("B reads A's progress: %+v %v", p, err)
		}
		if err := e.gov.ClearMove(ctx, e.aid, "old@example.test", false); err != nil {
			return err
		}
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM file_moves`).Scan(&n); err != nil || n != 0 {
			t.Errorf("B sees %d file_moves rows %v", n, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, e.a, "file_moves"); n != len(rows) {
		t.Errorf("A keeps %d rows, want %d", n, len(rows))
	}
	err = db.InAssociation(context.Background(), e.pool, bid, "", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO file_moves (file_id, association_id) VALUES ($1, $2)`, uuid.New(), e.aid)
		return err
	})
	if db.SQLState(err) != "42501" {
		t.Errorf("B writes a row of A: %v, want the policy to refuse it", err)
	}
}

func TestMovingRefusesWhatAddsOrRemovesAFile(t *testing.T) {
	e := newMoveEnv(t)
	rows := e.twoFiles(t)
	var document, caseID string
	e.seed(t, e.aid, func(ctx context.Context, tx db.DBTX) {
		if err := tx.QueryRow(ctx, `SELECT id::text, case_id::text FROM case_documents WHERE association_id = $1 AND case_id IS NOT NULL`, e.aid).
			Scan(&document, &caseID); err != nil {
			t.Fatal(err)
		}
	})
	empty := e.mustCreate(t, "head", e.a, "Порожня")
	split := e.splittable(t, "pachka.pdf", pdfOf(2, "two_documents"))
	e.set(true, "old@example.test")
	stored := e.old.Len()

	wantProblem(t, "upload", e.libUpload(t, "head", e.a, "a.pdf", casePDF, ""), 409, "governance.storage_moving")
	wantProblem(t, "case document", e.upload(t, "head", e.a, caseID, "a.pdf", "application/pdf", casePDF, nil), 409, "governance.storage_moving")
	wantProblem(t, "split", e.split(t, split, [2]int{1, 1}, [2]int{2, 2}), 409, "governance.storage_moving")
	wantProblem(t, "delete a document", e.send(t, "head", "DELETE", libBase(e.a)+"/"+document, "", nil), 409, "governance.storage_moving")
	wantProblem(t, "delete a справа", e.send(t, "head", "DELETE", caseBase(e.a)+"/"+caseID, "", nil), 409, "governance.storage_moving")
	if got := e.send(t, "head", "DELETE", caseBase(e.a)+"/"+empty.ID, "", nil); got.status != http.StatusNoContent {
		t.Errorf("delete an empty справа: %d %s", got.status, got.body)
	}
	if n := len(e.fileRows(t)); n != len(rows)+1 || e.old.Len() != stored {
		t.Errorf("after the refusals: %d rows, %d stored files", n, e.old.Len())
	}
}

// The originals of samples and layouts are files like any other: copied into their folder, a .docx too.
func TestMoveCopiesTheOriginalsOfSamplesAndLayouts(t *testing.T) {
	e := newMoveEnv(t)
	sample := e.sample(t, sampleInput("Мій", "", "", "Так."))
	layout := e.addLayout(t, "Наш", "А", false)
	docx := exampleDocx(t)
	ofSample := decodeCase[fileRef](t, mustStatus(t, e.keep(t, "head", "Протокол.docx", docx, "", sample.ID), 201))
	ofLayout := decodeCase[fileRef](t, mustStatus(t, e.keep(t, "head", "Вигляд.pdf", casePDF, layout.ID), 201))
	want := map[uuid.UUID][]byte{uuid.MustParse(ofSample.ID): docx, uuid.MustParse(ofLayout.ID): casePDF}
	rows := e.fileRows(t)
	if len(rows) != len(want) {
		t.Fatalf("files = %+v", rows)
	}
	e.set(true, "old@example.test")
	e.mustCopy(t)
	for _, r := range rows {
		name, path, err := e.new.Locate(context.Background(), e.copyID(t, r.id))
		if err != nil || name != r.name || !slices.Equal(path, []ports.Folder{{Key: "examples", Name: "Зразки"}}) {
			t.Errorf("Locate(copy of %s) = %q %v %v", r.name, name, path, err)
		}
	}
	if err := e.switchFiles(t); err != nil {
		t.Fatalf("SwitchFiles: %v", err)
	}
	e.current = e.new
	e.set(false, "new@example.test")
	for id, data := range want {
		if got := e.download(t, id); got.status != http.StatusOK || !bytes.Equal(got.body, data) {
			t.Errorf("download after the switch: %d %s", got.status, got.body)
		}
	}
}

// As with a document, no original is added or trashed while the files are moved; what touches no file goes through.
func TestMovingRefusesToAddOrTrashAnOriginal(t *testing.T) {
	e := newMoveEnv(t)
	first := e.sample(t, sampleInput("Перший", "", "", "Так."))
	second := e.sample(t, sampleInput("Другий", "", "", "Ні."))
	alone := e.sample(t, sampleInput("Третій", "", "", "Так."))
	layout := e.addLayout(t, "Наш", "А", false)
	mustStatus(t, e.keep(t, "head", "спільний.pdf", casePDF, "", first.ID, second.ID), 201)
	mustStatus(t, e.keep(t, "head", "свій.pdf", casePDF, "", alone.ID), 201)
	mustStatus(t, e.keep(t, "head", "вигляд.pdf", casePDF, layout.ID), 201)
	state := func() string {
		t.Helper()
		var out string
		e.seed(t, e.aid, func(ctx context.Context, tx db.DBTX) {
			if err := tx.QueryRow(ctx, `SELECT jsonb_build_array(
				(SELECT jsonb_agg(to_jsonb(f) ORDER BY f.id) FROM files f),
				(SELECT jsonb_agg(to_jsonb(d) ORDER BY d.id) FROM decision_templates d),
				(SELECT jsonb_agg(to_jsonb(l) ORDER BY l.id) FROM protocol_layouts l),
				(SELECT count(*) FROM change_records))::text`).Scan(&out); err != nil {
				t.Fatal(err)
			}
		})
		var trashed []string
		for _, r := range e.fileRows(t) {
			st, err := e.old.Stat(context.Background(), r.drive)
			if err != nil {
				t.Fatal(err)
			}
			if st.Trashed {
				trashed = append(trashed, r.name)
			}
		}
		return fmt.Sprint(out, e.old.Len(), trashed)
	}
	without := func(name string) map[string]any {
		in := sampleInput(name, "", "", "Так.")
		in["remove_example_file"] = true
		return in
	}
	before := state()
	e.set(true, "old@example.test")
	refused := map[string]func() caseResp{
		"keep for a sample": func() caseResp { return e.keep(t, "head", "a.pdf", casePDF, "", first.ID) },
		"keep for a layout": func() caseResp { return e.keep(t, "head", "a.pdf", casePDF, layout.ID) },
		"remove from a sample": func() caseResp {
			return e.call(t, "head", "PUT", templatePath(e.a, alone.ID, 1), without("Третій"))
		},
		"remove from a layout": func() caseResp {
			in := layoutInput("Наш", layoutBody("А"), false)
			in["remove_example_file"] = true
			return e.call(t, "head", "PUT", layoutPath(e.a, layout.ID, 1), in)
		},
		"delete a sample": func() caseResp { return e.deleteTemplate(t, "head", alone) },
		"delete a layout": func() caseResp {
			return e.json(t, "head", "DELETE", layoutPath(e.a, layout.ID, 1), "")
		},
	}
	for name, action := range refused {
		wantProblem(t, name+" during a move", action(), 409, "governance.storage_moving")
		if got := state(); got != before {
			t.Errorf("%s changed: %s, want %s", name, got, before)
		}
	}
	// The other sample still names the shared original, so no file is touched.
	mustStatus(t, e.call(t, "head", "PUT", templatePath(e.a, first.ID, 1), without("Перший")), 200)
	mustStatus(t, e.call(t, "head", "PUT", templatePath(e.a, alone.ID, 1), sampleInput("Інший", "", "", "Так.")), 200)
	if n := len(e.fileRows(t)); n != 3 || !strings.HasSuffix(state(), "3 []") {
		t.Errorf("files = %d, state %s", n, state())
	}

	// A move that starts while the bytes go to the storage: nothing is recorded and the file goes.
	e.set(false, "old@example.test")
	stored := e.old.Len()
	e.old.afterUpload = func() { e.set(true, "old@example.test") }
	wantProblem(t, "keep overtaken by a move", e.keep(t, "head", "a.pdf", casePDF, "", first.ID), 409, "governance.storage_moving")
	if n := len(e.fileRows(t)); n != 3 || e.old.Len() != stored {
		t.Errorf("after the overtaken keep: %d rows, %d stored files", n, e.old.Len())
	}
}

// A move or a change of account that starts while the bytes go to the storage: nothing is recorded and the file
// goes.
func TestMoveStartedDuringAnUploadRefusesItAndRemovesTheFile(t *testing.T) {
	e := newMoveEnv(t)
	c := e.mustCreate(t, "head", e.a, caseTitle1)
	split := e.splittable(t, "pachka.pdf", pdfOf(2, "two_documents"))
	writes := map[string]func() caseResp{
		"library": func() caseResp { return e.libUpload(t, "head", e.a, "a.pdf", casePDF, "") },
		"case":    func() caseResp { return e.upload(t, "head", e.a, c.ID, "a.pdf", "application/pdf", casePDF, nil) },
		"split":   func() caseResp { return e.split(t, split, [2]int{1, 1}, [2]int{2, 2}) },
	}
	for name, write := range writes {
		for _, during := range []struct {
			what    string
			moving  bool
			account string
			status  int
			code    string
		}{
			{"a move starts", true, "old@example.test", 409, "governance.storage_moving"},
			{"the account changes", false, "new@example.test", 503, "governance.storage_unavailable"},
		} {
			e.set(false, "old@example.test")
			rows, stored := len(e.fileRows(t)), e.old.Len()
			e.old.afterUpload = func() { e.set(during.moving, during.account) }
			wantProblem(t, name+" while "+during.what, write(), during.status, during.code)
			if len(e.fileRows(t)) != rows || e.old.Len() != stored {
				t.Errorf("%s while %s: %d rows %d files, want %d %d", name, during.what, len(e.fileRows(t)), e.old.Len(), rows, stored)
			}
		}
	}
}

// The id of a file and the storage it is opened from are read under the share lock, so a switch cannot pass between.
func TestDownloadResolvesTheStorageUnderTheLock(t *testing.T) {
	e := newMoveEnv(t)
	libOK(t, e.libUpload(t, "head", e.a, "ustav.pdf", casePDF, ""), http.StatusCreated)
	var blocked error
	e.gov.WithFiles(func(context.Context, uuid.UUID) (governance.Files, error) {
		blocked = db.InAssociation(context.Background(), e.pool, e.aid, "", func(ctx context.Context) error {
			tx, err := db.From(ctx)
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `SELECT id FROM associations WHERE id = $1 FOR NO KEY UPDATE NOWAIT`, e.aid)
			return err
		})
		return e.old, nil
	})
	if got := e.download(t, e.fileRows(t)[0].id); got.status != http.StatusOK {
		t.Fatalf("download: %d %s", got.status, got.body)
	}
	if db.SQLState(blocked) != "55P03" {
		t.Errorf("a switch during the resolve: %v, want lock_not_available", blocked)
	}
}

// The protocol's PDFs are files like any other (board-protocol ADR-0024): none is made while the files are moved,
// one laid out before a move is not recorded after it and its file goes, and what writes nothing to the storage
// stays allowed.
func TestMovingRefusesEveryProtocolPDF(t *testing.T) {
	e := newPollEnv(t)
	var mu sync.Mutex
	moving := false
	set := func(v bool) { mu.Lock(); defer mu.Unlock(); moving = v }
	e.gov.WithStorageHold(func(ctx context.Context, association uuid.UUID) (string, bool, error) {
		if err := shareLock(ctx, association); err != nil {
			return "", false, err
		}
		mu.Lock()
		defer mu.Unlock()
		return "old@example.test", moving, nil
	})

	march, may := e.finished(t, pageDay(3, 3)), e.finished(t, pageDay(5, 5))
	wantVoted(t, e.setNumber(t, "head", may, 40), http.StatusOK)
	march = wantVoted(t, e.setNumber(t, "head", march, 41), http.StatusOK)
	list := e.renumberingList(t)
	lines := make([]map[string]any, len(list))
	for i, it := range list {
		lines[i] = map[string]any{"protocol_id": it.ID, "protocol_revision": it.Revision, "new_number": it.New}
	}
	voting := e.inVote(t, "")
	draft, _ := e.readyToVote(t)

	actions := map[string]func() caseResp{
		"start":    func() caseResp { return e.startPoll(t, draft) },
		"finish":   func() caseResp { return e.finishPoll(t, "head", voting, 1) },
		"number":   func() caseResp { return e.setNumber(t, "head", march, 50) },
		"date":     func() caseResp { return e.setDate(t, "head", march, pageDay(4, 4)) },
		"renumber": func() caseResp { return e.call(t, "head", "POST", e.renumberingPath(), map[string]any{"items": lines}) },
	}
	rows, stored := e.rows(t, "files"), e.files.stored()
	for name, action := range actions {
		set(true)
		wantProblem(t, name+" during a move", action(), 409, "governance.storage_moving")
		set(false)
		var once sync.Once
		e.files.onUpload = func() { once.Do(func() { set(true) }) }
		wantProblem(t, name+" overtaken by a move", action(), 409, "governance.storage_moving")
		e.files.onUpload = nil
		if r, s := e.rows(t, "files"), e.files.stored(); r != rows || s != stored {
			t.Errorf("%s: %d rows %d stored files, want %d %d", name, r, s, rows, stored)
		}
	}

	set(true)
	wantPage := func(what string, got caseResp) {
		t.Helper()
		if got.status != http.StatusOK {
			t.Errorf("%s during a move: %d %s", what, got.status, got.body)
		}
	}
	wantPage("vote", e.vote(t, "head", voting, 1, voting.Items[0].ID, e.headA, "for"))
	wantPage("return from the vote", e.returnPoll(t, voting))
	wantPage("return from signing", e.returnPoll(t, march))
	if n := e.rows(t, "files"); n != rows {
		t.Errorf("files after returning = %d, want %d", n, rows)
	}
}

// Every PDF of a protocol is a file: the current one, the voided ones and the preview of a vote move into the same
// folders with the same bytes (AC-61, AC-65).
func TestMoveTakesEveryProtocolPDF(t *testing.T) {
	e := newMoveEnv(t)
	e.pageSettings(t)
	e.requisites(t)
	final := e.finished(t, pageDay(3, 3)) // the preview is void now
	final = wantVoted(t, e.setNumber(t, "head", final, 40), http.StatusOK)
	voting := e.inVote(t, "")
	voided := 0
	for _, c := range append(final.Copies, voting.Copies...) {
		if c.VoidedAt != nil {
			voided++
		}
	}
	if voided < 2 || len(final.Copies)+len(voting.Copies) < 4 {
		t.Fatalf("copies = %+v %+v, want voided ones and a preview", final.Copies, voting.Copies)
	}
	rows := e.fileRows(t)
	type where struct {
		name  string
		path  []ports.Folder
		bytes []byte
	}
	old := map[uuid.UUID]where{}
	for _, r := range rows {
		name, path, err := e.old.Locate(context.Background(), r.drive)
		if err != nil {
			t.Fatal(err)
		}
		got := e.download(t, r.id)
		if got.status != http.StatusOK {
			t.Fatalf("download %s: %d", r.name, got.status)
		}
		old[r.id] = where{name, path, got.body}
	}

	e.set(true, "old@example.test")
	e.mustCopy(t)
	if err := e.switchFiles(t); err != nil {
		t.Fatal(err)
	}
	e.current = e.new
	e.set(false, "new@example.test")

	for _, r := range e.fileRows(t) {
		want := old[r.id]
		name, path, err := e.new.Locate(context.Background(), r.drive)
		if err != nil || name != want.name || !slices.Equal(path, want.path) {
			t.Errorf("%s: %q %v %v, want %q %v", r.name, name, path, err, want.name, want.path)
		}
		if got := e.download(t, r.id); got.status != http.StatusOK || !bytes.Equal(got.body, want.bytes) {
			t.Errorf("download %s after the switch: %d", r.name, got.status)
		}
	}
	if e.new.Len() != len(rows) {
		t.Errorf("files in the new storage = %d, want %d", e.new.Len(), len(rows))
	}
}
