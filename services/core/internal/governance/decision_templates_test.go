package governance_test

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// Decision templates (board-protocol T48: AC-86, AC-90, AC-91, AC-94; ADR-0023).

type templateDoc struct {
	ID            string  `json:"id"`
	Revision      int     `json:"revision"`
	Name          string  `json:"name"`
	Context       string  `json:"context"`
	Report        *string `json:"report"`
	Motion        *string `json:"motion"`
	Decision      *string `json:"decision"`
	SharePart     *int64  `json:"share_part"`
	ShareWhole    *int64  `json:"share_whole"`
	BasisDocument *struct {
		ID     string `json:"id"`
		UsedIn []struct {
			ProtocolID string `json:"protocol_id"`
		} `json:"used_in"`
	} `json:"basis_document"`
	ChangedBy string `json:"changed_by_member_id"`
}

type templateList struct {
	Items []templateDoc `json:"items"`
}

func templatesPath(assoc string) string {
	return "/governance/associations/" + assoc + "/decision-templates"
}

func templatePath(assoc, id string, revision int) string {
	return templatesPath(assoc) + "/" + id + "?revision=" + strconv.Itoa(revision)
}

// templateInput is a valid body; a non-empty basis comes with the areas.
func templateInput(name, basis string) map[string]any {
	in := map[string]any{"name": name, "context": "Платить управляюча компанія", "report": nil, "motion": nil, "decision": nil,
		"facts_confirmed": true, "share_part": nil, "share_whole": nil, "basis_document_id": nil}
	if basis != "" {
		in["share_part"], in["share_whole"], in["basis_document_id"] = 400000, 5000000, basis
	}
	return in
}

func (e *caseEnv) createTemplate(t *testing.T, as, assoc string, in map[string]any) caseResp {
	t.Helper()
	return e.call(t, as, "POST", templatesPath(assoc), in)
}

func (e *caseEnv) mustTemplate(t *testing.T, name, basis string) templateDoc {
	t.Helper()
	got := e.createTemplate(t, "head", e.a, templateInput(name, basis))
	if got.status != http.StatusCreated {
		t.Fatalf("create: %d %s", got.status, got.body)
	}
	return decodeCase[templateDoc](t, got)
}

func (e *caseEnv) templates(t *testing.T, as, assoc string) []templateDoc {
	t.Helper()
	got := e.json(t, as, "GET", templatesPath(assoc), "")
	if got.status != http.StatusOK {
		t.Fatalf("list: %d %s", got.status, got.body)
	}
	e.noStorageIDs(t, "templates", got)
	return decodeCase[templateList](t, got).Items
}

func templateNames(list []templateDoc) (out []string) {
	for _, x := range list {
		out = append(out, x.Name)
	}
	return out
}

func (e *caseEnv) deleteTemplate(t *testing.T, as string, x templateDoc) caseResp {
	t.Helper()
	return e.json(t, as, "DELETE", templatePath(e.a, x.ID, x.Revision), "")
}

func TestDecisionTemplates(t *testing.T) {
	e := newLibEnv(t)
	if got := e.templates(t, "head", e.a); len(got) != 0 {
		t.Fatalf("a new association has %v", got)
	}

	in := templateInput("  Спільні витрати \n", "")
	in["share_part"], in["share_whole"] = 400000, 5000000
	got := e.createTemplate(t, "head", e.a, in)
	if got.status != http.StatusCreated {
		t.Fatalf("create: %d %s", got.status, got.body)
	}
	first := decodeCase[templateDoc](t, got)
	if first.Name != "Спільні витрати" || first.Revision != 1 || *first.SharePart != 400000 || *first.ShareWhole != 5000000 ||
		first.BasisDocument != nil || first.ChangedBy != e.headA.String() {
		t.Errorf("created = %+v", first)
	}
	e.mustTemplate(t, "Друге", "")

	saved := e.call(t, "head", "PUT", templatePath(e.a, first.ID, 1), templateInput("Інша назва", ""))
	if saved.status != http.StatusOK {
		t.Fatalf("save: %d %s", saved.status, saved.body)
	}
	if x := decodeCase[templateDoc](t, saved); x.Revision != 2 || x.Name != "Інша назва" || x.SharePart != nil || x.ShareWhole != nil {
		t.Errorf("saved = %+v", x)
	}
	// Oldest first, and a change keeps the place.
	if names := templateNames(e.templates(t, "head", e.a)); !slices.Equal(names, []string{"Інша назва", "Друге"}) {
		t.Errorf("list = %v", names)
	}

	wantProblem(t, "stale save", e.call(t, "head", "PUT", templatePath(e.a, first.ID, 1), templateInput("Затерти", "")), 409, "governance.template_conflict")
	wantProblem(t, "stale delete", e.deleteTemplate(t, "head", first), 409, "governance.template_conflict")
	if list := e.templates(t, "head", e.a); len(list) != 2 || list[0].Name != "Інша назва" || list[0].Revision != 2 {
		t.Errorf("after the refusals = %+v", list)
	}
	first.Revision = 2
	if got := e.deleteTemplate(t, "head", first); got.status != http.StatusNoContent {
		t.Fatalf("delete: %d %s", got.status, got.body)
	}
	if n := e.rows(t, "decision_templates"); n != 1 {
		t.Errorf("rows = %d, want 1", n)
	}
	wantProblem(t, "delete again", e.deleteTemplate(t, "head", first), 404, "")
	wantProblem(t, "save a deleted one", e.call(t, "head", "PUT", templatePath(e.a, first.ID, 2), templateInput("x", "")), 404, "")
}

func TestDecisionTemplateInvalid(t *testing.T) {
	e := newLibEnv(t)
	x := e.mustTemplate(t, "Було", "")
	in := map[string]any{"name": " ", "context": "a\x00", "report": nil, "motion": nil, "decision": nil, "facts_confirmed": false, "share_part": 2, "share_whole": 1, "basis_document_id": uuid.NewString()}
	for name, got := range map[string]caseResp{
		"create": e.createTemplate(t, "head", e.a, in),
		"save":   e.call(t, "head", "PUT", templatePath(e.a, x.ID, 1), in),
	} {
		wantProblem(t, name, got, 422, "", "/name", "/context", "/share_part", "/basis_document_id")
	}
	// Another association's document is refused in the same words as a missing one.
	missing := uuid.NewString()
	foreign := e.createTemplate(t, "head", e.a, templateInput("x", e.foreignDoc.String()))
	unknown := e.createTemplate(t, "head", e.a, templateInput("x", missing))
	wantProblem(t, "foreign basis", foreign, 422, "", "/basis_document_id")
	if string(foreign.body) != string(unknown.body) {
		t.Errorf("foreign = %s, missing = %s, want the same", foreign.body, unknown.body)
	}
	if list := e.templates(t, "head", e.a); len(list) != 1 || list[0].Name != "Було" || list[0].Revision != 1 {
		t.Errorf("after the refusals = %+v", list)
	}
}

func TestDecisionTemplateLimit(t *testing.T) {
	e := newLibEnv(t)
	for i := range 19 {
		e.mustTemplate(t, fmt.Sprintf("Шаблон %d", i), "")
	}
	for range 10 {
		var one, two caseResp
		both2(func() { one = e.createTemplate(t, "head", e.a, templateInput("a", "")) },
			func() { two = e.createTemplate(t, "head", e.a, templateInput("b", "")) })
		if one.status == http.StatusConflict {
			one, two = two, one
		}
		if one.status != http.StatusCreated {
			t.Fatalf("neither creation succeeded: %d %s", one.status, one.body)
		}
		wantProblem(t, "the 21st", two, 409, "governance.template_limit_reached")
		if n := e.rows(t, "decision_templates"); n != 20 {
			t.Fatalf("templates = %d, want 20", n)
		}
		e.sql(t, `DELETE FROM decision_templates WHERE name IN ('a', 'b')`)
	}
}

func TestDecisionTemplateBasisDocument(t *testing.T) {
	e := newPageEnv(t)
	v1 := e.libAdd(t, "v1.pdf", "")
	x := e.mustTemplate(t, "Частка", v1.ID)
	if x.BasisDocument == nil || x.BasisDocument.ID != v1.ID {
		t.Fatalf("basis = %+v, want %s", x.BasisDocument, v1.ID)
	}
	v2 := e.libAdd(t, "v2.pdf", v1.ID)
	p := e.addPageItem(t, e.newProtocol(t))
	p = wantPage(t, e.link(t, p, 0, v2.ID), http.StatusOK)

	list := e.templates(t, "head", e.a)
	if b := list[0].BasisDocument; b == nil || b.ID != v2.ID || len(b.UsedIn) != 1 || b.UsedIn[0].ProtocolID != p.ID {
		t.Errorf("basis = %+v, want the newest version %s used in %s", b, v2.ID, p.ID)
	}
	e.sql(t, `DELETE FROM agenda_item_documents`)
	for _, id := range []string{v1.ID, v2.ID} {
		wantProblem(t, "delete the basis", e.libDelete(t, id), 409, "governance.document_in_use")
	}
	if got := e.call(t, "head", "PUT", templatePath(e.a, x.ID, 1), templateInput("Частка", "")); got.status != http.StatusOK {
		t.Fatalf("let go: %d %s", got.status, got.body)
	}
	wantDeleted(t, e.libDelete(t, v1.ID))
}

// A deleted template lets its document go.
func TestDecisionTemplateDeletedLetsTheDocumentGo(t *testing.T) {
	e := newLibEnv(t)
	d := e.libAdd(t, "a.pdf", "")
	x := e.mustTemplate(t, "Частка", d.ID)
	wantProblem(t, "delete the basis", e.libDelete(t, d.ID), 409, "governance.document_in_use")
	if got := e.deleteTemplate(t, "head", x); got.status != http.StatusNoContent {
		t.Fatalf("delete: %d %s", got.status, got.body)
	}
	wantDeleted(t, e.libDelete(t, d.ID))
}

func TestDecisionTemplateBasisOfACaseDocument(t *testing.T) {
	e := newLibEnv(t)
	c := e.mustCreate(t, "head", e.a, caseTitle1)
	d := decodeCase[caseDoc](t, e.upload(t, "head", e.a, c.ID, "a.pdf", "application/pdf", casePDF, nil))
	x := e.mustTemplate(t, "Частка", d.ID)
	wantProblem(t, "delete the case", e.json(t, "head", "DELETE", caseBase(e.a)+"/"+c.ID, ""), 409, "governance.case_in_use")
	if n := e.rows(t, "case_documents"); n != 1 {
		t.Errorf("documents = %d, want 1", n)
	}
	e.deleteTemplate(t, "head", x)
	if got := e.json(t, "head", "DELETE", caseBase(e.a)+"/"+c.ID, ""); got.status != http.StatusNoContent {
		t.Errorf("delete the case: %d %s", got.status, got.body)
	}
}

func TestDecisionTemplateBasisIsNotSplit(t *testing.T) {
	e := newLibEnv(t)
	d := e.twoPages(t)
	x := e.mustTemplate(t, "Частка", d.id)
	e.refused(t, "a split", func() caseResp { return e.split(t, d) }, 409, "governance.document_in_use")
	e.deleteTemplate(t, "head", x)
	if got := e.split(t, d); got.status != http.StatusCreated {
		t.Errorf("split after the template let go: %d %s", got.status, got.body)
	}
}

// Whichever of the two wins, the other is refused cleanly.
func TestConcurrentDeleteAndTemplate(t *testing.T) {
	e := newLibEnv(t)
	for i := range 10 {
		d := e.libAdd(t, "a.pdf", "")
		var del, create caseResp
		both2(func() { del = e.libDelete(t, d.ID) },
			func() {
				create = e.createTemplate(t, "head", e.a, templateInput(fmt.Sprintf("Частка %d", i), d.ID))
			})
		switch {
		case del.status == 204 && create.status == 422:
		case del.status == 409 && create.status == 201:
		default:
			t.Fatalf("delete = %d %s, create = %d %s", del.status, del.body, create.status, create.body)
		}
	}
}

func TestDecisionTemplatesAreIsolatedBetweenAssociations(t *testing.T) {
	e := newLibEnv(t)
	x := e.mustTemplate(t, "Шаблон А", "")
	wantProblem(t, "list by B", e.json(t, "bhead", "GET", templatesPath(e.a), ""), 403, "identity.not_current_member")
	wantProblem(t, "create by B", e.createTemplate(t, "bhead", e.a, templateInput("x", "")), 403, "identity.not_current_member")
	if list := e.templates(t, "bhead", e.b); len(list) != 0 {
		t.Errorf("B's list = %+v, want empty", list)
	}
	wantProblem(t, "save through B", e.call(t, "bhead", "PUT", templatePath(e.b, x.ID, 1), templateInput("x", "")), 404, "")
	wantProblem(t, "delete through B", e.json(t, "bhead", "DELETE", templatePath(e.b, x.ID, 1), ""), 404, "")
	if list := e.templates(t, "head", e.a); len(list) != 1 || list[0].Name != "Шаблон А" || list[0].Revision != 1 {
		t.Errorf("A's list = %+v", list)
	}
}

// AC-94: the board writes, the ревізор only reads, a former member does neither.
func TestDecisionTemplateRoles(t *testing.T) {
	e := newLibEnv(t)
	x := e.mustTemplate(t, "Шаблон", "")
	aid := uuid.MustParse(e.a)
	e.seed(t, aid, func(_ context.Context, tx db.DBTX) {
		governancetest.Member(t, tx, aid, caseAuditorEmail, "auditor")
		governancetest.MemberTerm(t, tx, aid, rosterOperatorEmail, "member", time.Now().AddDate(-2, 0, 0), time.Now().AddDate(-1, 0, 0))
	})
	if list := e.templates(t, "auditor", e.a); len(list) != 1 {
		t.Errorf("the ревізор reads %+v", list)
	}
	for who, code := range map[string]string{"auditor": "identity.board_only", "operator": "identity.not_current_member"} {
		wantProblem(t, who+" creates", e.createTemplate(t, who, e.a, templateInput("x", "")), 403, code)
		wantProblem(t, who+" saves", e.call(t, who, "PUT", templatePath(e.a, x.ID, 1), templateInput("x", "")), 403, code)
		wantProblem(t, who+" deletes", e.deleteTemplate(t, who, x), 403, code)
	}
	wantProblem(t, "a former member reads", e.json(t, "operator", "GET", templatesPath(e.a), ""), 403, "identity.not_current_member")
	if list := e.templates(t, "head", e.a); len(list) != 1 || list[0].Revision != 1 || list[0].Name != "Шаблон" {
		t.Errorf("after the refusals = %+v", list)
	}
}

func TestDecisionTemplatesLogNoText(t *testing.T) {
	e := newLibEnv(t)
	logs := captureLog(t)
	const secret = "Таємний-Іваненко"
	in := templateInput(secret, "")
	in["context"] = secret
	x := decodeCase[templateDoc](t, e.createTemplate(t, "head", e.a, in))
	for _, got := range []struct {
		resp   caseResp
		status int
	}{
		{e.call(t, "head", "PUT", templatePath(e.a, x.ID, 1), in), 200},
		{e.call(t, "head", "PUT", templatePath(e.a, x.ID, 1), in), 409},
		{e.createTemplate(t, "head", e.a, templateInput(secret, e.foreignDoc.String())), 422},
	} {
		if got.resp.status != got.status {
			t.Fatalf("status = %d, want %d; body %s", got.resp.status, got.status, got.resp.body)
		}
	}
	if strings.Contains(logs.String(), "Таємний") {
		t.Errorf("the log holds a template's text: %s", logs.String())
	}
}

// Two changes made from one revision: the write itself refuses the later one.
func TestConcurrentDecisionTemplateSaves(t *testing.T) {
	e := newLibEnv(t)
	x := e.mustTemplate(t, "Шаблон", "")
	for revision := range 10 {
		got := both(func() caseResp {
			return e.call(t, "head", "PUT", templatePath(e.a, x.ID, revision+1), templateInput("Інший", ""))
		})
		if got[0].status == http.StatusConflict {
			got[0], got[1] = got[1], got[0]
		}
		if got[0].status != http.StatusOK {
			t.Fatalf("neither save succeeded: %d %s", got[0].status, got[0].body)
		}
		wantProblem(t, "the later save", got[1], 409, "governance.template_conflict")
	}
}
