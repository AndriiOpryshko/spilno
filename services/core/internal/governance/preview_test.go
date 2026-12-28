package governance_test

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/pdf/pdftext"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// The preview of a чернетка (board-protocol T51: US-20, AC-119 to AC-121, AC-132, ADR-0025).

// The colours of the marks, as the PDF writes them.
const (
	proposedFill = "0.804 0.894 1.000"
	unsureFill   = "1.000 0.925 0.549"
	factFill     = "1.000 0.745 0.686"
)

func (e *caseEnv) preview(t *testing.T, as, protocol, query string) caseResp {
	t.Helper()
	return e.call(t, as, "GET", e.protocolPath(protocol)+"/preview"+query, nil)
}

// shownPreview is the words of the preview on one line, no-break spaces made plain, and the words under each colour.
func (e *caseEnv) shownPreview(t *testing.T, protocol, query string) (string, map[string]string) {
	t.Helper()
	got := e.preview(t, "head", protocol, query)
	if got.status != http.StatusOK || got.header.Get("Content-Type") != "application/pdf" || got.header.Get("Cache-Control") != "no-store" {
		t.Fatalf("preview: %d %v %.200s", got.status, got.header, got.body)
	}
	var lines []string
	for _, page := range pdftext.Pages(t, got.body) {
		lines = append(lines, pdftext.Lines(page)...)
	}
	all := strings.ReplaceAll(strings.Join(lines, " "), "\u00a0", " ")
	return strings.Join(strings.Fields(all), " "), pdftext.Marked(t, got.body)
}

// stored is what a preview must leave as it was.
func (e *caseEnv) stored(t *testing.T, protocol string) string {
	t.Helper()
	out := libMarshal(t, e.readProtocol(t, protocol))
	for _, table := range []string{"protocols", "agenda_items", "agenda_item_versions", "print_copies", "poll_rounds", "protocol_transitions", "files", "change_records", "decision_proposals"} {
		out += " " + table + "=" + strings.Repeat("|", e.rows(t, table))
	}
	return out + strings.Repeat("+", e.files.stored())
}

// AC-119: the same words at the same places on the same pages as the PDF the board then votes on.
func TestPreviewIsThePDFOfTheVote(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	before := e.stored(t, p.ID)
	got := e.preview(t, "head", p.ID, "")
	if got.status != http.StatusOK {
		t.Fatalf("%d %s", got.status, got.body)
	}
	if e.stored(t, p.ID) != before {
		t.Error("the preview changed something")
	}
	if marked := pdftext.Marked(t, got.body); len(marked) != 0 {
		t.Errorf("a finished draft has marks: %q", marked)
	}
	if again := e.preview(t, "head", p.ID, "?proposals=true"); again.status != http.StatusOK ||
		!slices.EqualFunc(pdftext.Pages(t, again.body), pdftext.Pages(t, got.body), slices.Equal) {
		t.Error("with no offered proposal the switch changes the pages")
	}
	v := wantVoted(t, e.startPoll(t, p), http.StatusCreated)
	_, voted := e.pdfText(t, v.Copies[0].File.ID)
	if !slices.EqualFunc(pdftext.Pages(t, got.body), pdftext.Pages(t, voted), slices.Equal) {
		t.Errorf("the preview is not the PDF of the vote:\n%v\n%v", pdftext.Pages(t, got.body), pdftext.Pages(t, voted))
	}
	wantProblem(t, "not a чернетка", e.preview(t, "head", p.ID, ""), http.StatusConflict, "governance.transition_not_allowed")
}

// AC-120: what the vote refuses is shown, and marked.
func TestPreviewShowsAndMarksWhatIsNotReady(t *testing.T) {
	e := newPollEnv(t)
	doc := e.libAdd(t, "rakhunok.pdf", "")
	libOK(t, e.libSave(t, doc.ID, 0, map[string]any{"number": "14", "total_kopiyky": 1260000}), 200) // nobody confirmed
	p := wantPage(t, e.link(t, e.newProtocol(t), 0, doc.ID), 200)
	link := p.Items[0].Documents[0].ID
	p = wantPage(t, e.wording(t, p, 0, map[string]any{
		"subject":          "Про ремонт",
		"report_fragments": []any{text("Від "), value(link, "counterparty"), text(" на суму ____ і "), value(link, "total")},
		"fragments":        []any{},
	}), 200)
	p = e.addPageItem(t, p) // neither a name nor a text
	before := e.stored(t, p.ID)

	all, marked := e.shownPreview(t, p.ID, "")
	if !strings.Contains(all, "Від ___ на суму ____ і 12 600,00 грн") || !strings.Contains(all, "Питання № 2.") {
		t.Errorf("words: %s", all)
	}
	// The missing company, the typed blank and the unconfirmed sum, in this order.
	if marked[unsureFill] != "_______12600,00грн" || len(marked) != 1 {
		t.Errorf("marked = %q", marked)
	}
	if e.stored(t, p.ID) != before {
		t.Error("the preview changed something")
	}
}

// AC-121: an offered proposal stands in place of the saved texts, one question or several; without the switch it does not.
func TestPreviewWithOfferedProposals(t *testing.T) {
	e := newPollEnv(t)
	p, proposal := e.fourDocuments(t)
	before := e.stored(t, p.ID)

	saved, marked := e.shownPreview(t, p.ID, "")
	if strings.Contains(saved, "Друге") || strings.Contains(saved, "пропозиція") || marked[proposedFill] != "" ||
		!strings.Contains(saved, "Питання № 3.") || strings.Contains(saved, "Питання № 4.") {
		t.Errorf("without the switch: %q %s", marked, saved)
	}
	all, marked := e.shownPreview(t, p.ID, "?proposals=true")
	for _, want := range []string{"Питання № 2. Перше", "Питання № 3. Друге", "Питання № 4. Третє", "Питання № 5. Після", "пропозиція"} {
		if !strings.Contains(all, want) {
			t.Errorf("no %q in %s", want, all)
		}
	}
	for _, want := range []string{"Перше:", "Друге:", "Третє:"} {
		if !strings.Contains(marked[proposedFill], want) {
			t.Errorf("%q is not marked as proposed: %q", want, marked)
		}
	}
	if strings.Contains(marked[proposedFill], "Після") || e.stored(t, p.ID) != before {
		t.Errorf("marked %q, or something changed", marked)
	}

	// What Apply makes reads as the preview did.
	wantPage(t, e.apply(t, p, 1, proposal.ID), http.StatusOK)
	applied, marked := e.shownPreview(t, p.ID, "?proposals=true")
	if applied != strings.Join(strings.Fields(strings.ReplaceAll(all, "пропозиція", "")), " ") || marked[proposedFill] != "" {
		t.Errorf("after Apply:\n%s\nbefore it:\n%s", applied, all)
	}
}

// The main risk of T51: a number of a sample may be an old one. Once proposed, it never stands unmarked: not before it
// is taken, not after, not after a later edit, not after the sample is gone, and not after its item is.
func TestPreviewMarksAnOldSumFromASample(t *testing.T) {
	const old = "7 777,00"
	e := newPollEnv(t)
	sample := e.template(t, "Ремонт замка", "Минулого разу платили "+old+" грн.", false)
	e.writer.SetHook(func(_ context.Context, w ports.Written) (ports.Written, error) {
		base := w.Answer.Questions[0]
		w.Answer.Template, w.Answer.Questions = "T1", nil
		for _, name := range []string{"Перше", "Друге"} {
			q := base
			q.Name, q.Report, q.Motion = name, nil, nil
			q.Decision = append(q.Decision[:0:0], textPiece("Сплатити "+old+" грн за замок."))
			w.Answer.Questions = append(w.Answer.Questions, q)
		}
		return w, nil
	})
	p := e.newProtocol(t)
	got := proposed(t, e.propose(t, p, 0, map[string]any{"template_id": sample}))
	marks := func(when, query string, times int) {
		t.Helper()
		all, marked := e.shownPreview(t, p.ID, query)
		if n := strings.Count(all, old); n != times || strings.Count(marked[factFill], "7777,00") != times {
			t.Errorf("%s: %q stands %d times, marked %q", when, old, n, marked[factFill])
		}
	}
	marks("offered", "?proposals=true", 2)

	p = wantPage(t, e.apply(t, p, 0, got.ID), http.StatusOK)
	marks("taken", "", 2)

	templates := e.templates(t, "head", e.a)
	if res := e.deleteTemplate(t, "head", templates[0]); res.status != http.StatusNoContent {
		t.Fatalf("%d %s", res.status, res.body)
	}
	marks("the sample deleted", "", 2)

	// A later edit names no proposal and writes the number another way.
	p = wantPage(t, e.wording(t, p, 1, map[string]any{"subject": "Друге", "fragments": []any{text("Отже 7777,00 грн.")}}), http.StatusOK)
	_, marked := e.shownPreview(t, p.ID, "")
	if strings.Count(marked[factFill], "7777,00") != 2 {
		t.Errorf("after an edit: %q", marked[factFill])
	}

	// The item the proposal belongs to goes; the other one still holds its text.
	p = wantPage(t, e.call(t, "head", "DELETE", e.itemPath(p, 0)+"?protocol_revision="+strconv.Itoa(p.Revision), nil), http.StatusOK)
	_, marked = e.shownPreview(t, p.ID, "")
	if marked[factFill] != "7777,00" {
		t.Errorf("after its item is deleted: %q", marked[factFill])
	}
	if o := e.offerOf(t, p, 0); o.Proposal != nil || o.Outdated {
		t.Errorf("a moved proposal is offered again: %+v", o)
	}
}

// AC-132: another association's чернетка does not exist, a person off the roster is refused, the ревізор sees it.
func TestPreviewAccess(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		governancetest.Member(t, tx, uuid.MustParse(e.a), caseAuditorEmail, "auditor")
	})
	if got := e.preview(t, "auditor", p.ID, ""); got.status != http.StatusOK {
		t.Errorf("auditor: %d %s", got.status, got.body)
	}
	wantProblem(t, "not a member", e.preview(t, "second", p.ID, ""), http.StatusForbidden, "identity.not_current_member")
	for name, path := range map[string]string{
		"through its own": "/governance/associations/" + e.b + "/protocols/" + p.ID + "/preview",
		"an unknown one":  e.protocolPath(uuid.NewString()) + "/preview",
	} {
		as := "bhead"
		if name == "an unknown one" {
			as = "head"
		}
		if got := e.call(t, as, "GET", path, nil); got.status != http.StatusNotFound {
			t.Errorf("%s: %d %s", name, got.status, got.body)
		}
	}
	if got := e.preview(t, "bhead", p.ID, ""); got.status != http.StatusForbidden {
		t.Errorf("another association's member: %d %s", got.status, got.body)
	}
}

// The log carries no text of a protocol.
func TestPreviewLogsNoText(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	logs := captureLog(t)
	e.shownPreview(t, p.ID, "?proposals=true")
	for _, s := range []string{"SECRET", "Зразкова", "Test User", "Подано рахунок", "Погодити", pollSubject, libSupplier, "12 600", "Оплатити"} {
		if strings.Contains(logs.String(), s) {
			t.Errorf("the log carries %q: %s", s, logs.String())
		}
	}
}

// AC-135: a value in a cell of a table is a value like any other.
func TestValueInATableCell(t *testing.T) {
	e := newPollEnv(t)
	doc := e.libAdd(t, "rakhunok.pdf", "")
	libOK(t, e.libSave(t, doc.ID, 0, map[string]any{"total_kopiyky": 1260000}), 200) // nobody confirmed
	p := wantPage(t, e.link(t, e.newProtocol(t), 0, doc.ID), 200)
	link := p.Items[0].Documents[0].ID
	p = wantPage(t, e.wording(t, p, 0, map[string]any{
		"subject":   "Про ремонт",
		"fragments": []any{text("| Робота | Сума |\n| ремонт | "), value(link, "total"), text(" |")},
	}), 200)
	if want := []string{"amounts_unconfirmed"}; !slices.Equal(p.kinds(), want) {
		t.Errorf("before_pdf = %v", p.kinds())
	}
	wantProblem(t, "in a cell", e.call(t, "head", "DELETE", fmt.Sprintf("%s/documents/%s?protocol_revision=%d", e.itemPath(p, 0), link, p.Revision), nil),
		http.StatusConflict, "governance.document_in_text")
	all, marked := e.shownPreview(t, p.ID, "")
	if strings.Contains(all, "|") || !strings.Contains(all, "ремонт 12 600,00 грн") || marked[unsureFill] != "12600,00грн" {
		t.Errorf("%q, marked %q", all, marked)
	}
}
