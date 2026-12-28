package governance_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// The search of listProtocols, on the environment of the protocol page tests.

// searchDraft is a protocol of A on pageDay(month, day) whose first item has the subject and the documents.
func (e *caseEnv) searchDraft(t *testing.T, month time.Month, day int, subject string, docs ...string) pageProtocol {
	t.Helper()
	p := wantPage(t, e.call(t, "head", "POST", protocolsPath(e.a), map[string]any{"meeting_date": pageDay(month, day)}), http.StatusCreated)
	if len(docs) > 0 {
		p = wantPage(t, e.link(t, p, 0, docs...), http.StatusOK)
	}
	if subject != "" {
		p = wantPage(t, e.word(t, p, 0, subject), http.StatusOK)
	}
	return p
}

// card saves the next revision of the document's card; a zero total leaves the amount empty.
func (e *caseEnv) card(t *testing.T, doc string, revision int, counterparty string, total int64) {
	t.Helper()
	fields := map[string]any{"counterparty": counterparty}
	if total != 0 {
		fields["total_kopiyky"] = total
	}
	libOK(t, e.libSave(t, doc, revision, fields), http.StatusOK)
}

// cardDoc is a new library document with that card.
func (e *caseEnv) cardDoc(t *testing.T, counterparty string, total int64) string {
	t.Helper()
	d := e.libAdd(t, "doc.pdf", "")
	e.card(t, d.ID, 0, counterparty, total)
	return d.ID
}

// found asserts the ids the search returns, in any order.
func (e *caseEnv) found(t *testing.T, what string, query url.Values, want ...pageProtocol) {
	t.Helper()
	got := e.call(t, "head", "GET", protocolsPath(e.a)+"?"+query.Encode(), nil)
	if got.status != http.StatusOK {
		t.Errorf("%s: %d %s", what, got.status, got.body)
		return
	}
	var ids, wanted []string
	for _, it := range decodeCase[struct{ Items []struct{ ID string } }](t, got).Items {
		ids = append(ids, it.ID)
	}
	for _, p := range want {
		wanted = append(wanted, p.ID)
	}
	slices.Sort(ids)
	slices.Sort(wanted)
	if !slices.Equal(ids, wanted) {
		t.Errorf("%s: %s found %v, want %v", what, query.Encode(), ids, wanted)
	}
}

func TestSearchProtocolsByCardsOfDrafts(t *testing.T) {
	e := newPageEnv(t)
	roof := e.cardDoc(t, "ТОВ Тест Покрівля", 18450000)
	// The roof sum is confirmed, the lift sum is not: both are searched.
	libOK(t, e.libConfirm(t, roof, 1, "total"), http.StatusOK)
	a := e.searchDraft(t, 1, 10, "Про ремонт покрівлі", roof)
	b := e.searchDraft(t, 2, 10, "Про заміну ліфта", e.cardDoc(t, "ПП Тест Ліфт", 25000000))
	bare := e.searchDraft(t, 3, 10, "") // no subject, no document
	noSum := e.searchDraft(t, 4, 10, "Без суми", e.cardDoc(t, "ФОП 100%_знижка", 0))
	// The card was typed decomposed, as macOS gives it.
	nfd := e.searchDraft(t, 5, 10, "Про двір", e.cardDoc(t, "ФОП Андрі\u0438\u0306ко", 500))
	// The subject is on one item, the card on the other.
	split := e.searchDraft(t, 6, 10, "Перший пункт")
	split = e.addPageItem(t, split)
	split = wantPage(t, e.link(t, split, 1, e.cardDoc(t, "ТОВ Розділ", 700)), http.StatusOK)
	// Two documents of one item: the counterparty on one, the sum on the other.
	two := e.searchDraft(t, 7, 10, "Два документи", e.cardDoc(t, "ТОВ Перший", 100), e.cardDoc(t, "ТОВ Другий", 900))

	e.found(t, "no filter", q(), a, b, bare, noSum, nfd, split, two)
	e.found(t, "counterparty, any case", q("counterparty", "тест покрівля"), a)
	e.found(t, "subject, any case", q("subject", "ЗАМІНУ"), b)
	e.found(t, "amount from, unconfirmed", q("amount_from_kopiyky", "20000000"), b)
	e.found(t, "amount bounds are inclusive", q("amount_from_kopiyky", "18450000", "amount_to_kopiyky", "18450000"), a)
	e.found(t, "a card without a sum meets no bound", q("counterparty", "знижка", "amount_from_kopiyky", "0"))
	e.found(t, "percent and underscore are literal", q("counterparty", "%_"), noSum)
	e.found(t, "a lone underscore", q("counterparty", "_"), noSum)
	e.found(t, "composed text finds a decomposed card", q("counterparty", "андрійко"), nfd)
	e.found(t, "subject and counterparty on one item", q("subject", "ремонт", "counterparty", "покрівля"), a)
	e.found(t, "subject and counterparty on two items", q("subject", "Перший пункт", "counterparty", "Розділ"))
	e.found(t, "counterparty and sum on two documents", q("counterparty", "ТОВ Перший", "amount_from_kopiyky", "900", "amount_to_kopiyky", "900"))
	e.found(t, "counterparty and sum on one of them", q("counterparty", "ТОВ Другий", "amount_to_kopiyky", "900"), two)
	e.found(t, "a date alone finds an empty draft", q("date_from", pageDay(3, 10), "date_to", pageDay(3, 10)), bare)
	e.found(t, "date and a card", q("counterparty", "Тест", "date_from", pageDay(2, 1)), b)

	// A later subject and a later card replace the earlier ones.
	a = wantPage(t, e.word(t, a, 0, "Про фасад"), http.StatusOK)
	e.card(t, roof, 2, "ТОВ Нова Назва", 111)
	e.found(t, "the old subject", q("subject", "ремонт"))
	e.found(t, "the new subject", q("subject", "фасад"), a)
	e.found(t, "the old counterparty", q("counterparty", "тест покрівля"))
	e.found(t, "the old sum", q("amount_from_kopiyky", "18450000", "amount_to_kopiyky", "18450000"))
	e.found(t, "the new card", q("counterparty", "нова назва", "amount_to_kopiyky", "111"), a)

	// Only the card of the newest version of a linked document counts.
	// A new version starts with a copy of the card as its revision 1.
	v2 := e.libAdd(t, "v2.pdf", roof)
	e.card(t, v2.ID, 1, "ТОВ Друга Версія", 222)
	e.found(t, "the card of the replaced version", q("counterparty", "нова назва"))
	v3 := e.libAdd(t, "v3.pdf", v2.ID)
	e.card(t, v3.ID, 1, "ТОВ Третя Версія", 333)
	e.found(t, "a middle version", q("counterparty", "Друга Версія"))
	e.found(t, "the newest version", q("counterparty", "Третя Версія", "amount_to_kopiyky", "333"), a)

	// Every state but signed reads the cards, also with a number and after a withdrawal.
	e.sql(t, `UPDATE protocols SET number = 40, state = 'ready_for_signing' WHERE id = $1`, a.ID)
	e.sql(t, `UPDATE protocols SET number = 41, state = 'withdrawn' WHERE id = $1`, b.ID)
	e.found(t, "a numbered protocol", q("counterparty", "Третя"), a)
	e.found(t, "a withdrawn protocol", q("counterparty", "Ліфт"), b)
	e.found(t, "a withdrawn protocol by state", q("counterparty", "Ліфт", "state", "withdrawn"), b)
	e.found(t, "another state", q("counterparty", "Ліфт", "state", "draft"))

	// The ревізор searches too.
	e.seed(t, uuid.MustParse(e.a), func(_ context.Context, tx db.DBTX) {
		governancetest.Member(t, tx, uuid.MustParse(e.a), caseAuditorEmail, "auditor")
	})
	if got := e.call(t, "auditor", "GET", protocolsPath(e.a)+"?subject=x", nil); got.status != http.StatusOK {
		t.Errorf("auditor: %d %s", got.status, got.body)
	}
}

// A withdrawn protocol is answered without a number by the list and by the protocol itself; the stored one stays.
func TestWithdrawnProtocolIsAnsweredWithoutItsNumber(t *testing.T) {
	e := newPageEnv(t)
	p := e.searchDraft(t, 1, 10, "Про знятий")
	for state, want := range map[string]string{"draft": "41", "withdrawn": "null"} {
		e.sql(t, `UPDATE protocols SET number = 41, state = $2 WHERE id = $1`, p.ID, state)
		list := e.call(t, "head", "GET", protocolsPath(e.a), nil)
		items := decodeCase[struct{ Items []map[string]json.RawMessage }](t, list).Items
		if len(items) != 1 || string(items[0]["number"]) != want {
			t.Errorf("listProtocols of a %s protocol: number is not %s: %s", state, want, list.body)
		}
		one := e.call(t, "head", "GET", e.protocolPath(p.ID), nil)
		if got := string(decodeCase[map[string]json.RawMessage](t, one)["number"]); got != want {
			t.Errorf("getProtocol of a %s protocol: number = %s, want %s: %s", state, got, want, one.body)
		}
	}
	var stored int
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		if err := tx.QueryRow(ctx, `SELECT number FROM protocols WHERE id = $1`, p.ID).Scan(&stored); err != nil {
			t.Fatal(err)
		}
	})
	if stored != 41 {
		t.Errorf("stored number = %d, want 41 kept", stored)
	}
}

// A signed protocol is found by what was signed, not by the cards of its documents as they are now.
func TestSearchProtocolsBySignedValues(t *testing.T) {
	e := newPageEnv(t)
	var s governancetest.Signed
	e.seed(t, uuid.MustParse(e.a), func(_ context.Context, tx db.DBTX) {
		s = governancetest.SeedSigned(t, tx, uuid.MustParse(e.a), governancetest.SignedSpec{
			Number: 31, MeetingDate: date("2026-02-10"), Subject: "Про ремонт покрівлі",
			Counterparty: "ТОВ Підписаний", AmountKopiyky: kop(5000), LockedBy: e.headA,
		})
	})
	// The item still links the document, whose card now says something else.
	e.sql(t, `INSERT INTO agenda_item_documents (id, association_id, agenda_item_id, document_id, created_by_member_id)
		VALUES ($1, $2, $3, $4, $5)`, uuid.Must(uuid.NewV7()), e.a, s.AgendaItemID, s.DocumentID, e.headA)
	e.card(t, s.DocumentID.String(), 0, "ТОВ Змінений", 9000)
	p := pageProtocol{ID: s.ProtocolID.String()}

	e.found(t, "signed counterparty, subject and sum", q("counterparty", "підписаний", "subject", "РЕМОНТ",
		"amount_from_kopiyky", "5000", "amount_to_kopiyky", "5000"), p)
	e.found(t, "signed meeting date", q("date_from", "2026-02-10", "date_to", "2026-02-10"), p)
	e.found(t, "before it", q("date_to", "2026-02-09"))
	e.found(t, "after it", q("date_from", "2026-02-11"))
	e.found(t, "the changed counterparty", q("counterparty", "Змінений"))
	e.found(t, "the changed sum", q("amount_from_kopiyky", "9000"))
}

// The period holds Europe/Kyiv dates: 00:30 and 23:30 in Kyiv belong to that day, whatever the UTC date.
func TestSearchProtocolsByKyivDate(t *testing.T) {
	e := newPageEnv(t)
	kyiv, err := time.LoadLocation("Europe/Kyiv")
	if err != nil {
		t.Fatal(err)
	}
	at := func(hour, minute int) pageProtocol {
		p := e.searchDraft(t, 4, 15+hour%2, "")
		held := time.Date(time.Now().Year()+1, 4, 15, hour, minute, 0, 0, kyiv)
		e.sql(t, `UPDATE meetings SET held_at = $2 WHERE id = $1`, p.Meeting.ID, held)
		return p
	}
	early, late := at(0, 30), at(23, 30)
	day := pageDay(4, 15)
	e.found(t, "the day", q("date_from", day, "date_to", day), early, late)
	e.found(t, "up to the day before", q("date_to", pageDay(4, 14)))
	e.found(t, "from the day after", q("date_from", pageDay(4, 16)))
}

func TestSearchProtocolsPagesAndRefusals(t *testing.T) {
	e := newPageEnv(t)
	logs := captureLog(t)
	var want []string
	for day := range 3 {
		want = append([]string{e.searchDraft(t, 1, day+1, "Про SECRETSUBJECT").ID}, want...)
		e.searchDraft(t, 2, day+1, "Інше")
	}
	var got []string
	query := q("subject", "secretsubject", "state", "draft", "limit", "1")
	for range 4 {
		resp := e.call(t, "head", "GET", protocolsPath(e.a)+"?"+query.Encode(), nil)
		if resp.status != http.StatusOK {
			t.Fatalf("page: %d %s", resp.status, resp.body)
		}
		page := decodeCase[struct {
			Items      []struct{ ID string }
			NextCursor *string `json:"next_cursor"`
		}](t, resp)
		for _, it := range page.Items {
			got = append(got, it.ID)
		}
		if page.NextCursor == nil {
			break
		}
		query.Set("cursor", *page.NextCursor)
	}
	if !slices.Equal(got, want) {
		t.Errorf("pages = %v, want %v newest first", got, want)
	}

	refused := func(what string, query url.Values, pointers ...string) {
		resp := e.call(t, "head", "GET", protocolsPath(e.a)+"?"+query.Encode(), nil)
		code := "governance.search_invalid"
		if pointers[0] == "/query/counterparty" {
			code = "" // the shared request validator
		}
		wantProblem(t, what, resp, http.StatusUnprocessableEntity, code, pointers...)
		if strings.Contains(string(resp.body), "SECRET") {
			t.Errorf("%s: the problem echoes the typed text: %s", what, resp.body)
		}
	}
	refused("both ranges reversed", q("counterparty", "SECRETPARTY", "subject", "SECRETSUBJECT",
		"amount_from_kopiyky", "987654322", "amount_to_kopiyky", "987654321", "date_from", "2026-05-02", "date_to", "2026-05-01"),
		"/query/amount_from_kopiyky", "/query/date_from")
	refused("too long", q("counterparty", "SECRET"+strings.Repeat("x", 500)), "/query/counterparty")

	// A NUL byte makes the database refuse the query: whatever is answered and logged carries none of the text.
	resp := e.call(t, "head", "GET", protocolsPath(e.a)+"?counterparty=SECRETPARTY%00&subject=SECRETSUBJECT&amount_to_kopiyky=987654321", nil)
	if strings.Contains(string(resp.body), "SECRET") {
		t.Errorf("the problem echoes the typed text: %s", resp.body)
	}
	e.found(t, "a counterparty nobody has", q("counterparty", "SECRETPARTY"))
	// The search itself writes nothing; a deletion does, which shows the capture works.
	if resp := e.call(t, "head", "DELETE", e.protocolPath(want[0])+"?protocol_revision=2", nil); resp.status != http.StatusNoContent {
		t.Fatalf("delete: %d %s", resp.status, resp.body)
	}
	log := logs.String()
	if log == "" {
		t.Fatal("captured no log")
	}
	for _, s := range []string{"SECRET", "secretsubject", "987654321"} {
		if strings.Contains(log, s) {
			t.Errorf("the log carries %q: %s", s, log)
		}
	}
}

// B's protocols that match never appear in A's search (the app role, RLS).
func TestSearchProtocolsIsolatesAssociations(t *testing.T) {
	e := newPageEnv(t)
	b := uuid.MustParse(e.b)
	var signed governancetest.Signed
	e.seed(t, b, func(_ context.Context, tx db.DBTX) {
		signed = governancetest.SeedSigned(t, tx, b, governancetest.SignedSpec{
			Number: 1, MeetingDate: date("2026-02-10"), Subject: "Про спільне", Counterparty: "ТОВ Спільний", LockedBy: e.headB,
		})
	})
	if got := e.call(t, "bhead", "PUT", settingsPath(e.b), validSettings(5)); got.status != http.StatusOK {
		t.Fatalf("B's settings: %d %s", got.status, got.body)
	}
	draft := wantPage(t, e.call(t, "bhead", "POST", protocolsPath(e.b), map[string]any{"meeting_date": pageDay(1, 12)}), http.StatusCreated)
	item := protocolsPath(e.b) + "/" + draft.ID + "/agenda-items/" + draft.Items[0].ID
	draft = wantPage(t, e.call(t, "bhead", "POST", item+"/documents",
		map[string]any{"protocol_revision": draft.Revision, "document_ids": []string{e.foreignDoc.String()}}), http.StatusOK)
	wantPage(t, e.call(t, "bhead", "PUT", item+"/wording", map[string]any{"protocol_revision": draft.Revision, "subject": "Про спільне",
		"description": nil, "report_fragments": []any{}, "motion_fragments": []any{}, "proposal_id": nil, "fragments": []any{}}), http.StatusOK)
	e.seed(t, b, func(ctx context.Context, tx db.DBTX) {
		if _, err := tx.Exec(ctx, `INSERT INTO document_card_revisions (id, association_id, document_id, revision, counterparty, currency, amounts_state, created_by_member_id)
			VALUES ($1, $2, $3, 1, 'ТОВ Спільний', 'UAH', 'needs_review', $4)`, uuid.Must(uuid.NewV7()), b, e.foreignDoc, e.headB); err != nil {
			t.Fatal(err)
		}
	})

	query := q("counterparty", "спільний", "subject", "спільне")
	got := e.call(t, "bhead", "GET", protocolsPath(e.b)+"?"+query.Encode(), nil)
	for _, id := range []string{draft.ID, signed.ProtocolID.String()} {
		if !strings.Contains(string(got.body), id) {
			t.Fatalf("B does not find its own %s: %d %s", id, got.status, got.body)
		}
	}
	e.found(t, "A", query)
	e.found(t, "A by date", q("date_from", "2026-01-01"))
	wantProblem(t, "A's head searching B", e.call(t, "head", "GET", protocolsPath(e.b)+"?"+query.Encode(), nil), 403, "identity.not_current_member")
}
