package main

// The change of the Drive account as cmd/api runs it (repo ADR 0011): the consent of wireGoogle, the resolver of
// driveFiles, the runner over storageCopier and the real Drive adapter against a fake Google of two accounts.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/oauth2"

	"github.com/AndriiOpryshko/spilno/services/core/internal/finance"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
)

type driveEntry struct {
	Name     string
	MimeType string
	Parents  []string
	Props    map[string]string
	data     []byte
}

// twoDrives is Google with the accounts «a» and «b»: the code of a consent names the account.
type twoDrives struct {
	srv *httptest.Server

	mu       sync.Mutex
	seq      int
	files    map[string]map[string]*driveEntry // by account, then id
	sessions map[string]struct {
		account, id string
		entry       driveEntry
	}
	// loseUpload is the number, from 1, of the upload to «b» that is stored and never answered; lost is closed then.
	loseUpload, uploads int
	lost                chan struct{}
}

var folderQuery = regexp.MustCompile(`'([^']+)' in parents and appProperties has \{ key='spilnoKey' and value='([^']+)' \}`)

func newTwoDrives(t *testing.T) *twoDrives {
	t.Helper()
	g := &twoDrives{files: map[string]map[string]*driveEntry{"a": {}, "b": {}}, lost: make(chan struct{})}
	g.sessions = map[string]struct {
		account, id string
		entry       driveEntry
	}{}
	g.srv = httptest.NewServer(http.HandlerFunc(g.serve))
	t.Cleanup(g.srv.Close)
	return g
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (g *twoDrives) resource(id string, f *driveEntry) map[string]any {
	sum := sha256.Sum256(f.data)
	return map[string]any{"id": id, "name": f.Name, "mimeType": f.MimeType, "parents": f.Parents, "appProperties": f.Props,
		"headRevisionId": "rev-" + id, "sha256Checksum": hex.EncodeToString(sum[:]), "size": strconv.Itoa(len(f.data))}
}

func (g *twoDrives) newID(account string) string {
	g.seq++
	return fmt.Sprintf("%s-%d", account, g.seq)
}

func (g *twoDrives) serve(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/token" {
		_ = r.ParseForm()
		account := r.PostForm.Get("code")
		if r.PostForm.Get("grant_type") == "refresh_token" {
			account = strings.TrimPrefix(r.PostForm.Get("refresh_token"), "rt-")
		}
		reply(w, map[string]any{"access_token": "at-" + account, "refresh_token": "rt-" + account, "token_type": "Bearer", "expires_in": 3600})
		return
	}
	account := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer at-")
	body, _ := io.ReadAll(r.Body)
	var meta struct {
		ID            string            `json:"id"`
		Name          string            `json:"name"`
		MimeType      string            `json:"mimeType"`
		Parents       []string          `json:"parents"`
		AppProperties map[string]string `json:"appProperties"`
	}

	g.mu.Lock()
	if session, ok := g.sessions[r.URL.Path]; ok {
		entry := session.entry
		entry.data = body
		g.files[session.account][session.id] = &entry
		lose := false
		if session.account == "b" {
			g.uploads++
			lose = g.uploads == g.loseUpload
		}
		out := g.resource(session.id, &entry)
		g.mu.Unlock()
		if lose { // the client goes away before the answer
			close(g.lost)
			<-r.Context().Done()
			return
		}
		reply(w, out)
		return
	}
	defer g.mu.Unlock()
	files := g.files[account]
	switch path := r.URL.Path; {
	case files == nil:
		w.WriteHeader(http.StatusUnauthorized)
	case path == "/drive/v3/about":
		reply(w, map[string]any{"user": map[string]any{"emailAddress": "osbb-" + account + "@example.test"}})
	case path == "/drive/v3/files/generateIds":
		reply(w, map[string]any{"ids": []string{g.newID(account)}})
	case path == "/upload/drive/v3/files":
		_ = json.Unmarshal(body, &meta)
		if meta.ID == "" {
			meta.ID = g.newID(account)
		}
		if files[meta.ID] != nil {
			w.WriteHeader(http.StatusConflict)
			return
		}
		session := "/session/" + g.newID(account)
		g.sessions[session] = struct {
			account, id string
			entry       driveEntry
		}{account, meta.ID, driveEntry{Name: meta.Name, MimeType: meta.MimeType, Parents: meta.Parents}}
		w.Header().Set("Location", g.srv.URL+session)
	case path == "/drive/v3/files" && r.Method == http.MethodPost:
		_ = json.Unmarshal(body, &meta)
		id := g.newID(account)
		files[id] = &driveEntry{Name: meta.Name, MimeType: meta.MimeType, Parents: meta.Parents, Props: meta.AppProperties}
		reply(w, map[string]any{"id": id})
	case path == "/drive/v3/files":
		q := r.URL.Query().Get("q")
		var found []map[string]string
		m := folderQuery.FindStringSubmatch(q)
		for id, f := range files {
			isRoot := m == nil && f.Name == "spilno" && len(f.Parents) == 0
			if isRoot || m != nil && slices.Contains(f.Parents, m[1]) && f.Props["spilnoKey"] == m[2] {
				found = append(found, map[string]string{"id": id})
			}
		}
		reply(w, map[string]any{"files": found})
	default:
		id := strings.TrimPrefix(path, "/drive/v3/files/")
		f := files[id]
		switch {
		case f == nil:
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodDelete:
			delete(files, id)
		case r.Method == http.MethodPatch:
			reply(w, map[string]any{"id": id})
		case r.URL.Query().Get("alt") == "media":
			_, _ = w.Write(f.data)
		default:
			reply(w, g.resource(id, f))
		}
	}
}

// uploaded are the ids of the account's files that are not folders.
func (g *twoDrives) uploaded(account string) (ids []string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for id, f := range g.files[account] {
		if f.MimeType != "application/vnd.google-apps.folder" {
			ids = append(ids, id)
		}
	}
	return ids
}

// place is the file's name under the names of its folders.
func (g *twoDrives) place(account, id string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	f := g.files[account][id]
	if f == nil {
		return "gone"
	}
	out := f.Name
	for len(f.Parents) > 0 {
		if f = g.files[account][f.Parents[0]]; f == nil {
			return "orphan/" + out
		}
		out = f.Name + "/" + out
	}
	return out
}

func TestTheStorageMovesToAnotherAccount(t *testing.T) { // AC-60, AC-61, AC-64, AC-65
	for name, hosted := range map[string]bool{"one association": false, "hosted": true} {
		t.Run(name, func(t *testing.T) { moveOfTheStorage(t, hosted) })
	}
}

func moveOfTheStorage(t *testing.T, hosted bool) {
	g := newTwoDrives(t)
	pool, a, _ := testdb.NewTwoAssociations(t)
	assoc := uuid.MustParse(a)
	idm := identity.New(pool)
	gov := governance.New(pool, idm.HasStorageConnection, consentActorAccess)
	if hosted {
		idm.EnableHosted()
		gov.EnableHosted()
	}
	idm.EnableSignIn(identity.SignInConfig{Provider: consentProvider{}})
	gc := &identity.GoogleConfig{KeyID: "k1", Key: make([]byte, 32), OAuth: &oauth2.Config{
		ClientID: "client-1", ClientSecret: "secret-1", RedirectURL: "http://localhost:5180/storage/callback",
		Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.example.test/o/oauth2/auth", TokenURL: g.srv.URL + "/token", AuthStyle: oauth2.AuthStyleInParams},
	}}
	apiURL, uploadURL := g.srv.URL+"/drive/v3", g.srv.URL+"/upload/drive/v3"
	if wired, err := wireGoogle(idm, gov, gc, apiURL, "", true); err != nil || !wired {
		t.Fatalf("wireGoogle: %v %v", wired, err)
	}
	gov.WithFiles(driveFiles(idm, apiURL, uploadURL))
	inA := func(fn func(ctx context.Context, tx db.DBTX) error) {
		t.Helper()
		err := db.InAssociation(context.Background(), pool, assoc, "seed@example.test", func(ctx context.Context) error {
			tx, err := db.From(ctx)
			if err != nil {
				return err
			}
			return fn(ctx, tx)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	var head uuid.UUID
	inA(func(ctx context.Context, tx db.DBTX) error {
		governancetest.Member(t, tx, assoc, consentMemberEmail, "head")
		return tx.QueryRow(ctx, `SELECT board_member_id FROM board_member_revisions WHERE association_id = $1`, assoc).Scan(&head)
	})
	r := httpapi.NewRouter()
	if err := serveContexts(r, pool, idm, gov, finance.Config{}); err != nil {
		t.Fatal(err)
	}
	cookie := consentSignIn(t, r)
	do := func(want int, method, path, contentType string, body io.Reader) []byte {
		t.Helper()
		req := httptest.NewRequest(method, path, body)
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		req.AddCookie(cookie)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s = %d %s, want %d", method, path, w.Code, w.Body, want)
		}
		return w.Body.Bytes()
	}
	send := func(want int, method, path string, body any) []byte {
		t.Helper()
		raw, _ := json.Marshal(body)
		return do(want, method, path, "application/json", bytes.NewReader(raw))
	}
	base := "/identity/associations/" + a + "/storage-connection"
	gbase := "/governance/associations/" + a
	connect := func(account string) []byte {
		t.Helper()
		req := httptest.NewRequest("GET", base+"/authorization", nil)
		req.AddCookie(cookie)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		loc, err := url.Parse(w.Header().Get("Location"))
		if err != nil || w.Code != http.StatusFound {
			t.Fatalf("authorization = %d %s", w.Code, w.Body)
		}
		return send(http.StatusCreated, "POST", base, map[string]string{"code": account, "state": loc.Query().Get("state")})
	}
	upload := func(path, name string, data []byte) {
		t.Helper()
		body, ct := consentMultipart(t, name, data)
		do(http.StatusCreated, "POST", gbase+path, ct, body)
	}

	connect("a")
	var created struct{ ID string }
	if err := json.Unmarshal(send(http.StatusCreated, "POST", gbase+"/cases", map[string]string{"title": "Покрівля"}), &created); err != nil {
		t.Fatal(err)
	}
	upload("/cases/"+created.ID+"/documents", "dohovir.pdf", []byte("%PDF-1.7 case document"))
	upload("/documents", "ustav.pdf", []byte("%PDF-1.7 library document"))

	// A signed protocol, a void PDF copy and a preview, their bytes in the protocol's folder.
	var signed governancetest.Signed
	inA(func(_ context.Context, tx db.DBTX) error {
		signed = governancetest.SeedSigned(t, tx, assoc, governancetest.SignedSpec{
			Number: 1, MeetingDate: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), Subject: "Покрівля", LockedBy: head,
		})
		return nil
	})
	source, err := driveFiles(idm, apiURL, uploadURL)(context.Background(), assoc)
	if err != nil {
		t.Fatal(err)
	}
	var protocol uuid.UUID
	inA(func(ctx context.Context, tx db.DBTX) error {
		return tx.QueryRow(ctx, `SELECT protocol_id FROM print_copies WHERE file_id = $1`, signed.PrintFileID).Scan(&protocol)
	})
	folder := []governance.Folder{{Key: "protocols", Name: "Протоколи"}, {Key: protocol.String(), Name: "Протокол від 15.01.2026"}}
	store := func(name string, data []byte) (id, revision, sum string) {
		t.Helper()
		got, err := source.Upload(context.Background(), folder, name, "application/pdf", bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		return got.ID, got.Revision, got.SHA256
	}
	keep := func(file uuid.UUID, name string) {
		t.Helper()
		data := []byte("%PDF-1.7 " + name)
		id, revision, sum := store(name, data)
		inA(func(ctx context.Context, tx db.DBTX) error {
			_, err := tx.Exec(ctx, `UPDATE files SET drive_file_id = $2, drive_revision_id = $3, sha256 = decode($4, 'hex'),
				size_bytes = $5, original_name = $6 WHERE id = $1`, file, id, revision, sum, len(data), name)
			return err
		})
	}
	keep(signed.PrintFileID, "Протокол № 1 від 15.01.2026.pdf")
	keep(signed.ScanFileID, "Підписана копія.pdf")
	keep(signed.DocumentFileID, "rahunok.pdf")
	for i, name := range []string{"Протокол № 2 від 15.01.2026.pdf", "Проєкт протоколу від 15.01.2026.pdf"} {
		file := uuid.Must(uuid.NewV7())
		inA(func(ctx context.Context, tx db.DBTX) error {
			voided := "now()"
			if strings.HasPrefix(name, "Проєкт") {
				voided = "NULL"
			}
			if _, err := tx.Exec(ctx, `INSERT INTO files (id, association_id, drive_file_id, drive_revision_id, sha256, size_bytes,
				media_type, original_name) VALUES ($1, $2, $3, 'r', '\x00', 1, 'application/pdf', 'x.pdf')`, file, assoc, file.String()); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO print_copies (id, association_id, protocol_id, protocol_revision, file_id,
				requested_by_member_id, voided_at) VALUES ($1, $2, $3, $6, $4, $5, `+voided+`)`,
				uuid.Must(uuid.NewV7()), assoc, protocol, file, head, i+2)
			return err
		})
		keep(file, name)
	}

	type fileRow struct {
		id    uuid.UUID
		drive string
	}
	rows := func() (out []fileRow) {
		t.Helper()
		inA(func(ctx context.Context, tx db.DBTX) error {
			found, err := tx.Query(ctx, `SELECT id, drive_file_id FROM files ORDER BY id`)
			if err != nil {
				return err
			}
			defer found.Close()
			for found.Next() {
				var f fileRow
				if err := found.Scan(&f.id, &f.drive); err != nil {
					return err
				}
				out = append(out, f)
			}
			return found.Err()
		})
		return out
	}
	download := func(id uuid.UUID) []byte {
		t.Helper()
		return do(http.StatusOK, "GET", gbase+"/files/"+id.String(), "", nil)
	}
	before := rows()
	if len(before) != 7 {
		t.Fatalf("files = %d, want 7", len(before))
	}
	places, contents := map[uuid.UUID]string{}, map[uuid.UUID][]byte{}
	for _, f := range before {
		places[f.id], contents[f.id] = g.place("a", f.drive), download(f.id)
	}

	connect("b")
	g.mu.Lock()
	g.loseUpload = 3
	g.mu.Unlock()
	run := func() (stop func()) {
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() {
			defer close(done)
			idm.RunStorageMoves(ctx, storageCopier(idm, gov, apiURL, uploadURL))
		}()
		return func() { cancel(); <-done }
	}
	stop := run()
	send(http.StatusOK, "POST", base+"/move", map[string]string{"google_account_email": "osbb-b@example.test"})
	select {
	case <-g.lost:
	case <-time.After(20 * time.Second):
		t.Fatal("the third upload never came")
	}
	stop() // the API stops in the middle
	if got := g.uploaded("b"); len(got) != 3 {
		t.Fatalf("before the restart: %d files in the new account", len(got))
	}
	t.Cleanup(run())

	var status struct {
		Email     string  `json:"google_account_email"`
		MovedFrom *string `json:"moved_from_account_email"`
		Move      any     `json:"move"`
	}
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if err := json.Unmarshal(do(http.StatusOK, "GET", base, "", nil), &status); err != nil {
			t.Fatal(err)
		}
		if status.Move == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("not switched: %+v", status)
		}
	}
	if status.Email != "osbb-b@example.test" || status.MovedFrom == nil || *status.MovedFrom != "osbb-a@example.test" {
		t.Errorf("after the move: %+v", status)
	}
	if got := len(g.uploaded("b")); got != len(before) {
		t.Errorf("files in the new account = %d, want %d without duplicates", got, len(before))
	}
	if got := len(g.uploaded("a")); got != len(before) {
		t.Errorf("files left in the old account = %d, want all %d", got, len(before))
	}
	for _, f := range rows() {
		if got := g.place("b", f.drive); got != places[f.id] {
			t.Errorf("place = %q, want %q", got, places[f.id])
		}
		if !bytes.Equal(download(f.id), contents[f.id]) {
			t.Errorf("%s: other bytes after the move", places[f.id])
		}
	}
	upload("/documents", "new.pdf", []byte("%PDF-1.7 after the move"))
	if a, b := len(g.uploaded("a")), len(g.uploaded("b")); a != len(before) || b != len(before)+1 {
		t.Errorf("an upload after the move: %d in the old account, %d in the new", a, b)
	}
}
