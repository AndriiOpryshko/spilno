package governance_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/exaring/otelpgx"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/pdf/pdftext"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

const (
	pollAssociation = "ОСББ «Зразкова 1»"
	pollCode        = "00000009"
	pollAddress     = "вул. Зразкова, 1"
	pollPhone       = "+380000000000"
	pollEmail       = "osbb@example.test"
	pollIBAN        = "UA000000000000000000000000000"
	pollBank        = "АТ Тест Банк"
	pollSubject     = "Про ремонт покрівлі"
)

type voteRound struct {
	NotVoted *int    `json:"members_not_voted"`
	Number   int     `json:"round_number"`
	Revision int     `json:"protocol_revision"`
	ClosedAt *string `json:"closed_at"`
	ClosedBy *string `json:"closed_by_member_id"`
	Items    []struct {
		ID    string `json:"agenda_item_id"`
		Tally struct {
			For     int `json:"for"`
			Against int `json:"against"`
			Abstain int `json:"abstain"`
		} `json:"tally"`
		Votes []struct {
			Member string `json:"board_member_id"`
			Choice string `json:"choice"`
		} `json:"votes"`
	} `json:"items"`
}

type voted struct {
	pageProtocol
	Number *int        `json:"number"`
	Rounds []voteRound `json:"poll_rounds"`
	Copies []struct {
		Number   *int     `json:"number"`
		Revision int      `json:"protocol_revision"`
		File     caseFile `json:"file"`
		VoidedAt *string  `json:"voided_at"`
	} `json:"print_copies"`
}

func wantVoted(t *testing.T, got caseResp, status int) voted {
	t.Helper()
	if got.status != status {
		t.Fatalf("status = %d, want %d; body %s", got.status, status, got.body)
	}
	return decodeCase[voted](t, got)
}

func (e *caseEnv) requisites(t *testing.T) {
	t.Helper()
	e.sql(t, `UPDATE associations SET name = $2, edrpou = $3, address = $4 WHERE id = $1`, e.a, pollAssociation, pollCode, pollAddress)
	e.sql(t, `INSERT INTO association_requisites (association_id, phone, email, iban, bank_name) VALUES ($1, $2, $3, $4, $5)`,
		e.a, pollPhone, pollEmail, pollIBAN, pollBank)
}

func newPollEnv(t *testing.T, configure ...func(*pgxpool.Config)) *caseEnv {
	t.Helper()
	e := newCaseEnv(t, configure...)
	e.connectStorage(t, uuid.MustParse(e.a))
	e.pageSettings(t)
	e.requisites(t)
	return e
}

// readyToVote is a чернетка whose «Перед PDF» has nothing blocking: one item with the three texts, its sums and
// values from the confirmed card of one document.
func (e *caseEnv) readyToVote(t *testing.T) (voted, libDoc) {
	t.Helper()
	doc := e.confirmedDocument(t, "SECRETFILE.pdf", 1260000)
	p := wantPage(t, e.link(t, e.newProtocol(t), 0, doc.ID), 200)
	link := p.Items[0].Documents[0].ID
	got := e.call(t, "head", "PUT", e.itemPath(p, 0)+"/wording", map[string]any{
		"protocol_revision": p.Revision, "subject": pollSubject, "description": nil, "proposal_id": nil,
		"report_fragments": []any{text("Подано рахунок № "), value(link, "number"), text(" від "), value(link, "counterparty")},
		"motion_fragments": []any{text("Погодити оплату.")},
		"fragments":        []any{text("Оплатити "), map[string]any{"document": link, "field": "total", "in_words": true}},
	})
	wantPage(t, got, 200)
	return wantVoted(t, e.call(t, "head", "GET", e.protocolPath(p.ID), nil), 200), doc
}

func (e *caseEnv) startPoll(t *testing.T, p voted) caseResp {
	t.Helper()
	return e.call(t, "head", "POST", e.protocolPath(p.ID)+"/poll-rounds", map[string]any{"protocol_revision": p.Revision})
}

func (e *caseEnv) returnPoll(t *testing.T, p voted) caseResp {
	t.Helper()
	return e.call(t, "head", "POST", e.protocolPath(p.ID)+"/return-to-draft", map[string]any{"protocol_revision": p.Revision})
}

func (e *caseEnv) vote(t *testing.T, as string, p voted, round int, item string, member uuid.UUID, choice string) caseResp {
	t.Helper()
	return e.call(t, as, "PUT", fmt.Sprintf("%s/poll-rounds/%d/votes", e.protocolPath(p.ID), round),
		map[string]any{"agenda_item_id": item, "board_member_id": member, "choice": choice})
}

// noPDF fails unless nothing of a PDF was kept: no row, no stored file beyond the before ones, still a чернетка.
func (e *caseEnv) noPDF(t *testing.T, p voted, stored int) voted {
	t.Helper()
	got := wantVoted(t, e.call(t, "head", "GET", e.protocolPath(p.ID), nil), 200)
	if got.State != "draft" || len(got.Rounds) != 0 || len(got.Copies) != 0 || e.files.stored() != stored || got.Number != nil {
		t.Fatalf("left behind: state %s, %d rounds, %d copies, %d files (want %d), number %v", got.State,
			len(got.Rounds), len(got.Copies), e.files.stored(), stored, got.Number)
	}
	return got
}

func (e *caseEnv) frozen(t *testing.T) (out string) {
	t.Helper()
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		if err := tx.QueryRow(ctx, `SELECT string_agg(frozen::text, E'\n' ORDER BY round_number) FROM poll_rounds`).Scan(&out); err != nil {
			t.Fatal(err)
		}
	})
	return out
}

func (e *caseEnv) pdfText(t *testing.T, fileID string) (string, []byte) {
	t.Helper()
	got := e.call(t, "head", "GET", "/governance/associations/"+e.a+"/files/"+fileID, nil)
	if got.status != 200 {
		t.Fatalf("download: %d %s", got.status, got.body)
	}
	var lines []string
	for _, page := range pdftext.Pages(t, got.body) {
		lines = append(lines, pdftext.Lines(page)...)
	}
	// Lines break anywhere a sentence is long: compare over one line, the no-break spaces of sums made plain.
	return strings.Join(strings.Fields(strings.Join(lines, " ")), " "), got.body
}

// AC-102, AC-104, AC-105, AC-106.
func TestStartPollRound(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	stored := e.files.stored()
	var held atomic.Int32
	e.files.onUpload = func() { held.Store(e.pool.Stat().AcquiredConns()) }

	got := wantVoted(t, e.startPoll(t, p), http.StatusCreated)
	if held.Load() != 0 {
		t.Errorf("%d pooled connections held during the upload", held.Load())
	}
	if got.State != "ready_for_vote" || got.Revision != p.Revision || got.Number != nil || p.Number != nil {
		t.Fatalf("state %s, revision %d, number %v", got.State, got.Revision, got.Number)
	}
	if len(got.Rounds) != 1 || got.Rounds[0].Number != 1 || got.Rounds[0].ClosedAt != nil || len(got.Rounds[0].Items) != 1 ||
		len(got.Rounds[0].Items[0].Votes) != 0 || len(got.Copies) != 1 || got.Copies[0].VoidedAt != nil ||
		got.Copies[0].Number != nil || len(got.BeforePDF) != 0 || e.files.stored() != stored+1 {
		t.Fatalf("round and copy = %+v %+v", got.Rounds, got.Copies)
	}

	date := dotted(t, p.Meeting.Date)
	up := e.files.uploaded()
	last := up[len(up)-1]
	keys := []string{last.Path[0].Key, last.Path[0].Name, last.Path[1].Key, last.Path[1].Name}
	if last.Name != "Проєкт протоколу від "+date+".pdf" || last.MediaType != "application/pdf" ||
		!slices.Equal(keys, []string{"protocols", "Протоколи", p.ID, "Протокол від " + date}) || got.Copies[0].File.Name != last.Name {
		t.Errorf("stored as %q in %v", last.Name, keys)
	}

	all, data := e.pdfText(t, got.Copies[0].File.ID)
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != got.Copies[0].File.SHA256 {
		t.Error("the file's sha256 is not that of its bytes")
	}
	sum := "12\u00a0600,00\u00a0грн"
	words := "дванадцять тисяч шістсот гривень 00 копійок"
	plain := strings.ReplaceAll(all, "\u00a0", " ")
	for _, want := range []string{
		"ПРОЄКТ ДЛЯ ГОЛОСУВАННЯ, НЕ ДЛЯ ПІДПИСУ", "ПРОТОКОЛ засідання правління", "Підписи членів правління " + pollAssociation + ":", pollAssociation, pollCode, pollAddress, pollPhone, pollEmail, pollIBAN, pollBank,
		"Засідання правління в очній формі", pollSubject,
		"Подано рахунок № 14 від " + libSupplier, "Погодити оплату.", "Оплатити " + sum, words,
	} {
		if want = strings.ReplaceAll(want, "\u00a0", " "); !strings.Contains(plain, strings.Join(strings.Fields(want), " ")) {
			t.Errorf("the PDF lacks %q:\n%s", want, plain)
		}
	}
	frozen := e.frozen(t)
	if strings.Contains(frozen, `"number":`) {
		t.Errorf("frozen claims a number: %s", frozen)
	}
	for _, want := range []string{
		pollAssociation, pollCode, pollIBAN, pollBank, pollSubject, libSupplier, words, "12\u00a0600,00 грн",
		`"revision": 2`, p.Meeting.Date, `"in_words": true`, `"layout": ">>**{назва_осбб}**<<`,
	} {
		if !strings.Contains(frozen, want) {
			t.Errorf("frozen lacks %q: %s", want, frozen)
		}
	}
}

// AC-102: nothing that changes afterwards changes what was printed.
func TestPrintedStaysAsItWas(t *testing.T) {
	e := newPollEnv(t)
	p, doc := e.readyToVote(t)
	got := wantVoted(t, e.startPoll(t, p), http.StatusCreated)
	frozen := e.frozen(t)

	libOK(t, e.libSave(t, doc.ID, 2, map[string]any{"number": "99", "total_kopiyky": 1}), 200)
	e.sql(t, `UPDATE association_requisites SET iban = 'UA999999999999999999999999999'`)
	e.sql(t, `UPDATE associations SET name = 'Інше ОСББ' WHERE id = $1`, e.a)
	changed := validSettings(31)
	changed["meeting_form"] = "Інша форма"
	if r := e.call(t, "head", "PUT", settingsPath(e.a), changed); r.status != 200 {
		t.Fatal(r.status, string(r.body))
	}
	e.seed(t, uuid.MustParse(e.a), func(_ context.Context, tx db.DBTX) {
		governancetest.Member(t, tx, uuid.MustParse(e.a), "new@example.test", "member")
	})

	after := wantVoted(t, e.call(t, "head", "GET", e.protocolPath(p.ID), nil), 200)
	if after.Copies[0].File.SHA256 != got.Copies[0].File.SHA256 || e.frozen(t) != frozen {
		t.Error("the PDF or the frozen content changed")
	}
	if _, data := e.pdfText(t, after.Copies[0].File.ID); len(data) != int(got.Copies[0].File.Size) {
		t.Error("the downloaded bytes changed")
	}
}

// AC-130: a round opened before layouts froze none, and still ends in the final PDF.
func TestFinishPollRoundFrozenWithoutLayout(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	voting := wantVoted(t, e.startPoll(t, p), http.StatusCreated)
	e.sql(t, `UPDATE poll_rounds SET frozen = frozen - 'layout'`)
	done := wantVoted(t, e.finishPoll(t, "head", voting, 1), http.StatusOK)
	all := e.wantNumber(t, done, 31)
	for _, want := range []string{"ПРОТОКОЛ № 31", "Порядок денний:", "Підписи членів правління " + pollAssociation + ":"} {
		if !strings.Contains(all, want) {
			t.Errorf("the final PDF lacks %q: %s", want, all)
		}
	}
}

// AC-64, AC-104: every blocking line is named and nothing is made.
func TestStartPollRoundRefusesAnUnfinishedDraft(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	doc := e.libAdd(t, "unconfirmed.pdf", "")
	libOK(t, e.libSave(t, doc.ID, 0, map[string]any{"total_kopiyky": 500}), 200)
	page := e.addPageItem(t, p.pageProtocol)
	page = wantPage(t, e.link(t, page, 1, doc.ID), 200)
	page = wantPage(t, e.call(t, "head", "PUT", e.protocolPath(p.ID)+"/meeting", map[string]any{
		"protocol_revision": page.Revision, "meeting_date": page.Meeting.Date, "chair_board_member_id": nil}), 200)
	p.pageProtocol = page
	stored := e.files.stored()

	got := e.startPoll(t, p)
	wantProblem(t, "unfinished", got, 409, "governance.draft_incomplete",
		"/meeting/chair_board_member_id", "/agenda_items/1/subject", "/agenda_items/1/fragments",
		"/agenda_items/1/documents/"+page.Items[1].Documents[0].ID)
	e.noPDF(t, p, stored)
}

// AC-64: an unconfirmed слот рішення never reaches the PDF.
func TestStartPollRoundRefusesAnUnconfirmedSlot(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	page := wantPage(t, e.call(t, "head", "POST", e.itemPath(p.pageProtocol, 0)+"/slots", map[string]any{
		"protocol_revision": p.Revision, "kind": "amount", "value": map[string]any{"amount_kopiyky": 100, "currency": "UAH"}}), 201)
	slot := decodeCase[struct {
		ID string `json:"id"`
	}](t, caseResp{body: page.Items[0].Slots[0]})
	page = wantPage(t, e.call(t, "head", "PUT", e.itemPath(page, 0)+"/wording", map[string]any{
		"protocol_revision": page.Revision, "subject": pollSubject, "description": nil, "proposal_id": nil,
		"report_fragments": []any{}, "motion_fragments": []any{}, "fragments": []any{map[string]any{"slot": slot.ID}}}), 200)
	e.sql(t, `UPDATE decision_slots SET status = 'unconfirmed'`)
	p.pageProtocol = page
	stored := e.files.stored()
	wantProblem(t, "unconfirmed slot", e.startPoll(t, p), 409, "governance.draft_incomplete", "/agenda_items/0/fragments")
	e.noPDF(t, p, stored)

	e.sql(t, `UPDATE decision_slots SET status = 'confirmed'`)
	got := wantVoted(t, e.startPoll(t, p), http.StatusCreated)
	if all, _ := e.pdfText(t, got.Copies[0].File.ID); !strings.Contains(all, "1,00 грн") {
		t.Errorf("the confirmed slot is not printed: %s", all)
	}
}

// Two presses that both pass the first check make one copy, one round and keep one file.
func TestStartPollRoundTwiceAtOnce(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	stored := e.files.stored()
	var waiting sync.WaitGroup
	waiting.Add(2)
	e.files.onUpload = func() { waiting.Done(); waiting.Wait() }

	got := both(func() caseResp { return e.startPoll(t, p) })
	if got[0].status != http.StatusCreated {
		got[0], got[1] = got[1], got[0]
	}
	if got[0].status != http.StatusCreated || got[1].status != 409 || got[1].code() != "governance.draft_revision_conflict" {
		t.Fatalf("%d %s / %d %s", got[0].status, got[0].body, got[1].status, got[1].body)
	}
	if e.rows(t, "print_copies") != 1 || e.rows(t, "poll_rounds") != 1 || e.files.stored() != stored+1 {
		t.Errorf("%d copies, %d rounds, %d files (want %d)", e.rows(t, "print_copies"), e.rows(t, "poll_rounds"),
			e.files.stored(), stored+1)
	}
}

// Anything printed that changes between the layout and the record refuses the press and leaves nothing.
func TestStartPollRoundWhilePrintedFactsChange(t *testing.T) {
	for name, change := range map[string]func(t *testing.T, e *caseEnv, doc libDoc){
		"card": func(t *testing.T, e *caseEnv, doc libDoc) {
			libOK(t, e.libSave(t, doc.ID, 2, map[string]any{"number": "15", "counterparty": libSupplier, "total_kopiyky": 1260000}), 200)
		},
		"new version": func(t *testing.T, e *caseEnv, doc libDoc) { e.libAdd(t, "newer.pdf", doc.ID) },
		"requisites": func(t *testing.T, e *caseEnv, _ libDoc) {
			e.sql(t, `UPDATE association_requisites SET phone = '+380111111111'`)
		},
		"board": func(t *testing.T, e *caseEnv, _ libDoc) {
			e.seed(t, uuid.MustParse(e.a), func(_ context.Context, tx db.DBTX) {
				governancetest.Member(t, tx, uuid.MustParse(e.a), "new@example.test", "member")
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newPollEnv(t)
			p, doc := e.readyToVote(t)
			stored := e.files.stored()
			e.files.onUpload = func() {
				e.files.onUpload = nil
				change(t, e, doc)
			}
			got := e.startPoll(t, p)
			if got.status != 409 || got.code() != "governance.draft_revision_conflict" {
				t.Fatalf("%d %s", got.status, got.body)
			}
			if name == "new version" {
				stored++ // the version itself
			}
			p = e.noPDF(t, p, stored)
			if name == "new version" {
				return // the newer version's card waits for its confirmation
			}
			wantVoted(t, e.startPoll(t, p), http.StatusCreated)
		})
	}
}

func TestStartPollRoundWhenSomethingFails(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	stored := e.files.stored()
	for name, c := range map[string]struct {
		break_, mend func()
		status       int
		code         string
	}{
		"storage down": {func() { e.files.unavailable = true }, func() { e.files.unavailable = false }, 503, "governance.storage_unavailable"},
		"checksum":     {func() { e.files.wrongSHA = true }, func() { e.files.wrongSHA = false }, 503, "governance.storage_unavailable"},
		"transaction":  {func() { e.files.badRevision = true }, func() { e.files.badRevision = false }, 500, ""},
	} {
		c.break_()
		got := e.startPoll(t, p)
		c.mend()
		if got.status != c.status || got.code() != c.code {
			t.Errorf("%s: %d %s", name, got.status, got.body)
		}
		e.noPDF(t, p, stored)
	}
	wantVoted(t, e.startPoll(t, p), http.StatusCreated)

	q := e.draft(t)
	e.sql(t, `DELETE FROM google_connections WHERE association_id = $1`, e.a)
	got := e.call(t, "head", "POST", e.protocolPath(q.ID)+"/poll-rounds", map[string]any{"protocol_revision": q.Revision})
	wantProblem(t, "not connected", got, 409, "governance.drive_not_connected")
}

// AC-103, AC-05d: the return of a protocol in voting.
func TestReturnToDraft(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	wantProblem(t, "return of a чернетка", e.returnPoll(t, p), 409, "governance.transition_not_allowed")
	p = wantVoted(t, e.startPoll(t, p), http.StatusCreated)
	item := p.Items[0].ID
	if r := e.vote(t, "head", p, 1, item, e.headA, "for"); r.status != 200 {
		t.Fatal(r.status, string(r.body))
	}

	back := wantVoted(t, e.returnPoll(t, p), http.StatusOK)
	round := back.Rounds[0]
	if back.State != "draft" || back.Revision != p.Revision+1 || back.Number != nil || round.ClosedAt == nil ||
		round.ClosedBy == nil || *round.ClosedBy != e.headA.String() || round.NotVoted != nil || back.Copies[0].VoidedAt == nil {
		t.Fatalf("returned = %+v %+v", back, round)
	}
	if tally := round.Items[0].Tally; tally.For != 0 || len(round.Items[0].Votes) != 1 || e.rows(t, "poll_votes") != 1 {
		t.Errorf("votes of a closed round: tally %+v, %d shown", tally, len(round.Items[0].Votes))
	}
	wantProblem(t, "second return", e.returnPoll(t, p), 409, "governance.draft_revision_conflict")
	wantProblem(t, "vote in чернетка", e.vote(t, "head", back, 1, item, e.headA, "for"), 409, "governance.poll_not_open")
	wantProblem(t, "delete after a PDF", e.call(t, "head", "DELETE",
		fmt.Sprintf("%s?protocol_revision=%d", e.protocolPath(p.ID), back.Revision), nil), 409, "governance.protocol_not_deletable")

	again := wantVoted(t, e.startPoll(t, back), http.StatusCreated)
	if len(again.Rounds) != 2 || again.Rounds[0].Number != 2 || len(again.Rounds[0].Items[0].Votes) != 0 ||
		len(again.Copies) != 2 || again.Copies[0].VoidedAt != nil || again.Copies[0].Number != nil {
		t.Fatalf("second round = %+v %+v", again.Rounds, again.Copies)
	}
	wantProblem(t, "vote in the closed round", e.vote(t, "head", again, 1, item, e.headA, "for"), 409, "governance.poll_not_open")
	back = wantVoted(t, e.returnPoll(t, again), http.StatusOK)

	// An item voted on in an earlier round stays.
	two := e.addPageItem(t, back.pageProtocol)
	wantProblem(t, "delete a voted item", e.call(t, "head", "DELETE",
		fmt.Sprintf("%s?protocol_revision=%d", e.itemPath(two, 0), two.Revision), nil), 409, "governance.transition_not_allowed")
}

// AC-31, AC-32, AC-05e, AC-41.
func TestCastPollVote(t *testing.T) {
	e := newPollEnv(t)
	aid := uuid.MustParse(e.a)
	var second uuid.UUID
	e.seed(t, aid, func(ctx context.Context, tx db.DBTX) {
		governancetest.Member(t, tx, aid, caseAuditorEmail, "auditor")
		governancetest.Member(t, tx, aid, "second@example.test", "member")
		if err := tx.QueryRow(ctx, `SELECT board_member_id FROM board_member_revisions WHERE sign_in_email = 'second@example.test'`).Scan(&second); err != nil {
			t.Fatal(err)
		}
	})
	p, _ := e.readyToVote(t)
	other := e.draft(t)
	foreignItem := e.readProtocol(t, other.ID).Items[0].ID
	item := p.Items[0].ID
	wantProblem(t, "vote in чернетка", e.vote(t, "head", p, 1, item, e.headA, "for"), 404, "")
	p = wantVoted(t, e.startPoll(t, p), http.StatusCreated)

	var round voteRound
	for i, choice := range []string{"against", "for", "for"} {
		got := e.vote(t, "head", p, 1, item, e.headA, choice)
		if got.status != 200 {
			t.Fatalf("vote %d: %d %s", i, got.status, got.body)
		}
		round = decodeCase[voteRound](t, got)
	}
	if tally := round.Items[0].Tally; tally.For != 1 || tally.Against != 0 || len(round.Items[0].Votes) != 1 ||
		round.Items[0].Votes[0].Choice != "for" || e.rows(t, "poll_votes") != 2 {
		t.Errorf("round = %+v, %d casts", round, e.rows(t, "poll_votes"))
	}

	wantProblem(t, "on behalf", e.vote(t, "head", p, 1, item, second, "for"), 403, "governance.vote_on_behalf")
	wantProblem(t, "no such round", e.vote(t, "head", p, 2, item, e.headA, "for"), 404, "")
	wantProblem(t, "item of another protocol", e.vote(t, "head", p, 1, foreignItem, e.headA, "for"), 404, "")
	q := voted{pageProtocol: pageProtocol{ID: other.ID}}
	wantProblem(t, "another protocol", e.vote(t, "head", q, 1, item, e.headA, "for"), 404, "")
	for _, as := range []string{"auditor", "operator", "bhead"} {
		if got := e.vote(t, as, p, 1, item, e.headA, "for"); got.status != 403 {
			t.Errorf("%s votes: %d %s", as, got.status, got.body)
		}
		for _, path := range []string{"/poll-rounds", "/return-to-draft"} {
			if got := e.call(t, as, "POST", e.protocolPath(p.ID)+path, map[string]any{"protocol_revision": p.Revision}); got.status != 403 {
				t.Errorf("%s %s: %d %s", as, path, got.status, got.body)
			}
		}
	}
	// The ревізор reads all of it.
	read := wantVoted(t, e.call(t, "auditor", "GET", e.protocolPath(p.ID), nil), 200)
	if len(read.Rounds) != 1 || len(read.Rounds[0].Items[0].Votes) != 1 || len(read.Copies) != 1 {
		t.Errorf("the ревізор reads %+v %+v", read.Rounds, read.Copies)
	}
	e.sql(t, `UPDATE protocols SET state = 'withdrawn' WHERE id = $1`, p.ID)
	wantProblem(t, "withdrawn", e.vote(t, "head", p, 1, item, e.headA, "against"), 409, "governance.transition_not_allowed")
}

// AC-103: outside чернетка every other change is refused.
func TestNothingChangesWhileVoting(t *testing.T) {
	e := newPollEnv(t)
	p, doc := e.readyToVote(t)
	p = wantVoted(t, e.startPoll(t, p), http.StatusCreated)
	before := e.readProtocol(t, p.ID)
	item, link := e.itemPath(p.pageProtocol, 0), p.Items[0].Documents[0].ID
	query := fmt.Sprintf("?protocol_revision=%d", p.Revision)
	for name, got := range map[string]caseResp{
		"wording":  e.word(t, p.pageProtocol, 0, "Інша тема", text("Інший текст.")),
		"add item": e.call(t, "head", "POST", e.protocolPath(p.ID)+"/agenda-items", map[string]any{"protocol_revision": p.Revision, "template_ids": []any{}}),
		"delete":   e.call(t, "head", "DELETE", item+query, nil),
		"link":     e.link(t, p.pageProtocol, 0, doc.ID),
		"unlink":   e.call(t, "head", "DELETE", item+"/documents/"+link+query, nil),
		"meeting": e.call(t, "head", "PUT", e.protocolPath(p.ID)+"/meeting",
			map[string]any{"protocol_revision": p.Revision, "meeting_date": pageDay(2, 1), "chair_board_member_id": nil}),
		"number": e.call(t, "head", "PUT", e.protocolPath(p.ID)+"/number", map[string]any{"protocol_revision": p.Revision, "number": 99}),
		"press":  e.startPoll(t, p),
	} {
		if got.status != 409 || got.code() != "governance.transition_not_allowed" {
			t.Errorf("%s: %d %s", name, got.status, got.body)
		}
	}
	wantProblem(t, "delete protocol", e.call(t, "head", "DELETE", e.protocolPath(p.ID)+query, nil), 409, "governance.protocol_not_deletable")
	proposal := uuid.Must(uuid.NewV7())
	e.sql(t, `INSERT INTO decision_proposals (id, association_id, agenda_item_id, state, model, created_by_member_id)
		VALUES ($1, $2, $3, 'succeeded', 'm', $4)`, proposal, e.a, p.Items[0].ID, e.headA)
	wantProblem(t, "reject a proposal", e.call(t, "head", "DELETE", item+"/proposals/"+proposal.String(), nil), 404, "")
	var rejected bool
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		if err := tx.QueryRow(ctx, `SELECT rejected_at IS NOT NULL FROM decision_proposals WHERE id = $1`, proposal).Scan(&rejected); err != nil {
			t.Fatal(err)
		}
	})
	if rejected {
		t.Error("a proposal was rejected while voting")
	}
	if after := e.readProtocol(t, p.ID); libMarshal(t, after) != libMarshal(t, before) {
		t.Errorf("changed while voting:\n%s\n%s", libMarshal(t, before), libMarshal(t, after))
	}
}

// Opening the vote leaves the revision, so a writer who read the чернетка before it must still be refused.
func TestAWriterOfTheDraftLosesToTheVote(t *testing.T) {
	hook := &onQuery{}
	e := newPollEnv(t, func(cfg *pgxpool.Config) { cfg.ConnConfig.Tracer = hook })
	p, _ := e.readyToVote(t)
	var pressed caseResp
	hook.before("UpdateProtocolAtRevision", func() { pressed = e.startPoll(t, p) })
	got := e.word(t, p.pageProtocol, 0, "Інша тема", text("Інший текст."))
	if pressed.status != http.StatusCreated || got.status != 409 {
		t.Fatalf("press %d %s; wording %d %s", pressed.status, pressed.body, got.status, got.body)
	}
	if after := e.readProtocol(t, p.ID); after.State != "ready_for_vote" || *after.Items[0].Subject != pollSubject {
		t.Errorf("after: %s %v", after.State, *after.Items[0].Subject)
	}
}

// A vote and a return never pass each other.
func TestVoteWhileReturning(t *testing.T) {
	hook := &onQuery{}
	e := newPollEnv(t, func(cfg *pgxpool.Config) { cfg.ConnConfig.Tracer = hook })
	p, _ := e.readyToVote(t)
	p = wantVoted(t, e.startPoll(t, p), http.StatusCreated)
	item := p.Items[0].ID
	during := func(query string, f func() caseResp) chan caseResp {
		out := make(chan caseResp, 1)
		hook.before(query, func() {
			go func() { out <- f() }()
			time.Sleep(time.Second) // the other request reaches the lock it waits for
		})
		return out
	}

	returned := during("InsertPollVote", func() caseResp { return e.returnPoll(t, p) })
	cast := e.vote(t, "head", p, 1, item, e.headA, "for")
	if r := <-returned; cast.status != 200 || r.status != 200 {
		t.Fatalf("vote first: %d %s / %d %s", cast.status, cast.body, r.status, r.body)
	}

	p = wantVoted(t, e.startPoll(t, wantVoted(t, e.call(t, "head", "GET", e.protocolPath(p.ID), nil), 200)), http.StatusCreated)
	late := during("ClosePollRound", func() caseResp { return e.vote(t, "head", p, 2, item, e.headA, "for") })
	back := e.returnPoll(t, p)
	if r := <-late; back.status != 200 || r.status != 409 || r.code() != "governance.poll_not_open" || e.rows(t, "poll_votes") != 1 {
		t.Fatalf("return first: %d %s / %d %s, %d casts", back.status, back.body, r.status, r.body, e.rows(t, "poll_votes"))
	}
}

// Another association sees none of it.
func TestPollIsIsolatedBetweenAssociations(t *testing.T) {
	e := newPollEnv(t)
	p, _ := e.readyToVote(t)
	p = wantVoted(t, e.startPoll(t, p), http.StatusCreated)
	foreign := "/governance/associations/" + e.b
	base := foreign + "/protocols/" + p.ID
	rev := map[string]any{"protocol_revision": p.Revision}
	for name, got := range map[string]caseResp{
		"press": e.call(t, "bhead", "POST", base+"/poll-rounds", rev),
		"vote": e.call(t, "bhead", "PUT", base+"/poll-rounds/1/votes",
			map[string]any{"agenda_item_id": p.Items[0].ID, "board_member_id": e.headB, "choice": "for"}),
		"return": e.call(t, "bhead", "POST", base+"/return-to-draft", rev),
		"file":   e.call(t, "bhead", "GET", foreign+"/files/"+p.Copies[0].File.ID, nil),
	} {
		if got.status != 404 {
			t.Errorf("%s: %d %s, want 404", name, got.status, got.body)
		}
	}
}

// Neither the log nor a span carries what a protocol holds, with the instrumentation cmd/api uses.
func TestPollLogsNoPersonalData(t *testing.T) {
	spans := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans))
	e := newPollEnv(t, func(c *pgxpool.Config) { c.ConnConfig.Tracer = otelpgx.NewTracer(otelpgx.WithTracerProvider(tp)) })
	srv := httptest.NewServer(otelhttp.NewHandler(e.srv.Config.Handler, "http.server", otelhttp.WithTracerProvider(tp)))
	t.Cleanup(srv.Close)
	e.srv = srv
	logs := captureLog(t)
	p, _ := e.readyToVote(t)
	e.files.unavailable = true
	e.startPoll(t, p)
	e.files.unavailable, e.files.badRevision, e.files.removeErr = false, true, context.DeadlineExceeded
	if got := e.startPoll(t, p); got.status != 500 {
		t.Fatalf("%d %s", got.status, got.body)
	}
	e.files.badRevision, e.files.removeErr = false, nil
	p = wantVoted(t, e.startPoll(t, p), http.StatusCreated)
	e.vote(t, "head", p, 1, p.Items[0].ID, e.headA, "for")
	e.files.badRevision, e.files.removeErr = true, context.DeadlineExceeded
	if got := e.finishPoll(t, "head", p, 1); got.status != 500 {
		t.Fatalf("%d %s", got.status, got.body)
	}
	e.files.badRevision, e.files.removeErr = false, nil
	p = wantVoted(t, e.finishPoll(t, "head", p, 1), 200)
	p = wantVoted(t, e.setNumber(t, "head", p, 40), 200)
	p = wantVoted(t, e.setDate(t, "head", p, pageDay(6, 6)), 200)
	wantProblem(t, "renumber", e.accept(t, "head", e.renumberingList(t)), 200, "")
	wantVoted(t, e.returnPoll(t, e.get(t, p.ID)), 200)
	log := logs.String()
	if !strings.Contains(log, "protocol pdf made") {
		t.Fatalf("no line of the PDF: %s", log)
	}
	srv.Close() // waits for the handlers, so every span has ended
	var traced strings.Builder
	for _, s := range spans.Ended() {
		fmt.Fprint(&traced, s.Name(), s.Attributes(), s.Status())
		for _, ev := range s.Events() {
			fmt.Fprint(&traced, ev.Name, ev.Attributes)
		}
	}
	if traced.Len() == 0 {
		t.Fatal("no spans recorded")
	}
	for _, s := range []string{
		"SECRET", "Зразкова", pollCode, "Test User", "Подано рахунок", "Погодити оплату", pollAddress, pollPhone, pollEmail, pollIBAN, pollBank, pollSubject,
		libSupplier, "Протокол №", "Протокол від", "Проєкт протоколу", "12 600", "Оплатити", caseHeadEmail,
	} {
		if strings.Contains(log, s) {
			t.Errorf("the log carries %q: %s", s, log)
		}
		if strings.Contains(traced.String(), s) {
			t.Errorf("a span carries %q", s)
		}
	}
}

func (e *caseEnv) draft(t *testing.T) voted {
	t.Helper()
	return wantVoted(t, e.call(t, "head", "POST", protocolsPath(e.a), map[string]any{"meeting_date": pageDay(1, 12)}), http.StatusCreated)
}

func dotted(t *testing.T, date string) string {
	t.Helper()
	d, err := time.Parse(time.DateOnly, date)
	if err != nil {
		t.Fatal(err)
	}
	return d.Format("02.01.2006")
}
