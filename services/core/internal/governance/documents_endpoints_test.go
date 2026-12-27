package governance_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// The document library over HTTP (board-protocol T45: AC-45 to AC-53), on the environment of the справа tests.

const libSupplier = "ТОВ «Приклад-Сервіс»"

type libAmount struct {
	Kopiyky *int64  `json:"amount_kopiyky"`
	By      *string `json:"confirmed_by_member_id"`
	At      *string `json:"confirmed_at"`
}

type libCard struct {
	Revision     int       `json:"revision"`
	Kind         *string   `json:"kind"`
	Number       *string   `json:"number"`
	Date         *string   `json:"document_date"`
	Counterparty *string   `json:"counterparty"`
	Code         *string   `json:"counterparty_code"`
	Subject      *string   `json:"subject"`
	DueText      *string   `json:"due_text"`
	Description  *string   `json:"description"`
	Currency     string    `json:"currency"`
	Net          libAmount `json:"net"`
	VAT          libAmount `json:"vat"`
	Total        libAmount `json:"total"`
	State        string    `json:"amounts_state"`
}

type libDoc struct {
	ID         string   `json:"id"`
	File       caseFile `json:"file"`
	Card       libCard  `json:"card"`
	Superseded bool     `json:"superseded"`
	Versions   []struct {
		ID       string  `json:"id"`
		Previous *string `json:"previous_version_id"`
	} `json:"versions"`
}

func (d libDoc) versionIDs() (out []string) {
	for _, v := range d.Versions {
		out = append(out, v.ID)
	}
	return out
}

type libPage struct {
	Items      []libDoc `json:"items"`
	NextCursor *string  `json:"next_cursor"`
}

func libBase(assoc string) string { return "/governance/associations/" + assoc + "/documents" }

// newLibEnv is newCaseEnv with A's storage connected.
func newLibEnv(t *testing.T) *caseEnv {
	t.Helper()
	e := newCaseEnv(t)
	e.connectStorage(t, uuid.MustParse(e.a))
	return e
}

func (e *caseEnv) libUpload(t *testing.T, as, assoc, name string, data []byte, previous string) caseResp {
	t.Helper()
	fields := map[string]string{}
	if previous != "" {
		fields["previous_version_id"] = previous
	}
	body, ct := caseMultipart(t, fields, &partSpec{"file", name, "application/pdf", data})
	return e.send(t, as, "POST", libBase(assoc), ct, body)
}

func libOK(t *testing.T, got caseResp, status int) libDoc {
	t.Helper()
	if got.status != status {
		t.Fatalf("status = %d, want %d; body %s", got.status, status, got.body)
	}
	return decodeCase[libDoc](t, got)
}

func (e *caseEnv) libAdd(t *testing.T, name, previous string) libDoc {
	t.Helper()
	return libOK(t, e.libUpload(t, "head", e.a, name, casePDF, previous), http.StatusCreated)
}

func (e *caseEnv) libGet(t *testing.T, id string) libDoc {
	t.Helper()
	return libOK(t, e.json(t, "head", "GET", libBase(e.a)+"/"+id, ""), http.StatusOK)
}

func (e *caseEnv) libSave(t *testing.T, id string, revision int, fields map[string]any) caseResp {
	t.Helper()
	if fields == nil {
		fields = map[string]any{}
	}
	fields["card_revision"] = revision
	b, _ := json.Marshal(fields)
	return e.json(t, "head", "PUT", libBase(e.a)+"/"+id+"/card", string(b))
}

func (e *caseEnv) libConfirm(t *testing.T, id string, revision int, amount string) caseResp {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"card_revision": revision, "amount": amount})
	return e.json(t, "head", "POST", libBase(e.a)+"/"+id+"/card/confirmations", string(b))
}

func (e *caseEnv) libList(t *testing.T, query string) libPage {
	t.Helper()
	got := e.json(t, "head", "GET", libBase(e.a)+"?"+query, "")
	if got.status != http.StatusOK {
		t.Fatalf("list %q: status = %d; body %s", query, got.status, got.body)
	}
	e.noStorageIDs(t, "list", got)
	return decodeCase[libPage](t, got)
}

func libIDs(p libPage) (out []string) {
	for _, d := range p.Items {
		out = append(out, d.ID)
	}
	return out
}

func wantProblem(t *testing.T, what string, got caseResp, status int, code string, pointers ...string) {
	t.Helper()
	if got.status != status || got.code() != code || (len(pointers) > 0 && !slices.Equal(got.pointers(), pointers)) {
		t.Errorf("%s: status = %d code = %q pointers = %v, want %d %q %v; body %s", what, got.status, got.code(), got.pointers(), status, code, pointers, got.body)
	}
}

func fullCard() map[string]any {
	return map[string]any{
		"kind": "estimate", "number": "14", "document_date": "2027-01-08", "counterparty": libSupplier,
		"subject": "Заміна насоса", "due_text": "10 днів", "description": "для будинку 1",
		"net_kopiyky": 4275000, "vat_kopiyky": 855000, "total_kopiyky": 5130000,
	}
}

func isEmptyCard(c libCard) bool {
	return c.Revision == 0 && c.State == "no_card" && c.Kind == nil && c.Number == nil && c.Date == nil && c.Counterparty == nil &&
		c.Subject == nil && c.DueText == nil && c.Description == nil && c.Net.Kopiyky == nil && c.VAT.Kopiyky == nil && c.Total.Kopiyky == nil
}

// AC-45: PDF, JPEG and PNG become documents of no справа, listed first with an empty card; anything else stores nothing.
func TestLibraryUpload(t *testing.T) {
	e := newLibEnv(t)
	for _, f := range []struct {
		name string
		data []byte
	}{{"a.pdf", casePDF}, {"b.jpg", caseJPEG}, {"c.png", casePNG}} {
		d := libOK(t, e.libUpload(t, "head", e.a, f.name, f.data, ""), http.StatusCreated)
		if !isEmptyCard(d.Card) || d.Card.Currency != "UAH" || d.Superseded || !slices.Equal(d.versionIDs(), []string{d.ID}) {
			t.Errorf("%s: uploaded = %+v, want an empty card and one version", f.name, d)
		}
		if ids := libIDs(e.libList(t, "")); ids[0] != d.ID {
			t.Errorf("%s: list = %v, want %s first", f.name, ids, d.ID)
		}
		if got := e.json(t, "head", "GET", "/governance/associations/"+e.a+"/files/"+d.File.ID, ""); got.status != http.StatusOK || string(got.body) != string(f.data) {
			t.Errorf("%s: download status = %d, want the uploaded bytes", f.name, got.status)
		}
	}
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM case_documents WHERE case_id IS NOT NULL AND association_id = $1`, e.a).Scan(&n); err != nil || n != 0 {
			t.Errorf("documents with a справа = %d (%v), want 0", n, err)
		}
	})
	if up := e.files.uploaded()[0]; len(up.Path) != 1 || up.Path[0].Name != "Документи" || up.Path[0].Key == "" {
		t.Errorf("folder = %+v, want «Документи»", up.Path)
	}

	files, docs, stored := e.count(t, e.a, "files"), e.count(t, e.a, "case_documents"), e.files.stored()
	for name, data := range map[string][]byte{"x.exe": []byte("MZ\x90\x00 executable"), "empty.pdf": {}, "big.pdf": append(slices.Clone(casePDF), make([]byte, 20*mebibyte)...)} {
		wantProblem(t, name, e.libUpload(t, "head", e.a, name, data, ""), 422, "governance.file_invalid", "/file")
	}
	wantProblem(t, "unknown previous version", e.libUpload(t, "head", e.a, "a.pdf", casePDF, uuid.NewString()), 422, "", "/previous_version_id")
	if e.count(t, e.a, "files") != files || e.count(t, e.a, "case_documents") != docs || e.files.stored() != stored {
		t.Error("a refused upload stored something")
	}
}

// A file name Postgres would refuse is a refused file, not a 500.
func TestUploadRefusesAFileNameWithNUL(t *testing.T) {
	e := newLibEnv(t)
	body := "--b\r\nContent-Disposition: form-data; name=\"file\"; filename*=utf-8''a%00.pdf\r\nContent-Type: application/pdf\r\n\r\n" +
		string(casePDF) + "\r\n--b--\r\n"
	got := e.send(t, "head", "POST", libBase(e.a), "multipart/form-data; boundary=b", strings.NewReader(body))
	wantProblem(t, "NUL in the file name", got, 422, "governance.file_invalid", "/file")
	if e.files.stored() != 0 {
		t.Error("the file reached the storage")
	}
}

// AC-46: the latest version of a справа's document is in the library with its earlier ones; a branch lists each end.
func TestLibraryShowsDocumentsOfCases(t *testing.T) {
	e := newLibEnv(t)
	c := e.mustCreate(t, "head", e.a, caseTitle1)
	add := func(previous string) string {
		fields := map[string]string{}
		if previous != "" {
			fields["previous_version_id"] = previous
		}
		got := e.upload(t, "head", e.a, c.ID, "k.pdf", "application/pdf", casePDF, fields)
		if got.status != http.StatusCreated {
			t.Fatalf("status = %d; body %s", got.status, got.body)
		}
		return decodeCase[caseDoc](t, got).ID
	}
	v1 := add("")
	v2 := add(v1)
	if ids := libIDs(e.libList(t, "")); !slices.Equal(ids, []string{v2}) {
		t.Fatalf("list = %v, want only the latest %s", ids, v2)
	}
	d := e.libGet(t, v2)
	if !isEmptyCard(d.Card) || d.Superseded || !slices.Equal(d.versionIDs(), []string{v1, v2}) || d.Versions[1].Previous == nil || *d.Versions[1].Previous != v1 {
		t.Errorf("v2 = %+v, want an empty card and versions oldest first", d)
	}
	if old := e.libGet(t, v1); !old.Superseded || !slices.Equal(old.versionIDs(), []string{v1, v2}) {
		t.Errorf("v1 = %+v, want superseded with its descendants", old)
	}

	// A branch made before one line of versions was kept: the справа upload refuses it now.
	v3 := uuid.Must(uuid.NewV7()).String()
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		file := uuid.Must(uuid.NewV7())
		if _, err := tx.Exec(ctx, `INSERT INTO files (id, association_id, drive_file_id, drive_revision_id, sha256, size_bytes,
			media_type, original_name) VALUES ($1, $2, $3, 'r1', '\x00', 1, 'application/pdf', 'k.pdf')`,
			file, e.a, "drive-"+file.String()); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO case_documents (id, association_id, case_id, file_id, previous_version_id, created_by_member_id)
			VALUES ($1, $2, $3, $4, $5, $6)`, v3, e.a, c.ID, file, v1, e.headA); err != nil {
			t.Fatal(err)
		}
	})
	if ids := libIDs(e.libList(t, "")); !slices.Equal(ids, []string{v3, v2}) {
		t.Errorf("list = %v, want both ends of the branch", ids)
	}
	if got := e.libGet(t, v1).versionIDs(); !slices.Equal(got, []string{v1, v2, v3}) {
		t.Errorf("versions of v1 = %v, want the whole tree", got)
	}
	if got := e.libGet(t, v2).versionIDs(); !slices.Equal(got, []string{v1, v2}) {
		t.Errorf("versions of v2 = %v, want its own line", got)
	}
	if docs := decodeCase[caseDetail](t, e.open(t, "head", e.a, c.ID)).Documents; len(docs) != 3 {
		t.Errorf("the справа shows %d documents, want 3", len(docs))
	}
}

// AC-47: a new version starts from the earlier card without date, amounts and confirmations; the replaced one is
// read-only and refuses a further version.
func TestLibraryNewVersion(t *testing.T) {
	e := newLibEnv(t)
	v1 := e.libAdd(t, "v1.pdf", "")
	libOK(t, e.libSave(t, v1.ID, 0, fullCard()), 200)
	old := libOK(t, e.libConfirm(t, v1.ID, 1, "net"), 200).Card

	v2 := e.libAdd(t, "v2.pdf", v1.ID)
	c := v2.Card
	if c.Revision != 1 || c.State != "no_card" || *c.Kind != "estimate" || *c.Number != "14" || *c.Counterparty != libSupplier ||
		*c.Subject != "Заміна насоса" || *c.DueText != "10 днів" || *c.Description != "для будинку 1" || c.Date != nil ||
		c.Net != (libAmount{}) || c.VAT != (libAmount{}) || c.Total != (libAmount{}) {
		t.Errorf("new card = %+v, want the descriptive fields only", c)
	}
	if ids := libIDs(e.libList(t, "")); !slices.Equal(ids, []string{v2.ID}) {
		t.Errorf("list = %v, want the new version only", ids)
	}
	read := e.libGet(t, v1.ID)
	if a, b := libMarshal(t, read.Card), libMarshal(t, old); !read.Superseded || a != b {
		t.Errorf("earlier card = %s, want unchanged %s", a, b)
	}

	stored := e.files.stored()
	wantProblem(t, "save on replaced", e.libSave(t, v1.ID, 2, fullCard()), 409, "governance.document_superseded")
	wantProblem(t, "stale save on replaced", e.libSave(t, v1.ID, 0, fullCard()), 409, "governance.document_superseded")
	wantProblem(t, "confirm on replaced", e.libConfirm(t, v1.ID, 2, "vat"), 409, "governance.document_superseded")
	wantProblem(t, "version of replaced", e.libUpload(t, "head", e.a, "v3.pdf", casePDF, v1.ID), 409, "governance.document_superseded")
	if e.files.stored() != stored {
		t.Error("a refused version reached the storage")
	}

	bare := e.libAdd(t, "bare.pdf", "")
	if d := e.libAdd(t, "bare2.pdf", bare.ID); !isEmptyCard(d.Card) {
		t.Errorf("version of a document without a card = %+v, want none", d.Card)
	}
}

// AC-47: a new version of a справа's document keeps the справа and its folder, and one uploaded through the справа
// copies the card with the date given there.
func TestNewVersionOfACaseDocument(t *testing.T) {
	e := newLibEnv(t)
	c := e.mustCreate(t, "head", e.a, caseTitle1)
	v1 := decodeCase[caseDoc](t, e.upload(t, "head", e.a, c.ID, "v1.pdf", "application/pdf", casePDF, map[string]string{"document_date": "2026-05-05"}))
	if d := e.libGet(t, v1.ID); d.Card.Date == nil || *d.Card.Date != "2026-05-05" || d.Card.Revision != 0 {
		t.Errorf("card without a row = %+v, want the date of the справа upload", d.Card)
	}
	libOK(t, e.libSave(t, v1.ID, 0, fullCard()), 200)

	v2 := e.libAdd(t, "v2.pdf", v1.ID)
	docs := decodeCase[caseDetail](t, e.open(t, "head", e.a, c.ID)).Documents
	if len(docs) != 2 || docs[1].ID != v2.ID || docs[1].CaseID != c.ID {
		t.Fatalf("справа documents = %+v, want the library's new version in it", docs)
	}
	if up := e.files.uploaded(); !slices.Equal(up[1].Path, up[0].Path) {
		t.Errorf("folder = %+v, want the справа's %+v", up[1].Path, up[0].Path)
	}

	v3 := decodeCase[caseDoc](t, e.upload(t, "head", e.a, c.ID, "v3.pdf", "application/pdf", casePDF,
		map[string]string{"previous_version_id": v2.ID, "document_date": "2026-06-06"}))
	card := e.libGet(t, v3.ID).Card
	if card.Revision != 1 || card.State != "no_card" || card.Number == nil || *card.Number != "14" || card.Date == nil || *card.Date != "2026-06-06" || card.Total.Kopiyky != nil {
		t.Errorf("card of a version through the справа = %+v", card)
	}
}

// AC-47: one line of versions holds through a справа too, before the upload and after the lock.
func TestAddCaseDocumentRefusesAVersionOfAReplacedOne(t *testing.T) {
	e := newLibEnv(t)
	c := e.mustCreate(t, "head", e.a, caseTitle1)
	add := func(previous string) caseResp {
		return e.upload(t, "head", e.a, c.ID, "k.pdf", "application/pdf", casePDF, map[string]string{"previous_version_id": previous})
	}
	v1 := decodeCase[caseDoc](t, e.upload(t, "head", e.a, c.ID, "k.pdf", "application/pdf", casePDF, nil)).ID

	var arrived sync.WaitGroup
	arrived.Add(2)
	// Both passed the check before the upload; only the one in the recording transaction can stop the second.
	e.files.onUpload = func() { arrived.Done(); arrived.Wait() }
	got := both(func() caseResp { return add(v1) })
	if got[0].status > got[1].status {
		got[0], got[1] = got[1], got[0]
	}
	if got[0].status != 201 {
		t.Fatalf("first = %d %s", got[0].status, got[0].body)
	}
	wantProblem(t, "the second at once", got[1], 409, "governance.document_superseded")
	e.files.onUpload = nil

	stored := e.files.stored()
	wantProblem(t, "a later one", add(v1), 409, "governance.document_superseded")
	if e.files.stored() != stored || len(e.files.removed) != 1 || e.count(t, e.a, "case_documents") != 2 {
		t.Errorf("stored %d removed %v, want no file or row of a refused version", e.files.stored(), e.files.removed)
	}
}

func libMarshal(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// AC-48: values are kept with the author and time of every change; fields may be empty; broken ones are all named.
func TestSaveDocumentCard(t *testing.T) {
	e := newLibEnv(t)
	d := e.libAdd(t, "a.pdf", "")
	in := fullCard()
	in["number"] = "  14  "
	in["due_text"] = "   "
	c := libOK(t, e.libSave(t, d.ID, 0, in), 200).Card
	if c.Revision != 1 || *c.Number != "14" || c.DueText != nil || *c.Date != "2027-01-08" || *c.Total.Kopiyky != 5130000 || c.State != "needs_review" {
		t.Errorf("saved card = %+v", c)
	}
	c = libOK(t, e.libSave(t, d.ID, 1, nil), 200).Card
	if c.Revision != 2 || c.State != "no_amounts" || c.Number != nil || c.Kind != nil || c.Date != nil || c.Net.Kopiyky != nil {
		t.Errorf("emptied card = %+v", c)
	}
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM document_card_revisions WHERE document_id = $1 AND created_by_member_id = $2 AND created_at IS NOT NULL`,
			d.ID, e.headA).Scan(&n); err != nil || n != 2 {
			t.Errorf("revisions with an author and time = %d (%v), want 2", n, err)
		}
	})

	wantProblem(t, "too long and negative", e.libSave(t, d.ID, 2, map[string]any{"number": strings.Repeat("9", 101), "net_kopiyky": -1}),
		422, "", "/net_kopiyky", "/number")
	wantProblem(t, "NUL", e.libSave(t, d.ID, 2, map[string]any{"number": "a\x00b"}), 422, "", "/number")
	wantProblem(t, "NUL in q", e.json(t, "head", "GET", libBase(e.a)+"?q=%00", ""), 422, "", "/query/q")
	if got := e.libGet(t, d.ID).Card.Revision; got != 2 {
		t.Errorf("revision = %d after refused saves, want 2", got)
	}
}

// AC-49, AC-50: one amount is confirmed at a time, with who and when; a change drops only its confirmation.
func TestConfirmDocumentAmounts(t *testing.T) {
	e := newLibEnv(t)
	d := e.libAdd(t, "a.pdf", "")
	save := func(rev int, net, vat, total any) libCard {
		return libOK(t, e.libSave(t, d.ID, rev, map[string]any{"net_kopiyky": net, "vat_kopiyky": vat, "total_kopiyky": total}), 200).Card
	}
	confirm := func(rev int, amount string) libCard { return libOK(t, e.libConfirm(t, d.ID, rev, amount), 200).Card }

	save(0, 100, 20, 120)
	c := confirm(1, "net")
	if c.Revision != 2 || c.Net.By == nil || *c.Net.By != e.headA.String() || c.Net.At == nil || c.VAT.By != nil || c.Total.By != nil || c.State != "needs_review" {
		t.Errorf("after net = %+v", c)
	}
	if again := confirm(2, "net"); libMarshal(t, again) != libMarshal(t, c) {
		t.Errorf("second confirm = %+v, want the card unchanged", again)
	}
	confirm(2, "vat")
	if c = confirm(3, "total"); c.State != "confirmed" {
		t.Errorf("all confirmed = %s", c.State)
	}
	if c = save(4, 100, 21, 120); c.VAT.By != nil || c.Net.By == nil || c.Total.By == nil || c.State != "needs_review" {
		t.Errorf("after changing vat = %+v", c)
	}
	if c = confirm(5, "vat"); c.VAT.By == nil || c.State != "needs_review" {
		t.Errorf("one kopiyka off, all confirmed = %+v, want needs_review", c)
	}
	if c = save(6, 100, nil, 120); c.State != "confirmed" {
		t.Errorf("one missing = %+v, want confirmed: nothing is compared", c)
	}
	wantProblem(t, "empty amount", e.libConfirm(t, d.ID, 7, "vat"), 422, "", "/amount")
}

// AC-51: a change made from a stale revision is refused and the first one is kept.
func TestStaleDocumentCardIsRefused(t *testing.T) {
	e := newLibEnv(t)
	d := e.libAdd(t, "a.pdf", "")
	wantProblem(t, "revision of a card that does not exist", e.libSave(t, d.ID, 3, fullCard()), 409, "governance.document_card_conflict")
	wantProblem(t, "confirm without a card", e.libConfirm(t, d.ID, 1, "net"), 409, "governance.document_card_conflict")
	libOK(t, e.libSave(t, d.ID, 0, fullCard()), 200)
	wantProblem(t, "stale save", e.libSave(t, d.ID, 0, map[string]any{"number": "99"}), 409, "governance.document_card_conflict")
	libOK(t, e.libConfirm(t, d.ID, 1, "net"), 200)
	wantProblem(t, "stale confirm", e.libConfirm(t, d.ID, 1, "vat"), 409, "governance.document_card_conflict")
	if c := e.libGet(t, d.ID).Card; c.Revision != 2 || *c.Number != "14" || c.VAT.By != nil {
		t.Errorf("card = %+v, want the first changes only", c)
	}
}

func both(f func() caseResp) (out [2]caseResp) {
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range out {
		wg.Go(func() {
			<-start
			out[i] = f()
		})
	}
	close(start)
	wg.Wait()
	return out
}

// AC-51: of two simultaneous saves exactly one succeeds.
func TestConcurrentCardSaves(t *testing.T) {
	e := newLibEnv(t)
	d := e.libAdd(t, "a.pdf", "")
	for rev := range 5 {
		got := both(func() caseResp { return e.libSave(t, d.ID, rev, fullCard()) })
		statuses := []int{got[0].status, got[1].status}
		slices.Sort(statuses)
		if !slices.Equal(statuses, []int{200, 409}) {
			t.Fatalf("statuses = %v, want one 200 and one 409; %s %s", statuses, got[0].body, got[1].body)
		}
	}
	if n := e.count(t, e.a, "document_card_revisions"); n != 5 {
		t.Errorf("revisions = %d, want 5", n)
	}
}

// AC-47: of two simultaneous new versions exactly one is stored, and the loser's file leaves the storage.
func TestConcurrentNewVersions(t *testing.T) {
	e := newLibEnv(t)
	v1 := e.libAdd(t, "v1.pdf", "")
	var arrived sync.WaitGroup
	arrived.Add(2)
	// Both passed the check before the upload; only the one in the recording transaction can stop the second.
	e.files.onUpload = func() { arrived.Done(); arrived.Wait() }
	got := both(func() caseResp { return e.libUpload(t, "head", e.a, "v2.pdf", casePDF, v1.ID) })
	if got[0].status > got[1].status {
		got[0], got[1] = got[1], got[0]
	}
	if got[0].status != 201 || got[1].status != 409 || got[1].code() != "governance.document_superseded" {
		t.Fatalf("answers = %d %s / %d %s, want 201 and 409 document_superseded", got[0].status, got[0].body, got[1].status, got[1].body)
	}
	if e.files.stored() != 2 || len(e.files.removed) != 1 || e.count(t, e.a, "case_documents") != 2 || e.count(t, e.a, "files") != 2 {
		t.Errorf("stored = %d removed = %v, want the loser's file removed and no rows of it", e.files.stored(), e.files.removed)
	}
}

// AC-52: a person of another board is refused, and another association's document is as missing as an unknown one.
func TestLibraryIsIsolatedBetweenAssociations(t *testing.T) {
	e := newLibEnv(t)
	d := e.libAdd(t, "a.pdf", "")
	libOK(t, e.libSave(t, d.ID, 0, fullCard()), 200)

	confirm := `{"card_revision":1,"amount":"net"}`
	for name, got := range map[string]caseResp{
		"list":    e.json(t, "bhead", "GET", libBase(e.a), ""),
		"open":    e.json(t, "bhead", "GET", libBase(e.a)+"/"+d.ID, ""),
		"upload":  e.libUpload(t, "bhead", e.a, "x.pdf", casePDF, ""),
		"save":    e.json(t, "bhead", "PUT", libBase(e.a)+"/"+d.ID+"/card", `{"card_revision":1}`),
		"confirm": e.json(t, "bhead", "POST", libBase(e.a)+"/"+d.ID+"/card/confirmations", confirm),
		"file":    e.json(t, "bhead", "GET", "/governance/associations/"+e.a+"/files/"+d.File.ID, ""),
	} {
		wantProblem(t, "A's "+name+" by B's голова", got, 403, "identity.not_current_member")
	}

	page := decodeCase[libPage](t, e.json(t, "bhead", "GET", libBase(e.b), ""))
	if ids := libIDs(page); !slices.Equal(ids, []string{e.foreignDoc.String()}) {
		t.Errorf("B's list = %v, want only B's document", ids)
	}
	if ids := libIDs(e.libList(t, "")); !slices.Equal(ids, []string{d.ID}) {
		t.Errorf("A's list = %v, want only A's document", ids)
	}

	missing := uuid.NewString()
	for name, call := range map[string]func(id string) caseResp{
		"open": func(id string) caseResp { return e.json(t, "bhead", "GET", libBase(e.b)+"/"+id, "") },
		"save": func(id string) caseResp {
			return e.json(t, "bhead", "PUT", libBase(e.b)+"/"+id+"/card", `{"card_revision":1}`)
		},
		"confirm": func(id string) caseResp {
			return e.json(t, "bhead", "POST", libBase(e.b)+"/"+id+"/card/confirmations", confirm)
		},
		"new version": func(id string) caseResp { return e.libUpload(t, "bhead", e.b, "x.pdf", casePDF, id) },
	} {
		want := 404
		if name == "new version" {
			want = 422
		}
		theirs, unknown := call(d.ID), call(missing)
		if theirs.status != want || unknown.status != want || strings.ReplaceAll(string(theirs.body), d.ID, "X") != strings.ReplaceAll(string(unknown.body), missing, "X") {
			t.Errorf("%s: A's document = %d %s, missing = %d %s, want the same %d", name, theirs.status, theirs.body, unknown.status, unknown.body, want)
		}
	}
	if got := e.json(t, "bhead", "GET", "/governance/associations/"+e.b+"/files/"+d.File.ID, ""); got.status != 404 {
		t.Errorf("A's file on B's path: status = %d, want 404", got.status)
	}
	if n := e.count(t, e.b, "case_documents"); n != 1 {
		t.Errorf("B's documents = %d, want 1", n)
	}
}

// AC-53: search, type, «Лише непідтверджені», paging and the empty result.
func TestListDocumentsSearchAndPages(t *testing.T) {
	e := newLibEnv(t)
	add := func(name string, card map[string]any) string {
		d := e.libAdd(t, name, "")
		if card != nil {
			libOK(t, e.libSave(t, d.ID, 0, card), 200)
		}
		return d.ID
	}
	byName := add("Кошторис НАСОС.pdf", nil)
	byNumber := add("a.pdf", map[string]any{"kind": "invoice", "number": "РФ-77"})
	bySupplier := add("b.pdf", map[string]any{"kind": "invoice", "counterparty": libSupplier, "net_kopiyky": 100})
	percent := add("100%.pdf", map[string]any{"kind": "act", "net_kopiyky": 100})
	libOK(t, e.libConfirm(t, percent, 1, "net"), 200)
	under := add("x_y.pdf", map[string]any{"kind": "contract"})
	v1 := add("old.pdf", map[string]any{"number": "СТАРИЙ-1"})
	copied := e.libAdd(t, "new.pdf", v1).ID
	// macOS hands out decomposed names (NFD): «й» is «и» + U+0306, «ї» is «і» + U+0308.
	decomposed := add("Акт приймання\u0438\u0306.pdf", nil)
	composedNumber := add("c.pdf", map[string]any{"number": "Ї-5"})
	decomposedParty := add("d.pdf", map[string]any{"counterparty": "Водіи\u0306"})

	q := func(s string) string { return "q=" + url.QueryEscape(s) }
	for query, want := range map[string][]string{
		"":                              {decomposedParty, composedNumber, decomposed, copied, under, percent, bySupplier, byNumber, byName},
		q("насос"):                      {byName},
		q("рф-77"):                      {byNumber},
		q("приклад-СЕРВІС"):             {bySupplier},
		q("%"):                          {percent},
		q("_"):                          {under},
		q("old"):                        nil,
		q("приймання\u0439"):            {decomposed},      // NFC query, NFD file name
		q("\u0456\u0308-5"):             {composedNumber},  // NFD query, NFC number
		q("воді\u0439"):                 {decomposedParty}, // NFC query, NFD counterparty
		q("старий"):                     {copied},
		"kind=invoice":                  {bySupplier, byNumber},
		"unconfirmed=true":              {decomposed, copied, bySupplier, byName},
		"unconfirmed=false&kind=act":    {percent},
		"unconfirmed=true&kind=invoice": {bySupplier},
		"kind=estimate":                 nil,
		q("pdf") + "&unconfirmed=true":  {decomposed, copied, bySupplier, byName},
		q("немає такого") + "&kind=other": nil,
	} {
		for _, limit := range []string{"1", "2", "100"} {
			var got []string
			cursor := ""
			for range 10 {
				p := e.libList(t, query+"&limit="+limit+cursor)
				got = append(got, libIDs(p)...)
				if p.NextCursor == nil {
					break
				}
				cursor = "&cursor=" + *p.NextCursor
			}
			if !slices.Equal(got, want) {
				t.Errorf("%q limit %s = %v, want %v", query, limit, got, want)
			}
		}
	}
	if got := e.json(t, "head", "GET", libBase(e.a)+"?kind=estimate", ""); strings.TrimSpace(string(got.body)) != `{"items":[],"next_cursor":null}` {
		t.Errorf("empty result = %s", got.body)
	}
	wantProblem(t, "foreign cursor", e.json(t, "head", "GET", libBase(e.a)+"?cursor=nope", ""), 422, "", "/query/cursor")
}

// AC-43: a справа with a saved card is deleted with the card revisions of its documents, and only them.
func TestDeleteCaseRemovesDocumentCards(t *testing.T) {
	e := newLibEnv(t)
	c := e.mustCreate(t, "head", e.a, caseTitle1)
	inCase := decodeCase[caseDoc](t, e.upload(t, "head", e.a, c.ID, "a.pdf", "application/pdf", casePDF, nil))
	libOK(t, e.libSave(t, inCase.ID, 0, fullCard()), 200)
	e.libAdd(t, "b.pdf", inCase.ID)
	kept := e.libAdd(t, "kept.pdf", "")
	libOK(t, e.libSave(t, kept.ID, 0, fullCard()), 200)

	if got := e.json(t, "head", "DELETE", caseBase(e.a)+"/"+c.ID, ""); got.status != http.StatusNoContent {
		t.Fatalf("deleteCase: status = %d, want 204; body %s", got.status, got.body)
	}
	if n := e.count(t, e.a, "document_card_revisions"); n != 1 {
		t.Errorf("card revisions = %d, want only the library document's", n)
	}
	if ids := libIDs(e.libList(t, "")); !slices.Equal(ids, []string{kept.ID}) {
		t.Errorf("list = %v, want only %s", ids, kept.ID)
	}
}

// The library operations, refusals and failures included, never log what a person typed or named a file.
func TestLibraryLogsNoPersonalData(t *testing.T) {
	e := newLibEnv(t)
	logs := captureLog(t)
	secret := map[string]any{"number": "SECRETNUM", "counterparty": "SECRETPARTY", "subject": "SECRETSUBJ", "net_kopiyky": 987654321}
	d := e.libAdd(t, "SECRETNAME.pdf", "")
	libOK(t, e.libSave(t, d.ID, 0, secret), 200)
	libOK(t, e.libConfirm(t, d.ID, 1, "net"), 200)
	e.libSave(t, d.ID, 0, secret)
	e.libSave(t, d.ID, 2, map[string]any{"number": "SECRETNUM\x00"})
	e.libList(t, "q=SECRETQUERY")
	e.libAdd(t, "SECRETNAME2.pdf", d.ID)
	e.libUpload(t, "head", e.a, "SECRETNAME3.pdf", casePDF, d.ID)
	e.files.badRevision, e.files.removeErr = true, errors.New("drive is down")
	if got := e.libUpload(t, "head", e.a, "SECRETNAME4.pdf", casePDF, ""); got.status < 500 {
		t.Fatalf("failing insert: status = %d, want 5xx", got.status)
	}
	log := logs.String()
	if log == "" {
		t.Fatal("captured no log: the failed removal is logged")
	}
	for _, s := range []string{"SECRET", "987654321"} {
		if strings.Contains(log, s) {
			t.Errorf("the log carries %q: %s", s, log)
		}
	}
}
