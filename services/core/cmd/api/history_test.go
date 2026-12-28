package main

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/google"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
)

// The history of changes of what identity and finance save, served as cmd/api wires it.

// history is the section's entries, newest first, as «action email {field old>new; ...}» with «-» for a null.
func (e *installation) history(cookie *http.Cookie, section string) (out []string) {
	e.t.Helper()
	var page struct {
		Items []struct {
			Section string  `json:"section"`
			Action  string  `json:"action"`
			Email   *string `json:"changed_by_email"`
			Changes []struct {
				Field string  `json:"field"`
				Old   *string `json:"old"`
				New   *string `json:"new"`
			} `json:"changes"`
		} `json:"items"`
	}
	e.call(200, "GET", "/governance/associations/"+e.id+"/history?limit=100", cookie, nil, &page)
	v := func(s *string) string {
		if s == nil {
			return "-"
		}
		return *s
	}
	for _, h := range page.Items {
		if h.Section != section {
			continue
		}
		changes := make([]string, len(h.Changes))
		for i, c := range h.Changes {
			changes[i] = c.Field + " " + v(c.Old) + ">" + v(c.New)
		}
		out = append(out, h.Action+" "+v(h.Email)+" {"+strings.Join(changes, "; ")+"}")
	}
	return out
}

func wantHistory(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("history:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

const (
	byAdmin = " " + adminEmail + " "
	byHead  = " head@example.test "
)

func TestHistoryOfAnOpening(t *testing.T) {
	const created = "created" + byAdmin + "{association_name ->ОСББ Тест; edrpou ->12345678; address ->Test street 1}"

	command := newInstallation(t, false)
	admin, _ := command.signIn("")
	wantHistory(t, command.history(admin, "association"), created)

	browser := emptyInstallation(t, false)
	admin, _ = browser.signIn("")
	var got associationData
	browser.call(201, "POST", "/identity/associations", admin, association(" ОСББ Тест ", "12345678", "Test street 1"), &got)
	browser.id = got.ID
	wantHistory(t, browser.history(admin, "association"), created)
}

func TestHistoryOfTheAssociationData(t *testing.T) {
	e, head, admin, _ := board(t)
	path := "/identity/associations/" + e.id
	created := e.history(head, "association")[0]

	e.call(200, "PUT", path, head, association("New name", "87654321", "Test street 1"), nil)
	e.call(200, "PUT", path, admin, association("New name", "87654321", "New street"), nil)
	e.call(200, "PUT", path, admin, association(" New name ", "87654321", "New street"), nil)
	e.refusedAs(422, "identity.application_invalid", "PUT", path, head, association(" ", "1", ""))
	if _, err := e.pool.Exec(t.Context(), `INSERT INTO associations (id, name, edrpou, state) VALUES (gen_random_uuid(), 'Other', '55555555', 'connected')`); err != nil {
		t.Fatal(err)
	}
	e.refusedAs(409, "identity.association_already_connected", "PUT", path, head, association("A", "55555555", "B"))

	wantHistory(t, e.history(head, "association"),
		"changed"+byAdmin+"{address Test street 1>New street}",
		"changed"+byHead+"{association_name ОСББ Тест>New name; edrpou 12345678>87654321}",
		created)
}

const otherIBAN = "UA713000000000000000000000002"

func TestHistoryOfTheRequisites(t *testing.T) {
	e, head, admin, _ := board(t)
	path := "/identity/associations/" + e.id + "/requisites"
	in := map[string]any{"phone": "0 (00) 000-00-01", "email": " osbb@example.test ", "iban": testIBANSpaced, "bank_name": "Test Bank"}
	e.answer("PUT", path, head, in)
	e.answer("PUT", path, head, in)
	e.refusedAs(422, "identity.application_invalid", "PUT", path, head, map[string]any{"iban": "UA00"}, "/iban")
	e.answer("PUT", path, admin, map[string]any{"iban": otherIBAN, "email": "osbb@example.test"})

	wantHistory(t, e.history(head, "requisites"),
		"changed"+byAdmin+"{phone +380000000001>-; iban "+testIBAN+">"+otherIBAN+"; bank_name Test Bank>-}",
		"changed"+byHead+"{phone ->+380000000001; email ->osbb@example.test; iban ->"+testIBAN+"; bank_name ->Test Bank}")
}

// Two first saves at once: the second reads what the first stored, not «empty».
func TestConcurrentRequisitesSavesChain(t *testing.T) {
	e, head, admin, _ := board(t)
	path := "/identity/associations/" + e.id + "/requisites"
	holder, err := pgx.Connect(t.Context(), e.pool.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = holder.Close(context.Background()) }()
	tx, err := holder.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(t.Context(), "LOCK TABLE association_requisites IN SHARE MODE"); err != nil {
		t.Fatal(err)
	}
	done := make(chan int, 2)
	for cookie, name := range map[*http.Cookie]string{head: "First", admin: "Second"} {
		go func() {
			status := 0
			defer func() { done <- status }()
			resp, _ := e.do("PUT", path, cookie, map[string]any{"bank_name": name})
			status = resp.StatusCode
		}()
	}
	deadline := time.Now().Add(20 * time.Second)
	for waiting := 0; waiting < 2; {
		if err := e.pool.QueryRow(t.Context(), `SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d saves wait on a lock, want 2", waiting)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if status := <-done; status != http.StatusOK {
			t.Fatalf("save = %d, want 200", status)
		}
	}
	last, _ := e.answer("GET", path, head, nil)["bank_name"].(string)
	first := map[string]string{"First": "Second", "Second": "First"}[last]
	who := map[string]string{"First": byHead, "Second": byAdmin}
	// Newest first along the chain, whichever transaction began first.
	wantHistory(t, e.history(head, "requisites"),
		"changed"+who[last]+"{bank_name "+first+">"+last+"}",
		"changed"+who[first]+"{bank_name ->"+first+"}")
}

// The entries list in the order they were written, not the order their transactions began: a save that waited for
// the row lock began before the one it chains onto was written.
func TestHistoryListsInTheOrderOfWriting(t *testing.T) {
	e := newInstallation(t, false)
	admin, _ := e.signIn("")
	id := uuid.MustParse(e.id)
	record := func(ctx context.Context, name string) error {
		return e.gov.RecordChange(ctx, id, "requisites", "changed", nil, map[string]any{"bank_name": name})
	}
	err := db.InAssociation(t.Context(), e.pool, id, adminEmail, func(early context.Context) error {
		if err := db.InAssociation(t.Context(), e.pool, id, adminEmail, func(late context.Context) error {
			return record(late, "First")
		}); err != nil {
			return err
		}
		return record(early, "Second")
	})
	if err != nil {
		t.Fatal(err)
	}
	wantHistory(t, e.history(admin, "requisites"),
		"changed"+byAdmin+"{bank_name ->Second}",
		"changed"+byAdmin+"{bank_name ->First}")
}

func TestHistoryOfTheFund(t *testing.T) {
	e, head, admin, _ := board(t)
	path := "/finance/associations/" + e.id + "/fund"
	main, addendum := e.upload(head, ""), e.upload(head, "")
	in := fundInput(true, true, map[string]any{
		"name": "Test fund", "iban": testIBANSpaced, "bank_name": "Test Bank", "contribution_kopiyky": int64(99999999999999),
		"service_fee_kopiyky": 50000, "agreement_signed_on": "2026-01-01", "managing_company_name": "Test company",
		"managing_company_edrpou": "12345678", "contract_document_id": main, "agreement_document_id": addendum,
	})
	e.answer("PUT", path, admin, in)
	e.answer("PUT", path, head, in)
	e.refusedAs(422, "", "PUT", path, head, fundInput(false, false, map[string]any{"iban": "UA00"}), "/iban")
	e.answer("PUT", path, head, fundInput(false, false, map[string]any{"name": "Test fund", "iban": otherIBAN}))

	wantHistory(t, e.history(head, "fund"),
		"changed"+byHead+"{has_managing_company true>-; managing_company_name Test company>-; managing_company_edrpou 12345678>-; "+
			"contract_document a.pdf>-; company_manages_fund true>-; agreement_document a.pdf>-; agreement_signed_on 2026-01-01>-; "+
			"service_fee_kopiyky 50000>-; fund_iban "+testIBAN+">"+otherIBAN+"; fund_bank_name Test Bank>-; contribution_kopiyky 99999999999999>-}",
		"changed"+byAdmin+"{has_managing_company ->true; managing_company_name ->Test company; managing_company_edrpou ->12345678; "+
			"contract_document ->a.pdf; company_manages_fund ->true; agreement_document ->a.pdf; agreement_signed_on ->2026-01-01; "+
			"service_fee_kopiyky ->50000; fund_name ->Test fund; fund_iban ->"+testIBAN+"; fund_bank_name ->Test Bank; contribution_kopiyky ->99999999999999}")
}

// storageConsent is a Google consent that answers with what the test put in it.
type storageConsent struct{ account, token string }

func (c *storageConsent) AuthURL(state string) string {
	return "https://accounts.example.test/auth?" + url.Values{"state": {state}}.Encode()
}

func (c *storageConsent) Complete(context.Context, string) (google.Grant, error) {
	return google.Grant{AccountEmail: c.account, RefreshToken: c.token, Scopes: []string{"https://scope.example.test/secret"}, DriveRootFolderID: "secret-folder-id"}, nil
}

func TestHistoryOfTheStorage(t *testing.T) {
	e, head, admin, _ := board(t)
	gc := &identity.GoogleConfig{KeyID: "secret-key-id", Key: make([]byte, 32), OAuth: &oauth2.Config{ClientID: "client-1", ClientSecret: "secret-1", RedirectURL: "http://localhost:5180/storage/callback"}}
	if _, err := wireGoogle(e.idm, e.gov, gc, "http://drive.example.test", "", false); err != nil {
		t.Fatal(err)
	}
	consent := &storageConsent{}
	e.idm.EnableStorageConnection(identity.StorageConnectionConfig{Consent: consent, Members: e.gov})
	base := "/identity/associations/" + e.id + "/storage-connection"
	var secrets []string
	connect := func(status int, cookie *http.Cookie, account, token string) {
		t.Helper()
		consent.account, consent.token = account, token
		resp, b := e.do("GET", base+"/authorization", cookie, nil)
		loc, err := url.Parse(resp.Header.Get("Location"))
		if err != nil || resp.StatusCode != http.StatusFound {
			t.Fatalf("authorization = %d %s", resp.StatusCode, b)
		}
		resp, b = e.do("POST", base, cookie, map[string]any{"code": "code-1", "state": loc.Query().Get("state")})
		if resp.StatusCode != status {
			t.Fatalf("connect %s = %d %s, want %d", account, resp.StatusCode, b, status)
		}
		err = db.InAssociation(t.Context(), e.pool, uuid.MustParse(e.id), "", func(ctx context.Context) error {
			tx, err := db.From(ctx)
			if err != nil {
				return err
			}
			var ciphertext, nonce []byte
			if err := tx.QueryRow(ctx, "SELECT refresh_token_ciphertext, refresh_token_nonce FROM google_connections").Scan(&ciphertext, &nonce); err != nil {
				return err
			}
			secrets = append(secrets, token, hex.EncodeToString(ciphertext), hex.EncodeToString(nonce),
				base64.StdEncoding.EncodeToString(ciphertext), base64.StdEncoding.EncodeToString(nonce))
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	connect(201, head, "osbb@example.test", "secret-token-1")
	connect(201, admin, "osbb@example.test", "secret-token-2")
	connect(201, head, "other@example.test", "secret-token-3")
	e.upload(head, "")
	// With a file another account is only proposed, and a proposal is not recorded (repo ADR 0011).
	connect(201, head, "third@example.test", "secret-token-4")

	wantHistory(t, e.history(head, "storage"),
		"changed"+byHead+"{storage_account osbb@example.test>other@example.test}",
		"created"+byAdmin+"{storage_account ->osbb@example.test}",
		"created"+byHead+"{storage_account ->osbb@example.test}")

	var stored string
	err := db.InAssociation(t.Context(), e.pool, uuid.MustParse(e.id), "", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, "SELECT string_agg(c::text, ' ') FROM change_records c WHERE section = 'storage'").Scan(&stored)
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range append(secrets, "secret-key-id", "secret-folder-id", "scope.example.test") {
		if strings.Contains(stored, s) {
			t.Errorf("a stored record holds %q", s)
		}
	}
}

// The API's start deletes old records of every association; one that fails does not stop it.
func TestRunPurgesTheHistory(t *testing.T) {
	app, owner, a, b := testdb.NewTwoAssociationsWithOwner(t)
	failing, other := min(a, b), max(a, b)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := owner.Exec(t.Context(), sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{failing, other} {
		exec(`INSERT INTO change_records (id, association_id, section, action, created_at) VALUES
			(gen_random_uuid(), $1, 'fund', 'changed', now() - interval '4 years'),
			(gen_random_uuid(), $1, 'fund', 'changed', now() - interval '2 years')`, id)
	}
	exec(`CREATE FUNCTION refuse_delete() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE 'refused'; END $$`)
	exec(`CREATE TRIGGER refuse_delete BEFORE DELETE ON change_records FOR EACH ROW
		WHEN (OLD.association_id = '` + failing + `') EXECUTE FUNCTION refuse_delete()`)
	for name, value := range map[string]string{
		"DATABASE_URL":            app.Config().ConnString(),
		"MIGRATIONS_DATABASE_URL": owner.Config().ConnString(),
		// No such port: run returns right after everything it does before listening.
		"HTTP_ADDR":                   "127.0.0.1:99999",
		"SPILNO_HOSTED":               "true",
		"SPILNO_DEV_SIGN_IN":          "",
		"SPILNO_DEV_STORAGE":          "",
		"SPILNO_DEV_READER":           "",
		"SPILNO_GOOGLE_SIGN_IN":       "",
		"SPILNO_OPERATOR_PASSWORD":    "",
		"OTEL_EXPORTER_OTLP_ENDPOINT": "",
	} {
		t.Setenv(name, value)
	}
	logger := slog.Default()
	t.Cleanup(func() { slog.SetDefault(logger) })

	if err := run(); err == nil || !strings.Contains(err.Error(), "port") {
		t.Fatalf("run() = %v, want only the refused port", err)
	}
	for id, want := range map[string]int{failing: 2, other: 1} {
		var n int
		if err := owner.QueryRow(t.Context(), "SELECT count(*) FROM change_records WHERE association_id = $1", id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != want {
			t.Errorf("association %s keeps %d records, want %d", id, n, want)
		}
	}
}
