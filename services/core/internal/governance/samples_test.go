package governance_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
	"github.com/AndriiOpryshko/spilno/services/core/migrations"
)

// Samples of items (board-protocol T51: AC-87, AC-90, AC-91, AC-94, AC-122, AC-123, AC-131, AC-132, AC-134,
// ADR-0025).

// sampleInput is a sample with the three texts, "" for none; the facts in them are not confirmed.
func sampleInput(name, report, motion, decision string) map[string]any {
	in := templateInput(name, "")
	in["context"], in["facts_confirmed"] = "", false
	for key, text := range map[string]string{"report": report, "motion": motion, "decision": decision} {
		if text != "" {
			in[key] = text
		}
	}
	return in
}

func confirmed(in map[string]any) map[string]any {
	in["facts_confirmed"] = true
	return in
}

func (e *caseEnv) sample(t *testing.T, in map[string]any) templateDoc {
	t.Helper()
	got := e.createTemplate(t, "head", e.a, in)
	if got.status != http.StatusCreated {
		t.Fatalf("sample: %d %s", got.status, got.body)
	}
	return decodeCase[templateDoc](t, got)
}

func (e *caseEnv) addSamples(t *testing.T, p pageProtocol, ids ...string) caseResp {
	t.Helper()
	return e.call(t, "head", "POST", e.protocolPath(p.ID)+"/agenda-items",
		map[string]any{"protocol_revision": p.Revision, "template_ids": append([]string{}, ids...)})
}

type sampledItem struct {
	Subject   *string `json:"subject"`
	Template  *string `json:"template_id"`
	Report    []any   `json:"report_fragments"`
	Motion    []any   `json:"motion_fragments"`
	Fragments []any   `json:"fragments"`
}

// sampled is each item of the protocol as «name|sample id».
func (e *caseEnv) sampled(t *testing.T, protocol string) (out []string) {
	t.Helper()
	got := e.json(t, "head", "GET", e.protocolPath(protocol), "")
	for _, it := range decodeCase[struct {
		Items []sampledItem `json:"agenda_items"`
	}](t, got).Items {
		subject, sample := "-", "-"
		if it.Subject != nil {
			subject = *it.Subject
		}
		if it.Template != nil {
			sample = *it.Template
			if len(it.Report)+len(it.Motion)+len(it.Fragments) != 0 {
				t.Errorf("an item from a sample has texts: %+v", it)
			}
		}
		out = append(out, subject+"|"+sample)
	}
	return out
}

func TestSampleTexts(t *testing.T) {
	e := newLibEnv(t)
	wantProblem(t, "neither a note nor «Вирішили»", e.createTemplate(t, "head", e.a, sampleInput("Без тексту", "Розгляд.", "", "")), 422, "", "/context")
	wantProblem(t, "too long", e.createTemplate(t, "head", e.a, sampleInput("Довгий", strings.Repeat("а", 5001), "", "Так.")), 422, "", "/report")

	// A note is optional beside «Вирішили»; free variables and odd braces are words of the sample.
	const decision = "Оплатити {сума_рахунка_2} з причини {причина} { так }."
	x := e.sample(t, sampleInput("Оплата", " Надійшов рахунок. ", "", decision))
	if x.Context != "" || *x.Report != "Надійшов рахунок." || x.Motion != nil || *x.Decision != decision {
		t.Errorf("sample = %+v", x)
	}

	// Typed facts are asked about, each with its field.
	in := sampleInput("Ремонт за договором № 45", "ТОВ «Стара-Фірма».", "Доручити Тестенку Тарасу Івановичу.", "Оплатити 7 777,00 грн 12.03.2025.")
	in["context"] = "Було 300."
	for name, got := range map[string]caseResp{
		"create": e.createTemplate(t, "head", e.a, in),
		"save":   e.call(t, "head", "PUT", templatePath(e.a, x.ID, 1), in),
	} {
		wantProblem(t, name, got, 409, "governance.sample_facts_unconfirmed", "/name", "/context", "/report", "/motion", "/decision", "/decision")
		for _, words := range []string{"№ 45", "300", "ТОВ «Стара-Фірма»", "Тестенку Тарасу Івановичу", "7 777,00", "12.03.2025"} {
			if !strings.Contains(string(got.body), words) {
				t.Errorf("%s does not list %q: %s", name, words, got.body)
			}
		}
	}
	if got := e.templates(t, "head", e.a); len(got) != 1 || got[0].Revision != 1 {
		t.Fatalf("a refused save changed something: %+v", got)
	}
	saved := mustStatus(t, e.call(t, "head", "PUT", templatePath(e.a, x.ID, 1), confirmed(in)), 200)
	// Seen once: a change of anything else does not ask again, a change of a text does.
	in["facts_confirmed"], in["share_part"], in["share_whole"] = false, 1, 2
	saved = mustStatus(t, e.call(t, "head", "PUT", templatePath(e.a, x.ID, decodeCase[templateDoc](t, saved).Revision), in), 200)
	in["motion"] = "Інакше 5."
	got := e.call(t, "head", "PUT", templatePath(e.a, x.ID, decodeCase[templateDoc](t, saved).Revision), in)
	wantProblem(t, "a changed text", got, 409, "governance.sample_facts_unconfirmed", "/name", "/context", "/report", "/motion", "/decision", "/decision")
}

// AC-134: several samples give as many items, in order, or none.
func TestAddItemsFromSamples(t *testing.T) {
	e := newPollEnv(t)
	first := e.sample(t, sampleInput("Перший {причина}", "", "", "Так."))
	second := e.sample(t, sampleInput("Другий", "Розгляд.", "", "Ні."))
	p := e.newProtocol(t)

	for name, got := range map[string]caseResp{
		"unknown": e.addSamples(t, p, first.ID, uuid.NewString()),
		"missing": e.call(t, "head", "POST", e.protocolPath(p.ID)+"/agenda-items", map[string]any{"protocol_revision": p.Revision}),
	} {
		if got.status != http.StatusUnprocessableEntity || name == "unknown" && !strings.Contains(string(got.body), "/template_ids") {
			t.Errorf("%s: %d %s", name, got.status, got.body)
		}
	}
	if got := e.sampled(t, p.ID); !slices.Equal(got, []string{"-|-"}) {
		t.Fatalf("a refused add changed the protocol: %v", got)
	}

	p = wantPage(t, e.addSamples(t, p, second.ID, first.ID), http.StatusCreated)
	want := []string{"-|-", "Другий|" + second.ID, "Перший ___|" + first.ID}
	if got := e.sampled(t, p.ID); !slices.Equal(got, want) {
		t.Fatalf("items = %v, want %v", got, want)
	}
	p = wantPage(t, e.addSamples(t, p), http.StatusCreated)
	if got := e.sampled(t, p.ID); !slices.Equal(got, append(want, "-|-")) {
		t.Fatalf("an empty list adds one empty item: %v", got)
	}

	// A deleted sample takes only its name out of the items.
	before := e.readProtocol(t, p.ID)
	if res := e.deleteTemplate(t, "head", second); res.status != http.StatusNoContent {
		t.Fatalf("%d %s", res.status, res.body)
	}
	want[1] = "Другий|-"
	if got := e.sampled(t, p.ID); !slices.Equal(got, append(want, "-|-")) {
		t.Errorf("after the delete: %v", got)
	}
	if after := e.readProtocol(t, p.ID); after.Revision != before.Revision {
		t.Errorf("revision %d became %d", before.Revision, after.Revision)
	}
}

// AC-132: a sample of another association is no sample here, and only the board adds items.
func TestAddItemsFromSamplesIsScoped(t *testing.T) {
	e := newPollEnv(t)
	mine := e.sample(t, sampleInput("Мій", "", "", "Так."))
	p := e.newProtocol(t)
	aid := uuid.MustParse(e.a)
	e.seed(t, aid, func(_ context.Context, tx db.DBTX) {
		governancetest.Member(t, tx, aid, caseAuditorEmail, "auditor")
		governancetest.MemberTerm(t, tx, aid, rosterOperatorEmail, "member", time.Now().AddDate(-2, 0, 0), time.Now().AddDate(-1, 0, 0))
	})
	body := map[string]any{"protocol_revision": p.Revision, "template_ids": []string{mine.ID}}
	path := e.protocolPath(p.ID) + "/agenda-items"
	for who, code := range map[string]string{"auditor": "identity.board_only", "operator": "identity.not_current_member", "bhead": "identity.not_current_member"} {
		wantProblem(t, who, e.call(t, who, "POST", path, body), 403, code)
	}
	// B's board cannot reach A's sample through its own protocol.
	theirs := e.sample(t, sampleInput("Свій", "", "", "Так."))
	got := e.call(t, "bhead", "POST", strings.Replace(path, e.a, e.b, 1), map[string]any{"protocol_revision": 1, "template_ids": []string{theirs.ID}})
	if got.status != http.StatusNotFound {
		t.Errorf("A's protocol through B: %d %s", got.status, got.body)
	}
	if rows := e.rows(t, "agenda_items"); rows != 1 {
		t.Errorf("items = %d", rows)
	}
}

// The main risk of T51: an old sum, number, date, company and name of a sample that a model copied are reported and
// never stand unmarked. The next step puts «read the example, compose the sample» in front of the save.
func TestAnOldFactOfASampleStaysMarked(t *testing.T) {
	e := newPollEnv(t)
	const name = "Тестенку Тарасу Івановичу"
	old := []string{"7 777,00", "№ 45", "12.03.2025", "ТОВ «Стара-Фірма»", name}

	// save
	sample := e.sample(t, confirmed(sampleInput("Заміна насоса",
		"Надійшов рахунок {номер_рахунка} за договором № 45 від 12.03.2025, ТОВ «Стара-Фірма».",
		"Доручити "+name+" оплатити {сума_рахунка}.",
		"Оплатити {сума_рахунка} з причини {причина}, як минулого разу 7 777,00 грн.")))

	// proposal: the model copies every old fact
	doc := e.libAdd(t, "rakhunok.pdf", "")
	libOK(t, e.libSave(t, doc.ID, 0, map[string]any{"kind": "invoice", "number": "14", "total_kopiyky": 1260000}), 200)
	p := wantPage(t, e.addSamples(t, e.newProtocol(t), sample.ID), http.StatusCreated)
	p = wantPage(t, e.link(t, p, 1, doc.ID), http.StatusOK)
	got := proposed(t, e.propose(t, p, 1, map[string]any{"template_id": sample.ID, "description": "spilno-fake:old_facts"}))
	var reported []string
	for _, r := range got.Questions[0].Remarks {
		if r.Kind == "in_template" && r.Text != nil {
			reported = append(reported, strings.ReplaceAll(*r.Text, "\u00a0", " "))
		}
	}
	for _, fact := range old {
		if !slices.Contains(reported, fact) {
			t.Errorf("%q is not reported as of the sample: %v", fact, reported)
		}
	}

	marked := func(when, query string) {
		t.Helper()
		all, marks := e.shownPreview(t, p.ID, query)
		for _, fact := range old {
			bare := strings.NewReplacer(" ", "", "\u00a0", "").Replace(fact)
			if !strings.Contains(all, fact) || !strings.Contains(strings.ReplaceAll(marks[factFill], "\u00a0", ""), bare) {
				t.Errorf("%s: %q is not shown marked: %q\n%s", when, fact, marks[factFill], all)
			}
		}
		if strings.Contains(all, "{") {
			t.Errorf("%s: a variable is shown: %s", when, all)
		}
	}
	marked("offered", "?proposals=true")

	q := got.Questions[0] // one question: it is taken by saving it
	p = wantPage(t, e.wording(t, p, 1, map[string]any{
		"subject": "Заміна насоса", "proposal_id": got.ID, "report_fragments": q.Report, "motion_fragments": q.Motion, "fragments": q.Fragments,
	}), http.StatusOK)
	marked("taken", "")
	if res := e.deleteTemplate(t, "head", sample); res.status != http.StatusNoContent {
		t.Fatalf("%d %s", res.status, res.body)
	}
	marked("the sample deleted", "")
}

// AC-131: templates saved before samples keep their values, have no texts and are sent to the model as before.
func TestSampleMigrationKeepsTemplates(t *testing.T) {
	ctx := context.Background()
	_, owner, a, _ := testdb.NewTwoAssociationsWithOwner(t)
	sqlDB := stdlib.OpenDBFromPool(owner)
	t.Cleanup(func() { _ = sqlDB.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.DownTo(ctx, 76); err != nil {
		t.Fatalf("down to 76: %v", err)
	}
	assoc := uuid.MustParse(a)
	id := func() uuid.UUID { return uuid.Must(uuid.NewV7()) }
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := owner.Exec(ctx, query, args...); err != nil {
			t.Fatalf("seed %q: %v", query, err)
		}
	}
	member, meeting, protocol := id(), id(), id()
	exec(`INSERT INTO board_members (id, association_id) VALUES ($1, $2)`, member, assoc)
	exec(`INSERT INTO meetings (id, association_id, title, kind, held_at, ends_at, location, quorum_required)
		VALUES ($1, $2, 'Test meeting', 'REGULAR', now(), now() + interval '1 hour', 'Test hall', true)`, meeting, assoc)
	exec(`INSERT INTO protocols (id, association_id, meeting_id, state, revision, created_by_member_id)
		VALUES ($1, $2, $3, 'draft', 1, $4)`, protocol, assoc, meeting, member)
	exec(`INSERT INTO agenda_items (id, association_id, protocol_id, position) VALUES ($1, $2, $3, 1)`, id(), assoc, protocol)
	exec(`INSERT INTO decision_templates (id, association_id, revision, name, context, share_part, share_whole, changed_by_member_id)
		VALUES ($1, $2, 3, 'Test template', 'Test context', 1, 4, $3)`, id(), assoc, member)
	rows := func() (out string) {
		t.Helper()
		if err := owner.QueryRow(ctx, `SELECT jsonb_build_array(
			(SELECT jsonb_agg(to_jsonb(d) - '{report,motion,decision,example_file_id}'::text[]) FROM decision_templates d),
			(SELECT jsonb_agg(to_jsonb(i) - 'template_id') FROM agenda_items i))::text`).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	before := rows()
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	var filled int
	if err := owner.QueryRow(ctx, `SELECT (SELECT count(*) FROM decision_templates WHERE num_nonnulls(report, motion, decision, example_file_id) > 0)
		+ (SELECT count(*) FROM agenda_items WHERE template_id IS NOT NULL)`).Scan(&filled); err != nil {
		t.Fatal(err)
	}
	if after := rows(); after != before || filled != 0 {
		t.Errorf("rows = %s, want %s; filled %d", after, before, filled)
	}
}

// A vote frozen before layouts, a чернетка and a sample go down to before this feature's migrations and up again.
func TestLayoutMigrationsKeepTheVoteAndTheSample(t *testing.T) {
	ctx := context.Background()
	e := newPollEnv(t)
	in := sampleInput("Заміна насоса", "", "", "Так.")
	in["context"] = "Коли ламається насос."
	sample := e.sample(t, in)
	voting := e.inVote(t, "")
	draft := e.newProtocol(t)
	e.sql(t, `UPDATE poll_rounds SET frozen = frozen - 'layout'`)

	owner := e.pool.Config().ConnConfig.Copy()
	owner.User, owner.Password = "spilno", "spilno"
	sqlDB := stdlib.OpenDB(*owner)
	t.Cleanup(func() { _ = sqlDB.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.DownTo(ctx, 74); err != nil {
		t.Fatalf("down to 74: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	e.pool.Reset() // the plans of the dropped columns

	wantPage(t, e.addSamples(t, draft, sample.ID), http.StatusCreated)
	e.wantNumber(t, wantVoted(t, e.finishPoll(t, "head", voting, 1), http.StatusOK), 31)
}

func TestSamplesLogNoText(t *testing.T) {
	e := newPollEnv(t)
	logs := captureLog(t)
	const secret = "Таємниця"
	in := sampleInput(secret, secret+" 4 444,00", secret, secret+" {причина}")
	wantProblem(t, "unconfirmed", e.createTemplate(t, "head", e.a, in), 409, "governance.sample_facts_unconfirmed", "/report")
	x := e.sample(t, confirmed(in))
	p := wantPage(t, e.addSamples(t, e.newProtocol(t), x.ID), http.StatusCreated)
	proposed(t, e.propose(t, p, 1, map[string]any{"template_id": x.ID, "description": "Так."}))
	e.shownPreview(t, p.ID, "?proposals=true")
	if got := logs.String(); strings.Contains(got, secret) || strings.Contains(got, "4 444") {
		t.Errorf("the log holds a sample's text: %s", got)
	}
}
