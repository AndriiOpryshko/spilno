package governance_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
)

// The history of changes (listChangeHistory).

type historyEntry struct {
	ID        string    `json:"id"`
	ChangedAt time.Time `json:"changed_at"`
	Section   string    `json:"section"`
	Action    string    `json:"action"`
	Subject   *string   `json:"subject"`
	Name      *string   `json:"changed_by_name"`
	Email     *string   `json:"changed_by_email"`
	Changes   []struct {
		Field string  `json:"field"`
		Old   *string `json:"old"`
		New   *string `json:"new"`
	} `json:"changes"`
}

// String is «section action subject by name <email> {field old>new ...}», with «-» for a null.
func (h historyEntry) String() string {
	v := func(s *string) string {
		if s == nil {
			return "-"
		}
		return *s
	}
	var changes []string
	for _, c := range h.Changes {
		changes = append(changes, c.Field+" "+v(c.Old)+">"+v(c.New))
	}
	return fmt.Sprintf("%s %s %s by %s <%s> {%s}", h.Section, h.Action, v(h.Subject), v(h.Name), v(h.Email), strings.Join(changes, "; "))
}

func historyPath(assoc string) string { return "/governance/associations/" + assoc + "/history" }

// selfHosted serves the env's module and database the way an installation for one association does, where the
// history exists; the sessions of the hosted server work on it too.
func selfHosted(t *testing.T, pool *pgxpool.Pool, gov *governance.Module) *httptest.Server {
	t.Helper()
	idm := identity.New(pool)
	idm.EnableSignIn(identity.SignInConfig{Provider: rosterProvider{}, OperatorEmail: rosterOperatorEmail})
	r := httpapi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(idm.Guard(guardedRoster{gov}))
		for _, err := range []error{idm.Routes(r), gov.Routes(r)} {
			if err != nil {
				t.Fatal(err)
			}
		}
	})
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

type historyEnv struct {
	*caseEnv
	own *caseEnv // the same env, asking the self-hosted server
}

func newHistoryEnv(t *testing.T) historyEnv {
	t.Helper()
	e := newLibEnv(t)
	own := *e
	own.srv = selfHosted(t, e.pool, e.gov)
	return historyEnv{e, &own}
}

func (e historyEnv) page(t *testing.T, as, query string) ([]historyEntry, *string) {
	t.Helper()
	got := e.own.json(t, as, "GET", historyPath(e.a)+query, "")
	if got.status != http.StatusOK {
		t.Fatalf("history as %s: %d %s", as, got.status, got.body)
	}
	p := decodeCase[struct {
		Items      []historyEntry `json:"items"`
		NextCursor *string        `json:"next_cursor"`
	}](t, got)
	return p.Items, p.NextCursor
}

func (e historyEnv) history(t *testing.T) []historyEntry {
	t.Helper()
	items, _ := e.page(t, "head", "?limit=100")
	return items
}

func lines(entries []historyEntry) (out []string) {
	for _, h := range entries {
		out = append(out, h.String())
	}
	return out
}

func wantLines(t *testing.T, got []historyEntry, want ...string) {
	t.Helper()
	if !slices.Equal(lines(got), want) {
		t.Errorf("history:\n%s\nwant:\n%s", strings.Join(lines(got), "\n"), strings.Join(want, "\n"))
	}
}

const byHead = " by Test User <" + caseHeadEmail + "> "

func mustStatus(t *testing.T, got caseResp, status int) caseResp {
	t.Helper()
	if got.status != status {
		t.Fatalf("status = %d, want %d; %s", got.status, status, got.body)
	}
	return got
}

// change runs fn in a transaction of the association, signed in as email.
func change(t *testing.T, pool *pgxpool.Pool, assoc, email string, fn func(ctx context.Context) error) error {
	t.Helper()
	return db.InAssociation(context.Background(), pool, uuid.MustParse(assoc), email, fn)
}

func TestHistorySettingsAndRoster(t *testing.T) {
	e := newHistoryEnv(t)
	settings := "/governance/associations/" + e.a + "/settings"
	mustStatus(t, e.call(t, "head", "PUT", settings, validSettings(5)), 200)
	mustStatus(t, e.call(t, "head", "PUT", settings, validSettings(5)), 200) // no-op
	mustStatus(t, e.call(t, "head", "PUT", settings, validSettings(7)), 200)
	wantLines(t, e.history(t),
		"settings changed -"+byHead+"{register_start_number 5>7}",
		"settings created -"+byHead+"{meeting_form ->Засідання правління в очній формі; signers ->Головуючий і секретар засідання; register_start_number ->5}",
		// the seeded roster entry, which no member made
		"board created Test User by - <-> {full_name ->Test User; sign_in_email ->"+caseHeadEmail+"; position ->head; term_start ->"+
			time.Now().UTC().AddDate(-1, 0, 0).Format("2006-01-02")+"}",
	)

	board := "/governance/associations/" + e.a + "/board-members"
	in := map[string]any{"full_name": "Second Member", "sign_in_email": "second@example.test", "term_start": "2026-01-01"}
	created := mustStatus(t, e.call(t, "head", "POST", board, in), 201)
	id := decodeCase[struct {
		ID string `json:"id"`
	}](t, created).ID
	mustStatus(t, e.call(t, "head", "PUT", board+"/"+id, in), 200) // no-op
	in["full_name"], in["term_end"] = "Second Renamed", "2030-01-02"
	mustStatus(t, e.call(t, "head", "PUT", board+"/"+id, in), 200)
	got := e.history(t)[:2]
	wantLines(t, got,
		"board changed Second Renamed"+byHead+"{full_name Second Member>Second Renamed; term_end ->2030-01-02}",
		"board created Second Member"+byHead+"{full_name ->Second Member; sign_in_email ->second@example.test; position ->member; term_start ->2026-01-01}",
	)

	// The author leaves the board: the entries keep their name, and the ревізор reads them.
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		governancetest.Member(t, tx, uuid.MustParse(e.a), caseAuditorEmail, "auditor")
		if _, err := tx.Exec(ctx, `INSERT INTO board_member_revisions
			(id, association_id, board_member_id, full_name, sign_in_email, term_start, term_end, position)
			VALUES ($1, $2, $3, 'Test User', $4, '2020-01-01', '2020-02-01', 'head')`,
			uuid.Must(uuid.NewV7()), e.a, e.headA, caseHeadEmail); err != nil {
			t.Fatal(err)
		}
	})
	all, _ := e.page(t, "auditor", "?limit=100")
	i := slices.IndexFunc(all, func(h historyEntry) bool { return h.Section == "settings" })
	if i < 0 || !strings.Contains(all[i].String(), byHead) {
		t.Errorf("after the author left: %v", lines(all))
	}
}

// The admin off the board has neither name nor address on what is kept as a revision.
func TestHistoryByTheAdmin(t *testing.T) {
	pool, owner, a, b := testdb.NewTwoAssociationsWithOwner(t)
	if _, err := owner.Exec(t.Context(), `DELETE FROM associations WHERE id = $1`, b); err != nil {
		t.Fatal(err)
	}
	idm := identity.New(pool)
	people := rosterProvider{map[string]identity.ProviderIdentity{"admin": {
		Issuer: "https://accounts.example.test", Subject: "sub-admin", Email: rosterOperatorEmail, EmailVerified: true,
	}}}
	idm.EnableSignIn(identity.SignInConfig{Provider: people, OperatorEmail: rosterOperatorEmail})
	gov := governance.New(pool, idm.HasStorageConnection, actorAccess)
	r := httpapi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(idm.Guard(guardedRoster{gov}))
		for _, err := range []error{idm.Routes(r), gov.Routes(r)} {
			if err != nil {
				t.Fatal(err)
			}
		}
	})
	own := &caseEnv{pool: pool, a: a, srv: httptest.NewServer(r), cookies: map[string]*http.Cookie{"admin": rosterSignIn(t, r, "admin")}}
	t.Cleanup(own.srv.Close)
	e := historyEnv{own, own}

	mustStatus(t, own.call(t, "admin", "PUT", "/governance/associations/"+a+"/settings", validSettings(3)), 200)
	items, _ := e.page(t, "admin", "")
	if len(items) != 1 || items[0].Name != nil || items[0].Email != nil || items[0].Section != "settings" {
		t.Errorf("history = %v", lines(items))
	}
	// A recorded change names the admin by address, with no name.
	if err := change(t, pool, a, rosterOperatorEmail, func(ctx context.Context) error {
		return gov.RecordChange(ctx, uuid.MustParse(a), "association", "changed", map[string]any{"address": "1"}, map[string]any{"address": "2"})
	}); err != nil {
		t.Fatal(err)
	}
	items, _ = e.page(t, "admin", "?limit=1")
	wantLines(t, items, "association changed - by - <"+rosterOperatorEmail+"> {address 1>2}")
}

func TestHistoryTemplates(t *testing.T) {
	e := newHistoryEnv(t)
	basis := e.libAdd(t, "areas.pdf", "")
	x := e.mustTemplate(t, "Перший", basis.ID)
	in := templateInput("Перший", basis.ID)
	saved := decodeCase[templateDoc](t, mustStatus(t, e.call(t, "head", "PUT", templatePath(e.a, x.ID, 1), in), 200)) // no-op
	in["name"], in["share_part"] = "Другий", 500000
	saved = decodeCase[templateDoc](t, mustStatus(t, e.call(t, "head", "PUT", templatePath(e.a, x.ID, saved.Revision), in), 200))
	before := len(e.history(t))
	mustStatus(t, e.call(t, "head", "PUT", templatePath(e.a, x.ID, 1), templateInput("Затерти", "")), 409)
	mustStatus(t, e.deleteTemplate(t, "head", x), 409)
	if after := len(e.history(t)); after != before || e.rows(t, "change_records") != 2 {
		t.Errorf("a refused write left a record: %d entries, %d records", after, e.rows(t, "change_records"))
	}
	mustStatus(t, e.deleteTemplate(t, "head", saved), 204)
	got := e.history(t)[:3]
	const ctxText = "Платить управляюча компанія"
	wantLines(t, got,
		"template deleted Другий"+byHead+"{template_name Другий>-; template_context "+ctxText+">-; share_part 500000>-; share_whole 5000000>-; basis_document areas.pdf>-}",
		"template changed Другий"+byHead+"{template_name Перший>Другий; share_part 400000>500000}",
		"template created Перший"+byHead+"{template_name ->Перший; template_context ->"+ctxText+"; share_part ->400000; share_whole ->5000000; basis_document ->areas.pdf}",
	)
}

// The texts of a sample are recorded with old and new in full; a save that changes nothing writes nothing.
func TestHistorySampleTexts(t *testing.T) {
	e := newHistoryEnv(t)
	in := sampleInput("Зразок", "Розгляд.", "", "Так.")
	x := decodeCase[templateDoc](t, mustStatus(t, e.createTemplate(t, "head", e.a, in), 201))
	before := len(e.history(t))
	saved := decodeCase[templateDoc](t, mustStatus(t, e.call(t, "head", "PUT", templatePath(e.a, x.ID, x.Revision), in), 200))
	if got := e.history(t); len(got) != before {
		t.Fatalf("a save without a change wrote %v", lines(got))
	}
	in["report"], in["motion"], in["decision"] = nil, "Оплатити.", "Ні."
	saved = decodeCase[templateDoc](t, mustStatus(t, e.call(t, "head", "PUT", templatePath(e.a, x.ID, saved.Revision), in), 200))
	mustStatus(t, e.deleteTemplate(t, "head", saved), 204)
	wantLines(t, e.history(t)[:3],
		"template deleted Зразок"+byHead+"{template_name Зразок>-; template_motion Оплатити.>-; template_decision Ні.>-}",
		"template changed Зразок"+byHead+"{template_report Розгляд.>-; template_motion ->Оплатити.; template_decision Так.>Ні.}",
		"template created Зразок"+byHead+"{template_name ->Зразок; template_report ->Розгляд.; template_decision ->Так.}",
	)
}

// twoVersionsWithCards is a document with two versions and several card revisions, one of them saved unchanged.
func (e historyEnv) twoVersionsWithCards(t *testing.T) (v1, v2 libDoc) {
	t.Helper()
	v1 = e.libAdd(t, "v1.pdf", "")
	libOK(t, e.libSave(t, v1.ID, 0, fullCard()), 200)
	libOK(t, e.libConfirm(t, v1.ID, 1, "total"), 200)
	v2 = e.libAdd(t, "v2.pdf", v1.ID)
	card := fullCard()
	card["number"] = "15"
	saved := libOK(t, e.libSave(t, v2.ID, v2.Card.Revision, card), 200)
	libOK(t, e.libSave(t, v2.ID, saved.Card.Revision, card), 200) // no-op
	return v1, v2
}

func documentEntries(entries []historyEntry) []historyEntry {
	return slices.DeleteFunc(slices.Clone(entries), func(h historyEntry) bool { return h.Section != "document" })
}

func TestHistoryDocumentVersionsAndCards(t *testing.T) {
	e := newHistoryEnv(t)
	e.twoVersionsWithCards(t)
	got := lines(documentEntries(e.history(t)))
	if len(got) != 6 {
		t.Fatalf("document entries:\n%s", strings.Join(got, "\n"))
	}
	for i, want := range []string{
		"document changed v2.pdf" + byHead + "{number 14>15",
		// the card the upload of v2 carries over is compared with the last one of v1
		"document changed v2.pdf" + byHead + "{document_date 2027-01-08>-; net_kopiyky 4275000>-",
		"document created v2.pdf" + byHead + "{file_name v1.pdf>v2.pdf}",
		"document changed v1.pdf" + byHead + "{total_confirmed ->true}",
		"document changed v1.pdf" + byHead + "{kind ->estimate; number ->14; document_date ->2027-01-08; counterparty ->",
		"document created v1.pdf" + byHead + "{file_name ->v1.pdf}",
	} {
		if !strings.HasPrefix(got[i], want) {
			t.Errorf("entry %d = %s, want %s...", i, got[i], want)
		}
	}
	if !strings.Contains(got[4], "total_kopiyky ->5130000") {
		t.Errorf("money is not in kopiyky: %s", got[4])
	}
}

// Everything read from a document's rows stays after they are gone, with its time and author.
func TestHistoryOfDeletedDocuments(t *testing.T) {
	// kept says every entry of before is still there, unchanged, and returns the new ones.
	kept := func(t *testing.T, before, after []historyEntry) (added []historyEntry) {
		t.Helper()
		byID := map[string]string{}
		for _, h := range after {
			byID[h.ID] = h.ChangedAt.String() + h.String()
		}
		for _, h := range before {
			if byID[h.ID] != h.ChangedAt.String()+h.String() {
				t.Errorf("entry %s became %q", h, byID[h.ID])
			}
			delete(byID, h.ID)
		}
		for _, h := range after {
			if _, ok := byID[h.ID]; ok {
				added = append(added, h)
			}
		}
		return added
	}
	const cardOfV2 = "kind estimate>-; number 15>-; document_date 2027-01-08>-; counterparty "

	t.Run("document delete", func(t *testing.T) {
		e := newHistoryEnv(t)
		v1, _ := e.twoVersionsWithCards(t)
		before := e.history(t)
		e.linkTo(v1.ID)
		mustStatus(t, e.libDelete(t, v1.ID), 409)
		if got := e.history(t); !slices.Equal(lines(got), lines(before)) || e.rows(t, "change_records") != 0 {
			t.Errorf("a refused deletion left a record: %v", lines(got))
		}
		e.linkTo(uuid.NewString())
		wantDeleted(t, e.libDelete(t, v1.ID))
		added := kept(t, before, e.history(t))
		if len(added) != 1 || !strings.HasPrefix(added[0].String(), "document deleted v2.pdf"+byHead+"{file_name v2.pdf>-; "+cardOfV2) {
			t.Errorf("added = %v", lines(added))
		}
	})
	t.Run("справа delete", func(t *testing.T) {
		e := newHistoryEnv(t)
		c := e.mustCreate(t, "head", e.a, "Справа")
		add := func(name string, fields map[string]string) string {
			got := mustStatus(t, e.upload(t, "head", e.a, c.ID, name, "application/pdf", casePDF, fields), 201)
			return decodeCase[caseDoc](t, got).ID
		}
		v1 := add("c1.pdf", nil)
		libOK(t, e.libSave(t, v1, 0, fullCard()), 200)
		v2 := add("c2.pdf", map[string]string{"previous_version_id": v1})
		card := fullCard()
		card["number"] = "15"
		libOK(t, e.libSave(t, v2, e.libGet(t, v2).Card.Revision, card), 200)
		add("other.pdf", nil)
		before := e.history(t)
		e.linkTo(v2)
		if got := e.json(t, "head", "DELETE", caseBase(e.a)+"/"+c.ID, ""); got.status != http.StatusConflict {
			t.Fatalf("linked: %d %s", got.status, got.body)
		}
		if e.rows(t, "change_records") != 0 {
			t.Error("a refused deletion left a record")
		}
		e.linkTo(uuid.NewString())
		mustStatus(t, e.json(t, "head", "DELETE", caseBase(e.a)+"/"+c.ID, ""), 204)
		added := lines(kept(t, before, e.history(t)))
		slices.Sort(added)
		if len(added) != 2 || added[0] != "document deleted c2.pdf"+byHead+"{file_name c2.pdf>-; "+cardOfV2+libSupplier+
			">-; subject Заміна насоса>-; due_text 10 днів>-; description для будинку 1>-; net_kopiyky 4275000>-; vat_kopiyky 855000>-; total_kopiyky 5130000>-}" ||
			added[1] != "document deleted other.pdf"+byHead+"{file_name other.pdf>-}" {
			t.Errorf("added = %v", added)
		}
	})
	t.Run("split", func(t *testing.T) {
		e := newHistoryEnv(t)
		d := e.twoPages(t)
		libOK(t, e.libSave(t, d.id, 0, fullCard()), 200)
		before := e.history(t)
		mustStatus(t, e.json(t, "head", "POST", splitPath(e.a, d.id), splitBody(d.reading, 1, onePageEach...)), 201)
		added := kept(t, before, e.history(t))
		i := slices.IndexFunc(added, func(h historyEntry) bool { return h.Action == "deleted" })
		if len(added) != 3 || i < 0 ||
			!strings.HasPrefix(added[i].String(), "document deleted two.pdf"+byHead+"{file_name two.pdf>-; split_into ->two, с. 1.pdf; two, с. 2.pdf; kind estimate>-") {
			t.Errorf("added = %v", lines(added))
		}
	})
}

func TestHistoryIsOneAssociations(t *testing.T) {
	e := newHistoryEnv(t)
	aid, bid := uuid.MustParse(e.a), uuid.MustParse(e.b)
	// The head of A sits on B's board too: row-level security shows them that entry of B.
	e.seed(t, bid, func(ctx context.Context, tx db.DBTX) {
		governancetest.Member(t, tx, bid, caseHeadEmail, "member")
		if _, err := tx.Exec(ctx, `INSERT INTO association_settings
			(id, association_id, meeting_form, signers, register_start_number) VALUES ($1, $2, 'B form', 'B signers', 1)`,
			uuid.Must(uuid.NewV7()), bid); err != nil {
			t.Fatal(err)
		}
	})
	if err := change(t, e.pool, e.b, caseHeadEmail, func(ctx context.Context) error {
		return e.gov.RecordChange(ctx, bid, "association", "changed", nil, map[string]any{"address": "B street"})
	}); err != nil {
		t.Fatal(err)
	}
	got := e.history(t)
	if len(got) != 1 || got[0].Section != "board" {
		t.Errorf("A's history = %v", lines(got))
	}
	// Every branch of the query filters by itself, even where row-level security would let B's row through.
	err := change(t, e.pool, e.a, caseHeadEmail, func(ctx context.Context) error {
		rows, err := postgres.NewHistory().List(ctx, aid, nil, 100)
		if len(rows) != 1 {
			t.Errorf("rows = %d, want A's one", len(rows))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// insertAt writes, as the app role, one row of every source dated at.
func (e historyEnv) insertAt(t *testing.T, at time.Time) {
	t.Helper()
	aid := uuid.MustParse(e.a)
	e.seed(t, aid, func(ctx context.Context, tx db.DBTX) {
		exec := func(query string, args ...any) {
			if _, err := tx.Exec(ctx, query, args...); err != nil {
				t.Fatal(err)
			}
		}
		id := func() uuid.UUID { return uuid.Must(uuid.NewV7()) }
		member, file, document := id(), id(), id()
		exec(`INSERT INTO board_members (id, association_id) VALUES ($1, $2)`, member, aid)
		exec(`INSERT INTO board_member_revisions (id, association_id, board_member_id, full_name, term_start, position, created_at)
			VALUES ($1, $2, $3, 'Old Member', '2020-01-01', 'member', $4)`, id(), aid, member, at)
		exec(`INSERT INTO association_settings (id, association_id, meeting_form, signers, register_start_number, created_at)
			VALUES ($1, $2, $3, 's', 1, $4)`, id(), aid, id().String(), at)
		exec(`INSERT INTO files (id, association_id, drive_file_id, drive_revision_id, sha256, size_bytes, media_type, original_name, uploaded_by_member_id)
			VALUES ($1, $2, $3, 'r', '\x00', 1, 'application/pdf', 'old.pdf', $4)`, file, aid, id().String(), e.headA)
		exec(`INSERT INTO case_documents (id, association_id, file_id, created_by_member_id, created_at) VALUES ($1, $2, $3, $4, $5)`,
			document, aid, file, e.headA, at)
		exec(`INSERT INTO document_card_revisions (id, association_id, document_id, revision, kind, currency, amounts_state, created_by_member_id, created_at)
			VALUES ($1, $2, $3, 1, 'estimate', 'UAH', 'no_amounts', $4, $5)`, id(), aid, document, e.headA, at)
		exec(`INSERT INTO change_records (id, association_id, section, action, after, created_at)
			VALUES ($1, $2, 'fund', 'changed', '{"fund_name": "F"}', $3)`, id(), aid, at)
	})
}

func TestHistoryPagesAndKeepsThreeYears(t *testing.T) {
	e := newHistoryEnv(t)
	start := len(e.history(t)) // the seeded head

	// Five sources at one instant: paging one by one gives each entry once.
	e.insertAt(t, time.Now().Add(-time.Hour))
	e.insertAt(t, time.Now().AddDate(-3, 0, -1))
	all := e.history(t)
	if len(all) != start+5 {
		t.Fatalf("history = %v, want the five new ones and nothing older than 3 years", lines(all))
	}
	var paged []historyEntry
	for query := "?limit=1"; ; {
		items, next := e.page(t, "head", query)
		paged = append(paged, items...)
		if next == nil || len(paged) > len(all) {
			break
		}
		query = "?limit=1&cursor=" + *next
	}
	if !slices.Equal(lines(paged), lines(all)) {
		t.Errorf("paged:\n%v\nwant:\n%v", lines(paged), lines(all))
	}

	aid := uuid.MustParse(e.a)
	if n := e.rows(t, "change_records"); n != 2 {
		t.Fatalf("records = %d, want 2", n)
	}
	if err := change(t, e.pool, e.a, caseHeadEmail, func(ctx context.Context) error {
		return e.gov.RecordChange(ctx, aid, "storage", "changed", nil, map[string]any{"storage_account": "x@example.test"})
	}); err != nil {
		t.Fatal(err)
	}
	if n := e.rows(t, "change_records"); n != 2 {
		t.Errorf("records = %d, want the old one purged by the insert", n)
	}
	e.insertAt(t, time.Now().AddDate(-4, 0, 0))
	if err := change(t, e.pool, e.a, caseHeadEmail, func(ctx context.Context) error { return e.gov.PurgeHistory(ctx, aid) }); err != nil {
		t.Fatal(err)
	}
	if n := e.rows(t, "change_records"); n != 2 {
		t.Errorf("records after purge = %d, want 2", n)
	}

	got := e.own.json(t, "head", "GET", historyPath(e.a)+"?cursor=nonsense", "")
	wantProblem(t, "bad cursor", got, 422, "", "/query/cursor")
	wantProblem(t, "hosted", e.json(t, "head", "GET", historyPath(e.a), ""), 404, "identity.self_hosted_only")
}

func TestRecordChange(t *testing.T) {
	e := newHistoryEnv(t)
	aid := uuid.MustParse(e.a)
	one, two := e.libAdd(t, "same.pdf", ""), e.libAdd(t, "same.pdf", "")
	record := func(before, after map[string]any, fail error) error {
		return change(t, e.pool, e.a, caseHeadEmail, func(ctx context.Context) error {
			if err := e.gov.RecordChange(ctx, aid, "fund", "changed", before, after); err != nil {
				return err
			}
			return fail
		})
	}
	var none *int64
	five := int64(5)
	day := time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)
	doc := uuid.MustParse(one.ID)

	// Equal values, however they are «not given», write nothing.
	if err := record(
		map[string]any{"fund_name": "", "service_fee_kopiyky": none, "has_managing_company": false, "agreement_signed_on": &day, "agreement_document": doc, "contribution_kopiyky": &five},
		map[string]any{"fund_name": nil, "has_managing_company": nil, "agreement_signed_on": day, "agreement_document": &doc, "contribution_kopiyky": int64(5)},
		nil); err != nil {
		t.Fatal(err)
	}
	rollback := errors.New("rollback")
	if err := record(nil, map[string]any{"fund_name": "F"}, rollback); !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	if n := e.rows(t, "change_records"); n != 0 {
		t.Fatalf("records = %d, want none", n)
	}
	if err := record(
		map[string]any{"contract_document": doc, "fund_name": "Same"},
		map[string]any{"contract_document": [16]byte(uuid.MustParse(two.ID)), "fund_name": "Same", "company_manages_fund": true,
			"agreement_signed_on": day, "service_fee_kopiyky": &five},
		nil); err != nil {
		t.Fatal(err)
	}
	got := e.history(t)[:1]
	wantLines(t, got, "fund changed -"+byHead+
		"{contract_document same.pdf>same.pdf; company_manages_fund ->true; agreement_signed_on ->2026-03-04; service_fee_kopiyky ->"+"5}")

	err := record(nil, map[string]any{"fund_name": 1.5}, nil)
	if err == nil || strings.Contains(err.Error(), "1.5") {
		t.Errorf("a float: %v, want a refusal without the value", err)
	}
	// Append-only for the app role.
	if err := change(t, e.pool, e.a, caseHeadEmail, func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE change_records SET section = 'fund'`)
		return err
	}); err == nil || !strings.Contains(err.Error(), "42501") {
		t.Errorf("update = %v, want permission denied", err)
	}
}

// Every key the queries and the recorder write is in the contract's enum, in the order the entries show them.
func TestHistoryFieldsAreTheContracts(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var enum []string
	for _, v := range doc.Components.Schemas["ChangeHistoryField"].Value.Enum {
		enum = append(enum, v.(string))
	}
	if !slices.Equal(enum, domain.ChangeFields) {
		t.Errorf("contract = %v\ndomain = %v", enum, domain.ChangeFields)
	}

	// The list drops a key it does not know, so look at what is stored and read.
	e := newHistoryEnv(t)
	v1, _ := e.twoVersionsWithCards(t)
	mustStatus(t, e.call(t, "head", "PUT", "/governance/associations/"+e.a+"/settings", validSettings(5)), 200)
	e.mustTemplate(t, "Шаблон", e.libAdd(t, "areas.pdf", "").ID)
	aid := uuid.MustParse(e.a)
	check := func() {
		t.Helper()
		err := change(t, e.pool, e.a, caseHeadEmail, func(ctx context.Context) error {
			rows, err := postgres.NewHistory().List(ctx, aid, nil, 100)
			for _, r := range rows {
				for _, side := range []map[string]string{r.Before, r.After} {
					for key := range side {
						if !slices.Contains(enum, key) {
							t.Errorf("%s writes %q, which the contract does not name", r.Section, key)
						}
					}
				}
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	check()
	wantDeleted(t, e.libDelete(t, v1.ID))
	check()
}

// AC-57: the refusals of the list; the hosted 404 is in TestHistoryPagesAndKeepsThreeYears.
func TestHistoryIsRefused(t *testing.T) {
	e := newHistoryEnv(t)
	res, err := http.Get(e.own.srv.URL + historyPath(e.a))
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("without a session: %d, want 401", res.StatusCode)
	}
	wantProblem(t, "off the roster", e.own.json(t, "bhead", "GET", historyPath(e.a), ""), 403, "identity.not_current_member")
	e.history(t) // readable until disabled
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		if _, err := tx.Exec(ctx, `UPDATE associations SET state = 'disabled' WHERE id = $1`, e.a); err != nil {
			t.Fatal(err)
		}
	})
	wantProblem(t, "disabled", e.own.json(t, "head", "GET", historyPath(e.a), ""), 403, "identity.association_disabled")
}

// AC-53: a later rename of the author does not rewrite the entries made before it.
func TestHistoryKeepsTheAuthorsNameOfThatDay(t *testing.T) {
	e := newHistoryEnv(t)
	aid := uuid.MustParse(e.a)
	mustStatus(t, e.call(t, "head", "PUT", "/governance/associations/"+e.a+"/settings", validSettings(5)), 200) // a revision
	e.mustTemplate(t, "Шаблон", "")                                                                             // a change_records row
	doc := e.libAdd(t, "named.pdf", "")                                                                         // copied by its deletion
	own := "/governance/associations/" + e.a + "/board-members/" + e.headA.String()
	entry := map[string]any{"full_name": "Renamed Head", "sign_in_email": caseHeadEmail, "term_start": "2020-01-01"}
	mustStatus(t, e.call(t, "head", "PUT", own, entry), 200)
	if err := change(t, e.pool, e.a, caseHeadEmail, func(ctx context.Context) error {
		return e.gov.RecordChange(ctx, aid, "association", "changed", nil, map[string]any{"address": "1"})
	}); err != nil {
		t.Fatal(err)
	}
	wantDeleted(t, e.libDelete(t, doc.ID))
	by := map[string]string{}
	for _, h := range slices.Backward(e.history(t)) { // the newest of a kind wins
		if h.Name != nil {
			by[h.Section+" "+h.Action] = *h.Name
		}
	}
	for kind, want := range map[string]string{
		"settings created": "Test User", "template created": "Test User", "board changed": "Test User",
		"document created": "Test User", "document deleted": "Renamed Head", "association changed": "Renamed Head",
	} {
		if by[kind] != want {
			t.Errorf("%s by %q, want %q", kind, by[kind], want)
		}
	}

	// A new sign-in address too: the edit that gives it is shown with the one before.
	e.seed(t, aid, func(ctx context.Context, tx db.DBTX) { governancetest.Member(t, tx, aid, caseAuditorEmail, "auditor") })
	entry["sign_in_email"] = "moved@example.test"
	mustStatus(t, e.call(t, "head", "PUT", own, entry), 200)
	items, _ := e.page(t, "auditor", "?limit=1")
	wantLines(t, items, "board changed Renamed Head by Renamed Head <"+caseHeadEmail+"> {sign_in_email "+caseHeadEmail+">moved@example.test}")
}

// AC-55: a deletion stores no card change older than 3 years, and the newer one with its own time.
func TestHistoryOfADeletedDocumentOlderThanThreeYears(t *testing.T) {
	e := newHistoryEnv(t)
	d := e.libAdd(t, "old.pdf", "")
	old := uuid.Must(uuid.NewV7())
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		if _, err := tx.Exec(ctx, `INSERT INTO document_card_revisions
			(id, association_id, document_id, revision, number, currency, amounts_state, created_by_member_id, created_at)
			VALUES ($1, $2, $3, 1, '1', 'UAH', 'no_amounts', $4, now() - interval '4 years')`, old, e.a, d.ID, e.headA); err != nil {
			t.Fatal(err)
		}
	})
	libOK(t, e.libSave(t, d.ID, 1, map[string]any{"number": "2"}), 200)
	card := func() (out []historyEntry) {
		for _, h := range e.history(t) {
			if h.Section == "document" && h.Action == "changed" {
				out = append(out, h)
			}
		}
		return out
	}
	before := card()
	wantLines(t, before, "document changed old.pdf"+byHead+"{number 1>2}")
	wantDeleted(t, e.libDelete(t, d.ID))
	after := card()
	wantLines(t, after, lines(before)...)
	if len(before) != 1 || len(after) != 1 || after[0].ID != before[0].ID || !after[0].ChangedAt.Equal(before[0].ChangedAt) {
		t.Errorf("the newer change: %+v, was %+v", after, before)
	}
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		var stored, older int
		if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE id = $1),
			count(*) FILTER (WHERE created_at < now() - interval '3 years') FROM change_records`, old).Scan(&stored, &older); err != nil {
			t.Fatal(err)
		}
		if stored != 0 || older != 0 {
			t.Errorf("stored the old change %d times, %d records older than 3 years", stored, older)
		}
	})
}

// AC-56: the purge is of change_records only; old revisions and uploads stay where they are, unlisted.
func TestHistoryPurgeKeepsTheDataItself(t *testing.T) {
	e := newHistoryEnv(t)
	listed := len(e.history(t))
	e.insertAt(t, time.Now().AddDate(-4, 0, 0))
	if err := change(t, e.pool, e.a, caseHeadEmail, func(ctx context.Context) error {
		return e.gov.RecordChange(ctx, uuid.MustParse(e.a), "storage", "changed", nil, map[string]any{"storage_account": "x@example.test"})
	}); err != nil {
		t.Fatal(err)
	}
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		for table, want := range map[string]int{
			"board_member_revisions": 1, "association_settings": 1, "document_card_revisions": 1, "case_documents": 1, "change_records": 0,
		} {
			var n int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM `+table+
				` WHERE association_id = $1 AND created_at < now() - interval '3 years'`, e.a).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != want {
				t.Errorf("%s: %d old rows, want %d", table, n, want)
			}
		}
	})
	if got := e.history(t); len(got) != listed+1 {
		t.Errorf("history = %v, want only the storage entry added", lines(got))
	}
}

// The basis of a template is a document: the API answers its newest version and the form sends that id back.
func TestHistoryOfATemplateWhoseBasisGotAVersion(t *testing.T) {
	e := newHistoryEnv(t)
	v1 := e.libAdd(t, "areas.pdf", "")
	x := e.mustTemplate(t, "Перший", v1.ID)
	v2 := e.libAdd(t, "areas-2.pdf", v1.ID)
	save := func(revision int, name, basis string) int {
		t.Helper()
		got := mustStatus(t, e.call(t, "head", "PUT", templatePath(e.a, x.ID, revision), templateInput(name, basis)), 200)
		return decodeCase[templateDoc](t, got).Revision
	}
	entries := func() []historyEntry {
		return slices.DeleteFunc(e.history(t), func(h historyEntry) bool { return h.Section != "template" })
	}
	revision := save(x.Revision, "Перший", v2.ID)
	if got := entries(); len(got) != 1 {
		t.Errorf("a newer version of the same basis left %v", lines(got))
	}
	v3 := e.libAdd(t, "areas-3.pdf", v2.ID)
	revision = save(revision, "Другий", v3.ID)
	wantLines(t, entries()[:1], "template changed Другий"+byHead+"{template_name Перший>Другий}")
	// Another document under the same file name is a change.
	save(revision, "Другий", e.libAdd(t, "areas-3.pdf", "").ID)
	wantLines(t, entries()[:1], "template changed Другий"+byHead+"{basis_document areas-3.pdf>areas-3.pdf}")
}

// A new version under the same file name keeps the pair, which tells it from a first upload.
func TestHistoryOfAVersionWithTheSameFileName(t *testing.T) {
	e := newHistoryEnv(t)
	v1 := e.libAdd(t, "act.pdf", "")
	libOK(t, e.libSave(t, v1.ID, 0, fullCard()), 200)
	v2 := e.libAdd(t, "act.pdf", v1.ID)
	uploaded := func() []string {
		return lines(slices.DeleteFunc(e.history(t), func(h historyEntry) bool { return h.Section != "document" || h.Action != "created" }))
	}
	want := []string{
		"document created act.pdf" + byHead + "{file_name act.pdf>act.pdf}",
		"document created act.pdf" + byHead + "{file_name ->act.pdf}",
	}
	check := func(when string) {
		t.Helper()
		if got := uploaded(); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", when, got, want)
		}
		for _, h := range e.history(t) {
			if h.Action == "changed" && strings.Contains(h.String(), "file_name") {
				t.Errorf("%s: a card entry names the file: %s", when, h)
			}
		}
	}
	check("before the deletion")
	wantDeleted(t, e.libDelete(t, v2.ID))
	check("after it")
}

// The app role deletes a change record only once it is older than 3 years.
func TestHistoryRecordsAreDeletedOnlyWhenExpired(t *testing.T) {
	e := newHistoryEnv(t)
	e.insertAt(t, time.Now().Add(-time.Hour))
	e.insertAt(t, time.Now().AddDate(-3, 0, -1))
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		tag, err := tx.Exec(ctx, `DELETE FROM change_records`)
		if err != nil {
			t.Fatal(err)
		}
		if n := tag.RowsAffected(); n != 1 {
			t.Errorf("deleted %d records, want only the expired one", n)
		}
	})
	if n := e.rows(t, "change_records"); n != 1 {
		t.Errorf("records = %d, want the fresh one", n)
	}
}
