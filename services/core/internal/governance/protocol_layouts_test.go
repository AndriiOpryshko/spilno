package governance_test

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/pdf/pdftext"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// The layouts of an association (board-protocol T51: US-20, AC-127 to AC-130, AC-132, ADR-0025).

type layoutDoc struct {
	ID           string `json:"id"`
	Revision     int    `json:"revision"`
	Name         string `json:"name"`
	Body         string `json:"body"`
	IsDefault    bool   `json:"is_default"`
	UsedByDrafts int    `json:"used_by_drafts"`
	ExampleFile  *struct {
		ID string `json:"id"`
	} `json:"example_file"`
}

// layoutBody is a valid layout that says which one it is: «Вигляд <mark>» stands on every page.
func layoutBody(mark string) string { return "Вигляд " + mark + "\n\n" + domain.StandardLayout }

func layoutInput(name, body string, isDefault bool) map[string]any {
	return map[string]any{"name": name, "body": body, "is_default": isDefault, "facts_confirmed": false}
}

func layoutsPath(assoc string) string {
	return "/governance/associations/" + assoc + "/protocol-layouts"
}

func layoutPath(assoc, id string, revision int) string {
	return layoutsPath(assoc) + "/" + id + "?revision=" + strconv.Itoa(revision)
}

func (e *caseEnv) addLayout(t *testing.T, name, mark string, isDefault bool) layoutDoc {
	t.Helper()
	got := e.call(t, "head", "POST", layoutsPath(e.a), layoutInput(name, layoutBody(mark), isDefault))
	return decodeCase[layoutDoc](t, mustStatus(t, got, http.StatusCreated))
}

func (e *caseEnv) saveLayout(t *testing.T, l layoutDoc, body string, isDefault bool) caseResp {
	t.Helper()
	return e.call(t, "head", "PUT", layoutPath(e.a, l.ID, l.Revision), layoutInput(l.Name, body, isDefault))
}

func (e *caseEnv) layouts(t *testing.T, as string) []layoutDoc {
	t.Helper()
	got := mustStatus(t, e.json(t, as, "GET", layoutsPath(e.a), ""), http.StatusOK)
	list := decodeCase[struct {
		Items        []layoutDoc `json:"items"`
		StandardBody string      `json:"standard_body"`
	}](t, got)
	if list.StandardBody != domain.StandardLayout {
		t.Errorf("standard_body = %q", list.StandardBody)
	}
	return list.Items
}

func defaults(list []layoutDoc) (out []string) {
	for _, l := range list {
		if l.IsDefault {
			out = append(out, l.Name)
		}
	}
	return out
}

func (e *caseEnv) pick(t *testing.T, as, protocol string, revision int, layout any) caseResp {
	t.Helper()
	return e.call(t, as, "PUT", e.protocolPath(protocol)+"/layout", map[string]any{"protocol_revision": revision, "layout_id": layout})
}

type picked struct {
	voted
	LayoutID *string `json:"layout_id"`
}

func wantPicked(t *testing.T, got caseResp) picked {
	t.Helper()
	return decodeCase[picked](t, mustStatus(t, got, http.StatusOK))
}

func (e *caseEnv) samplePreview(t *testing.T, as string, in map[string]any) caseResp {
	t.Helper()
	body := map[string]any{"layout_body": nil, "layout_id": nil, "report": nil, "motion": nil, "decision": nil}
	for k, v := range in {
		body[k] = v
	}
	return e.call(t, as, "POST", "/governance/associations/"+e.a+"/sample-previews", body)
}

func words(t *testing.T, got caseResp) string {
	t.Helper()
	mustStatus(t, got, http.StatusOK)
	var lines []string
	for _, page := range pdftext.Pages(t, got.body) {
		lines = append(lines, pdftext.Lines(page)...)
	}
	return strings.Join(strings.Fields(strings.ReplaceAll(strings.Join(lines, " "), "\u00a0", " ")), " ")
}

// wantLayout fails unless the preview of the чернетка is printed by the layout with the mark, "" for the standard one.
func (e *caseEnv) wantLayout(t *testing.T, protocol, mark string) {
	t.Helper()
	all, _ := e.shownPreview(t, protocol, "")
	if mark == "" && strings.Contains(all, "Вигляд ") || mark != "" && !strings.Contains(all, "Вигляд "+mark) {
		t.Errorf("want layout %q: %s", mark, all)
	}
}

// AC-127, AC-129.
func TestProtocolLayouts(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	if got := e.layouts(t, "head"); len(got) != 0 {
		t.Fatalf("a new association has %v", got)
	}
	e.wantLayout(t, p.ID, "")

	first := e.addLayout(t, "  Перший  ", "ПЕРШИЙ", true)
	if first.Name != "Перший" || first.Revision != 1 || !first.IsDefault || first.ExampleFile != nil || first.UsedByDrafts != 0 {
		t.Fatalf("created = %+v", first)
	}
	e.wantLayout(t, p.ID, "ПЕРШИЙ")
	second := e.addLayout(t, "Другий", "ДРУГИЙ", false)
	e.wantLayout(t, p.ID, "ПЕРШИЙ")

	// The new default takes the place of the old one, whose revision moves so that a form open on it cannot take it back.
	second = decodeCase[layoutDoc](t, mustStatus(t, e.saveLayout(t, second, second.Body, true), 200))
	list := e.layouts(t, "head")
	if !slices.Equal(defaults(list), []string{"Другий"}) || list[0].Revision != 2 {
		t.Fatalf("list = %+v", list)
	}
	wantProblem(t, "stale", e.saveLayout(t, first, first.Body, true), 409, "governance.layout_conflict")
	wantProblem(t, "stale delete", e.json(t, "head", "DELETE", layoutPath(e.a, first.ID, 1), ""), 409, "governance.layout_conflict")
	wantProblem(t, "unknown", e.json(t, "head", "DELETE", layoutPath(e.a, uuid.NewString(), 1), ""), 404, "")
	e.wantLayout(t, p.ID, "ДРУГИЙ")

	// A save that changes nothing keeps the revision.
	same := decodeCase[layoutDoc](t, mustStatus(t, e.saveLayout(t, second, second.Body, true), 200))
	if same.Revision != second.Revision {
		t.Errorf("no-op: %+v", same)
	}

	got := wantPicked(t, e.pick(t, "head", p.ID, p.Revision, first.ID))
	if got.LayoutID == nil || *got.LayoutID != first.ID || got.Revision != p.Revision+1 {
		t.Fatalf("picked = %+v", got)
	}
	e.wantLayout(t, p.ID, "ПЕРШИЙ")
	wantProblem(t, "stale pick", e.pick(t, "head", p.ID, p.Revision, nil), 409, "governance.draft_revision_conflict")
	wantProblem(t, "unknown layout", e.pick(t, "head", p.ID, got.Revision, uuid.NewString()), 422, "", "/layout_id")
	if again := wantPicked(t, e.pick(t, "head", p.ID, got.Revision, first.ID)); again.Revision != got.Revision {
		t.Errorf("the same pick made revision %d", again.Revision)
	}
	if used := e.layouts(t, "head"); used[0].UsedByDrafts != 1 || used[1].UsedByDrafts != 0 {
		t.Errorf("used_by_drafts = %+v", used)
	}

	// The deleted one's чернетка follows the default again.
	mustStatus(t, e.json(t, "head", "DELETE", layoutPath(e.a, first.ID, 2), ""), http.StatusNoContent)
	after := wantPicked(t, e.call(t, "head", "GET", e.protocolPath(p.ID), nil))
	if after.LayoutID != nil || after.Revision != got.Revision {
		t.Fatalf("after the deletion = %+v", after)
	}
	e.wantLayout(t, p.ID, "ДРУГИЙ")
	back := wantPicked(t, e.pick(t, "head", p.ID, after.Revision, nil))
	if back.Revision != after.Revision {
		t.Errorf("nil over nil made a revision")
	}
}

// AC-128.
func TestProtocolLayoutInvalid(t *testing.T) {
	e := newPollEnv(t)
	bad := layoutInput("   ", "Лише {щось} {назва_осбб} 1 234,00 грн", false)
	got := e.call(t, "head", "POST", layoutsPath(e.a), bad)
	mustStatus(t, got, 422)
	if got.code() != "governance.layout_invalid" || got.pointers()[0] != "/name" || len(got.pointers()) < 9 {
		t.Errorf("an invalid layout with a typed sum: %d %s", got.status, got.body)
	}
	long := layoutInput("x", domain.StandardLayout+strings.Repeat("а", 10000), false)
	mustStatus(t, e.call(t, "head", "POST", layoutsPath(e.a), long), 422)
	only := layoutInput("   ", domain.StandardLayout, false)
	wantProblem(t, "blank name", e.call(t, "head", "POST", layoutsPath(e.a), only), 422, "", "/name")

	l := e.addLayout(t, "Добрий", "Д", false)
	wantProblem(t, "saved broken", e.saveLayout(t, l, "{назва_осбб}", false), 422, "governance.layout_invalid")
	if e.rows(t, "protocol_layouts") != 1 {
		t.Error("a refused layout was kept")
	}

	wantProblem(t, "preview of a broken one", e.samplePreview(t, "head", map[string]any{"layout_body": "{назва_осбб}"}), 422, "governance.layout_invalid")
	wantProblem(t, "preview of an unknown one", e.samplePreview(t, "head", map[string]any{"layout_id": uuid.NewString()}), 422, "", "/layout_id")
}

// AC-123.
func TestProtocolLayoutTypedFacts(t *testing.T) {
	e := newPollEnv(t)
	// The standard one asks nothing.
	mustStatus(t, e.call(t, "head", "POST", layoutsPath(e.a), layoutInput("Стандартний", domain.StandardLayout, false)), 201)

	body := layoutBody("Ф") + "\nСплачено **1 234,00** грн.\nГолова Тестенко Т.Т. {головуючий}"
	in := layoutInput("Факти", body, false)
	got := e.call(t, "head", "POST", layoutsPath(e.a), in)
	wantProblem(t, "unconfirmed", got, 409, "governance.sample_facts_unconfirmed", "/body", "/body")
	for _, want := range []string{`"1 234,00"`, `"Тестенко Т.Т."`} {
		if !strings.Contains(string(got.body), want) {
			t.Errorf("no %s in %s", want, got.body)
		}
	}
	in["facts_confirmed"] = true
	l := decodeCase[layoutDoc](t, mustStatus(t, e.call(t, "head", "POST", layoutsPath(e.a), in), 201))
	// Making it the default changes no text, so nothing is asked; a changed text asks again.
	l = decodeCase[layoutDoc](t, mustStatus(t, e.saveLayout(t, l, l.Body, true), 200))
	wantProblem(t, "changed body", e.saveLayout(t, l, l.Body+"\nще", true), 409, "governance.sample_facts_unconfirmed")
}

// AC-127: ten, also when two ask for the last place at once; one default, also when two take it at once.
func TestProtocolLayoutLimitAndDefaultUnderConcurrency(t *testing.T) {
	e := newPollEnv(t)
	for i := range 9 {
		e.addLayout(t, "В"+strconv.Itoa(i), "В", false)
	}
	for range 5 {
		var one, two caseResp
		in := layoutInput("Десятий", domain.StandardLayout, true)
		both2(func() { one = e.call(t, "head", "POST", layoutsPath(e.a), in) },
			func() { two = e.call(t, "head", "POST", layoutsPath(e.a), in) })
		if one.status == http.StatusConflict {
			one, two = two, one
		}
		mustStatus(t, one, 201)
		wantProblem(t, "the 11th", two, 409, "governance.layout_limit_reached")
		if n := e.rows(t, "protocol_layouts"); n != 10 {
			t.Fatalf("layouts = %d", n)
		}
		e.sql(t, `DELETE FROM protocol_layouts WHERE name = 'Десятий'`)
	}
	for range 10 {
		now := e.layouts(t, "head")
		var one, two caseResp
		both2(func() { one = e.saveLayout(t, now[0], now[0].Body, true) },
			func() { two = e.saveLayout(t, now[1], now[1].Body, true) })
		// The later one either takes the default or lost it its revision.
		for _, got := range []caseResp{one, two} {
			if got.status != 200 && got.code() != "governance.layout_conflict" {
				t.Fatalf("%d %s", got.status, got.body)
			}
		}
		if d := defaults(e.layouts(t, "head")); len(d) != 1 {
			t.Fatalf("defaults = %v", d)
		}
		e.sql(t, `UPDATE protocol_layouts SET is_default = false`)
	}
}

// AC-129: a deleted layout changes nothing of a voted or signed protocol.
func TestDeletingALayoutLeavesVotedAndSignedProtocols(t *testing.T) {
	e := newPollEnv(t)
	l := e.addLayout(t, "Обраний", "ОБРАНИЙ", false)
	vote := func() picked {
		p, _ := e.readyToVote(t)
		p2 := wantPicked(t, e.pick(t, "head", p.ID, p.Revision, l.ID))
		return picked{voted: wantVoted(t, e.startPoll(t, p2.voted), http.StatusCreated)}
	}
	voting, signed := vote(), vote()
	e.sql(t, `UPDATE protocols SET state = 'signed' WHERE id = $1`, signed.ID)
	draft := e.newProtocol(t)
	wantPicked(t, e.pick(t, "head", draft.ID, draft.Revision, l.ID))
	if used := e.layouts(t, "head"); used[0].UsedByDrafts != 1 {
		t.Errorf("used_by_drafts counts more than чернетки: %+v", used)
	}
	read := func(id string) string {
		p := wantPicked(t, e.call(t, "head", "GET", e.protocolPath(id), nil))
		p.LayoutID = nil
		return libMarshal(t, p)
	}
	before := []string{read(voting.ID), read(signed.ID), e.frozen(t)}

	mustStatus(t, e.json(t, "head", "DELETE", layoutPath(e.a, l.ID, 1), ""), http.StatusNoContent)

	for i, now := range []string{read(voting.ID), read(signed.ID), e.frozen(t)} {
		if now != before[i] {
			t.Errorf("changed %d:\n%s\n%s", i, before[i], now)
		}
	}
}

// AC-130: the vote keeps the layout it started with; after a return the current one is used.
func TestVoteKeepsItsLayout(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	l := e.addLayout(t, "Типовий", "СТАРИЙ", true)
	voting := wantVoted(t, e.startPoll(t, p), http.StatusCreated)
	if !strings.Contains(e.frozen(t), "Вигляд СТАРИЙ") {
		t.Fatalf("not frozen: %s", e.frozen(t))
	}
	l = decodeCase[layoutDoc](t, mustStatus(t, e.saveLayout(t, l, layoutBody("НОВИЙ"), true), 200))
	done := wantVoted(t, e.finishPoll(t, "head", voting, 1), http.StatusOK)
	for _, c := range done.Copies {
		if all, _ := e.pdfText(t, c.File.ID); !strings.Contains(all, "Вигляд СТАРИЙ") || strings.Contains(all, "НОВИЙ") {
			t.Errorf("a PDF of the vote: %s", all)
		}
	}
	back := wantVoted(t, e.returnPoll(t, done), http.StatusOK)
	e.wantLayout(t, back.ID, "НОВИЙ")
	again := wantVoted(t, e.startPoll(t, back), http.StatusCreated)
	if all, _ := e.pdfText(t, again.Copies[0].File.ID); !strings.Contains(all, "Вигляд НОВИЙ") {
		t.Errorf("after the return: %s", all)
	}
	mustStatus(t, e.json(t, "head", "DELETE", layoutPath(e.a, l.ID, l.Revision), ""), http.StatusNoContent)
	if all, _ := e.pdfText(t, again.Copies[0].File.ID); !strings.Contains(all, "Вигляд НОВИЙ") {
		t.Errorf("after the deletion: %s", all)
	}
}

// A layout or default changed between the layout of the PDF and its transaction refuses the press and leaves no file.
func TestStartPollRoundWhileTheLayoutChanges(t *testing.T) {
	for name, change := range map[string]func(t *testing.T, e *caseEnv, l layoutDoc){
		"changed": func(t *testing.T, e *caseEnv, l layoutDoc) {
			mustStatus(t, e.saveLayout(t, l, layoutBody("Інший"), true), 200)
		},
		"deleted": func(t *testing.T, e *caseEnv, l layoutDoc) {
			mustStatus(t, e.json(t, "head", "DELETE", layoutPath(e.a, l.ID, l.Revision), ""), 204)
		},
		"another default": func(t *testing.T, e *caseEnv, _ layoutDoc) { e.addLayout(t, "Другий", "ДРУГИЙ", true) },
	} {
		t.Run(name, func(t *testing.T) {
			e := newPollEnv(t)
			p, _ := e.readyToVote(t)
			l := e.addLayout(t, "Типовий", "Т", true)
			stored := e.files.stored()
			e.files.onUpload = func() {
				e.files.onUpload = nil
				change(t, e, l)
			}
			wantProblem(t, name, e.startPoll(t, p), 409, "governance.draft_revision_conflict")
			p = e.noPDF(t, p, stored)
			wantVoted(t, e.startPoll(t, p), http.StatusCreated)
		})
	}
}

// AC-122, AC-127: the sample preview shows a whole invented protocol, marks typed facts and writes nothing.
func TestPreviewSample(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	all := words(t, e.samplePreview(t, "head", nil))
	for _, want := range []string{pollAssociation, pollIBAN, "Test User", "(приклад)", "Питання № 2.", "Вирішили:"} {
		if !strings.Contains(all, want) {
			t.Errorf("no %q: %s", want, all)
		}
	}
	if strings.Contains(all, pollSubject) {
		t.Errorf("a real protocol's words: %s", all)
	}

	got := e.samplePreview(t, "head", map[string]any{
		"layout_body": layoutBody("Ч") + "\nАдреса 7 000,00 грн",
		"report":      "Надійшов рахунок {номер_рахунка}.", "decision": "Сплатити {сума_рахунка_2}, а торік 1 234,00 грн.",
	})
	all = words(t, got)
	for _, want := range []string{"Вигляд Ч", "{номер_рахунка}", "{сума_рахунка_2}"} {
		if !strings.Contains(all, want) {
			t.Errorf("no %q: %s", want, all)
		}
	}
	if marked := pdftext.Marked(t, got.body)[factFill]; marked != "7000,001234,00" && marked != "1234,007000,00" {
		t.Errorf("marked = %q", marked)
	}
	l := e.addLayout(t, "Збережений", "ЗБ", true)
	before := e.stored(t, p.ID)
	for name, in := range map[string]map[string]any{"the default": nil, "a saved one": {"layout_id": l.ID}} {
		if all := words(t, e.samplePreview(t, "head", in)); !strings.Contains(all, "Вигляд ЗБ") {
			t.Errorf("%s: %s", name, all)
		}
	}
	if e.stored(t, p.ID) != before || e.rows(t, "protocol_layouts") != 1 {
		t.Error("the preview wrote something")
	}
	e.sql(t, `DELETE FROM association_settings`)
	mustStatus(t, e.samplePreview(t, "head", nil), 200)
}

// AC-132.
func TestProtocolLayoutRoles(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	l := e.addLayout(t, "Свій", "СВІЙ", false)
	aid := uuid.MustParse(e.a)
	e.seed(t, aid, func(_ context.Context, tx db.DBTX) {
		governancetest.Member(t, tx, aid, caseAuditorEmail, "auditor")
		governancetest.MemberTerm(t, tx, aid, rosterOperatorEmail, "member", time.Now().AddDate(-2, 0, 0), time.Now().AddDate(-1, 0, 0))
	})
	writes := func(as, assoc string) map[string]caseResp {
		return map[string]caseResp{
			"create": e.call(t, as, "POST", layoutsPath(assoc), layoutInput("x", domain.StandardLayout, false)),
			"save":   e.call(t, as, "PUT", layoutPath(assoc, l.ID, 1), layoutInput("x", domain.StandardLayout, false)),
			"delete": e.json(t, as, "DELETE", layoutPath(assoc, l.ID, 1), ""),
			"pick": e.call(t, as, "PUT", protocolsPath(assoc)+"/"+p.ID+"/layout",
				map[string]any{"protocol_revision": p.Revision, "layout_id": l.ID}),
		}
	}
	if got := e.layouts(t, "auditor"); len(got) != 1 {
		t.Errorf("the ревізор reads %+v", got)
	}
	words(t, e.samplePreview(t, "auditor", nil))
	for who, code := range map[string]string{"auditor": "identity.board_only", "operator": "identity.not_current_member", "bhead": "identity.not_current_member"} {
		for name, got := range writes(who, e.a) {
			wantProblem(t, who+" "+name, got, 403, code)
		}
	}
	wantProblem(t, "former lists", e.json(t, "operator", "GET", layoutsPath(e.a), ""), 403, "identity.not_current_member")
	wantProblem(t, "former previews", e.samplePreview(t, "operator", nil), 403, "identity.not_current_member")

	// The other association sees nothing of it, in its own paths either.
	bPath := layoutsPath(e.b)
	if got := e.json(t, "bhead", "GET", bPath, ""); got.status != 200 || strings.Contains(string(got.body), l.ID) {
		t.Errorf("B lists %d %s", got.status, got.body)
	}
	wantProblem(t, "B saves", e.call(t, "bhead", "PUT", layoutPath(e.b, l.ID, 1), layoutInput("x", domain.StandardLayout, false)), 404, "")
	wantProblem(t, "B deletes", e.json(t, "bhead", "DELETE", layoutPath(e.b, l.ID, 1), ""), 404, "")
	wantProblem(t, "B previews", e.call(t, "bhead", "POST", "/governance/associations/"+e.b+"/sample-previews",
		map[string]any{"layout_body": nil, "layout_id": l.ID, "report": nil, "motion": nil, "decision": nil}), 422, "", "/layout_id")
}

// Disabled: nothing of the layouts, not even the preview the ревізор may ask for.
func TestProtocolLayoutsOfADisabledAssociation(t *testing.T) {
	e := newPollEnv(t)
	e.sql(t, `UPDATE associations SET state = 'disabled' WHERE id = $1`, e.a)
	wantProblem(t, "list", e.json(t, "head", "GET", layoutsPath(e.a), ""), 403, "identity.association_disabled")
	wantProblem(t, "preview", e.samplePreview(t, "head", nil), 403, "identity.association_disabled")
}

// No log line holds a layout's or a sample's text.
func TestProtocolLayoutsLogNoText(t *testing.T) {
	e := newPollEnv(t)
	logs := captureLog(t)
	const secret = "Таємний-Тестенко"
	in := layoutInput(secret, layoutBody(secret)+"\n1 234,00 грн", false)
	mustStatus(t, e.call(t, "head", "POST", layoutsPath(e.a), in), 409)
	in["facts_confirmed"] = true
	l := decodeCase[layoutDoc](t, mustStatus(t, e.call(t, "head", "POST", layoutsPath(e.a), in), 201))
	mustStatus(t, e.saveLayout(t, l, secret, false), 422)
	mustStatus(t, e.samplePreview(t, "head", map[string]any{"report": secret}), 200)
	mustStatus(t, e.samplePreview(t, "head", map[string]any{"layout_body": secret}), 422)
	mustStatus(t, e.json(t, "head", "DELETE", layoutPath(e.a, l.ID, 1), ""), 204)
	if strings.Contains(logs.String(), "Таємний") || strings.Contains(logs.String(), "1 234") {
		t.Errorf("the log holds a text: %s", logs.String())
	}
}

// Every change of a layout stands in the history with old and new text in full; a save without a change writes nothing.
func TestHistoryProtocolLayouts(t *testing.T) {
	e := newHistoryEnv(t)
	create := func(name, body string, isDefault bool) layoutDoc {
		return decodeCase[layoutDoc](t, mustStatus(t, e.call(t, "head", "POST", layoutsPath(e.a), layoutInput(name, body, isDefault)), 201))
	}
	one, two := layoutBody("АЛЬФА"), layoutBody("БЕТА")
	first := create("Перший", one, true)
	second := create("Другий", two, true)
	before := e.rows(t, "change_records")
	mustStatus(t, e.saveLayout(t, second, two, true), 200)
	mustStatus(t, e.saveLayout(t, first, one, false), 409)
	if after := e.rows(t, "change_records"); after != before {
		t.Errorf("nothing changed, yet %d records", after-before)
	}
	second = decodeCase[layoutDoc](t, mustStatus(t, e.saveLayout(t, second, one, true), 200))
	mustStatus(t, e.json(t, "head", "DELETE", layoutPath(e.a, second.ID, second.Revision), ""), 204)
	wantLines(t, e.history(t)[:5],
		"layout deleted Другий"+byHead+"{layout_name Другий>-; layout_body "+one+">-; layout_default true>-}",
		"layout changed Другий"+byHead+"{layout_body "+two+">"+one+"}",
		"layout created Другий"+byHead+"{layout_name ->Другий; layout_body ->"+two+"; layout_default ->true}",
		"layout changed Перший"+byHead+"{layout_default true>-}",
		"layout created Перший"+byHead+"{layout_name ->Перший; layout_body ->"+one+"; layout_default ->true}",
	)
}
