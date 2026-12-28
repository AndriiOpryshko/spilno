package governance_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// The signed copy of a protocol, its corrections and the renumbering of signed ones over HTTP (board-protocol T29:
// AC-14 to AC-17, AC-34, AC-40, AC-117, AC-118, AC-136 to AC-141).

var (
	scanPDF = []byte("%PDF-1.7\nsigned")
	scanJPG = append([]byte{0xff, 0xd8, 0xff, 0xe0}, "signed"...)
)

// finalCopy is the id of the current final PDF of p.
func (e *caseEnv) finalCopy(t *testing.T, p voted) string {
	t.Helper()
	var id string
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		if err := tx.QueryRow(ctx, `SELECT id::text FROM print_copies WHERE protocol_id = $1 AND voided_at IS NULL`, p.ID).Scan(&id); err != nil {
			t.Fatal(err)
		}
	})
	return id
}

// facts are complete ones for p: the голова present, three «за» on every item.
func (e *caseEnv) facts(p voted) map[string]any {
	votes := []any{}
	for _, it := range p.Items {
		votes = append(votes, map[string]any{"agenda_item_id": it.ID, "votes_for": 3, "votes_against": 0, "votes_abstained": 0})
	}
	return map[string]any{"present_member_ids": []any{e.headA}, "item_votes": votes, "has_handwritten_corrections": false}
}

// signedForm sends the facts as a part typed application/json, which the contract asks of a client.
func signedForm(t *testing.T, fields map[string]string, scan []byte) formBody {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part := func(name, filename, contentType string, data []byte) {
		h := textproto.MIMEHeader{}
		disposition := fmt.Sprintf(`form-data; name=%q`, name)
		if filename != "" {
			disposition += fmt.Sprintf(`; filename=%q`, filename)
		}
		h.Set("Content-Disposition", disposition)
		if contentType != "" {
			h.Set("Content-Type", contentType)
		}
		p, err := w.CreatePart(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	for name, value := range fields {
		if name == "meeting_facts" {
			part(name, "blob", "application/json", []byte(value))
		} else {
			part(name, "", "", []byte(value))
		}
	}
	if scan != nil {
		part("scan", "SECRETSCAN.pdf", "application/pdf", scan)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return formBody{&buf, w.FormDataContentType()}
}

func (e *caseEnv) lock(t *testing.T, as, protocol, copyID string, scan []byte, facts any) caseResp {
	t.Helper()
	f := signedForm(t, map[string]string{"print_copy_id": copyID, "meeting_facts": libMarshal(t, facts)}, scan)
	return e.send(t, as, "POST", e.protocolPath(protocol)+"/signed-copy", f.contentType, f.r)
}

func (e *caseEnv) correct(t *testing.T, as, protocol, version, reason string, scan []byte, facts any) caseResp {
	t.Helper()
	f := signedForm(t, map[string]string{"version_id": version, "reason": reason, "meeting_facts": libMarshal(t, facts)}, scan)
	return e.send(t, as, "POST", e.protocolPath(protocol)+"/signed-copy/corrections", f.contentType, f.r)
}

func wantSigned(t *testing.T, got caseResp, status int) signedProtocolBody {
	t.Helper()
	if got.status != status {
		t.Fatalf("status = %d, want %d; body %s", got.status, status, got.body)
	}
	return decodeCase[signedProtocolBody](t, got)
}

func (e *caseEnv) signed(t *testing.T, p voted) signedProtocolBody {
	t.Helper()
	return wantSigned(t, e.lock(t, "head", p.ID, e.finalCopy(t, p), scanPDF, e.facts(p)), http.StatusCreated)
}

func (e *caseEnv) signedPagePath(id string) string {
	return "/governance/associations/" + e.a + "/registry/protocols/" + id
}

func (e *caseEnv) signedPage(t *testing.T, id string) []byte {
	t.Helper()
	got := e.call(t, "head", "GET", e.signedPagePath(id), nil)
	wantProblem(t, "signed page", got, http.StatusOK, "")
	return got.body
}

// ready is what a lock may touch: a protocol that stays готовий до підпису keeps all of it.
func (e *caseEnv) ready(t *testing.T, p voted) string {
	t.Helper()
	return e.state(t, p) + libMarshal(t, []int{e.rows(t, "protocol_snapshots"), e.rows(t, "registry_entries"), e.rows(t, "protocol_transitions")})
}

// wantFingerprints fails unless every stored snapshot has the fingerprint of its own row.
func (e *caseEnv) wantFingerprints(t *testing.T, want int) {
	t.Helper()
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		rows, err := tx.Query(ctx, `SELECT protocol_id::text, number, meeting_date, snapshot, fingerprint FROM protocol_snapshots`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		n := 0
		for rows.Next() {
			var (
				protocol   string
				number     int
				date       time.Time
				stored, fp []byte
			)
			if err := rows.Scan(&protocol, &number, &date, &stored, &fp); err != nil {
				t.Fatal(err)
			}
			payload, err := domain.SnapshotPayload(json.RawMessage(stored))
			if err != nil {
				t.Fatal(err)
			}
			got, err := domain.Snapshot{
				SchemaVersion: domain.SignedSchemaVersion, Kind: domain.SnapshotSigned, ProtocolID: protocol,
				Number: number, MeetingDate: date, Payload: payload,
			}.Fingerprint()
			if err != nil || got != hex.EncodeToString(fp) {
				t.Errorf("fingerprint of the row = %s, %v; stored %x", got, err, fp)
			}
			n++
		}
		if n != want {
			t.Errorf("%d snapshots, want %d", n, want)
		}
	})
}

// AC-14, AC-16, AC-41, AC-140: the lock, what the page and the реєстр return, and that nothing changed later moves it.
func TestLockWithSignedCopy(t *testing.T) {
	e := newPollEnv(t)
	p, doc := e.readyToVote(t)
	// A second item rests on a document but takes no value from its card.
	other := e.confirmedDocument(t, "SECRETOTHER.pdf", 500)
	page := e.addPageItem(t, p.pageProtocol)
	page = wantPage(t, e.link(t, page, 1, other.ID), 200)
	wantPage(t, e.word(t, page, 1, "Друге питання", text("Друге рішення.")), 200)
	p = wantVoted(t, e.startPoll(t, e.get(t, p.ID)), http.StatusCreated)
	wantProblem(t, "vote", e.vote(t, "head", p, 1, p.Items[0].ID, e.headA, "for"), 200, "")
	p = wantVoted(t, e.finishPoll(t, "head", e.get(t, p.ID), 1), http.StatusOK)
	// Both documents get a newer version after the vote.
	e.libAdd(t, "newer.pdf", doc.ID)
	newerOther := e.libAdd(t, "newer-other.pdf", other.ID)

	facts := e.facts(p)
	facts["item_votes"].([]any)[0].(map[string]any)["votes_for"] = 0
	facts["item_votes"].([]any)[0].(map[string]any)["votes_against"] = 7 // more than were present: kept as written
	facts["corrections_note"] = "без позначки"
	copyID := e.finalCopy(t, p)
	got := wantSigned(t, e.lock(t, "head", p.ID, copyID, scanJPG, facts), http.StatusCreated)

	date := dotted(t, p.Meeting.Date)
	version := got.Versions[0]
	scan := version.MeetingFacts.SignedScan
	if got.Number != 31 || got.PaperNumber != 31 || got.MeetingDate != p.Meeting.Date || got.PrintCopy.ID != copyID ||
		len(got.Versions) != 1 || version.Reason != nil || version.MeetingFacts.CorrectionsNote != nil ||
		scan.OriginalName != "Протокол № 31 від "+date+", підписаний.jpg" || scan.MediaType != "image/jpeg" {
		t.Fatalf("signed: %+v", got)
	}
	// AC-41: the facts are those entered, not the poll's; the poll is history.
	if v := version.MeetingFacts.ItemVotes[0]; v.VotesFor != 0 || v.VotesAgainst != 7 {
		t.Errorf("facts: %+v", v)
	}
	if h := got.PollHistory; len(h) != 1 || h[0].Label != domain.PollInformalLabel || h[0].Items[0].Tally.For != 1 {
		t.Errorf("poll history: %+v", h)
	}
	cited := []string{got.Documents[0].ID, got.Documents[1].ID}
	if len(got.Documents) != 2 || !slices.Equal(cited, []string{doc.ID, newerOther.ID}) {
		t.Errorf("cited %v, want the printed %s and the shown %s", cited, doc.ID, newerOther.ID)
	}
	if after := e.get(t, p.ID); after.State != "signed" || after.Revision != p.Revision {
		t.Errorf("protocol: %s, revision %d", after.State, after.Revision)
	}
	e.wantFingerprints(t, 1)
	if up := e.files.uploaded(); up[len(up)-1].MediaType != "image/jpeg" || up[len(up)-1].Path[1].Key != p.ID ||
		len(e.files.readOnly) != 4 { // the PDF, the scan and two cited documents
		t.Errorf("upload %+v, read-only %v", up[len(up)-1].Path, e.files.readOnly)
	}

	var counterparty *string
	var amount *int64
	var currency *string
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		for _, q := range []struct{ item, subject string }{{p.Items[0].ID, pollSubject}, {p.Items[1].ID, "Друге питання"}} {
			var subject string
			if err := tx.QueryRow(ctx, `SELECT subject, counterparty, amount_kopiyky, currency FROM registry_entries WHERE agenda_item_id = $1`,
				q.item).Scan(&subject, &counterparty, &amount, &currency); err != nil {
				t.Fatal(err)
			}
			first := q.item == p.Items[0].ID
			if subject != q.subject || first != (counterparty != nil && *counterparty == libSupplier) ||
				first != (amount != nil && *amount == 1260000) || first != (currency != nil && *currency == "UAH") {
				t.Errorf("registry entry %q: %v %v %v", subject, counterparty, amount, currency)
			}
		}
	})

	// AC-140: a later card, requisites and roster do not change the page.
	before := e.signedPage(t, p.ID)
	libOK(t, e.libSave(t, newerOther.ID, e.libGet(t, newerOther.ID).Card.Revision, map[string]any{"number": "99", "counterparty": "Інший", "total_kopiyky": 1}), 200)
	e.sql(t, `UPDATE associations SET name = 'Інше ОСББ' WHERE id = $1`, e.a)
	e.seed(t, uuid.MustParse(e.a), func(_ context.Context, tx db.DBTX) {
		governancetest.Member(t, tx, uuid.MustParse(e.a), "later@example.test", "member")
	})
	if after := e.signedPage(t, p.ID); !bytes.Equal(before, after) {
		t.Errorf("the page changed:\n%s\n%s", before, after)
	}

	// AC-17: a signed protocol takes no second copy, number or date.
	done := e.get(t, p.ID)
	wantProblem(t, "again", e.lock(t, "head", p.ID, copyID, scanPDF, facts), 409, "governance.protocol_locked")
	wantProblem(t, "number", e.setNumber(t, "head", done, 40), 409, "governance.protocol_locked")
	wantProblem(t, "date", e.setDate(t, "head", done, pageDay(6, 6)), 409, "governance.protocol_locked")
}

// AC-15, AC-34, AC-40 and every other refusal of a lock: nothing is uploaded or changed.
func TestLockRefusals(t *testing.T) {
	e := newPollEnv(t)
	p := e.finished(t, "")
	copyID := e.finalCopy(t, p)
	before, uploads := e.ready(t, p), len(e.files.uploaded())

	empty := map[string]any{"present_member_ids": []any{}, "item_votes": []any{}, "has_handwritten_corrections": true}
	votes := "/meeting_facts/item_votes/" + p.Items[0].ID
	wantProblem(t, "every missing fact", e.lock(t, "head", p.ID, copyID, scanPDF, empty), 422, "governance.meeting_facts_missing",
		"/meeting_facts/present_member_ids", votes, "/meeting_facts/corrections_note")
	note := e.facts(p)
	note["has_handwritten_corrections"] = true
	wantProblem(t, "no note", e.lock(t, "head", p.ID, copyID, scanPDF, note), 422, "governance.correction_note_required",
		"/meeting_facts/corrections_note")
	uncounted := e.facts(p)
	delete(uncounted["item_votes"].([]any)[0].(map[string]any), "votes_against")
	wantProblem(t, "a count left out", e.lock(t, "head", p.ID, copyID, scanPDF, uncounted), 422, "")
	stranger := e.facts(p)
	stranger["present_member_ids"] = []any{uuid.New()}
	wantProblem(t, "a stranger", e.lock(t, "head", p.ID, copyID, scanPDF, stranger), 422, "governance.meeting_facts_missing",
		"/meeting_facts/present_member_ids")
	wantProblem(t, "not an object", e.lock(t, "head", p.ID, copyID, scanPDF, "x"), 422, "")

	var preview string
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		if err := tx.QueryRow(ctx, `SELECT id::text FROM print_copies WHERE protocol_id = $1 AND voided_at IS NOT NULL`, p.ID).Scan(&preview); err != nil {
			t.Fatal(err)
		}
	})
	for name, id := range map[string]string{"void": preview, "unknown": uuid.NewString()} {
		wantProblem(t, name+" print copy", e.lock(t, "head", p.ID, id, scanPDF, e.facts(p)), 409, "governance.draft_revision_conflict")
	}
	wantProblem(t, "no scan", e.lock(t, "head", p.ID, copyID, nil, e.facts(p)), 422, "")
	for name, scan := range map[string][]byte{"empty": {}, "text": []byte("hello"), "big": append(slices.Clone(scanPDF), make([]byte, domain.MaxDocumentSize)...)} {
		wantProblem(t, name+" file", e.lock(t, "head", p.ID, copyID, scan, e.facts(p)), 422, "governance.file_invalid", "/scan")
	}
	wantProblem(t, "no protocol", e.lock(t, "head", uuid.NewString(), copyID, scanPDF, e.facts(p)), 404, "")
	if after := e.ready(t, p); after != before || len(e.files.uploaded()) != uploads {
		t.Fatalf("changed:\n%s\n%s", before, after)
	}

	// AC-40 and the other wrong states.
	draft, _ := e.readyToVote(t)
	voting := e.inVote(t, "")
	for name, q := range map[string]voted{"draft": draft, "in voting": voting} {
		wantProblem(t, name, e.lock(t, "head", q.ID, copyID, scanPDF, e.facts(q)), 409, "governance.not_ready_for_signing")
	}
	e.sql(t, `UPDATE protocols SET state = 'withdrawn' WHERE id = $1`, draft.ID)
	wantProblem(t, "withdrawn", e.lock(t, "head", draft.ID, copyID, scanPDF, e.facts(draft)), 409, "governance.transition_not_allowed")

	e.sql(t, `DELETE FROM google_connections WHERE association_id = $1`, e.a)
	wantProblem(t, "no Drive", e.lock(t, "head", p.ID, copyID, scanPDF, e.facts(p)), 409, "governance.drive_not_connected")
}

// A failure after the upload leaves no file and the protocol as it was.
func TestLockFailures(t *testing.T) {
	e := newPollEnv(t)
	p := e.finished(t, "")
	copyID := e.finalCopy(t, p)
	before := e.ready(t, p)
	for name, c := range map[string]struct {
		arm    func()
		status int
	}{
		"storage": {func() { e.files.unavailable = true }, 503},
		"record":  {func() { e.files.badRevision = true }, 500},
	} {
		c.arm()
		if got := e.lock(t, "head", p.ID, copyID, scanPDF, e.facts(p)); got.status != c.status {
			t.Errorf("%s: %d %s", name, got.status, got.body)
		}
		e.files.unavailable, e.files.badRevision = false, false
		if after := e.ready(t, p); after != before {
			t.Fatalf("%s left behind:\n%s\n%s", name, before, after)
		}
	}
}

// A closed page lets the lock finish.
func TestLockOutlivesTheClient(t *testing.T) {
	e := newPollEnv(t)
	p := e.finished(t, "")
	form := signedForm(t, map[string]string{"print_copy_id": e.finalCopy(t, p), "meeting_facts": libMarshal(t, e.facts(p))}, scanPDF)
	e.leaveDuringUpload(t, "POST", e.protocolPath(p.ID)+"/signed-copy", form)
	e.until(t, p.ID, "signed")
}

// The record is committed, so a storage that will not mark the files is only logged; nothing personal is logged.
func TestSignedCopyLogsAndReadOnlyFailure(t *testing.T) {
	e := newPollEnv(t)
	p := e.finished(t, "")
	logs := captureLog(t)
	e.files.readOnlyErr = errors.New("SECRETERROR")
	facts := e.facts(p)
	facts["has_handwritten_corrections"], facts["corrections_note"] = true, "SECRETNOTE"
	got := wantSigned(t, e.lock(t, "head", p.ID, e.finalCopy(t, p), scanPDF, facts), http.StatusCreated)
	wantSigned(t, e.correct(t, "head", p.ID, got.Versions[0].ID, "SECRETREASON", scanPDF, facts), http.StatusCreated)

	out := logs.String()
	if strings.Count(out, "mark signed files read-only failed") != 2 || !strings.Contains(out, "governance.storage_unavailable") {
		t.Errorf("warnings: %s", out)
	}
	for _, secret := range []string{"SECRET", got.Board[0].FullName, "підписаний", pollSubject} {
		if strings.Contains(out, secret) {
			t.Errorf("logged %q: %s", secret, out)
		}
	}
}

// AC-136, AC-137, AC-141.
func TestCorrectSignedCopy(t *testing.T) {
	e := newPollEnv(t)
	p := e.finished(t, "")
	first := e.signed(t, p)
	v1 := first.Versions[0]
	uploads, entries := len(e.files.uploaded()), e.rows(t, "registry_entries")

	other := e.facts(p)
	other["item_votes"].([]any)[0].(map[string]any)["votes_abstained"] = 2
	wantProblem(t, "no reason", e.correct(t, "head", p.ID, v1.ID, "  ", nil, other), 422, "governance.reason_required", "/reason")
	wantProblem(t, "long reason", e.correct(t, "head", p.ID, v1.ID, strings.Repeat("я", 1001), nil, other), 422, "")
	wantProblem(t, "not current", e.correct(t, "head", p.ID, uuid.NewString(), "r", scanPDF, other), 409, "governance.signed_copy_changed")
	wantProblem(t, "no facts", e.correct(t, "head", p.ID, v1.ID, "r", scanPDF,
		map[string]any{"present_member_ids": []any{}, "item_votes": []any{}, "has_handwritten_corrections": false}), 422, "governance.meeting_facts_missing")
	wantProblem(t, "bad file", e.correct(t, "head", p.ID, v1.ID, "r", []byte("x"), other), 422, "governance.file_invalid", "/scan")
	wantProblem(t, "unknown", e.correct(t, "head", uuid.NewString(), v1.ID, "r", nil, other), 404, "")
	unsigned := e.finished(t, "")
	wantProblem(t, "not signed", e.correct(t, "head", unsigned.ID, v1.ID, "r", nil, other), 404, "")
	if len(e.files.uploaded()) != uploads+3 || e.rows(t, "protocol_snapshots") != 1 { // the document and two PDFs of «not signed»
		t.Fatalf("a refusal uploaded or wrote: %d uploads", len(e.files.uploaded())-uploads)
	}

	e.sql(t, `DELETE FROM google_connections WHERE association_id = $1`, e.a)
	wantProblem(t, "a scan without Drive", e.correct(t, "head", p.ID, v1.ID, "r", scanJPG, other), 409, "governance.drive_not_connected")
	second := wantSigned(t, e.correct(t, "head", p.ID, v1.ID, " описка ", nil, other), http.StatusCreated)
	v2 := second.Versions[0]
	if len(second.Versions) != 2 || v2.Reason == nil || *v2.Reason != "описка" || v2.MeetingFacts.SignedScan.ID != v1.MeetingFacts.SignedScan.ID ||
		v2.MeetingFacts.ItemVotes[0].VotesAbstained != 2 || libMarshal(t, second.Versions[1]) != libMarshal(t, v1) {
		t.Fatalf("corrected: %+v", second.Versions)
	}
	e.connectStorage(t, uuid.MustParse(e.a))
	third := wantSigned(t, e.correct(t, "head", p.ID, v2.ID, "інший скан", scanJPG, other), http.StatusCreated)
	v3 := third.Versions[0]
	if len(third.Versions) != 3 || v3.MeetingFacts.SignedScan.ID == v2.MeetingFacts.SignedScan.ID ||
		v3.MeetingFacts.SignedScan.MediaType != "image/jpeg" || libMarshal(t, third.Versions[1:]) != libMarshal(t, second.Versions) {
		t.Fatalf("second correction: %+v", third.Versions)
	}
	if third.Number != 31 || third.PaperNumber != 31 || third.PrintCopy.ID != first.PrintCopy.ID ||
		libMarshal(t, third.Items) != libMarshal(t, first.Items) || libMarshal(t, third.PollHistory) != libMarshal(t, first.PollHistory) {
		t.Errorf("the paper moved: %+v", third)
	}
	if after := e.get(t, p.ID); after.Revision != p.Revision || e.rows(t, "registry_entries") != entries {
		t.Errorf("revision %d, %d registry entries", after.Revision, e.rows(t, "registry_entries"))
	}
	e.wantFingerprints(t, 3)

	// Of two corrections of one version one gets in, and the loser's scan is removed.
	stored := e.files.stored()
	got := both(func() caseResp { return e.correct(t, "head", p.ID, v3.ID, "гонка", scanPDF, other) })
	if got[0].status > got[1].status {
		got[0], got[1] = got[1], got[0]
	}
	wantProblem(t, "winner", got[0], 201, "")
	wantProblem(t, "loser", got[1], 409, "governance.signed_copy_changed")
	if e.files.stored() != stored+1 || e.rows(t, "protocol_snapshots") != 4 {
		t.Errorf("%d files (want %d), %d snapshots", e.files.stored(), stored+1, e.rows(t, "protocol_snapshots"))
	}
}

// Of two writers of one protocol exactly one gets in.
func TestLockRaces(t *testing.T) {
	e := newPollEnv(t)
	p := e.finished(t, pageDay(5, 5))
	copyID, stored := e.finalCopy(t, p), e.files.stored()
	got := both(func() caseResp { return e.lock(t, "head", p.ID, copyID, scanPDF, e.facts(p)) })
	if got[0].status > got[1].status {
		got[0], got[1] = got[1], got[0]
	}
	wantProblem(t, "winner", got[0], 201, "")
	wantProblem(t, "loser", got[1], 409, "governance.protocol_locked")
	if e.files.stored() != stored+1 || e.rows(t, "protocol_snapshots") != 1 {
		t.Fatalf("%d files (want %d), %d snapshots", e.files.stored(), stored+1, e.rows(t, "protocol_snapshots"))
	}

	// Another writer gets in while the scan is on its way.
	q := e.finished(t, pageDay(5, 5))
	copyID, stored = e.finalCopy(t, q), e.files.stored()
	e.onUploadOnce(func() { wantProblem(t, "return", e.returnPoll(t, q), 200, "") })
	wantProblem(t, "after a return", e.lock(t, "head", q.ID, copyID, scanPDF, e.facts(q)), 409, "governance.draft_revision_conflict")
	if e.files.stored() != stored || e.get(t, q.ID).State != "draft" {
		t.Errorf("after a return: %d files (want %d), %s", e.files.stored(), stored, e.get(t, q.ID).State)
	}

	r := e.finished(t, pageDay(2, 2))
	copyID = e.finalCopy(t, r)
	lines := e.renumberingList(t)
	if len(lines) == 0 {
		t.Fatal("nothing to renumber")
	}
	e.onUploadOnce(func() { wantProblem(t, "renumber", e.accept(t, "head", lines), 200, "") })
	wantProblem(t, "after a renumbering", e.lock(t, "head", r.ID, copyID, scanPDF, e.facts(r)), 409, "governance.draft_revision_conflict")
	if e.get(t, r.ID).State != "ready_for_signing" || e.rows(t, "protocol_snapshots") != 1 {
		t.Errorf("after a renumbering: %s", e.get(t, r.ID).State)
	}

	// The lock first: a list read before it, and a return of what it read, are refused.
	r = e.get(t, r.ID)
	e.finished(t, pageDay(1, 1))
	lines = e.renumberingList(t)
	e.signed(t, r)
	wantProblem(t, "a list from before the lock", e.accept(t, "head", lines), 200, "")
	wantProblem(t, "a return after the lock", e.returnPoll(t, r), 409, "governance.protocol_locked")
}

// AC-106, AC-116: who may not lock or correct.
func TestSignedCopyAuthorization(t *testing.T) {
	e := newPollEnv(t)
	aid := uuid.MustParse(e.a)
	e.seed(t, aid, func(_ context.Context, tx db.DBTX) { governancetest.Member(t, tx, aid, caseAuditorEmail, "auditor") })
	p, q := e.finished(t, ""), e.finished(t, "")
	v := e.signed(t, q).Versions[0]
	copyID := e.finalCopy(t, p)
	before := e.ready(t, p)
	// «second» is on no roster, as a former member; «operator» is the admin off the board.
	for _, as := range []string{"auditor", "operator", "second", "bhead"} {
		for name, got := range map[string]caseResp{
			"lock": e.lock(t, as, p.ID, copyID, scanPDF, e.facts(p)), "correct": e.correct(t, as, q.ID, v.ID, "r", nil, e.facts(q)),
		} {
			if got.status != 403 {
				t.Errorf("%s %s: %d %s", as, name, got.status, got.body)
			}
		}
	}
	other := protocolsPath(e.b) + "/"
	form := signedForm(t, map[string]string{"print_copy_id": copyID, "meeting_facts": libMarshal(t, e.facts(p))}, scanPDF)
	wantProblem(t, "lock in B", e.send(t, "bhead", "POST", other+p.ID+"/signed-copy", form.contentType, form.r), 404, "")
	form = signedForm(t, map[string]string{"version_id": v.ID, "reason": "r", "meeting_facts": libMarshal(t, e.facts(q))}, nil)
	wantProblem(t, "correct in B", e.send(t, "bhead", "POST", other+q.ID+"/signed-copy/corrections", form.contentType, form.r), 404, "")
	e.sql(t, `UPDATE associations SET state = 'disabled' WHERE id = $1`, e.a)
	wantProblem(t, "disabled lock", e.lock(t, "head", p.ID, copyID, scanPDF, e.facts(p)), 403, "identity.association_disabled")
	wantProblem(t, "disabled correction", e.correct(t, "head", q.ID, v.ID, "r", nil, e.facts(q)), 403, "identity.association_disabled")
	e.sql(t, `UPDATE associations SET state = 'active' WHERE id = $1`, e.a)
	if after := e.ready(t, p); after != before {
		t.Errorf("changed:\n%s\n%s", before, after)
	}
}

// AC-117, AC-118, AC-138: signed protocols move with the rest, by their number alone.
func TestRenumberingSignedProtocols(t *testing.T) {
	e := newPollEnv(t)
	may, march := e.finished(t, pageDay(5, 5)), e.finished(t, pageDay(3, 3))
	e.signed(t, may)
	may = e.get(t, may.ID)
	lines := e.renumberingList(t)
	if len(lines) != 2 || lines[0].ID != march.ID || lines[0].Signed || lines[0].Paper != nil ||
		lines[1].ID != may.ID || !lines[1].Signed || lines[1].Paper == nil || *lines[1].Paper != 31 || lines[1].New != 32 {
		t.Fatalf("list: %+v", lines)
	}
	transitions, snapshots, stored, copies := e.rows(t, "protocol_transitions"), e.rows(t, "protocol_snapshots"), e.files.stored(), e.rows(t, "print_copies")
	wantProblem(t, "accept", e.accept(t, "head", lines), 200, "")
	moved := e.get(t, may.ID)
	if *moved.Number != 32 || moved.Revision != may.Revision+1 || moved.State != "signed" {
		t.Errorf("signed: %d, revision %d, %s", *moved.Number, moved.Revision, moved.State)
	}
	e.wantNumber(t, e.get(t, march.ID), 31)
	if e.rows(t, "protocol_transitions") != transitions || e.rows(t, "protocol_snapshots") != snapshots ||
		e.files.stored() != stored+1 || e.rows(t, "print_copies") != copies+1 {
		t.Error("the signed one got more than a number")
	}
	page := decodeCase[signedProtocolBody](t, e.call(t, "head", "GET", e.signedPagePath(may.ID), nil))
	if page.Number != 32 || page.PaperNumber != 31 {
		t.Errorf("page: %d, paper %d", page.Number, page.PaperNumber)
	}

	// Only signed ones change: no Drive is needed.
	e.signed(t, e.get(t, march.ID))
	e.sql(t, `UPDATE protocols SET number = 40 WHERE id = $1`, march.ID)
	e.sql(t, `DELETE FROM google_connections WHERE association_id = $1`, e.a)
	uploads := len(e.files.uploaded())
	wantProblem(t, "signed only", e.accept(t, "head", e.renumberingList(t)), 200, "")
	if *e.get(t, march.ID).Number != 31 || len(e.files.uploaded()) != uploads {
		t.Errorf("march %d", *e.get(t, march.ID).Number)
	}
}
