package governance_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/pdfpages"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// Splitting a file with several documents (board-protocol T47: AC-79 to AC-81, ADR-0022).

type splitDoc struct {
	ID   string `json:"id"`
	File struct {
		Name string `json:"original_name"`
	} `json:"file"`
	Card struct {
		Revision int `json:"revision"`
	} `json:"card"`
	Superseded bool `json:"superseded"`
	UsedIn     []struct {
		ProtocolID string `json:"protocol_id"`
	} `json:"used_in"`
	Reading *struct {
		readingJSON
		PageCount *int       `json:"page_count"`
		Parts     []partJSON `json:"parts"`
	} `json:"reading"`
}

// splittable is a document with a reading of several documents.
type splittable struct{ id, reading string }

func (e *caseEnv) splittable(t *testing.T, name string, data []byte) splittable {
	t.Helper()
	id := e.libPDF(t, name, data)
	return splittable{id, readParts(t, e.read(t, id)).Reading.ID}
}

func (e *caseEnv) twoPages(t *testing.T) splittable {
	t.Helper()
	return e.splittable(t, "two.pdf", pdfOf(2, "two_documents"))
}

func splitPath(assoc, id string) string { return libBase(assoc) + "/" + id + "/split" }

func splitBody(reading string, revision int, ranges ...[2]int) string {
	parts := []map[string]int{}
	for _, r := range ranges {
		parts = append(parts, map[string]int{"first_page": r[0], "last_page": r[1]})
	}
	raw, _ := json.Marshal(map[string]any{"reading_id": reading, "card_revision": revision, "parts": parts})
	return string(raw)
}

var onePageEach = [][2]int{{1, 1}, {2, 2}}

func (e *caseEnv) split(t *testing.T, d splittable, ranges ...[2]int) caseResp {
	t.Helper()
	if ranges == nil {
		ranges = onePageEach
	}
	return e.json(t, "head", "POST", splitPath(e.a, d.id), splitBody(d.reading, 0, ranges...))
}

func splitOK(t *testing.T, got caseResp) []splitDoc {
	t.Helper()
	if got.status != http.StatusCreated {
		t.Fatalf("split: status = %d, want 201; body %s", got.status, got.body)
	}
	return decodeCase[struct {
		Items []splitDoc `json:"items"`
	}](t, got).Items
}

// splitState is what a split may change: A's rows and the storage's files.
func (e *caseEnv) splitState(t *testing.T) string {
	t.Helper()
	var out []string
	for _, table := range []string{"case_documents", "files", "document_card_revisions", "document_readings", "document_reading_parts", "agenda_item_documents"} {
		out = append(out, fmt.Sprintf("%s=%d", table, e.rows(t, table)))
	}
	return fmt.Sprintf("%v stored=%d", out, e.files.stored())
}

// refused splits, expects the problem and nothing changed.
func (e *caseEnv) refused(t *testing.T, what string, split func() caseResp, status int, code string, pointers ...string) {
	t.Helper()
	before, trashed := e.splitState(t), len(e.files.trashed)
	wantProblem(t, what, split(), status, code, pointers...)
	if after := e.splitState(t); after != before || len(e.files.trashed) != trashed {
		t.Errorf("%s: %s, was %s; trashed %d, was %d", what, after, before, len(e.files.trashed), trashed)
	}
}

func (e *caseEnv) pagesOf(t *testing.T, data []byte) int {
	t.Helper()
	n, err := pdfpages.New().Count(context.Background(), data)
	if err != nil {
		t.Fatalf("count the pages of a stored part: %v", err)
	}
	return n
}

// AC-79: own files with only their pages, the proposed values as unsaved readings, the original gone.
func TestSplitDocument(t *testing.T) {
	e := newLibEnv(t)
	d := e.twoPages(t)
	logs := captureLog(t)
	original := e.files.handedOut()[0]
	got := splitOK(t, e.split(t, d))

	if len(got) != 2 || got[0].File.Name != "two, с. 1.pdf" || got[1].File.Name != "two, с. 2.pdf" {
		t.Fatalf("documents = %+v", got)
	}
	uploads := e.files.uploaded()
	for i, up := range uploads[1:] {
		if n := e.pagesOf(t, up.Data); n != 1 || up.MediaType != "application/pdf" || len(up.Path) != 1 || up.Path[0].Key != "documents" {
			t.Errorf("part %d: %d pages, %s in %v", i, n, up.MediaType, up.Path)
		}
	}
	for i, want := range []struct {
		number string
		total  int64
	}{{"7/26", 1200000}, {"15", 600000}} {
		doc := got[i]
		r := doc.Reading
		if doc.Card.Revision != 0 || r == nil || !r.Unsaved || *r.Number != want.number || *r.Total != want.total || r.PageCount != nil || len(r.Parts) != 0 || r.ID == d.reading {
			t.Errorf("document %d = %+v, reading %+v", i, doc, r)
			continue
		}
		if again := e.readGet(t, doc.ID); again.Reading == nil || again.Reading.ID != r.ID || again.Reading.Number == nil {
			t.Errorf("GET %d = %+v", i, again)
		}
	}
	wantProblem(t, "the original", e.json(t, "head", "GET", libBase(e.a)+"/"+d.id, ""), 404, "")
	for table, want := range map[string]int{"case_documents": 2, "files": 2, "document_readings": 2, "document_reading_parts": 0} {
		if n := e.rows(t, table); n != want {
			t.Errorf("%s = %d, want %d", table, n, want)
		}
	}
	if len(e.files.trashed) != 1 || !slices.Equal(e.files.trashed[0].Files, []string{original}) || len(e.files.removed) != 0 {
		t.Errorf("trashed = %+v, removed = %v, want the original's file trashed", e.files.trashed, e.files.removed)
	}
	saved := libOK(t, e.libSave(t, got[0].ID, 0, map[string]any{"number": "7/26", "reading_id": got[0].Reading.ID}), 200)
	if saved.Card.Revision != 1 {
		t.Errorf("card = %+v", saved.Card)
	}
	if log := logs.String(); !strings.Contains(log, "document split") || strings.Contains(log, "two") || strings.Contains(log, "7/26") {
		t.Errorf("log = %s", log)
	}
}

// AC-79: in a справа the parts stay in it and in its folder; the person's card of the original goes with it.
func TestSplitDocumentOfACaseWithACard(t *testing.T) {
	e := newLibEnv(t)
	c := e.mustCreate(t, "head", e.a, caseTitle1)
	long := strings.Repeat("ї", 251) + ".pdf"
	id := decodeCase[caseDoc](t, e.upload(t, "head", e.a, c.ID, long, "application/pdf", pdfOf(3, "two_documents"), map[string]string{"document_date": "2026-11-05"})).ID
	d := splittable{id, readParts(t, e.read(t, id)).Reading.ID}
	libOK(t, e.libSave(t, id, 0, map[string]any{"number": "mine", "document_date": "2026-11-09"}), 200)
	// Over the daily limit: the copied reading counts towards it, and a split is never refused by it.
	e.seedReadings(t, e.a, e.headA, id, "failed", "1 hour", 100)

	got := splitOK(t, e.json(t, "head", "POST", splitPath(e.a, id), splitBody(d.reading, 1, [2]int{1, 1}, [2]int{2, 3})))
	if n := len([]rune(got[1].File.Name)); n != 255 || !strings.HasSuffix(got[1].File.Name, "ї, с. 2–3.pdf") {
		t.Errorf("name of %d characters = %q", n, got[1].File.Name)
	}
	// The border of the second part moved from page 2 to pages 2–3: it has no values.
	if got[0].Reading == nil || got[1].Reading != nil {
		t.Errorf("readings = %+v and %+v", got[0].Reading, got[1].Reading)
	}
	uploads := e.files.uploaded()
	if pages := []int{e.pagesOf(t, uploads[1].Data), e.pagesOf(t, uploads[2].Data)}; !slices.Equal(pages, []int{1, 2}) {
		t.Errorf("pages = %v", pages)
	}
	if len(uploads[1].Path) != 2 || uploads[1].Path[1].Key != "case:"+c.ID {
		t.Errorf("folder = %v", uploads[1].Path)
	}
	detail := decodeCase[caseDetail](t, e.open(t, "head", e.a, c.ID))
	if len(detail.Documents) != 2 || deref(detail.Documents[0].DocumentOn) != "2026-11-05" || e.rows(t, "document_card_revisions") != 0 {
		t.Errorf("documents of the справа = %+v", detail.Documents)
	}
}

// AC-79: two documents on one sheet both take it; identical ranges get the two proposals in order.
func TestSplitDocumentsOnOnePage(t *testing.T) {
	e := newLibEnv(t)
	got := splitOK(t, e.split(t, e.splittable(t, "one.pdf", pdfOf(1, "two_on_one_page")), [2]int{1, 1}, [2]int{1, 1}))
	if got[0].Reading == nil || got[1].Reading == nil || *got[0].Reading.Number != "7/26" || *got[1].Reading.Number != "15" {
		t.Errorf("readings = %+v and %+v", got[0].Reading, got[1].Reading)
	}
}

// AC-79, AC-80: what is refused before anything is stored.
func TestSplitDocumentRefusals(t *testing.T) {
	e := newLibEnv(t)
	d := e.splittable(t, "three.pdf", pdfOf(3, "two_documents"))
	with := func(d splittable, revision int, ranges ...[2]int) func() caseResp {
		return func() caseResp {
			return e.json(t, "head", "POST", splitPath(e.a, d.id), splitBody(d.reading, revision, ranges...))
		}
	}
	all := [][2]int{{1, 1}, {2, 3}}
	e.refused(t, "a gap", with(d, 0, [2]int{1, 1}, [2]int{3, 3}), 422, "", "/parts")
	e.refused(t, "the last page left out", with(d, 0, [2]int{1, 1}, [2]int{2, 2}), 422, "", "/parts")
	e.refused(t, "out of the file", with(d, 0, [2]int{1, 3}, [2]int{2, 4}), 422, "", "/parts/1")
	e.refused(t, "first after last", with(d, 0, [2]int{1, 3}, [2]int{3, 2}), 422, "", "/parts/1")
	e.refused(t, "a stale card", with(d, 1, all...), 409, "governance.document_card_conflict")
	if got := with(d, 0, [2]int{1, 3})(); got.status != http.StatusUnprocessableEntity {
		t.Errorf("one part: %d %s", got.status, got.body)
	}
	older := d
	d.reading = readParts(t, e.read(t, d.id)).Reading.ID
	e.refused(t, "an older reading", with(older, 0, all...), 422, "", "/reading_id")
	e.refused(t, "another's reading", with(splittable{d.id, uuid.NewString()}, 0, all...), 422, "", "/reading_id")

	png := e.splittable(t, "photo.png", append(bytes.Clone(casePNG), "spilno-fake:two_documents"...))
	e.refused(t, "a photo", with(png, 0, onePageEach...), 409, "governance.document_not_splittable")
	uncounted := e.splittable(t, "broken.pdf", append(bytes.Clone(casePDF), "spilno-fake:two_documents"...))
	e.refused(t, "pages unknown", with(uncounted, 0, onePageEach...), 409, "governance.document_not_splittable")

	v1 := e.twoPages(t)
	v2 := e.libOK2(t, "v2.pdf", pdfOf(2, "two_documents"), v1.id)
	e.refused(t, "a replaced version", with(v1, 0, onePageEach...), 409, "governance.document_superseded")
	e.refused(t, "earlier versions", with(splittable{v2, readParts(t, e.read(t, v2)).Reading.ID}, 0, onePageEach...), 409, "governance.document_not_splittable")

	// The file decides, not the number the reading recorded.
	e.sql(t, `UPDATE document_readings SET page_count = 4 WHERE id = $1`, d.reading)
	e.refused(t, "a page the file does not have", with(d, 0, [2]int{1, 3}, [2]int{4, 4}), 422, "", "/parts/1")
}

func (e *caseEnv) libOK2(t *testing.T, name string, data []byte, previous string) string {
	t.Helper()
	return libOK(t, e.libUpload(t, "head", e.a, name, data, previous), http.StatusCreated).ID
}

// draftWith is a draft of two items that both rest on the documents.
func (e *caseEnv) draftWith(t *testing.T, documents ...string) pageProtocol {
	t.Helper()
	p := e.addPageItem(t, e.newProtocol(t))
	p = e.addPageItem(t, p)
	p = wantPage(t, e.link(t, p, 0, documents...), http.StatusOK)
	return wantPage(t, e.link(t, p, 1, documents...), http.StatusOK)
}

func rested(p pageProtocol, item int) (out []string) { return p.Items[item].documentIDs() }

// AC-80: the items of every чернетка rest on all the new documents instead, one revision per protocol.
func TestSplitMovesLinksOfDrafts(t *testing.T) {
	e := newPageEnv(t)
	d := e.twoPages(t)
	other := e.libAdd(t, "other.pdf", "").ID
	drafts := []pageProtocol{e.draftWith(t, other, d.id), e.draftWith(t, d.id)}

	got := splitOK(t, e.split(t, d))
	ids := []string{got[0].ID, got[1].ID}
	for i, before := range drafts {
		after := e.readProtocol(t, before.ID)
		want := ids
		if i == 0 {
			want = append([]string{other}, ids...)
		}
		for item := range 2 {
			if !slices.Equal(rested(after, item), want) {
				t.Errorf("draft %d item %d rests on %v, want %v", i, item, rested(after, item), want)
			}
		}
		if after.Revision != before.Revision+1 {
			t.Errorf("draft %d: revision %d, was %d", i, after.Revision, before.Revision)
		}
	}
	if len(got[0].UsedIn) != 2 || len(got[1].UsedIn) != 2 {
		t.Errorf("used in = %+v", got[0].UsedIn)
	}
}

// AC-80: a value in a text, or anything but the links of чернетки resting on the document, refuses.
func TestSplitRefusesADocumentInUse(t *testing.T) {
	e := newPageEnv(t)
	t.Run("a value in the text", func(t *testing.T) {
		d := e.twoPages(t)
		p := e.draftWith(t, d.id)
		wantPage(t, e.word(t, p, 0, "Насос", value(p.Items[0].Documents[0].ID, "total")), http.StatusOK)
		e.refused(t, "value", func() caseResp { return e.split(t, d) }, 409, "governance.document_in_text")
		if got := e.readProtocol(t, p.ID); got.Revision != p.Revision+1 {
			t.Errorf("revision = %d", got.Revision)
		}
	})
	for _, state := range []string{"ready_for_voting", "ready_for_signing", "signed", "withdrawn"} {
		t.Run("linked by a "+state+" protocol", func(t *testing.T) {
			d := e.twoPages(t)
			p := e.draftWith(t, d.id)
			e.sql(t, `UPDATE protocols SET state = $1 WHERE id = $2`, state, p.ID)
			e.refused(t, state, func() caseResp { return e.split(t, d) }, 409, "governance.document_in_use")
		})
	}
	t.Run("the source of a decision value", func(t *testing.T) {
		d := e.twoPages(t)
		p := e.addPageItem(t, e.newProtocol(t))
		slot := uuid.NewString()
		e.sql(t, `INSERT INTO decision_slots (id, association_id, agenda_item_id, kind, status) VALUES ($1, $2, $3, 'amount', 'unconfirmed')`, slot, e.a, p.Items[0].ID)
		e.sql(t, `INSERT INTO slot_values (id, association_id, slot_id, origin, source_document_id) VALUES ($1, $2, $3, 'human', $4)`, uuid.NewString(), e.a, slot, d.id)
		e.refused(t, "slot value", func() caseResp { return e.split(t, d) }, 409, "governance.document_in_use")
	})
	t.Run("of a справа behind a protocol out of draft", func(t *testing.T) {
		c := e.mustCreate(t, "head", e.a, caseTitle1)
		id := decodeCase[caseDoc](t, e.upload(t, "head", e.a, c.ID, "a.pdf", "application/pdf", pdfOf(2, "two_documents"), nil)).ID
		d := splittable{id, readParts(t, e.read(t, id)).Reading.ID}
		p := e.addPageItem(t, e.newProtocol(t))
		e.sql(t, `UPDATE agenda_items SET case_id = $1 WHERE id = $2`, c.ID, p.Items[0].ID)
		e.sql(t, `UPDATE protocols SET state = 'signed' WHERE id = $1`, p.ID)
		e.refused(t, "case", func() caseResp { return e.split(t, d) }, 409, "governance.document_in_use")
	})
}

// AC-79: a lost answer to the COMMIT of a split removes and trashes nothing, and every file id is in the log.
func TestSplitKeepsTheFilesWhenTheCommitOutcomeIsUnknown(t *testing.T) {
	var armed atomic.Bool
	e := newCaseEnv(t, losingCommit(&armed))
	e.connectStorage(t, uuid.MustParse(e.a))
	d := e.twoPages(t)
	logs := captureLog(t)

	// Armed while the storage holds a part: the next COMMIT is the one that records the split.
	e.onUploadOnce(func() { armed.Store(true) })
	got := e.split(t, d)
	if got.status != http.StatusInternalServerError || armed.Load() {
		t.Fatalf("split with a lost COMMIT answer: status = %d, still armed = %t; body %s", got.status, armed.Load(), got.body)
	}
	if n := e.rows(t, "case_documents"); n != 2 || e.files.stored() != 3 || len(e.files.removed) != 0 || len(e.files.trashed) != 0 {
		t.Errorf("documents = %d, stored = %d, removed = %v, trashed = %v, want all kept", n, e.files.stored(), e.files.removed, e.files.trashed)
	}
	log, ids := logs.String(), e.files.handedOut()
	for _, id := range []string{ids[0], ids[2], ids[4]} { // the original, then the parts
		if !strings.Contains(log, id) {
			t.Errorf("no storage id %q in the log %q", id, log)
		}
	}
}

// AC-79: a storage that answers nothing holds neither a failed nor a finished split past their short bounds.
func TestSplitDoesNotWaitForAHangingStorage(t *testing.T) {
	e := newLibEnv(t)
	d := e.splittable(t, "three.pdf", pdfOf(3, "two_documents"))
	ranges := [][2]int{{1, 1}, {2, 2}, {3, 3}}
	logs := captureLog(t)
	e.files.hang = true
	e.files.failUpload = len(e.files.uploaded()) + 3

	began := time.Now()
	wantProblem(t, "a failed split", e.split(t, d, ranges...), 503, "governance.storage_unavailable")
	if took := time.Since(began); took > 15*time.Second {
		t.Errorf("the failed split took %s, want one deadline for both removals", took)
	}
	ids := e.files.handedOut()
	for _, id := range []string{ids[2], ids[4]} {
		if !strings.Contains(logs.String(), id) {
			t.Errorf("no storage id %q of a part left in the log %q", id, logs.String())
		}
	}

	e.files.failUpload = 0
	began = time.Now()
	splitOK(t, e.split(t, d, ranges...))
	if took := time.Since(began); took > 10*time.Second {
		t.Errorf("the split took %s, want the trashing bounded", took)
	}
	if !strings.Contains(logs.String(), ids[0]) {
		t.Errorf("no storage id of the original left in the log %q", logs.String())
	}
}

// AC-74, AC-79: a file that is gone, replaced or unreachable is told apart in the log, by ids only.
func TestUnreadStoredFileIsLogged(t *testing.T) {
	e := newLibEnv(t)
	d := e.twoPages(t)
	original := e.files.handedOut()[0]
	data := e.files.data[original]
	for reason, arm := range map[string]func(){
		"missing":         func() { delete(e.files.data, original) },
		"digest_mismatch": func() { e.files.data[original] = casePDF },
		"storage_failed":  func() { e.files.openErr = errors.New("secret text of the library") },
	} {
		arm()
		for name, ask := range map[string]func() caseResp{
			"reading": func() caseResp { return e.read(t, d.id) },
			"split":   func() caseResp { return e.split(t, d) },
		} {
			logs := captureLog(t)
			wantProblem(t, name, ask(), 503, "governance.storage_unavailable")
			log := logs.String()
			for _, want := range []string{"reason=" + reason, "document_id=" + d.id, "association_id=" + e.a, "file_id="} {
				if !strings.Contains(log, want) {
					t.Errorf("%s, %s: no %q in the log %q", name, reason, want, log)
				}
			}
			if strings.Contains(log, "secret text") || strings.Contains(log, original) {
				t.Errorf("%s, %s: log = %q", name, reason, log)
			}
		}
		e.files.data[original], e.files.openErr = data, nil
	}
}

// AC-78, AC-79: a document that was found but not read is offered with its pages and opens as an empty card.
func TestSplitKeepsAnUnreadDocument(t *testing.T) {
	e := newLibEnv(t)
	e.reader.SetHook(func(_ context.Context, a ports.Reading) (ports.Reading, error) {
		a.Documents = append(a.Documents, domain.FoundDocument{FirstPage: 3, LastPage: 3, Printed: domain.PrintedDocument{Kind: "other"}})
		return a, nil
	})
	id := e.libPDF(t, "three.pdf", pdfOf(3, "two_documents"))
	r := readParts(t, e.read(t, id)).Reading
	if len(r.Parts) != 3 || r.Parts[2] != (partJSON{First: 3, Last: 3}) {
		t.Fatalf("parts = %+v, want the third with pages only", r.Parts)
	}
	got := splitOK(t, e.split(t, splittable{id, r.ID}, [2]int{1, 1}, [2]int{2, 2}, [2]int{3, 3}))
	if len(got) != 3 || got[0].Reading == nil || got[1].Reading == nil || got[2].Reading != nil {
		t.Errorf("documents = %+v, want no reading for the third", got)
	}
	if n := e.rows(t, "document_readings"); n != 2 {
		t.Errorf("document_readings = %d, want 2", n)
	}
}

// onUploadOnce runs change once, during the first upload from now: after the split's checks, before its transaction.
func (e *caseEnv) onUploadOnce(change func()) {
	done := false
	e.files.onUpload = func() {
		if !done {
			done = true
			change()
		}
	}
}

// AC-79: a failure at any step leaves the original whole and no stray file or document.
func TestSplitDocumentFailures(t *testing.T) {
	e := newPageEnv(t)
	d := e.twoPages(t)
	p := e.draftWith(t, d.id)
	failing := func(name string, status int, code string, arm func(), disarm func()) {
		t.Helper()
		arm()
		e.refused(t, name, func() caseResp { return e.split(t, d) }, status, code)
		disarm()
		if got := e.readProtocol(t, p.ID); got.Revision != p.Revision || !slices.Equal(rested(got, 0), []string{d.id}) {
			t.Errorf("%s: protocol = %+v", name, got)
		}
	}
	unavailable := &domain.DomainError{Code: domain.CodeStorageUnavailable}
	failing("download", 503, "governance.storage_unavailable",
		func() { e.files.openErr = unavailable }, func() { e.files.openErr = nil })
	for n := 1; n <= 2; n++ {
		at := len(e.files.uploaded()) + n
		failing(fmt.Sprintf("upload %d", n), 503, "governance.storage_unavailable",
			func() { e.files.failUpload = at }, func() { e.files.failUpload = 0 })
	}
	if len(e.files.removed) != 1 {
		t.Errorf("removed = %v, want the part stored before the second upload failed", e.files.removed)
	}
	before := e.splitState(t)
	e.files.badRevision = true
	if got := e.split(t, d); got.status != http.StatusInternalServerError {
		t.Errorf("transaction: %d %s", got.status, got.body)
	}
	e.files.badRevision = false
	if after := e.splitState(t); after != before {
		t.Errorf("transaction: %s, was %s", after, before)
	}

	// The second page cannot be cut, after the first part was stored.
	broken := e.splittable(t, "broken.pdf", pdfWithBrokenPage())
	removed := len(e.files.removed)
	e.refused(t, "cut", func() caseResp { return e.split(t, broken) }, 422, "governance.document_unreadable")
	if len(e.files.removed) != removed+1 {
		t.Errorf("cut: removed = %v, want the first part", e.files.removed)
	}

	// A trash that fails leaves the split done.
	e.files.trashErr = errors.New("drive is down")
	splitOK(t, e.split(t, d))
}

// pdfWithBrokenPage is two pages of which the second draws with a stream no filter can decode.
func pdfWithBrokenPage() []byte {
	out := pdfOf(2, "two_documents")
	// Object 5 is what the second page's Contents names; the offsets of the objects before the table stay.
	page := []byte("4 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] >>")
	head, tail, ok := bytes.Cut(out, page)
	if !ok {
		panic("the second page moved")
	}
	table := bytes.Index(tail, []byte("xref\n"))
	objects := tail[:table]
	body := append(slices.Clone(head), "4 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 5 0 R >>"...)
	body = append(body, objects...)
	at := len(body)
	body = append(body, "5 0 obj\n<< /Length 3 /Filter /FlateDecode >>\nstream\nxyz\nendstream\nendobj\n"...)
	var offsets []int
	for i := 1; i <= 5; i++ {
		offsets = append(offsets, bytes.Index(body, fmt.Appendf(nil, "\n%d 0 obj", i))+1)
	}
	offsets[4] = at
	xref := len(body)
	body = append(body, "xref\n0 6\n0000000000 65535 f \n"...)
	for _, o := range offsets {
		body = fmt.Appendf(body, "%010d 00000 n \n", o)
	}
	return fmt.Appendf(body, "trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xref)
}

// AC-79: a client that leaves does not leave half a split.
func TestSplitOutlivesTheClient(t *testing.T) {
	e := newLibEnv(t)
	d := e.twoPages(t)
	uploading, release := make(chan struct{}), make(chan struct{})
	e.onUploadOnce(func() { close(uploading); <-release })
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, "POST", e.srv.URL+splitPath(e.a, d.id), strings.NewReader(splitBody(d.reading, 0, onePageEach...)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(e.cookies["head"])
	gone := make(chan error, 1)
	go func() {
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			resp.Body.Close()
		}
		gone <- err
	}()
	<-uploading
	cancel()
	if err := <-gone; !errors.Is(err, context.Canceled) {
		t.Fatalf("request: %v", err)
	}
	time.Sleep(100 * time.Millisecond) // the server notices the closed connection
	close(release)
	for range 100 {
		if e.json(t, "head", "GET", libBase(e.a)+"/"+d.id, "").status == http.StatusNotFound {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if n, stored := e.rows(t, "case_documents"), len(e.files.uploaded()); n != 2 || stored != 3 {
		t.Errorf("documents = %d, uploads = %d, want the split finished", n, stored)
	}
}

// AC-79, AC-80: what happens between the checks and the transaction is seen by the transaction.
func TestSplitDocumentChangedMeanwhile(t *testing.T) {
	e := newPageEnv(t)
	// during splits a new document while change runs, and checks that a refused split took its files back.
	during := func(t *testing.T, change func(d splittable)) (splittable, caseResp) {
		t.Helper()
		d := e.twoPages(t)
		e.onUploadOnce(func() { change(d) })
		removed := len(e.files.removed)
		got := e.split(t, d)
		e.files.onUpload = nil
		if got.status != http.StatusCreated && len(e.files.removed) != removed+2 {
			t.Errorf("removed %d files, want both parts", len(e.files.removed)-removed)
		}
		return d, got
	}
	t.Run("a link", func(t *testing.T) {
		p := e.addPageItem(t, e.newProtocol(t))
		_, got := during(t, func(d splittable) { wantPage(t, e.link(t, p, 0, d.id), http.StatusOK) })
		docs := splitOK(t, got)
		after := e.readProtocol(t, p.ID)
		if !slices.Equal(rested(after, 0), []string{docs[0].ID, docs[1].ID}) || after.Revision != p.Revision+2 {
			t.Errorf("protocol = %+v", after)
		}
	})
	for name, c := range map[string]struct {
		change func(d splittable)
		status int
		code   string
	}{
		"a new version": {func(d splittable) { e.libAdd(t, "v2.pdf", d.id) }, 409, "governance.document_superseded"},
		"a card save": {func(d splittable) { libOK(t, e.libSave(t, d.id, 0, map[string]any{"number": "1"}), 200) },
			409, "governance.document_card_conflict"},
		"a value in a text": {func(d splittable) {
			p := e.draftWith(t, d.id)
			wantPage(t, e.word(t, p, 0, "Насос", value(p.Items[0].Documents[0].ID, "total")), http.StatusOK)
		}, 409, "governance.document_in_text"},
		"a delete":  {func(d splittable) { wantDeleted(t, e.libDelete(t, d.id)) }, 404, ""},
		"a reading": {func(d splittable) { readParts(t, e.read(t, d.id)) }, 422, ""},
	} {
		t.Run(name, func(t *testing.T) {
			_, got := during(t, c.change)
			var pointers []string
			if c.status == 422 {
				pointers = []string{"/reading_id"}
			}
			wantProblem(t, name, got, c.status, c.code, pointers...)
		})
	}
	t.Run("a reading still running", func(t *testing.T) {
		d := e.twoPages(t)
		var split caseResp
		got := e.during(t, d.id, func() { split = e.split(t, d) })
		splitOK(t, split)
		wantProblem(t, "the reading of the split document", got, 404, "")
	})
}

// AC-79: of two splits at once exactly one succeeds, and the other's files are removed.
func TestSplitTwiceAtOnce(t *testing.T) {
	e := newLibEnv(t)
	for range 5 {
		d := e.twoPages(t)
		stored := e.files.stored()
		var got [2]caseResp
		both2(func() { got[0] = e.split(t, d) }, func() { got[1] = e.split(t, d) })
		slices.SortFunc(got[:], func(a, b caseResp) int { return a.status - b.status })
		if got[0].status != 201 || got[1].status != 404 {
			t.Fatalf("splits = %d %s and %d %s", got[0].status, got[0].body, got[1].status, got[1].body)
		}
		// The fake trashes nothing: the original stays beside the two parts.
		if n := e.files.stored(); n != stored+2 {
			t.Fatalf("stored = %d, want %d", n, stored+2)
		}
	}
}

// AC-79, AC-80: against every writer of the document or the protocol at once, neither side loses work, waits for ever
// or leaves a link behind.
func TestSplitAgainstWritersAtOnce(t *testing.T) {
	e := newPageEnv(t)
	c := e.mustCreate(t, "head", e.a, caseTitle1)
	for round := range 4 {
		for name, writer := range map[string]func(d splittable, p pageProtocol) caseResp{
			"link": func(d splittable, p pageProtocol) caseResp { return e.link(t, p, 1, d.id) },
			"unlink": func(_ splittable, p pageProtocol) caseResp {
				return e.call(t, "head", "DELETE", fmt.Sprintf("%s/documents/%s?protocol_revision=%d", e.itemPath(p, 0), p.Items[0].Documents[0].ID, p.Revision), nil)
			},
			"wording": func(_ splittable, p pageProtocol) caseResp {
				return e.word(t, p, 0, "Насос", value(p.Items[0].Documents[0].ID, "total"))
			},
			"a decision value": func(d splittable, p pageProtocol) caseResp {
				return e.call(t, "head", "POST", slotsPath(e.a, p.ID, p.Items[0].ID), map[string]any{"protocol_revision": p.Revision,
					"kind": "amount", "value": map[string]any{"amount_kopiyky": 100, "currency": "UAH", "source_document_id": d.id}})
			},
			"new version": func(d splittable, _ pageProtocol) caseResp {
				return e.upload(t, "head", e.a, c.ID, "v2.pdf", "application/pdf", casePDF, map[string]string{"previous_version_id": d.id})
			},
			"card": func(d splittable, _ pageProtocol) caseResp {
				return e.libSave(t, d.id, 0, map[string]any{"number": "1"})
			},
			"delete":  func(d splittable, _ pageProtocol) caseResp { return e.libDelete(t, d.id) },
			"reading": func(d splittable, _ pageProtocol) caseResp { return e.read(t, d.id) },
		} {
			id := decodeCase[caseDoc](t, e.upload(t, "head", e.a, c.ID, "a.pdf", "application/pdf", pdfOf(2, "two_documents"), nil)).ID
			d := splittable{id, readParts(t, e.read(t, id)).Reading.ID}
			p := e.addPageItem(t, e.newProtocol(t))
			p = e.addPageItem(t, p)
			e.sql(t, `UPDATE agenda_items SET case_id = $1 WHERE id = $2`, c.ID, p.Items[0].ID)
			p = wantPage(t, e.link(t, p, 0, id), http.StatusOK)

			var split, other caseResp
			both2(func() { split = e.split(t, d) }, func() { other = writer(d, p) })
			what := fmt.Sprintf("round %d, %s: split %d %s; writer %d %s", round, name, split.status, split.body, other.status, other.body)
			if split.status >= 500 || other.status >= 500 {
				t.Fatal(what)
			}
			after := e.readProtocol(t, p.ID)
			switch {
			case split.status == 201:
				// The writer either came first and its work is in the result, or was refused.
				docs := splitOK(t, split)
				if other.status < 300 && name != "link" && name != "unlink" && name != "card" && name != "reading" {
					t.Error("both succeeded: " + what)
				}
				for _, got := range rested(after, 0) {
					if got != docs[0].ID && got != docs[1].ID {
						t.Error("a link to the original: " + what)
					}
				}
				wantUnlinked := name == "unlink" && other.status < 300
				if (len(rested(after, 0)) == 0) != wantUnlinked || (name == "link" && other.status == 200 && len(rested(after, 1)) != 2) {
					t.Error("links lost: " + what)
				}
			case name != "delete" && e.json(t, "head", "GET", libBase(e.a)+"/"+id, "").status != http.StatusOK:
				t.Error("the original is gone: " + what)
			case name != "delete" && name != "reading" && other.status >= 300:
				t.Error("both refused: " + what)
			}
			// Put away, so the next round starts with no document of the справа.
			e.sql(t, `UPDATE agenda_items SET case_id = NULL`)
			e.sql(t, `DELETE FROM agenda_item_documents`)
		}
	}
}

// AC-81: another association and a former member get the answer a missing id gets; nothing is stored.
func TestSplitIsScoped(t *testing.T) {
	e := newLibEnv(t)
	d := e.twoPages(t)
	body := splitBody(d.reading, 0, onePageEach...)
	missing := uuid.NewString()
	as := func(who, assoc, id string) func() caseResp {
		return func() caseResp { return e.json(t, who, "POST", splitPath(assoc, id), body) }
	}
	e.refused(t, "B's document", as("head", e.a, e.foreignDoc.String()), 404, "")
	e.refused(t, "a missing id", as("head", e.a, missing), 404, "")
	foreign, absent := as("head", e.a, e.foreignDoc.String())(), as("head", e.a, missing)()
	if strings.ReplaceAll(string(foreign.body), e.foreignDoc.String(), "") != strings.ReplaceAll(string(absent.body), missing, "") {
		t.Errorf("foreign = %s, missing = %s", foreign.body, absent.body)
	}
	e.refused(t, "B's голова", as("bhead", e.a, d.id), 403, "identity.not_current_member")
	e.refused(t, "B's голова, a missing id", as("bhead", e.a, missing), 403, "identity.not_current_member")
	disabling, _ := json.Marshal(map[string]string{"reason": caseWhy})
	if got := e.json(t, "operator", "POST", "/identity/operator/associations/"+e.a+"/disabling", string(disabling)); got.status != http.StatusOK {
		t.Fatalf("disableAssociation: %d %s", got.status, got.body)
	}
	e.refused(t, "disabled", as("head", e.a, d.id), 403, "identity.association_disabled")
	e.sql(t, `UPDATE board_member_revisions SET term_start = current_date - 30, term_end = current_date - 1 WHERE board_member_id = $1`, e.headA)
	e.refused(t, "a former member", as("head", e.a, d.id), 403, "identity.not_current_member")
	e.seed(t, uuid.MustParse(e.b), func(ctx context.Context, tx db.DBTX) {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM document_reading_parts`).Scan(&n); err != nil || n != 0 {
			t.Errorf("B reads %d parts (%v)", n, err)
		}
	})
}

// Repo ADR 0007: the ревізор writes nothing, and a reading or a split stops before the model and the storage.
func TestAuditorNeitherReadsNorSplits(t *testing.T) {
	e := newLibEnv(t)
	d := e.twoPages(t)
	e.seed(t, uuid.MustParse(e.a), func(_ context.Context, tx db.DBTX) {
		governancetest.Member(t, tx, uuid.MustParse(e.a), caseAuditorEmail, "auditor")
	})
	calls, uploads, state := e.reader.Calls(), len(e.files.uploads), e.splitState(t)
	e.refused(t, "a reading", func() caseResp { return e.json(t, "auditor", "POST", e.readPath(e.a, d.id), "") }, 403, "identity.board_only")
	e.refused(t, "a split", func() caseResp {
		return e.json(t, "auditor", "POST", splitPath(e.a, d.id), splitBody(d.reading, 0, onePageEach...))
	}, 403, "identity.board_only")
	if e.reader.Calls() != calls || len(e.files.uploads) != uploads || e.splitState(t) != state {
		t.Errorf("reader calls %d -> %d, uploads %d -> %d, or the data changed", calls, e.reader.Calls(), uploads, len(e.files.uploads))
	}
}
