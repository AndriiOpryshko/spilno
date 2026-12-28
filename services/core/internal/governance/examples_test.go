package governance_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// Samples from an example (board-protocol T51: AC-124, AC-125, AC-126, AC-132, AC-133, AC-134, AC-94, ADR-0025).

const docxType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"

// exampleDocx is an invented protocol with a sum, a number, a date, a company and a name, one paragraph a line.
func exampleDocx(t *testing.T, extra ...string) []byte {
	t.Helper()
	lines := append([]string{
		"ПРОТОКОЛ № 45",
		"ОСББ «Тестовий-Дім»",
		"засідання правління",
		"Присутні:",
		"Головуючий:",
		"12.03.2025",
		"Порядок денний:",
		"1. Про заміну насоса",
		"Питання №1. Про заміну насоса",
		"Слухали:",
		"Надійшов рахунок № 45 від 12.03.2025 на суму 7 777,00 грн від ТОВ «Стара-Фірма».",
	}, extra...)
	lines = append(lines,
		"Запропонував:",
		"Доручити Тестенку Тарасу Івановичу оплатити рахунок на суму 7 777,00 грн.",
		"Результати голосування:",
		"Вирішили:",
		"Оплатити 7 777,00 грн ТОВ «Стара-Фірма».",
		"Підписи членів правління:",
	)
	return docxOf(t, lines...)
}

func docxOf(t *testing.T, lines ...string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, err := z.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	var doc strings.Builder
	doc.WriteString(`<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
	for _, line := range lines {
		doc.WriteString(`<w:p><w:r><w:t xml:space="preserve">` + line + `</w:t></w:r></w:p>`)
	}
	doc.WriteString(`</w:body></w:document>`)
	if _, err := w.Write([]byte(doc.String())); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// form posts a multipart body of fields, repeated names kept, and files.
func (e *caseEnv) form(t *testing.T, as, path string, fields [][2]string, files ...partSpec) caseResp {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, f := range fields {
		if err := w.WriteField(f[0], f[1]); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range files {
		h := textproto.MIMEHeader{}
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, f.field, f.filename))
		h.Set("Content-Type", f.contentType)
		part, err := w.CreatePart(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(f.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return e.send(t, as, "POST", path, w.FormDataContentType(), &buf)
}

func examplePath(assoc, what string) string { return "/governance/associations/" + assoc + "/" + what }

type exampleQuestion struct {
	Name     string  `json:"name"`
	Report   *string `json:"report"`
	Motion   *string `json:"motion"`
	Decision *string `json:"decision"`
}

type exampleReading struct {
	Recognised bool                              `json:"recognised"`
	WholeText  string                            `json:"whole_text"`
	Layout     *string                           `json:"layout"`
	Questions  []exampleQuestion                 `json:"questions"`
	Facts      []struct{ Variable, Text string } `json:"facts"`
}

type composition struct {
	Layout    *string           `json:"layout"`
	Questions []exampleQuestion `json:"questions"`
	NewFacts  []string          `json:"new_facts"`
}

func (e *caseEnv) readExample(t *testing.T, data []byte) exampleReading {
	t.Helper()
	got := e.form(t, "head", examplePath(e.a, "example-readings"), nil, partSpec{"file", "protokol.docx", docxType, data})
	return decodeCase[exampleReading](t, mustStatus(t, got, 200))
}

func (e *caseEnv) compose(t *testing.T, as string, layout *string, questions []exampleQuestion) caseResp {
	t.Helper()
	return e.call(t, as, "POST", examplePath(e.a, "sample-compositions"),
		map[string]any{"layout": layout, "questions": append([]exampleQuestion{}, questions...)})
}

func (e *caseEnv) composeScan(t *testing.T, as string, confirmed string, data []byte) caseResp {
	t.Helper()
	var fields [][2]string
	if confirmed != "" {
		fields = append(fields, [2]string{"whole_file_confirmed", confirmed})
	}
	return e.form(t, as, examplePath(e.a, "scan-compositions"), fields, partSpec{"file", "skan.pdf", "application/pdf", data})
}

func (e *caseEnv) keep(t *testing.T, as string, name string, data []byte, layout string, samples ...string) caseResp {
	t.Helper()
	var fields [][2]string
	for _, id := range samples {
		fields = append(fields, [2]string{"template_ids", id})
	}
	if layout != "" {
		fields = append(fields, [2]string{"layout_id", layout})
	}
	return e.form(t, as, examplePath(e.a, "example-files"), fields, partSpec{"file", name, "application/octet-stream", data})
}

type fileRef struct {
	ID        string `json:"id"`
	Name      string `json:"original_name"`
	MediaType string `json:"media_type"`
}

func (e *caseEnv) originals(t *testing.T) (out []string) {
	t.Helper()
	list := decodeCase[struct {
		Items []struct {
			Name    string   `json:"name"`
			Example *fileRef `json:"example_file"`
		} `json:"items"`
	}](t, mustStatus(t, e.json(t, "head", "GET", templatesPath(e.a), ""), 200))
	for _, x := range list.Items {
		file := "-"
		if x.Example != nil {
			file = x.Example.Name
		}
		out = append(out, x.Name+"|"+file)
	}
	return out
}

func (e *caseEnv) trashedFiles() (out []string) {
	e.files.mu.Lock()
	defer e.files.mu.Unlock()
	for _, call := range e.files.trashed {
		out = append(out, call.Files...)
	}
	return out
}

func (e *caseEnv) stateOfCompositions(t *testing.T) (out []string) {
	t.Helper()
	aid := uuid.MustParse(e.a)
	e.seed(t, aid, func(ctx context.Context, tx db.DBTX) {
		rows, err := tx.Query(ctx, `SELECT state || ' ' || coalesce(error_class, '-') FROM sample_compositions ORDER BY created_at, id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			out = append(out, s)
		}
	})
	return out
}

// withoutOldFacts fails when v holds any of the example's facts.
func withoutOldFacts(t *testing.T, what string, v any) {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	for _, fact := range []string{"45", "12.03", "7 777", "7777", "Стара", "Тестенк", "Тарас"} {
		if strings.Contains(string(raw), fact) {
			t.Errorf("%s holds %q: %s", what, fact, raw)
		}
	}
}

func TestReadExampleStoresAndSendsNothing(t *testing.T) {
	e := newPollEnv(t)
	logs := captureLog(t)

	got := e.readExample(t, exampleDocx(t))
	if !got.Recognised || got.Layout == nil || len(got.Questions) != 1 || len(got.Facts) == 0 {
		t.Fatalf("reading = %+v", got)
	}
	withoutOldFacts(t, "the texts of the reading", []any{got.WholeText, got.Layout, got.Questions})

	pasted := e.form(t, "head", examplePath(e.a, "example-readings"), [][2]string{{"text", "Оплатити 7 777,00 грн."}})
	if r := decodeCase[exampleReading](t, mustStatus(t, pasted, 200)); r.Recognised || r.Layout != nil || len(r.Questions) != 0 {
		t.Errorf("unrecognised = %+v", r)
	} else {
		withoutOldFacts(t, "the pasted text", r.WholeText)
	}

	docx := partSpec{"file", "a.docx", docxType, exampleDocx(t)}
	for name, c := range map[string]struct {
		got     caseResp
		pointer string
		reason  string
	}{
		"neither": {e.form(t, "head", examplePath(e.a, "example-readings"), [][2]string{{"other", "x"}}), "", ""},
		"both":    {e.form(t, "head", examplePath(e.a, "example-readings"), [][2]string{{"text", "x"}}, docx), "/file", "one_of_file_or_text"},
		"an old doc": {e.form(t, "head", examplePath(e.a, "example-readings"), nil,
			partSpec{"file", "a.doc", "application/msword", []byte("\xD0\xCF\x11\xE0 old")}), "/file", "old_doc"},
		"not a docx": {e.form(t, "head", examplePath(e.a, "example-readings"), nil,
			partSpec{"file", "a.docx", docxType, casePDF}), "/file", "not_docx"},
		"over 10 MB": {e.form(t, "head", examplePath(e.a, "example-readings"), nil,
			partSpec{"file", "a.docx", docxType, make([]byte, 10<<20+1)}), "/file", "too_large"},
		"blank text": {e.form(t, "head", examplePath(e.a, "example-readings"), [][2]string{{"text", " \n "}}), "/text", "no_text"},
	} {
		if name == "neither" {
			if c.got.status != http.StatusUnprocessableEntity {
				t.Errorf("%s: %d %s", name, c.got.status, c.got.body)
			}
			continue
		}
		wantProblem(t, name, c.got, 422, "governance.example_invalid", c.pointer)
		if !strings.Contains(string(c.got.body), `"`+c.reason+`"`) {
			t.Errorf("%s: no reason %q in %s", name, c.reason, c.got.body)
		}
	}
	big := e.form(t, "head", examplePath(e.a, "example-readings"), nil, partSpec{"file", "a.docx", docxType, make([]byte, 22<<20)})
	wantProblem(t, "over the body limit", big, 413, "")

	if n := len(e.writer.compositions()); n != 0 || e.rows(t, "sample_compositions") != 0 || e.rows(t, "files") != 0 || len(e.files.uploaded()) != 0 {
		t.Errorf("reading asked the model or stored something: %d", n)
	}
	if got := logs.String(); strings.Contains(got, "насос") || strings.Contains(got, "Стара") {
		t.Errorf("the log holds the example: %s", got)
	}
}

// AC-132, AC-133: only the board sends anything, and only of its own association.
func TestExampleOperationsAreOfTheBoard(t *testing.T) {
	e := newPollEnv(t)
	sample := e.sample(t, sampleInput("Мій", "", "", "Так."))
	aid := uuid.MustParse(e.a)
	e.seed(t, aid, func(_ context.Context, tx db.DBTX) {
		governancetest.Member(t, tx, aid, caseAuditorEmail, "auditor")
		governancetest.MemberTerm(t, tx, aid, rosterOperatorEmail, "member", time.Now().AddDate(-2, 0, 0), time.Now().AddDate(-1, 0, 0))
	})
	for who, code := range map[string]string{"auditor": "identity.board_only", "operator": "identity.not_current_member", "bhead": "identity.not_current_member"} {
		for op, got := range map[string]caseResp{
			"read":    e.form(t, who, examplePath(e.a, "example-readings"), [][2]string{{"text", "Так."}}),
			"compose": e.compose(t, who, nil, []exampleQuestion{{Name: "Так"}}),
			"scan":    e.composeScan(t, who, "true", casePDF),
			"keep":    e.keep(t, who, "a.pdf", casePDF, "", sample.ID),
		} {
			wantProblem(t, who+" "+op, got, 403, code)
		}
	}
	if len(e.writer.compositions()) != 0 || len(e.files.uploaded()) != 0 {
		t.Error("something left for a refused person")
	}

	// B's board cannot name its file on A's sample through its own association.
	got := e.form(t, "bhead", examplePath(e.b, "example-files"), [][2]string{{"template_ids", sample.ID}}, partSpec{"file", "a.pdf", "application/pdf", casePDF})
	wantProblem(t, "A's sample through B", got, 422, "", "/template_ids/0")
	if len(e.files.uploaded()) != 0 || !slices.Equal(e.originals(t), []string{"Мій|-"}) {
		t.Error("B stored something")
	}
}

func TestComposeSendsExactlyTheTexts(t *testing.T) {
	e := newPollEnv(t)
	logs := captureLog(t)
	// Something of the association that must not travel.
	e.sample(t, sampleInput("Чужий для запиту", "", "", "Таємний зразок."))
	layout := "Вигляд  із  пробілами "
	report, decision := " Розгляд {причина} ", "Ухвалити 8 888,00 грн."
	questions := []exampleQuestion{
		{Name: "Перше", Report: &report, Decision: &decision},
		{Name: "Друге", Report: &report, Decision: &decision}, // built the same: once
		{Name: "Третє", Motion: &report},
		{Name: "Четверте", Motion: &report, Decision: &decision},
	}

	got := decodeCase[composition](t, mustStatus(t, e.compose(t, "head", &layout, questions), 200))
	sent := e.writer.compositions()
	if len(sent) != 1 || sent[0].Scan != nil {
		t.Fatalf("sent = %+v", sent)
	}
	want := libMarshal(t, map[string]any{"l": layout, "q": []domain.ExampleQuestion{
		{Name: "Перше", Report: &report, Decision: &decision}, {Name: "Друге", Report: &report, Decision: &decision}, {Name: "Третє", Motion: &report},
		{Name: "Четверте", Motion: &report, Decision: &decision},
	}})
	if have := libMarshal(t, map[string]any{"l": *sent[0].Layout, "q": sent[0].Questions}); have != want {
		t.Errorf("sent %s, want %s", have, want)
	}
	// Two alike and two different questions make three samples.
	if len(got.Questions) != 3 || got.Questions[0].Name != "Перше" || got.Questions[1].Name != "Третє" || got.Questions[2].Name != "Четверте" ||
		len(got.NewFacts) != 0 {
		t.Errorf("composition = %+v", got)
	}
	if states := e.stateOfCompositions(t); !slices.Equal(states, []string{"succeeded -"}) {
		t.Errorf("compositions = %v", states)
	}
	if out := logs.String(); strings.Contains(out, "Ухвалити") || strings.Contains(out, "8 888") {
		t.Errorf("the log holds the texts: %s", out)
	}

	wantProblem(t, "nothing to send", e.compose(t, "head", nil, nil), 422, "", "/questions")
	for marker, c := range map[string]struct{ code, state string }{
		"provider":  {"governance.reading_unavailable", "failed provider"},
		"malformed": {"governance.reading_unavailable", "failed malformed"},
		"refused":   {"governance.reading_refused", "failed refused"},
	} {
		text := "Таємниця spilno-fake:" + marker
		wantProblem(t, marker, e.compose(t, "head", &text, nil), 503, c.code)
		if states := e.stateOfCompositions(t); states[len(states)-1] != c.state {
			t.Errorf("%s: %v", marker, states)
		}
	}
	if out := logs.String(); strings.Contains(out, "Таємниця") {
		t.Errorf("the log of a failure holds the text: %s", out)
	}
}

func TestComposeWithoutTheModel(t *testing.T) {
	e := buildCaseEnv(t, nil, false)
	// The list of samples says beforehand what the compositions would answer.
	for want, env := range map[bool]*caseEnv{true: newPollEnv(t), false: e} {
		list := mustStatus(t, env.json(t, "head", "GET", "/governance/associations/"+env.a+"/decision-templates", ""), 200)
		got := decodeCase[struct {
			Composing *bool `json:"composing_available"`
		}](t, list)
		if got.Composing == nil || *got.Composing != want {
			t.Errorf("composing_available: want %v in %s", want, list.body)
		}
	}
	text := "Так."
	wantProblem(t, "text", e.compose(t, "head", &text, nil), 503, "governance.reading_unavailable")
	wantProblem(t, "scan", e.composeScan(t, "head", "true", casePDF), 503, "governance.reading_unavailable")
	if n := e.rows(t, "sample_compositions"); n != 0 {
		t.Errorf("rows = %d", n)
	}
}

// AC-125: compositions, readings and proposals share one limit of a day.
func TestCompositionsShareTheLimit(t *testing.T) {
	e := newPollEnv(t)
	doc := e.libAdd(t, "a.pdf", "")
	e.sql(t, `INSERT INTO sample_compositions (id, association_id, state, model, created_by_member_id)
		SELECT gen_random_uuid(), $1, 'succeeded', 'm', $2 FROM generate_series(1, 99)`, uuid.MustParse(e.a), e.headA)
	text := "Так."
	mustStatus(t, e.compose(t, "head", &text, nil), 200)
	wantProblem(t, "the 101st composition", e.compose(t, "head", &text, nil), 429, "governance.reading_limit_reached")
	wantProblem(t, "scan", e.composeScan(t, "head", "true", casePDF), 429, "governance.reading_limit_reached")
	wantProblem(t, "a reading", e.json(t, "head", "POST", libBase(e.a)+"/"+doc.ID+"/readings", ""), 429, "governance.reading_limit_reached")
	p := e.newProtocol(t)
	wantProblem(t, "a proposal", e.propose(t, p, 0, map[string]any{"description": "Купити"}), 429, "governance.reading_limit_reached")
	if n := len(e.writer.compositions()); n != 1 {
		t.Errorf("asked %d times", n)
	}
}

// A client that goes away does not lose the paid answer: the composition is still recorded as it ended.
func TestCompositionOutlivesTheClient(t *testing.T) {
	e := newPollEnv(t)
	started, release := make(chan struct{}), make(chan struct{})
	e.writer.onCompose = func() { close(started); <-release }
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, "POST", e.srv.URL+examplePath(e.a, "sample-compositions"),
		strings.NewReader(`{"layout":"Так.","questions":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(e.cookies["head"])
	gone := make(chan struct{})
	go func() {
		if resp, err := http.DefaultClient.Do(req); err == nil {
			_ = resp.Body.Close()
		}
		close(gone)
	}()
	<-started
	cancel()
	<-gone
	time.Sleep(100 * time.Millisecond)
	close(release)
	var states []string
	for range 100 {
		if states = e.stateOfCompositions(t); slices.Equal(states, []string{"succeeded -"}) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Errorf("compositions = %v", states)
}

// AC-133: a scan leaves only after the person agreed to send the whole file, and every fact left is reported.
func TestComposeFromScan(t *testing.T) {
	e := newPollEnv(t)
	for name, confirmed := range map[string]string{"not said": "", "no": "false"} {
		got := e.composeScan(t, "head", confirmed, casePDF)
		if got.status != http.StatusUnprocessableEntity || !strings.Contains(string(got.body), "whole_file_confirmed") {
			t.Errorf("%s: %d %s", name, got.status, got.body)
		}
	}
	wantProblem(t, "not a scan", e.composeScan(t, "head", "true", exampleDocx(t)), 422, "governance.file_invalid", "/file")
	wantProblem(t, "over 20 MB", e.composeScan(t, "head", "true", append([]byte("%PDF-"), make([]byte, 20<<20)...)), 422, "governance.file_invalid", "/file")
	if n := len(e.writer.compositions()); n != 0 || e.rows(t, "sample_compositions") != 0 {
		t.Fatalf("asked %d times before an agreement", n)
	}

	data := append(slices.Clone(casePDF), " spilno-fake:old_facts"...)
	got := decodeCase[composition](t, mustStatus(t, e.composeScan(t, "head", "true", data), 200))
	sent := e.writer.compositions()
	if len(sent) != 1 || sent[0].Scan == nil || sent[0].Scan.MediaType != "application/pdf" || !bytes.Equal(sent[0].Scan.Data, data) ||
		sent[0].Layout != nil || len(sent[0].Questions) != 0 {
		t.Fatalf("sent = %+v", sent)
	}
	if got.Layout == nil || len(got.Questions) != 2 {
		t.Fatalf("composition = %+v", got)
	}
	all := strings.ReplaceAll(strings.Join(got.NewFacts, "|"), " ", " ")
	for _, fact := range []string{"7 777", "45", "12.03.2025", "Стара-Фірма", "Тестенку"} {
		if !strings.Contains(all, fact) {
			t.Errorf("%q is not reported: %q", fact, all)
		}
	}
	if e.rows(t, "files") != 0 || len(e.files.uploaded()) != 0 {
		t.Error("the scan was stored")
	}
}

// The Definition of Done of T51: an old sum, number, date, company and name of an example go through every step, a
// model puts them back at each, and they never stand unreported or unmarked; none of them goes to the model.
func TestAnOldFactOfAnExampleStaysMarked(t *testing.T) {
	old := []string{"7 777,00", "№ 45", "12.03.2025", "ТОВ «Стара-Фірма»", "Тестенку Тарасу Івановичу"}
	for _, from := range []string{"docx", "scan"} {
		t.Run(from, func(t *testing.T) {
			e := newPollEnv(t)
			var got composition
			if from == "docx" {
				// read: spilno replaces every fact itself
				read := e.readExample(t, exampleDocx(t, "spilno-fake:old_facts"))
				if !read.Recognised || len(read.Questions) != 1 {
					t.Fatalf("reading = %+v", read)
				}
				withoutOldFacts(t, "the reading", []any{read.Layout, read.Questions})
				// compose: the request holds none of them, the model puts them back
				got = decodeCase[composition](t, mustStatus(t, e.compose(t, "head", read.Layout, read.Questions), 200))
				sent := e.writer.compositions()[0]
				withoutOldFacts(t, "the request", []any{sent.Layout, sent.Questions})
			} else {
				got = decodeCase[composition](t, mustStatus(t, e.composeScan(t, "head", "true", append(slices.Clone(casePDF), " spilno-fake:old_facts"...)), 200))
			}
			reported := strings.ReplaceAll(strings.Join(got.NewFacts, "|"), " ", " ")
			for _, fact := range old {
				if !strings.Contains(reported, strings.TrimPrefix(fact, "№ ")) {
					t.Errorf("composed: %q is not reported: %q", fact, reported)
				}
			}

			// save: refused until seen
			q := got.Questions[len(got.Questions)-1]
			if from == "docx" {
				q = got.Questions[0]
			}
			text := func(s *string) string {
				if s == nil {
					return ""
				}
				return *s
			}
			in := sampleInput("Заміна насоса", text(q.Report), text(q.Motion), text(q.Decision))
			refused := e.createTemplate(t, "head", e.a, in)
			wantProblem(t, "unseen facts", refused, 409, "governance.sample_facts_unconfirmed")
			for _, fact := range old {
				if !strings.Contains(strings.ReplaceAll(string(refused.body), " ", " "), fact) {
					t.Errorf("saving does not list %q: %s", fact, refused.body)
				}
			}
			sample := e.sample(t, confirmed(in))

			// proposal: the model copies them
			doc := e.libAdd(t, "rakhunok.pdf", "")
			libOK(t, e.libSave(t, doc.ID, 0, map[string]any{"kind": "invoice", "number": "14", "total_kopiyky": 1260000}), 200)
			p := wantPage(t, e.addSamples(t, e.newProtocol(t), sample.ID), http.StatusCreated)
			p = wantPage(t, e.link(t, p, 1, doc.ID), http.StatusOK)
			offered := proposed(t, e.propose(t, p, 1, map[string]any{"template_id": sample.ID, "description": "spilno-fake:old_facts"}))
			var fromSample []string
			for _, r := range offered.Questions[0].Remarks {
				if r.Kind == "in_template" && r.Text != nil {
					fromSample = append(fromSample, strings.ReplaceAll(*r.Text, " ", " "))
				}
			}
			for _, fact := range old {
				if !slices.Contains(fromSample, fact) {
					t.Errorf("proposed: %q is not reported as of the sample: %v", fact, fromSample)
				}
			}

			marked := func(when, query string) {
				t.Helper()
				all, marks := e.shownPreview(t, p.ID, query)
				for _, fact := range old {
					bare := strings.NewReplacer(" ", "", " ", "").Replace(fact)
					if !strings.Contains(all, fact) || !strings.Contains(strings.NewReplacer(" ", "", " ", "").Replace(marks[factFill]), bare) {
						t.Errorf("%s: %q is not shown marked: %q\n%s", when, fact, marks[factFill], all)
					}
				}
			}
			// preview, then apply
			marked("offered", "?proposals=true")
			proposal := offered.Questions[0]
			p = wantPage(t, e.wording(t, p, 1, map[string]any{
				"subject": "Заміна насоса", "proposal_id": offered.ID, "report_fragments": proposal.Report,
				"motion_fragments": proposal.Motion, "fragments": proposal.Fragments,
			}), http.StatusOK)
			marked("taken", "")

			// the layout the model gave holds them too: saving lists them, and a protocol without them elsewhere marks them
			if got.Layout == nil {
				t.Fatal("no layout composed")
			}
			body := map[string]any{"name": "З прикладу", "body": *got.Layout, "is_default": true, "facts_confirmed": false}
			wantProblem(t, "unseen facts of the layout", e.call(t, "head", "POST", layoutsPath(e.a), body), 409, "governance.sample_facts_unconfirmed")
			body["facts_confirmed"] = true
			mustStatus(t, e.call(t, "head", "POST", layoutsPath(e.a), body), 201)
			p = e.newProtocol(t)
			marked("the layout", "")
		})
	}
}

// AC-134: the original is kept beside what was made of it, and goes to the trash with the last of them.
func TestKeepExampleFile(t *testing.T) {
	e := newPollEnv(t, func(c *pgxpool.Config) { c.MaxConns = 1 }) // a Drive call inside a transaction would hang
	probe := func() { e.rows(t, "files") }
	e.files.onUpload, e.files.onTrash = probe, probe
	first := e.sample(t, sampleInput("Перший", "", "", "Так."))
	second := e.sample(t, sampleInput("Другий", "", "", "Ні."))
	layout := e.addLayout(t, "Наш", "А", false)
	data := exampleDocx(t)

	kept := decodeCase[fileRef](t, mustStatus(t, e.keep(t, "head", "Протокол.docx", data, layout.ID, first.ID, second.ID), 201))
	if kept.Name != "Протокол.docx" || kept.MediaType != docxType {
		t.Fatalf("kept = %+v", kept)
	}
	if got := e.originals(t); !slices.Equal(got, []string{"Перший|Протокол.docx", "Другий|Протокол.docx"}) {
		t.Fatalf("samples = %v", got)
	}
	if l := e.layouts(t, "head")[0]; l.ExampleFile == nil || l.ExampleFile.ID != kept.ID || l.Revision != layout.Revision {
		t.Fatalf("layout = %+v", l)
	}
	if up := e.files.uploaded(); len(up) != 1 || e.rows(t, "files") != 1 {
		t.Fatalf("uploads = %v", up)
	}
	down := e.json(t, "head", "GET", "/governance/associations/"+e.a+"/files/"+kept.ID, "")
	if down.status != 200 || !bytes.Equal(down.body, data) || down.header.Get("Content-Type") != docxType ||
		!strings.HasPrefix(down.header.Get("Content-Disposition"), "attachment;") {
		t.Errorf("download: %d %v", down.status, down.header)
	}
	if got := e.json(t, "head", "GET", libBase(e.a), ""); strings.Contains(string(got.body), "docx") {
		t.Errorf("the library lists the original: %s", got.body)
	}
	// A .docx is no document.
	wantProblem(t, "a docx as a document", e.libUpload(t, "head", e.a, "a.docx", data, ""), 422, "governance.file_invalid", "/file")

	// Removing it on a save takes it off that one only.
	in := sampleInput("Перший", "", "", "Так.")
	in["remove_example_file"] = true
	mustStatus(t, e.call(t, "head", "PUT", templatePath(e.a, first.ID, 1), in), 200)
	if got := e.originals(t); !slices.Equal(got, []string{"Перший|-", "Другий|Протокол.docx"}) || len(e.trashedFiles()) != 0 {
		t.Fatalf("after the removal: %v, trashed %v", got, e.trashedFiles())
	}
	mustStatus(t, e.deleteTemplate(t, "head", second), 204)
	if len(e.trashedFiles()) != 0 || e.rows(t, "files") != 1 {
		t.Fatal("trashed while the layout names it")
	}
	// Replaced on the last one that names it.
	other := decodeCase[fileRef](t, mustStatus(t, e.keep(t, "head", "Новий.pdf", casePDF, layout.ID), 201))
	if other.MediaType != "application/pdf" || len(e.trashedFiles()) != 1 || e.rows(t, "files") != 1 {
		t.Fatalf("replace: %+v, trashed %v", other, e.trashedFiles())
	}
	mustStatus(t, e.json(t, "head", "DELETE", layoutPath(e.a, layout.ID, 1), ""), 204)
	if len(e.trashedFiles()) != 2 || e.rows(t, "files") != 0 {
		t.Fatalf("after the last: trashed %v", e.trashedFiles())
	}
	var history []string
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		rows, err := tx.Query(ctx, `SELECT coalesce(before->>'example_file', '-') || ' > ' || coalesce(after->>'example_file', '-')
			FROM change_records WHERE before ? 'example_file' OR after ? 'example_file'`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			history = append(history, s)
		}
	})
	for _, want := range []string{"- > Протокол.docx", "Протокол.docx > -", "Протокол.docx > Новий.pdf", "Новий.pdf > -"} {
		if !slices.Contains(history, want) {
			t.Errorf("the history lacks %q: %v", want, history)
		}
	}
}

func TestKeepExampleFileFails(t *testing.T) {
	e := newPollEnv(t)
	sample := e.sample(t, sampleInput("Мій", "", "", "Так."))
	unchanged := func(what string, uploads int) {
		t.Helper()
		if got := e.originals(t); !slices.Equal(got, []string{"Мій|-"}) || e.rows(t, "files") != 0 || len(e.files.uploaded()) != uploads {
			t.Errorf("%s: %v, %d uploads", what, got, len(e.files.uploaded()))
		}
	}
	wantProblem(t, "another kind", e.keep(t, "head", "a.txt", []byte("просто текст"), "", sample.ID), 422, "governance.file_invalid", "/file")
	wantProblem(t, "a zip", e.keep(t, "head", "a.docx", []byte("PK\x03\x04 nothing"), "", sample.ID), 422, "governance.file_invalid", "/file")
	wantProblem(t, "no owner", e.keep(t, "head", "a.pdf", casePDF, ""), 422, "", "/template_ids")
	wantProblem(t, "unknown", e.keep(t, "head", "a.pdf", casePDF, uuid.NewString(), sample.ID), 422, "", "/layout_id")
	unchanged("refusals", 0)

	e.files.unavailable = true
	wantProblem(t, "a failing upload", e.keep(t, "head", "a.pdf", casePDF, "", sample.ID), 503, "governance.storage_unavailable")
	e.files.unavailable = false
	unchanged("upload", 0)

	// The record fails after the upload: nothing is left in the storage.
	e.files.badRevision = true
	if got := e.keep(t, "head", "a.pdf", casePDF, "", sample.ID); got.status != http.StatusInternalServerError {
		t.Errorf("record: %d %s", got.status, got.body)
	}
	e.files.badRevision = false
	unchanged("record", 1)
	if len(e.files.removed) != 1 {
		t.Errorf("orphans removed = %v", e.files.removed)
	}

	b := newCaseEnv(t)
	theirs := b.sample(t, sampleInput("Мій", "", "", "Так."))
	wantProblem(t, "not connected", b.keep(t, "head", "a.pdf", casePDF, "", theirs.ID), 409, "governance.drive_not_connected")
}

// Two deletions of the last two names of one original at once: the second waits for the first, so one of them finds
// it unnamed.
func TestConcurrentReleaseOfAnOriginal(t *testing.T) {
	e := newPollEnv(t)
	first := e.sample(t, sampleInput("Перший", "", "", "Так."))
	second := e.sample(t, sampleInput("Другий", "", "", "Ні."))
	kept := decodeCase[fileRef](t, mustStatus(t, e.keep(t, "head", "a.pdf", casePDF, "", first.ID, second.ID), 201))

	done := make(chan caseResp, 1)
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		// The first deletion, held before its commit: its row is gone and the file is locked.
		for _, q := range []struct{ sql, id string }{
			{`DELETE FROM decision_templates WHERE id = $1`, first.ID},
			{`SELECT id FROM files WHERE id = $1 FOR UPDATE`, kept.ID},
		} {
			if _, err := tx.Exec(ctx, q.sql, q.id); err != nil {
				t.Fatal(err)
			}
		}
		go func() { done <- e.deleteTemplate(t, "head", second) }()
		for range 100 {
			var waiting int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM pg_locks WHERE NOT granted`).Scan(&waiting); err != nil {
				t.Fatal(err)
			}
			if waiting > 0 || len(done) > 0 {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	})
	mustStatus(t, <-done, 204)
	// The first one saw the second name still there, so it was the second that had to trash it.
	if len(e.trashedFiles()) != 1 || e.rows(t, "files") != 0 {
		t.Errorf("trashed %v, files %d", e.trashedFiles(), e.rows(t, "files"))
	}
}
