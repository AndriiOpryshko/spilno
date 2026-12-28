package identity_test

// The change of the Drive account while files exist (repo ADR 0011) over HTTP, with the guard, the real runner and
// an in-memory storage for each of the two accounts.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/filesfake"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

type movedFile struct {
	FileID  string `json:"file_id"`
	Name    string `json:"name"`
	Reason  string `json:"reason"`
	Account string `json:"google_account_email"`
}

type connectionBody struct {
	Email     string      `json:"google_account_email"`
	MovedFrom *string     `json:"moved_from_account_email"`
	Left      []movedFile `json:"left_files"`
	Move      *struct {
		State       string      `json:"state"`
		Problem     *string     `json:"problem"`
		Email       string      `json:"google_account_email"`
		FilesTotal  int         `json:"files_total"`
		BytesTotal  int64       `json:"bytes_total"`
		FilesCopied int         `json:"files_copied"`
		BytesCopied int64       `json:"bytes_copied"`
		Unreadable  []movedFile `json:"unreadable_files"`
	} `json:"move"`
}

func decodeConnection(t *testing.T, body []byte) (out connectionBody) {
	t.Helper()
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("connection %s: %v", body, err)
	}
	return out
}

// target is the storage of the new account; gate, when set, holds an upload until it is closed.
type target struct {
	*filesfake.Fake
	mu      sync.Mutex
	gate    chan struct{}
	entered chan struct{}
}

func (s *target) UploadAs(ctx context.Context, id string, path []ports.Folder, name, mediaType string, body io.Reader) (ports.StoredFile, error) {
	s.mu.Lock()
	gate, entered := s.gate, s.entered
	s.gate = nil
	s.mu.Unlock()
	if gate != nil {
		close(entered)
		<-gate
	}
	return s.Fake.UploadAs(ctx, id, path, name, mediaType, body)
}

// hold makes the next upload wait; entered is closed when it does.
func (s *target) hold() (entered <-chan struct{}, release func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	gate, in := make(chan struct{}), make(chan struct{})
	s.gate, s.entered = gate, in
	return in, sync.OnceFunc(func() { close(gate) })
}

type movesEnv struct {
	*storageT114Env
	later map[string]*target // the storages of the accounts moved to after the first one
	to    *target
	old   *filesfake.Fake // association A's
	file  uuid.UUID
	bytes []byte
}

// newMovesEnv is association A connected to osbb@example.test with the three files of a signed protocol.
func newMovesEnv(t *testing.T) *movesEnv {
	t.Helper()
	e := &movesEnv{storageT114Env: newStorageT114Env(t), to: &target{Fake: filesfake.New()}}
	e.old = e.files[e.a].(*filesfake.Fake)
	e.consent(t, "member", "osbb@example.test")
	e.file, e.bytes = e.seedFile(t, e.old, e.a, "member@example.test")
	e.storeTheRest(t)
	return e
}

// storeTheRest gives the two files seedFile records without bytes some, so that every file can be read.
func (e *movesEnv) storeTheRest(t *testing.T) {
	t.Helper()
	for i, id := range strings.Fields(e.inA(t, `SELECT string_agg(id::text, ' ') FROM files WHERE id <> '`+e.file.String()+`'`)) {
		data := []byte("%PDF-1.7 file " + strconv.Itoa(i))
		stored, err := e.old.Upload(t.Context(), nil, "f.pdf", "application/pdf", bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		e.inA(t, `UPDATE files SET drive_file_id = '`+stored.ID+`', sha256 = '\x`+stored.SHA256+`', size_bytes = `+
			strconv.FormatInt(stored.Size, 10)+` WHERE id = '`+id+`' RETURNING id::text`)
	}
}

// consent connects account and expects 201.
func (e *movesEnv) consent(t *testing.T, as, account string) connectionBody {
	t.Helper()
	e.setDriveEmail(account)
	status, body := e.complete(t, as, e.a, "code", e.start(t, as, e.a))
	if status != http.StatusCreated {
		t.Fatalf("consent for %s: %d %s", account, status, body)
	}
	return decodeConnection(t, body)
}

func (e *movesEnv) setDriveEmail(email string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.driveEmail = email
}

// drive is the storage of an account: osbb@example.test is old, second@example.test is to.
func (e *movesEnv) drive(account string) ports.Files {
	switch strings.ToLower(account) {
	case "osbb@example.test":
		return e.old
	case "second@example.test":
		return e.to
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.later == nil {
		e.later = map[string]*target{}
	}
	if e.later[account] == nil {
		e.later[account] = &target{Fake: filesfake.New()}
	}
	return e.later[account]
}

// accounts are the connected one and the move's.
func (e *movesEnv) accounts(ctx context.Context, association uuid.UUID) (from, to string, err error) {
	err = db.InAssociation(ctx, e.pool, association, "", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT c.google_account_email, m.google_account_email
			FROM google_connections c JOIN storage_moves m ON m.association_id = c.association_id`).Scan(&from, &to)
	})
	return from, to, err
}

// run starts the runner, as cmd/api does, and stops it with the test.
func (e *movesEnv) run(t *testing.T) { e.runWith(t, func() {}) }

// runWith also calls copied after each pass of the copier.
func (e *movesEnv) runWith(t *testing.T, copied func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		e.idm.RunStorageMoves(ctx, func(ctx context.Context, association uuid.UUID, still func(context.Context) error) (string, error) {
			from, to, err := e.accounts(ctx, association)
			if err != nil {
				return "", err
			}
			err = e.gov.CopyFiles(ctx, association, e.drive(from), e.drive(to), still)
			if stop, ok := errors.AsType[*governance.MoveError](err); ok {
				return stop.Code, nil
			}
			copied()
			return "", err
		})
	}()
	t.Cleanup(func() { cancel(); <-done })
}

func (e *movesEnv) move(t *testing.T, as, method, suffix, body string) (int, []byte) {
	t.Helper()
	status, _, got := e.do(t, as, method, storageT33Path(e.a)+"/move"+suffix, body)
	return status, got
}

func (e *movesEnv) startMove(t *testing.T, account string) connectionBody {
	t.Helper()
	status, body := e.move(t, "member", "POST", "", `{"google_account_email":"`+account+`"}`)
	if status != http.StatusOK {
		t.Fatalf("startStorageMove: %d %s", status, body)
	}
	return decodeConnection(t, body)
}

func (e *movesEnv) connection(t *testing.T) connectionBody {
	t.Helper()
	status, _, body := e.do(t, "member", "GET", storageT33Path(e.a), "")
	if status != http.StatusOK {
		t.Fatalf("getStorageConnection: %d %s", status, body)
	}
	return decodeConnection(t, body)
}

func (e *movesEnv) until(t *testing.T, what string, ok func(connectionBody) bool) connectionBody {
	t.Helper()
	var got connectionBody
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if got = e.connection(t); ok(got) {
			return got
		}
	}
	t.Fatalf("never %s: %+v", what, got)
	return got
}

func switched(to string) func(connectionBody) bool {
	return func(c connectionBody) bool { return c.Email == to && c.Move == nil }
}

// inA runs a statement as association A and returns its one value.
func (e *movesEnv) inA(t *testing.T, sql string) (out string) {
	t.Helper()
	err := db.InAssociation(context.Background(), e.pool, uuid.MustParse(e.a), "", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, sql).Scan(&out)
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// history is the storage section, oldest first: who and what changed.
func (e *movesEnv) history(t *testing.T) string {
	t.Helper()
	return e.inA(t, `SELECT COALESCE(string_agg(changed_by_email || ' ' || action || ' ' || COALESCE(before::text, '{}') || ' > '
		|| COALESCE(after::text, '{}'), E'\n' ORDER BY created_at, id), '') FROM change_records WHERE section = 'storage'`)
}

func (e *movesEnv) wantProblem(t *testing.T, what string, status int, body []byte, want int, code string) {
	t.Helper()
	if status != want || assocStateProblemCode(body) != code {
		t.Errorf("%s: %d %s, want %d %s", what, status, body, want, code)
	}
}

func TestStorageMoveCopiesSwitchesAndRecords(t *testing.T) { // AC-61, AC-63, AC-65, AC-70
	e := newMovesEnv(t)
	logs := &lockedBuffer{}
	captureSlog(t, logs)
	proposed := e.consent(t, "other", "second@example.test")
	history := e.history(t)
	if proposed.Move == nil || strings.Contains(history, "second@example.test") {
		t.Fatalf("a proposal is not recorded: %+v, history %s", proposed, history)
	}
	oldToken := e.inA(t, `SELECT encode(refresh_token_ciphertext, 'hex') FROM google_connections`)
	newToken := e.inA(t, `SELECT encode(refresh_token_ciphertext, 'hex') FROM storage_moves`)

	status, body := e.move(t, "member", "POST", "", `{"google_account_email":"wrong@example.test"}`)
	e.wantProblem(t, "start with another address", status, body, 409, "identity.storage_move_changed")
	// The address the person confirmed, in any case. No runner yet: the move stays running.
	got := e.startMove(t, "SECOND@example.test")
	if got.Email != "osbb@example.test" || got.Move == nil || got.Move.State != "running" || got.Move.FilesTotal != 3 {
		t.Fatalf("after start: %+v", got)
	}
	if again := e.startMove(t, "second@example.test"); again.Move.State != "running" { // idempotent
		t.Errorf("second start: %+v", again)
	}

	e.run(t)
	done := e.until(t, "switched", switched("second@example.test"))
	if done.MovedFrom == nil || *done.MovedFrom != "osbb@example.test" || len(done.Left) != 0 {
		t.Errorf("after the switch: %+v", done)
	}
	if n := e.inA(t, `SELECT (SELECT count(*) FROM storage_moves)::text || '/' || (SELECT count(*) FROM file_moves)::text`); n != "0/0" {
		t.Errorf("moves/copies left = %s", n)
	}
	token := e.inA(t, `SELECT string_agg(encode(refresh_token_ciphertext, 'hex'), ' ') FROM google_connections`)
	if token != newToken || token == oldToken {
		t.Errorf("tokens after the switch = %s, want the new account's alone", token)
	}
	copied, err := e.to.Open(t.Context(), e.inA(t, `SELECT drive_file_id FROM files WHERE id = '`+e.file.String()+`'`))
	if err != nil {
		t.Fatal(err)
	}
	if data, err := io.ReadAll(copied); err != nil || !bytes.Equal(data, e.bytes) {
		t.Errorf("the file in the new account: %v", err)
	}

	history = e.history(t)
	lines := strings.Split(history, "\n")
	if len(lines) != 3 || !strings.Contains(lines[1], "member@example.test") || !strings.Contains(lines[1], `"storage_move_to": "second@example.test"`) ||
		!strings.Contains(lines[2], "member@example.test") || !strings.Contains(lines[2], `"storage_account": "osbb@example.test"`) ||
		!strings.Contains(lines[2], `"storage_account": "second@example.test"`) || strings.Contains(history, "files_left_behind") {
		t.Errorf("history:\n%s", history)
	}
	_, _, seen := e.do(t, "member", "GET", storageT33Path(e.a), "")
	for _, secret := range []string{storageT33Token, oldToken, newToken} {
		for where, text := range map[string]string{"log": logs.String(), "history": history, "response": string(seen)} {
			if strings.Contains(text, secret) {
				t.Errorf("the %s holds a token", where)
			}
		}
	}
	for _, personal := range []string{"second@example.test", "osbb@example.test", "protocol-signing-copy"} {
		if strings.Contains(logs.String(), personal) {
			t.Errorf("the log holds %q", personal)
		}
	}

	// The same account again keeps where the files came from; another one does not.
	if again := e.consent(t, "member", "second@example.test"); again.MovedFrom == nil {
		t.Errorf("after a reconnect: %+v", again)
	}
}

func TestStorageMoveProposalIsReplacedAndDropped(t *testing.T) { // AC-60
	e := newMovesEnv(t)
	e.consent(t, "member", "second@example.test")
	if got := e.consent(t, "member", "third@example.test"); got.Move == nil || got.Move.Email != "third@example.test" {
		t.Errorf("third account: %+v, want it to replace the proposal", got)
	}
	// Nothing is blocked by a proposal.
	err := db.InAssociation(context.Background(), e.pool, uuid.MustParse(e.a), "", func(ctx context.Context) error {
		_, moving, err := e.idm.HoldStorage(ctx, uuid.MustParse(e.a))
		if moving {
			t.Error("a proposed move blocks the storage")
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := e.consent(t, "member", "osbb@example.test"); got.Move != nil {
		t.Errorf("the current account again: %+v, want the proposal gone", got)
	}
	status, body := e.move(t, "member", "POST", "", `{"google_account_email":"third@example.test"}`)
	e.wantProblem(t, "start without a move", status, body, 404, "identity.storage_move_not_found")
}

func TestStorageMoveLeftFilesStayListed(t *testing.T) { // AC-66, AC-70
	e := newMovesEnv(t)
	drive := e.inA(t, `SELECT drive_file_id FROM files WHERE id = '`+e.file.String()+`'`)
	if err := e.old.Remove(context.Background(), drive); err != nil {
		t.Fatal(err)
	}
	status, body := e.move(t, "member", "POST", "/completion", completion("second@example.test"))
	e.wantProblem(t, "complete without a move", status, body, 404, "identity.storage_move_not_found")
	e.consent(t, "member", "second@example.test")
	e.run(t)
	status, body = e.move(t, "member", "POST", "/completion", completion("second@example.test"))
	e.wantProblem(t, "complete a proposal", status, body, 409, "identity.storage_move_changed")
	e.startMove(t, "second@example.test")
	got := e.until(t, "waiting for a person", func(c connectionBody) bool { return c.Move != nil && c.Move.State == "attention" })
	if got.Email != "osbb@example.test" || len(got.Move.Unreadable) != 1 || got.Move.Unreadable[0].FileID != e.file.String() ||
		got.Move.Unreadable[0].Reason != "missing" {
		t.Fatalf("attention: %+v", got.Move)
	}
	// «Перевірити ще раз» reads it again, and finds it missing again; who started the move stays.
	const startedBy = `SELECT started_by_account_id::text FROM storage_moves`
	starter := e.inA(t, startedBy)
	if status, body := e.move(t, "other", "POST", "", `{"google_account_email":"second@example.test"}`); status != 200 {
		t.Fatalf("check again: %d %s", status, body)
	}
	if got := e.inA(t, startedBy); got != starter {
		t.Errorf("started by %s after a check again, want %s", got, starter)
	}
	e.until(t, "waiting again", func(c connectionBody) bool { return c.Move != nil && c.Move.State == "attention" })

	for what, ids := range map[string]string{
		"none": `[]`, "another": `["` + uuid.NewString() + `"]`,
		"one more": `["` + e.file.String() + `","` + uuid.NewString() + `"]`, "twice": `["` + e.file.String() + `","` + e.file.String() + `"]`,
	} {
		status, body := e.move(t, "member", "POST", "/completion", `{"google_account_email":"second@example.test","file_ids":`+ids+`}`)
		e.wantProblem(t, "complete with "+what, status, body, 409, "identity.storage_move_changed")
	}
	status, body = e.move(t, "member", "POST", "/completion", completion("wrong@example.test", e.file.String()))
	e.wantProblem(t, "complete with another address", status, body, 409, "identity.storage_move_changed")
	// A copy checked long ago is gone by now.
	lost := e.inA(t, `SELECT drive_file_id FROM file_moves WHERE problem IS NULL ORDER BY file_id LIMIT 1`)
	if err := e.to.Remove(context.Background(), lost); err != nil {
		t.Fatal(err)
	}
	entered, release := e.to.hold()
	defer release()
	status, body = e.move(t, "other", "POST", "/completion", completion("SECOND@example.test", e.file.String()))
	if status != 200 {
		t.Fatalf("completeStorageMove: %d %s", status, body)
	}
	<-entered // it is copied again before the switch
	running := e.connection(t)
	if running.Email != "osbb@example.test" || running.Move == nil || running.Move.State != "running" || len(running.Left) != 0 ||
		running.Move.FilesTotal != 2 {
		t.Fatalf("after the completion: %+v %+v", running, running.Move)
	}
	release()
	done := e.until(t, "switched", switched("second@example.test"))
	if e.to.Len() != 2 {
		t.Errorf("files in the new account = %d, want the lost copy made again", e.to.Len())
	}
	wantLeft := func(c connectionBody) {
		t.Helper()
		if len(c.Left) != 1 || c.Left[0].FileID != e.file.String() || c.Left[0].Account != "osbb@example.test" || c.Left[0].Reason != "missing" {
			t.Errorf("left files = %+v", c.Left)
		}
	}
	wantLeft(done)
	history := e.history(t)
	last := history[strings.LastIndex(history, "\n")+1:]
	if !strings.HasPrefix(last, "other@example.test ") && !strings.HasPrefix(last, "Other@Example.Test ") || !strings.Contains(last, `"files_left_behind": "1"`) {
		t.Errorf("history of the completion: %s", last)
	}

	// A second move, started and cancelled, forgets nothing.
	e.seedFile(t, nil, e.b, "memberb@example.test") // another association's file is not A's
	proposed := e.consent(t, "member", "third@example.test")
	if proposed.Move == nil || proposed.Move.FilesTotal != 2 {
		t.Errorf("the left file counts in a later move: %+v", proposed.Move)
	}
	wantLeft(proposed)
	e.startMove(t, "third@example.test")
	e.until(t, "switched to the third", switched("third@example.test"))
	wantLeft(e.connection(t))
	// Back to the account it stayed in: it is one of the files again.
	e.consent(t, "member", "osbb@example.test")
	e.startMove(t, "osbb@example.test")
	back := e.until(t, "back", switched("osbb@example.test"))
	if len(back.Left) != 0 {
		t.Errorf("left files after returning = %+v", back.Left)
	}
}

func completion(account string, files ...string) string {
	ids := ""
	if len(files) > 0 {
		ids = `"` + strings.Join(files, `","`) + `"`
	}
	return `{"google_account_email":"` + account + `","file_ids":[` + ids + `]}`
}

// lose removes the file from the old account and waits for the move to ask about it.
func (e *movesEnv) lose(t *testing.T) {
	t.Helper()
	if err := e.old.Remove(context.Background(), e.inA(t, `SELECT drive_file_id FROM files WHERE id = '`+e.file.String()+`'`)); err != nil {
		t.Fatal(err)
	}
	e.consent(t, "member", "second@example.test")
	e.startMove(t, "second@example.test")
	e.until(t, "waiting for a person", func(c connectionBody) bool { return c.Move != nil && c.Move.State == "attention" })
}

func TestStorageMoveCancelAfterACompletionLeavesNothingLeft(t *testing.T) {
	e := newMovesEnv(t)
	e.run(t)
	e.lose(t)
	copied := e.inA(t, `SELECT file_id::text || ' ' || drive_file_id FROM file_moves WHERE problem IS NULL ORDER BY file_id LIMIT 1`)
	other, id, _ := strings.Cut(copied, " ")
	if err := e.to.Remove(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	entered, release := e.to.hold()
	defer release()
	if status, body := e.move(t, "member", "POST", "/completion", completion("second@example.test", e.file.String())); status != 200 {
		t.Fatalf("completeStorageMove: %d %s", status, body)
	}
	<-entered
	status, body := e.move(t, "member", "DELETE", "", "")
	if status != 200 || len(decodeConnection(t, body).Left) != 0 {
		t.Fatalf("cancel: %d %s", status, body)
	}
	if n := e.inA(t, `SELECT count(*)::text FROM file_moves`); n != "0" {
		t.Errorf("file_moves = %s, want 0", n)
	}
	if status, _ := e.download(t, "member", e.a, uuid.MustParse(other)); status != 200 {
		t.Errorf("download after the cancel: %d", status)
	}
}

func TestStorageMoveDoesNotSwitchADisabledAssociation(t *testing.T) {
	e := newMovesEnv(t)
	state := e.inA(t, `SELECT state FROM associations WHERE id = '`+e.a+`'`)
	e.consent(t, "member", "second@example.test")
	copied := make(chan struct{})
	var once sync.Once
	// Disabled after everything is copied, before the switch.
	e.runWith(t, func() {
		once.Do(func() {
			e.inA(t, `UPDATE associations SET state = 'disabled' WHERE id = '`+e.a+`' RETURNING state`)
			close(copied)
		})
	})
	e.startMove(t, "second@example.test")
	<-copied
	time.Sleep(300 * time.Millisecond)
	if got := e.inA(t, `SELECT google_account_email FROM google_connections`); got != "osbb@example.test" {
		t.Fatalf("a disabled association was switched to %s", got)
	}
	e.inA(t, `UPDATE associations SET state = '`+state+`' WHERE id = '`+e.a+`' RETURNING state`)
	e.until(t, "switched", switched("second@example.test"))
}

func TestStorageMoveHealsByItself(t *testing.T) {
	e := newMovesEnv(t)
	e.consent(t, "member", "second@example.test")
	e.to.SetUnavailable(true)
	e.run(t)
	e.startMove(t, "second@example.test")
	e.until(t, "stuck", func(c connectionBody) bool { return c.Move != nil && c.Move.Problem != nil })
	e.to.SetUnavailable(false) // no consent, no wake
	e.until(t, "switched", switched("second@example.test"))
}

func TestStorageMovePanicIsLoggedWithoutItsValue(t *testing.T) {
	e := newMovesEnv(t)
	logs := &lockedBuffer{}
	captureSlog(t, logs)
	e.consent(t, "member", "second@example.test")
	e.startMove(t, "second@example.test")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	panicked := make(chan struct{})
	var once sync.Once
	go func() {
		defer close(done)
		e.idm.RunStorageMoves(ctx, func(context.Context, uuid.UUID, func(context.Context) error) (string, error) {
			once.Do(func() { close(panicked) })
			panic("secret-value")
		})
	}()
	<-panicked
	time.Sleep(100 * time.Millisecond)
	cancel()
	<-done
	if got := logs.String(); !strings.Contains(got, "stack=") || strings.Contains(got, "secret-value") {
		t.Errorf("log: %s", got)
	}
}

func TestStorageMoveRefusesAPersonalAccount(t *testing.T) {
	e := newMovesEnv(t)
	e.setDriveEmail("member@example.test")
	status, body := e.complete(t, "member", e.a, "code", e.start(t, "member", e.a))
	e.wantProblem(t, "a consent of a member's account", status, body, 409, "identity.storage_account_personal")
	if got := e.connection(t); got.Move != nil {
		t.Errorf("proposed: %+v", got.Move)
	}
	// The address joins the roster after it was proposed.
	e.consent(t, "member", "second@example.test")
	err := db.InAssociation(context.Background(), e.pool, uuid.MustParse(e.a), "", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		governancetest.Member(t, tx, uuid.MustParse(e.a), "second@example.test", "member")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	status, body = e.move(t, "member", "POST", "", `{"google_account_email":"second@example.test"}`)
	e.wantProblem(t, "a start", status, body, 409, "identity.storage_account_personal")
}

func TestStorageMoveCancelledProposalWritesNoHistory(t *testing.T) {
	e := newMovesEnv(t)
	history := e.history(t)
	e.consent(t, "member", "second@example.test")
	if status, body := e.move(t, "member", "DELETE", "", ""); status != 200 {
		t.Fatalf("cancel: %d %s", status, body)
	}
	if got := e.history(t); got != history {
		t.Errorf("history:\n%s", got)
	}
}

func TestStorageMovesOfAnotherAssociationAreInvisible(t *testing.T) {
	e := newMovesEnv(t)
	e.consent(t, "member", "second@example.test")
	inB := func(sql string, args ...any) (rows int64, err error) {
		err = db.InAssociation(context.Background(), e.pool, uuid.MustParse(e.b), "", func(ctx context.Context) error {
			tx, err := db.From(ctx)
			if err != nil {
				return err
			}
			tag, err := tx.Exec(ctx, sql, args...)
			rows = tag.RowsAffected()
			return err
		})
		return rows, err
	}
	for _, sql := range []string{`SELECT * FROM storage_moves`, `UPDATE storage_moves SET state = 'running'`, `DELETE FROM storage_moves`} {
		if n, err := inB(sql); err != nil || n != 0 {
			t.Errorf("B: %s = %d rows %v, want none", sql, n, err)
		}
	}
	_, err := inB(`INSERT INTO storage_moves SELECT (jsonb_populate_record(NULL::storage_moves,
		jsonb_build_object('id', gen_random_uuid(), 'association_id', $1::uuid, 'google_account_email', 'x@example.test',
		'refresh_token_ciphertext', '\x00', 'refresh_token_nonce', '\x00', 'encryption_key_id', 'k', 'scopes', '{}'::text[],
		'authorized_by_account_id', gen_random_uuid(), 'state', 'proposed', 'created_at', now()))).*`, e.a)
	if db.SQLState(err) != "42501" {
		t.Errorf("B writes a move of A: %v, want the policy to refuse it", err)
	}
	if n := e.inA(t, `SELECT state FROM storage_moves`); n != "proposed" {
		t.Errorf("A's move = %s", n)
	}
}

func TestStorageMoveCancelWinsOverACopyUnderWay(t *testing.T) { // AC-67
	e := newMovesEnv(t)
	const ids = `SELECT string_agg(drive_file_id, ' ' ORDER BY id) FROM files`
	before := e.inA(t, ids)
	rows := e.rows(t, e.a)
	e.consent(t, "member", "second@example.test")
	entered, release := e.to.hold()
	e.run(t)
	e.startMove(t, "second@example.test")
	<-entered
	status, body := e.move(t, "member", "DELETE", "", "")
	if status != 200 || decodeConnection(t, body).Move != nil {
		t.Fatalf("cancelStorageMove: %d %s", status, body)
	}
	release()
	// Another move, once the runner is free again, shows the cancelled one changed nothing.
	time.Sleep(300 * time.Millisecond)
	if got := e.inA(t, ids); got != before {
		t.Errorf("file id = %s, want %s", got, before)
	}
	if after := e.rows(t, e.a); after[0][0] != rows[0][0] {
		t.Errorf("connection = %v, want %v", after, rows)
	}
	if n := e.inA(t, `SELECT (SELECT count(*) FROM storage_moves)::text || '/' || (SELECT count(*) FROM file_moves)::text`); n != "0/0" {
		t.Errorf("moves/copies = %s", n)
	}
	if e.to.Len() != 1 { // nothing is deleted on any Drive
		t.Errorf("copies in the new storage = %d, want the one made", e.to.Len())
	}
	if h := e.history(t); !strings.Contains(h, `{"storage_move_to": "second@example.test"} > {}`) {
		t.Errorf("history: %s", h)
	}
	status, body = e.move(t, "member", "DELETE", "", "")
	e.wantProblem(t, "cancel twice", status, body, 404, "identity.storage_move_not_found")
}

func TestStorageMoveSaysWhyItWaitsAndGoesOnAfterAReconnect(t *testing.T) { // AC-64, AC-68
	for _, c := range []struct {
		name, problem string
		fail          func(*movesEnv, bool)
		reconnect     string
	}{
		{"old access lost", "source_access_lost", func(e *movesEnv, on bool) { e.old.SetAccessLost(on) }, "osbb@example.test"},
		{"new access lost", "target_access_lost", func(e *movesEnv, on bool) { e.to.SetAccessLost(on) }, "second@example.test"},
		{"new one full", "target_full", func(e *movesEnv, on bool) { e.to.SetFull(on) }, "second@example.test"},
		{"storage down", "storage_unavailable", func(e *movesEnv, on bool) { e.to.SetUnavailable(on) }, "osbb@example.test"},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newMovesEnv(t)
			e.consent(t, "member", "second@example.test")
			c.fail(e, true)
			e.run(t)
			e.startMove(t, "second@example.test")
			got := e.until(t, "stuck", func(b connectionBody) bool { return b.Move != nil && b.Move.Problem != nil })
			if *got.Move.Problem != c.problem || got.Move.State != "running" || got.Email != "osbb@example.test" {
				t.Fatalf("stuck: %+v, want %s", got.Move, c.problem)
			}
			e.setDriveEmail("third@example.test")
			status, body := e.complete(t, "member", e.a, "code", e.start(t, "member", e.a))
			e.wantProblem(t, "a third account", status, body, 409, "identity.storage_move_running")

			// The fault goes after the reconnect: the runner may otherwise switch first, and the consent propose a move back.
			after := e.consent(t, "member", c.reconnect)
			c.fail(e, false)
			if after.Move != nil && after.Move.Email != "second@example.test" {
				t.Errorf("after the reconnect: %+v", after.Move)
			}
			e.until(t, "switched", switched("second@example.test"))
		})
	}
}

func TestStorageMoveRightsAndIsolation(t *testing.T) { // AC-69
	e := newMovesEnv(t)
	e.consent(t, "member", "second@example.test")
	calls := []struct{ method, suffix, body string }{
		{"POST", "", `{"google_account_email":"second@example.test"}`},
		{"POST", "/completion", completion("second@example.test")},
		{"DELETE", "", ""},
	}
	wantAll := func(what, as string, status int, code string) {
		t.Helper()
		for _, c := range calls {
			got, body := e.move(t, as, c.method, c.suffix, c.body)
			e.wantProblem(t, what+" "+c.method+c.suffix, got, body, status, code)
		}
	}
	wantAll("B's member", "memberB", 403, "identity.not_current_member")
	wantAll("a stranger", "nobody", 403, "identity.not_current_member")
	wantAll("no session", "", 401, "identity.session_required")
	// B's own connection shows nothing of A's move.
	status, _, body := e.do(t, "memberB", "GET", storageT33Path(e.b), "")
	if status != 200 || strings.Contains(string(body), "second@example.test") {
		t.Errorf("B reads %d %s", status, body)
	}
	// «other» becomes a ревізор: they see the move and change nothing.
	err := db.InAssociation(context.Background(), e.pool, uuid.MustParse(e.b), "", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		governancetest.Member(t, tx, uuid.MustParse(e.b), "other@example.test", "auditor")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range calls {
		status, _, body := e.do(t, "other", c.method, storageT33Path(e.b)+"/move"+c.suffix, c.body)
		e.wantProblem(t, "a ревізор "+c.method+c.suffix, status, body, 403, "identity.board_only")
	}
	e.inA(t, `UPDATE associations SET state = 'disabled' WHERE id = '`+e.a+`' RETURNING state`)
	wantAll("a disabled association", "member", 403, "identity.association_disabled")
}

// An upload whose bytes are on their way when the move starts is refused with identity's own lock, and its file goes.
func TestStorageMoveStartedDuringAnUploadRefusesIt(t *testing.T) { // AC-62, AC-71
	store := &target{Fake: filesfake.New()}
	var during func()
	files := &hookedStore{Fake: store.Fake, after: func() { during() }}
	env := newStorageT33EnvWithRoutes(t, func(gov *governance.Module, r chi.Router) {
		gov.WithFiles(func(context.Context, uuid.UUID) (governance.Files, error) { return files, nil })
		if err := gov.Routes(r); err != nil {
			t.Fatal(err)
		}
	})
	e := &movesEnv{storageT114Env: &storageT114Env{storageT33Env: env}, old: store.Fake}
	e.consent(t, "member", "osbb@example.test")
	e.seedFile(t, store.Fake, e.a, "member@example.test")
	e.consent(t, "member", "second@example.test")
	during = func() { e.startMove(t, "second@example.test") }
	stored, rows := store.Len(), e.inA(t, `SELECT count(*)::text FROM files`)

	upload := func() (int, []byte) {
		t.Helper()
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		part, err := w.CreatePart(textproto.MIMEHeader{
			"Content-Disposition": {`form-data; name="file"; filename="a.pdf"`}, "Content-Type": {"application/pdf"},
		})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write([]byte("%PDF-1.7 upload"))
		_ = w.Close()
		req, err := http.NewRequest("POST", env.srv.URL+"/governance/associations/"+env.a+"/documents", &body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", w.FormDataContentType())
		req.AddCookie(env.cookies["member"])
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, b
	}
	status, body := upload()
	e.wantProblem(t, "an upload overtaken by a start", status, body, 409, "governance.storage_moving")
	if store.Len() != stored || e.inA(t, `SELECT count(*)::text FROM files`) != rows {
		t.Errorf("left behind: %d stored files, want %d", store.Len(), stored)
	}
	during = func() {}
	status, body = upload()
	e.wantProblem(t, "an upload during the move", status, body, 409, "governance.storage_moving")
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func captureSlog(t *testing.T, to io.Writer) {
	t.Helper()
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(to, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
}

// hookedStore runs after once an upload is stored.
type hookedStore struct {
	*filesfake.Fake
	after func()
}

func (s *hookedStore) Upload(ctx context.Context, path []ports.Folder, name, mediaType string, body io.Reader) (ports.StoredFile, error) {
	got, err := s.Fake.Upload(ctx, path, name, mediaType, body)
	s.after()
	return got, err
}
