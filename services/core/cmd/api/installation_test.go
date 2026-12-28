package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/finance"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/config"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
)

// Repo ADR 0007: one association per installation, served as cmd/api wires it, with the development sign-in.

const adminEmail = "admin@example.test"

var openArgs = []string{"-name", "ОСББ Тест", "-edrpou", "12345678", "-address", "Test street 1"}

type installation struct {
	t    *testing.T
	pool *pgxpool.Pool
	srv  *httptest.Server
	id   string
	idm  *identity.Module
	gov  *governance.Module
}

// newInstallation serves a fresh database; when not hosted, its association is opened without a голова.
func newInstallation(t *testing.T, hosted bool) *installation {
	t.Helper()
	e := emptyInstallation(t, hosted)
	if !hosted {
		e.openByCommand()
	}
	return e
}

func (e *installation) openByCommand(extra ...string) {
	e.t.Helper()
	var out bytes.Buffer
	if err := openAssociation(e.t.Context(), e.pool, adminEmail, false, append(append([]string{}, openArgs...), extra...), &out); err != nil {
		e.t.Fatal(err)
	}
	e.id = strings.TrimSpace(strings.TrimPrefix(out.String(), "opened association "))
}

// emptyInstallation serves a fresh database with no association.
func emptyInstallation(t *testing.T, hosted bool) *installation {
	t.Helper()
	pool := testdb.NewApp(t)
	e := &installation{t: t, pool: pool}
	idm := identity.New(pool)
	gov := governance.New(pool, func(context.Context, uuid.UUID) (bool, error) { return true, nil }, consentActorAccess).
		WithFiles(governance.NewDevFiles())
	if hosted {
		idm.EnableHosted()
		gov.EnableHosted()
	}
	p, err := identity.DevSignInProvider(adminEmail, "")
	if err != nil {
		t.Fatal(err)
	}
	cfg := identity.SignInConfig{Provider: p, OperatorEmail: adminEmail}
	if !hosted {
		cfg.Admit = idm.AdmitRoster(adminEmail)
	}
	idm.EnableSignIn(cfg)
	idm.EnableMemberships(membershipsConfig(gov))
	r := httpapi.NewRouter()
	if err := serveContexts(r, pool, idm, gov, finance.Config{}); err != nil {
		t.Fatal(err)
	}
	e.idm, e.gov = idm, gov
	e.srv = httptest.NewServer(r)
	t.Cleanup(e.srv.Close)
	return e
}

var noRedirect = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (e *installation) do(method, path string, cookie *http.Cookie, body any) (*http.Response, []byte) {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			e.t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, e.srv.URL+path, reader)
	if err != nil {
		e.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	resp, err := noRedirect.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		e.t.Fatal(err)
	}
	return resp, b
}

// signIn runs the development sign-in for email; empty leaves `as` out. The cookie is nil for a refused person.
func (e *installation) signIn(email string) (*http.Cookie, string) {
	e.t.Helper()
	path := "/identity/sign-in"
	if email != "" {
		path += "?as=" + url.QueryEscape(email)
	}
	start, _ := e.do("GET", path, nil, nil)
	callback := start.Header.Get("Location")
	req, err := http.NewRequest("GET", e.srv.URL+callback, nil)
	if err != nil {
		e.t.Fatal(err)
	}
	for _, c := range start.Cookies() {
		req.AddCookie(c)
	}
	resp, err := noRedirect.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		e.t.Fatalf("callback = %d, want 302", resp.StatusCode)
	}
	for _, c := range resp.Cookies() {
		if c.Name == "spilno_session" {
			return c, resp.Header.Get("Location")
		}
	}
	return nil, resp.Header.Get("Location")
}

// call is do that fails the test on another status and decodes the body into out.
func (e *installation) call(want int, method, path string, cookie *http.Cookie, body, out any) {
	e.t.Helper()
	resp, b := e.do(method, path, cookie, body)
	if resp.StatusCode != want {
		e.t.Fatalf("%s %s = %d (%s), want %d", method, path, resp.StatusCode, b, want)
	}
	if out != nil {
		if err := json.Unmarshal(b, out); err != nil {
			e.t.Fatal(err)
		}
	}
}

func problemCode(b []byte) string {
	var p struct{ Code string }
	_ = json.Unmarshal(b, &p)
	return p.Code
}

type entry struct {
	ID       string `json:"id"`
	Position string `json:"position"`
}

type memberships struct {
	Items []struct {
		AssociationID string  `json:"association_id"`
		Name          string  `json:"association_name"`
		BoardMemberID *string `json:"board_member_id"`
		Position      *string `json:"position"`
	} `json:"items"`
}

func (e *installation) members() string {
	return "/governance/associations/" + e.id + "/board-members"
}

// person is a roster input; position "" leaves it out, end "" leaves the term open.
func person(email, position, end string) map[string]any {
	p := map[string]any{"full_name": "Test User", "sign_in_email": email, "term_start": "2020-01-01"}
	if position != "" {
		p["position"] = position
	}
	if end != "" {
		p["term_end"] = end
	}
	return p
}

// add puts a person on the roster as cookie and returns their entry id.
func (e *installation) add(cookie *http.Cookie, email, position, end string) string {
	e.t.Helper()
	var out entry
	e.call(201, "POST", e.members(), cookie, person(email, position, end), &out)
	return out.ID
}

func (e *installation) stored() (n int) {
	e.t.Helper()
	if err := e.pool.QueryRow(e.t.Context(), "SELECT (SELECT count(*) FROM accounts) + (SELECT count(*) FROM sessions)").Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

func (e *installation) refused(email string) {
	e.t.Helper()
	before := e.stored()
	if c, to := e.signIn(email); c != nil || to != "/no-access" {
		e.t.Errorf("sign-in of a person not admitted: session %v, redirect %q; want none and /no-access", c != nil, to)
	}
	if after := e.stored(); after != before {
		e.t.Errorf("accounts and sessions = %d, want %d", after, before)
	}
}

func TestInstallationAdminOffTheBoard(t *testing.T) {
	e := newInstallation(t, false)
	admin, _ := e.signIn("")
	var session struct {
		Hosted     bool `json:"hosted"`
		IsOperator bool `json:"is_operator"`
	}
	e.call(200, "GET", "/identity/session", admin, nil, &session)
	if session.Hosted || !session.IsOperator {
		t.Errorf("session = %+v, want the admin of a single installation", session)
	}
	var ms memberships
	e.call(200, "GET", "/identity/memberships", admin, nil, &ms)
	if len(ms.Items) != 1 || ms.Items[0].AssociationID != e.id || ms.Items[0].BoardMemberID != nil || ms.Items[0].Position != nil {
		t.Fatalf("memberships = %+v, want the installation's association with null board_member_id and position", ms)
	}
	var head entry
	e.call(201, "POST", e.members(), admin, person("head@example.test", "head", ""), &head)
	if head.Position != "head" {
		t.Errorf("position = %q, want head", head.Position)
	}
	var author *string
	if err := e.pool.QueryRow(t.Context(), "SELECT set_config('app.association_id', $1, false)", e.id).Scan(new(string)); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(t.Context(), "SELECT created_by_member_id::text FROM board_member_revisions WHERE board_member_id = $1", head.ID).Scan(&author); err != nil || author != nil {
		t.Errorf("author = %v, %v; want none", author, err)
	}
}

func TestInstallationSignInAdmitsTheAdminAndTheRoster(t *testing.T) {
	e := newInstallation(t, false)
	admin, _ := e.signIn("ADMIN@example.test")
	if admin == nil {
		t.Fatal("the admin was refused")
	}
	id := e.add(admin, "member@example.test", "", "")
	e.add(admin, "ended@example.test", "member", "2020-12-31")
	if c, _ := e.signIn("Member@example.test"); c == nil {
		t.Error("a person on the roster was refused")
	}
	e.refused("ended@example.test")
	e.refused("stranger@example.test")
	// The address moves to another one: the old revision still carries it and must not count.
	e.call(200, "PUT", e.members()+"/"+id, admin, person("new@example.test", "", ""), nil)
	e.refused("member@example.test")
}

func TestInstallationPositionsAndAccess(t *testing.T) {
	e := newInstallation(t, false)
	admin, _ := e.signIn("")
	headID := e.add(admin, "head@example.test", "head", "")
	auditorID := e.add(admin, "auditor@example.test", "auditor", "")
	head, _ := e.signIn("head@example.test")
	auditor, _ := e.signIn("auditor@example.test")

	// An absent position keeps the present one; a present one changes it.
	var got entry
	e.call(200, "PUT", e.members()+"/"+auditorID, head, person("auditor@example.test", "", ""), &got)
	if got.Position != "auditor" {
		t.Errorf("position = %q, want auditor kept", got.Position)
	}
	if added := e.add(head, "plain@example.test", "", ""); added == "" {
		t.Error("no entry")
	}
	var ms memberships
	e.call(200, "GET", "/identity/memberships", auditor, nil, &ms)
	if len(ms.Items) != 1 || ms.Items[0].Position == nil || *ms.Items[0].Position != "auditor" {
		t.Errorf("memberships of the auditor = %+v", ms)
	}

	// The board on the roster: head, plain; the auditor is left out of the protocol and cannot chair or be named.
	assoc := "/governance/associations/" + e.id
	e.call(200, "PUT", assoc+"/settings", head, map[string]any{"meeting_form": "очна", "signers": "голова", "register_start_number": 1}, nil)
	day := time.Now().UTC().Format(time.DateOnly)
	e.call(422, "POST", assoc+"/protocols", head, map[string]any{"meeting_date": day, "chair_board_member_id": auditorID}, nil)
	type protocol struct {
		ID            string  `json:"id"`
		Revision      int     `json:"revision"`
		RosterInForce []entry `json:"roster_in_force"`
		AgendaItems   []struct {
			ID string `json:"id"`
		} `json:"agenda_items"`
	}
	var p protocol
	e.call(201, "POST", assoc+"/protocols", head, map[string]any{"meeting_date": day, "chair_board_member_id": headID}, &p)
	if len(p.RosterInForce) != 2 {
		t.Errorf("roster in force = %+v, want the two board members", p.RosterInForce)
	}
	for _, m := range p.RosterInForce {
		if m.ID == auditorID {
			t.Error("the auditor is on the roster in force")
		}
	}
	slots := assoc + "/protocols/" + p.ID + "/agenda-items/" + p.AgendaItems[0].ID + "/slots"
	slot := func(person string) map[string]any {
		return map[string]any{"protocol_revision": p.Revision, "kind": "person", "value": map[string]any{"person_member_id": person}}
	}
	resp, b := e.do("POST", slots, head, slot(auditorID))
	if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(string(b), "/value/person_member_id") {
		t.Errorf("the auditor as the person of a decision = %d %s, want 422 on /value/person_member_id", resp.StatusCode, b)
	}
	e.call(201, "POST", slots, head, slot(headID), nil)

	// The admin's own roster entry, edited and ended by the board, takes nothing from the admin.
	own := e.add(head, adminEmail, "member", "")
	e.call(200, "PUT", e.members()+"/"+own, head, person(adminEmail, "head", "2020-12-31"), nil)
	e.call(200, "GET", e.members(), admin, nil, nil)
	e.add(admin, "after@example.test", "", "")
	if c, _ := e.signIn(""); c == nil {
		t.Error("the admin was refused after the board ended their entry")
	}
}

// An entry's latest position applies to its whole term, so a change never crosses between the board and the ревізор.
func TestInstallationChangeOfPosition(t *testing.T) {
	e := newInstallation(t, false)
	admin, _ := e.signIn("")
	id := e.add(admin, "p@example.test", "member", "")
	auditorID := e.add(admin, "auditor@example.test", "auditor", "")
	for _, position := range []string{"head", "member"} {
		var got entry
		e.call(200, "PUT", e.members()+"/"+id, admin, person("p@example.test", position, ""), &got)
		if got.Position != position {
			t.Errorf("position = %q, want %q", got.Position, position)
		}
	}
	for _, c := range []struct{ id, email, position string }{
		{id, "p@example.test", "auditor"},
		{auditorID, "auditor@example.test", "member"},
		{auditorID, "auditor@example.test", "head"},
	} {
		resp, b := e.do("PUT", e.members()+"/"+c.id, admin, person(c.email, c.position, ""))
		if resp.StatusCode != http.StatusUnprocessableEntity || problemCode(b) != "governance.roster_entry_invalid" || !strings.Contains(string(b), `"/position"`) {
			t.Errorf("to %s = %d %s, want 422 governance.roster_entry_invalid on /position", c.position, resp.StatusCode, b)
		}
	}
	// The other broken fields come back in the same answer.
	bad := person("p@example.test", "auditor", "2019-12-31")
	if _, b := e.do("PUT", e.members()+"/"+id, admin, bad); !strings.Contains(string(b), `"/position"`) || !strings.Contains(string(b), `"/term_end"`) {
		t.Errorf("two broken fields = %s, want /position and /term_end", b)
	}
}

func TestAdmission(t *testing.T) {
	e := newInstallation(t, false)
	admin, _ := e.signIn("")
	e.add(admin, "member@example.test", "", "")
	idm := identity.New(e.pool)
	idm.EnableMemberships(membershipsConfig(governance.New(e.pool, nil, nil)))
	for _, c := range []struct {
		hosted bool
		email  string
		want   bool
	}{
		{false, adminEmail, true},
		{false, "member@example.test", true},
		{false, "stranger@example.test", false},
		{true, adminEmail, true},
		{true, "member@example.test", false},
		{true, "stranger@example.test", false},
	} {
		got, err := admission(config.Config{Hosted: c.hosted, OperatorEmail: adminEmail}, idm)(t.Context(), c.email)
		if err != nil || got != c.want {
			t.Errorf("hosted %v, %s: admitted %v, %v; want %v", c.hosted, c.email, got, err, c.want)
		}
	}
}

// The API itself, not only `api check`, refuses a database with several associations unless it is hosted.
func TestRunRefusesSeveralAssociations(t *testing.T) {
	app, owner, _, _ := testdb.NewTwoAssociationsWithOwner(t)
	for name, value := range map[string]string{
		"DATABASE_URL":                app.Config().ConnString(),
		"MIGRATIONS_DATABASE_URL":     owner.Config().ConnString(),
		"HTTP_ADDR":                   "127.0.0.1:0", // any free port, should it ever get as far as listening
		"SPILNO_HOSTED":               "",
		"SPILNO_DEV_SIGN_IN":          "",
		"SPILNO_GOOGLE_SIGN_IN":       "",
		"SPILNO_OPERATOR_PASSWORD":    "",
		"OTEL_EXPORTER_OTLP_ENDPOINT": "",
	} {
		t.Setenv(name, value)
	}
	logger := slog.Default()
	t.Cleanup(func() { slog.SetDefault(logger) })
	done := make(chan error, 1)
	go func() { done <- run() }()
	select {
	case err := <-done:
		if !errors.Is(err, identity.ErrManyAssociations) || !strings.Contains(err.Error(), "SPILNO_HOSTED") {
			t.Errorf("run() = %v, want a refusal naming SPILNO_HOSTED", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("run() is serving a database with two associations")
	}
}

// Every association-scoped operation of the contract: a ревізор passes the reads and gets identity.board_only on
// the rest; the admin off the board the same, but for eleven.
func TestInstallationRefusesEveryWriteOfAnAuditorAndTheAdmin(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	e := newInstallation(t, false)
	admin, _ := e.signIn("")
	e.add(admin, "auditor@example.test", "auditor", "")
	auditor, _ := e.signIn("auditor@example.test")
	adminMay := map[string]bool{
		"createBoardMember": true, "updateBoardMember": true, "startStorageConnection": true, "completeStorageConnection": true,
		"saveAssociationSettings": true, "updateAssociation": true,
		"updateAssociationRequisites": true, "updateAssociationFund": true,
		"startStorageMove": true, "cancelStorageMove": true, "completeStorageMove": true,
	}
	param := regexp.MustCompile(`\{[^}]+\}`)
	seen, allowed := 0, 0
	for path, item := range doc.Paths.Map() {
		if !strings.Contains(path, "{association_id}") || strings.HasPrefix(path, "/identity/operator/") {
			continue
		}
		url := param.ReplaceAllStringFunc(strings.Replace(path, "{association_id}", e.id, 1), func(string) string { return uuid.NewString() })
		for method, op := range item.Operations() {
			seen++
			// previewSample is a POST that writes nothing: a reader runs it (AC-132).
			read := method == http.MethodGet && op.OperationID != "startStorageConnection" || op.OperationID == "previewSample"
			for who, c := range map[string]*http.Cookie{"auditor": auditor, "admin": admin} {
				may := read || who == "admin" && adminMay[op.OperationID]
				if who == "admin" && adminMay[op.OperationID] {
					allowed++
				}
				_, b := e.do(method, url, c, nil)
				code := problemCode(b)
				if may && (code == "identity.board_only" || code == "identity.not_current_member") {
					t.Errorf("%s %s: refused with %s, want it served", who, op.OperationID, code)
				}
				if !may && code != "identity.board_only" {
					t.Errorf("%s %s: code %q, want identity.board_only", who, op.OperationID, code)
				}
			}
		}
	}
	if seen < 30 || allowed != len(adminMay) {
		t.Fatalf("walked %d operations and %d of the admin's writes; the walk is broken", seen, allowed)
	}
}

func TestInstallationHasNoApplicationsAndNoBackOffice(t *testing.T) {
	e := newInstallation(t, false)
	admin, _ := e.signIn("")
	for _, path := range []string{
		"/identity/applications", "/identity/applications/" + uuid.NewString(),
		"/identity/operator/applications", "/identity/operator/associations",
	} {
		for _, c := range []*http.Cookie{nil, admin} {
			resp, b := e.do("GET", path, c, nil)
			if resp.StatusCode != http.StatusNotFound || problemCode(b) != "identity.hosted_only" {
				t.Errorf("GET %s = %d %s, want 404 identity.hosted_only", path, resp.StatusCode, b)
			}
		}
	}
}

func TestHostedInstallationKeepsTheOldRules(t *testing.T) {
	e := newInstallation(t, true)
	stranger, _ := e.signIn("stranger@example.test")
	if stranger == nil {
		t.Fatal("the development sign-in of a hosted installation admits everybody")
	}
	e.call(200, "GET", "/identity/applications", stranger, nil, nil)
	admin, _ := e.signIn("")
	var ms memberships
	e.call(200, "GET", "/identity/memberships", admin, nil, &ms)
	if len(ms.Items) != 0 {
		t.Errorf("memberships = %+v, want none", ms)
	}
	// A position in the roster input is refused: it comes from an approval.
	var out bytes.Buffer
	args := append(append([]string{}, openArgs...), "-head", "Test User", "-term-start", "2020-01-01")
	if err := openAssociation(t.Context(), e.pool, adminEmail, true, args, &out); err != nil {
		t.Fatal(err)
	}
	e.id = strings.TrimSpace(strings.TrimPrefix(out.String(), "opened association "))
	resp, b := e.do("POST", e.members(), admin, person("m@example.test", "auditor", ""))
	if resp.StatusCode != http.StatusUnprocessableEntity || problemCode(b) != "governance.roster_entry_invalid" || !strings.Contains(string(b), `"/position"`) {
		t.Errorf("position in hosted = %d %s, want 422 governance.roster_entry_invalid on /position", resp.StatusCode, b)
	}
	e.add(admin, "m@example.test", "", "")
}

func TestOpenAssociationOfAnInstallation(t *testing.T) {
	pool := testdb.NewApp(t)
	for name, c := range map[string]struct {
		hosted bool
		extra  []string
	}{
		"a term without -head":   {false, []string{"-term-start", "2026-01-01"}},
		"hosted without -head":   {true, nil},
		"-head without its term": {false, []string{"-head", "Test User"}},
	} {
		if err := openAssociation(t.Context(), pool, adminEmail, c.hosted, append(append([]string{}, openArgs...), c.extra...), io.Discard); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, found, err := identity.SoleAssociation(t.Context(), pool); err != nil || found {
		t.Fatalf("a fresh database: found %v, %v; want no association", found, err)
	}
	if err := openAssociation(t.Context(), pool, adminEmail, false, openArgs, io.Discard); err != nil {
		t.Fatal(err)
	}
	other := []string{"-name", "Other", "-edrpou", "87654321", "-address", "Test street 2"}
	if err := openAssociation(t.Context(), pool, adminEmail, false, other, io.Discard); err == nil {
		t.Error("a second association: no error")
	}
}

func TestCheck(t *testing.T) {
	pool := testdb.NewApp(t)
	t.Setenv("SPILNO_HOSTED", "")
	t.Setenv("DATABASE_URL", pool.Config().ConnString())
	if err := runCheck(t.Context()); err != nil {
		t.Fatalf("a fresh database: %v", err)
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO associations (id, name, state) VALUES (gen_random_uuid(), 'Secret name A', 'connected'), (gen_random_uuid(), 'Secret name B', 'connected')`); err != nil {
		t.Fatal(err)
	}
	err := runCheck(t.Context())
	if !errors.Is(err, identity.ErrManyAssociations) || !strings.Contains(err.Error(), "SPILNO_HOSTED=true") || strings.Contains(err.Error(), "Secret") {
		t.Errorf("two associations: %v", err)
	}
	if err := openAssociation(t.Context(), pool, adminEmail, false, openArgs, io.Discard); !errors.Is(err, identity.ErrManyAssociations) {
		t.Errorf("open-association over two: %v", err)
	}
	t.Setenv("SPILNO_HOSTED", "true")
	if err := runCheck(t.Context()); err != nil {
		t.Errorf("hosted: %v", err)
	}
	t.Setenv("SPILNO_HOSTED", "")
	// Nothing of the connection string reaches the output, whatever fails.
	for _, dsn := range []string{
		"postgres://secretuser:secretpass@127.0.0.1:1/secretdb?connect_timeout=2",
		"postgres://secretuser:secretpass@secrethost.invalid/secretdb",
		"postgres://secretuser:secretpass@127.0.0.1:notaport/secretdb",
		strings.Replace(pool.Config().ConnString(), "spilno_app_login:spilno_app_login@", "secretuser:secretpass@", 1),
	} {
		t.Setenv("DATABASE_URL", dsn)
		if err := runCheck(t.Context()); err == nil || strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "127.0.0.1") {
			t.Errorf("unreachable database: %v", err)
		}
	}
}

// The deploy runs `api check` against a database that has not been migrated yet.
func TestCheckOfADatabaseWithoutTables(t *testing.T) {
	pool := testdb.New(t)
	if _, err := pool.Exec(t.Context(), `DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
		t.Fatal(err)
	}
	if _, found, err := identity.SoleAssociation(t.Context(), pool); err != nil || found {
		t.Errorf("found %v, %v; want zero associations", found, err)
	}
}

// Repo ADR 0008: the admin opens and corrects the installation's association in the browser.

type associationData struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Edrpou  string `json:"edrpou"`
	Address string `json:"address"`
}

func association(name, edrpou, address string) map[string]any {
	return map[string]any{"association_name": name, "edrpou": edrpou, "association_address": address}
}

// refusedAs fails unless the request answers status with code, naming every pointer.
func (e *installation) refusedAs(status int, code, method, path string, cookie *http.Cookie, body any, pointers ...string) {
	e.t.Helper()
	resp, b := e.do(method, path, cookie, body)
	if resp.StatusCode != status || problemCode(b) != code {
		e.t.Errorf("%s %s = %d %s, want %d %s", method, path, resp.StatusCode, b, status, code)
	}
	for _, p := range pointers {
		if !strings.Contains(string(b), `"`+p+`"`) {
			e.t.Errorf("%s %s = %s, want %s named", method, path, b, p)
		}
	}
}

// rows is every association row, so that a refusal or an edit can be shown to have touched nothing else.
func (e *installation) rows(except string) (out string) {
	e.t.Helper()
	if err := e.pool.QueryRow(e.t.Context(), `SELECT coalesce(string_agg(concat_ws('|', id, name, edrpou, address, state), ';' ORDER BY id), '')
		FROM associations WHERE id::text <> $1`, except).Scan(&out); err != nil {
		e.t.Fatal(err)
	}
	return out
}

func TestInstallationAdminOpensTheAssociation(t *testing.T) {
	e := emptyInstallation(t, false)
	const path = "/identity/associations"
	admin, _ := e.signIn("")
	good := association("  ОСББ Тест ", " 12345678 ", " Test street 1 ")
	before := e.rows("")

	e.refusedAs(401, "identity.session_required", "POST", path, nil, good)
	e.refusedAs(422, "identity.application_invalid", "POST", path, admin, association("   ", "1", " "),
		"/association_name", "/edrpou", "/association_address")
	if after := e.rows(""); after != before {
		t.Fatalf("associations after refusals = %s, want %s", after, before)
	}

	var got associationData
	e.call(201, "POST", path, admin, good, &got)
	if got.Name != "ОСББ Тест" || got.Edrpou != "12345678" || got.Address != "Test street 1" {
		t.Errorf("opened = %+v, want the trimmed values", got)
	}
	e.id = got.ID
	var ms memberships
	e.call(200, "GET", "/identity/memberships", admin, nil, &ms)
	if len(ms.Items) != 1 || ms.Items[0].AssociationID != e.id || ms.Items[0].BoardMemberID != nil {
		t.Errorf("memberships = %+v, want the opened association without a roster entry", ms)
	}
	var roster struct{ Items []entry }
	e.call(200, "GET", e.members(), admin, nil, &roster)
	if len(roster.Items) != 0 {
		t.Errorf("roster = %+v, want nobody seated", roster.Items)
	}

	before = e.rows("")
	e.refusedAs(409, "identity.association_already_connected", "POST", path, admin, association("Other", "87654321", "Test street 2"))
	// A member of the roster, then the same session once their entry has ended.
	id := e.add(admin, "member@example.test", "", "")
	member, _ := e.signIn("member@example.test")
	e.refusedAs(403, "identity.not_operator", "POST", path, member, association("Other", "87654321", "Test street 2"))
	e.call(200, "PUT", e.members()+"/"+id, admin, person("member@example.test", "", "2020-12-31"), nil)
	e.refusedAs(403, "identity.not_operator", "POST", path, member, association("Other", "87654321", "Test street 2"))
	if after := e.rows(""); after != before {
		t.Errorf("associations = %s, want unchanged %s", after, before)
	}
}

// The seeded row of migration 00004 with board members is an association; RLS hides them from the locked re-check.
func TestOpeningRefusedOverASeededRosterRow(t *testing.T) {
	e := emptyInstallation(t, false)
	const seeded = "00000000-0000-7000-8000-000000000001"
	err := db.InAssociation(t.Context(), e.pool, uuid.MustParse(seeded), "", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "INSERT INTO board_members (id, association_id) VALUES (gen_random_uuid(), $1)", seeded)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	admin, _ := e.signIn("")
	e.refusedAs(409, "identity.association_already_connected", "POST", "/identity/associations", admin, association("A", "12345678", "B"))
}

// A database that once served many: the browser answers as for one association, the command says what to set.
func TestOpeningRefusedOverSeveralAssociations(t *testing.T) {
	e := emptyInstallation(t, false)
	admin, _ := e.signIn("")
	if _, err := e.pool.Exec(t.Context(), `INSERT INTO associations (id, name, state) VALUES (gen_random_uuid(), 'A', 'connected'), (gen_random_uuid(), 'B', 'connected')`); err != nil {
		t.Fatal(err)
	}
	before := e.rows("")
	e.refusedAs(409, "identity.association_already_connected", "POST", "/identity/associations", admin, association("C", "12345678", "D"))
	if err := openAssociation(t.Context(), e.pool, adminEmail, false, openArgs, io.Discard); !errors.Is(err, identity.ErrManyAssociations) {
		t.Errorf("the command = %v, want ErrManyAssociations", err)
	}
	if after := e.rows(""); after != before {
		t.Errorf("associations = %s, want %s", after, before)
	}
}

func TestHostedInstallationHasNoOpeningAndNoEditing(t *testing.T) {
	e := emptyInstallation(t, true)
	admin, _ := e.signIn("")
	for _, c := range []*http.Cookie{nil, admin} {
		body := association("A", "12345678", "B")
		e.refusedAs(404, "identity.self_hosted_only", "POST", "/identity/associations", c, body)
		e.refusedAs(404, "identity.self_hosted_only", "PUT", "/identity/associations/"+uuid.NewString(), c, body)
		for _, path := range []string{"/identity/associations/" + uuid.NewString() + "/requisites", "/finance/associations/" + uuid.NewString() + "/fund"} {
			e.refusedAs(404, "identity.self_hosted_only", "GET", path, c, nil)
			e.refusedAs(404, "identity.self_hosted_only", "PUT", path, c, map[string]any{})
		}
	}
}

// The browser and the command opening at once: one association. A SHARE lock on the table lets every opening pass
// its first check and holds them there, so nothing but the lock of the opening itself keeps them apart.
func TestConcurrentOpeningsMakeOneAssociation(t *testing.T) {
	e := emptyInstallation(t, false)
	admin, _ := e.signIn("")
	holder, err := pgx.Connect(t.Context(), e.pool.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = holder.Close(context.Background()) }()
	tx, err := holder.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(t.Context(), "LOCK TABLE associations IN SHARE MODE"); err != nil {
		t.Fatal(err)
	}

	const each = 2 // the pool has at least four connections, so all of them wait in the database at once
	results := make(chan bool, 2*each)
	for i := range each {
		go func() {
			created := false
			// Sent even when e.do ends the goroutine, so the receive below cannot block.
			defer func() { results <- created }()
			resp, b := e.do("POST", "/identity/associations", admin, association("HTTP", fmt.Sprintf("1000000%d", i), "B"))
			if resp.StatusCode != http.StatusCreated && problemCode(b) != "identity.association_already_connected" {
				t.Errorf("opening over HTTP = %d %s", resp.StatusCode, b)
			}
			created = resp.StatusCode == http.StatusCreated
		}()
		go func() {
			created := false
			defer func() { results <- created }()
			err := openAssociation(context.Background(), e.pool, adminEmail, false,
				[]string{"-name", "CLI", "-edrpou", fmt.Sprintf("2000000%d", i), "-address", "B"}, io.Discard)
			if err != nil && !errors.Is(err, identity.ErrAssociationExists) {
				t.Errorf("opening by the command: %v", err)
			}
			created = err == nil
		}()
	}
	deadline := time.Now().Add(20 * time.Second)
	for waiting := 0; waiting < 2*each; {
		if err := tx.QueryRow(t.Context(), `SELECT count(*) FROM pg_locks WHERE NOT granted
			AND database = (SELECT oid FROM pg_database WHERE datname = current_database())`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d openings wait on a lock, want %d", waiting, 2*each)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	opened := 0
	for range 2 * each {
		if <-results {
			opened++
		}
	}
	var stored int
	if err := e.pool.QueryRow(t.Context(), "SELECT count(*) FROM associations WHERE edrpou IS NOT NULL").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if opened != 1 || stored != 1 {
		t.Errorf("openings that succeeded = %d, associations = %d, want 1 and 1", opened, stored)
	}
}

func TestInstallationAssociationIsCorrected(t *testing.T) {
	e := emptyInstallation(t, false)
	e.openByCommand("-head", "Test User", "-term-start", "2020-01-01")
	admin, _ := e.signIn("")
	e.refusedAs(409, "identity.association_already_connected", "POST", "/identity/associations", admin, association("Other", "87654321", "B"))

	// The голова's entry moves to another address, which leaves the admin off the board.
	var roster struct{ Items []entry }
	e.call(200, "GET", e.members(), admin, nil, &roster)
	e.call(200, "PUT", e.members()+"/"+roster.Items[0].ID, admin, person("head@example.test", "", ""), nil)
	e.add(admin, "auditor@example.test", "auditor", "")
	head, _ := e.signIn("head@example.test")
	auditor, _ := e.signIn("auditor@example.test")
	path := "/identity/associations/" + e.id
	others := e.rows(e.id)

	for who, c := range map[string]*http.Cookie{"head": head, "admin": admin} {
		var got associationData
		e.call(200, "PUT", path, c, association(" Name by "+who, "87654321", "Street by "+who+" "), &got)
		if got != (associationData{ID: e.id, Name: "Name by " + who, Edrpou: "87654321", Address: "Street by " + who}) {
			t.Errorf("%s: saved = %+v", who, got)
		}
		var card associationData
		e.call(200, "GET", path, c, nil, &card)
		var ms memberships
		e.call(200, "GET", "/identity/memberships", c, nil, &ms)
		if card.Name != got.Name || card.Address != got.Address || card.Edrpou != got.Edrpou || ms.Items[0].Name != got.Name {
			t.Errorf("%s: card %+v, memberships %+v; want the new values", who, card, ms)
		}
	}
	mine := e.rows("")
	e.refusedAs(422, "identity.application_invalid", "PUT", path, head, association(" ", "1", ""),
		"/association_name", "/edrpou", "/association_address")
	e.refusedAs(403, "identity.board_only", "PUT", path, auditor, association("A", "87654321", "B"))
	e.refusedAs(401, "identity.session_required", "PUT", path, nil, association("A", "87654321", "B"))
	e.refusedAs(403, "identity.not_current_member", "PUT", "/identity/associations/00000000-0000-7000-8000-000000000001", head, association("A", "87654321", "B"))
	if after := e.rows(""); after != mine {
		t.Errorf("associations after refusals = %s, want %s", after, mine)
	}
	if after := e.rows(e.id); after != others {
		t.Errorf("another row changed: %s, want %s", after, others)
	}

	if _, err := e.pool.Exec(t.Context(), "UPDATE associations SET state = 'disabled' WHERE id = $1", e.id); err != nil {
		t.Fatal(err)
	}
	e.refusedAs(403, "identity.association_disabled", "PUT", path, head, association("A", "87654321", "B"))
	e.refusedAs(403, "identity.association_disabled", "PUT", path, admin, association("A", "87654321", "B"))
	for _, p := range []string{path + "/requisites", "/finance/associations/" + e.id + "/fund"} {
		e.refusedAs(403, "identity.association_disabled", "PUT", p, head, map[string]any{})
		e.refusedAs(403, "identity.association_disabled", "PUT", p, admin, map[string]any{})
	}

	// A second row with the code, as only a database that once served many can hold.
	if _, err := e.pool.Exec(t.Context(), `UPDATE associations SET state = 'connected' WHERE id = $1`, e.id); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(t.Context(), `INSERT INTO associations (id, name, edrpou, state) VALUES (gen_random_uuid(), 'Other', '55555555', 'connected')`); err != nil {
		t.Fatal(err)
	}
	e.refusedAs(409, "identity.association_already_connected", "PUT", path, head, association("A", "55555555", "B"))
}

func TestInstallationAdminOffTheBoardSavesTheSettings(t *testing.T) {
	e := newInstallation(t, false)
	admin, _ := e.signIn("")
	assoc := "/governance/associations/" + e.id
	settings := map[string]any{"meeting_form": "очна", "signers": "голова", "register_start_number": 1}
	type saved struct {
		Author *string `json:"created_by_member_id"`
	}
	var got saved
	e.call(200, "PUT", assoc+"/settings", admin, settings, &got)
	var read saved
	e.call(200, "GET", assoc+"/settings", admin, nil, &read)
	if got.Author != nil || read.Author != nil {
		t.Errorf("author of the admin's save = %v, read %v; want none", got.Author, read.Author)
	}
	headID := e.add(admin, "head@example.test", "head", "")
	head, _ := e.signIn("head@example.test")
	e.call(200, "PUT", assoc+"/settings", head, settings, &got)
	if got.Author == nil || *got.Author != headID {
		t.Errorf("author of the head's save = %v, want %s", got.Author, headID)
	}
	e.refusedAs(403, "identity.board_only", "POST", assoc+"/protocols", admin,
		map[string]any{"meeting_date": "2026-01-01", "chair_board_member_id": headID})
	e.refusedAs(403, "identity.board_only", "POST", assoc+"/documents", admin, nil)
}
