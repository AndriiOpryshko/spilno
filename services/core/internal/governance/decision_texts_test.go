package governance_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// The three texts, computed sums, ЄДРПОУ and proposals of an item (board-protocol T48: AC-85, AC-86, AC-95, AC-96).

// wording saves the item's wording; over replaces fields of an otherwise empty one.
func (e *caseEnv) wording(t *testing.T, p pageProtocol, item int, over map[string]any) caseResp {
	t.Helper()
	body := map[string]any{"protocol_revision": p.Revision, "subject": "Насос", "description": nil, "proposal_id": nil,
		"report_fragments": []any{}, "motion_fragments": []any{}, "fragments": []any{}}
	for k, v := range over {
		body[k] = v
	}
	return e.call(t, "head", "PUT", e.itemPath(p, item)+"/wording", body)
}

func computed(share any, terms ...map[string]any) map[string]any {
	return map[string]any{"computed": map[string]any{"terms": terms, "share": share}}
}

func plus(link, field string) map[string]any {
	return map[string]any{"document": link, "field": field, "sign": "plus"}
}

// proposal inserts a proposal of the item, as a later piece of T48 will.
func (e *caseEnv) proposal(t *testing.T, assoc, item string) string {
	t.Helper()
	id := uuid.NewString()
	e.seed(t, uuid.MustParse(assoc), func(ctx context.Context, tx db.DBTX) {
		if _, err := tx.Exec(ctx, `INSERT INTO decision_proposals (id, association_id, agenda_item_id, state, model, created_by_member_id)
			VALUES ($1, $2, $3, 'succeeded', 'test-model', (SELECT id FROM board_members WHERE association_id = $2 LIMIT 1))`, id, assoc, item); err != nil {
			t.Fatal(err)
		}
	})
	return id
}

func TestThreeTexts(t *testing.T) {
	e := newPageEnv(t)
	doc := e.confirmedDocument(t, "a.pdf", 100)
	p := wantPage(t, e.link(t, e.newProtocol(t), 0, doc.ID), 200)
	link := p.Items[0].Documents[0].ID

	// A wording stored before the other two texts existed reads as «Вирішили» alone.
	e.sql(t, `INSERT INTO agenda_item_versions (id, association_id, agenda_item_id, protocol_revision, subject, fragments)
		VALUES ($1, $2, $3, $4, 'Old', '[{"text":"Old text"}]')`, uuid.Must(uuid.NewV7()), e.a, p.Items[0].ID, p.Revision)
	old := e.readProtocol(t, p.ID).Items[0]
	if len(old.Fragments) != 1 || old.Fragments[0]["text"] != "Old text" || old.Report == nil || len(old.Report) != 0 || old.Motion == nil || len(old.Motion) != 0 {
		t.Errorf("old wording = %+v", old)
	}

	share := map[string]any{"part": 1, "whole": 2}
	saved := wantPage(t, e.wording(t, p, 0, map[string]any{
		"report_fragments": []any{text("Why "), computed(share, plus(strings.ToUpper(link), "total")), map[string]any{"share": share}},
		"motion_fragments": []any{text("What"), value(link, "counterparty_code")},
		"fragments":        []any{text("Done")},
	}), 200).Items[0]
	if len(saved.Report) != 3 || saved.Report[1]["computed"] == nil || saved.Report[2]["share"] == nil ||
		len(saved.Motion) != 2 || saved.Motion[1]["field"] != "counterparty_code" || len(saved.Fragments) != 1 {
		t.Fatalf("saved = %+v", saved)
	}
	sum := saved.Report[1]["computed"].(map[string]any)
	if sum["terms"].([]any)[0].(map[string]any)["document"] != link || sum["share"].(map[string]any)["whole"] != float64(2) {
		t.Errorf("computed = %+v", sum)
	}
	if got := e.readProtocol(t, p.ID); libMarshal(t, got.Items[0]) != libMarshal(t, saved) {
		t.Errorf("read back = %+v", got.Items[0])
	}

	p = e.readProtocol(t, p.ID)
	wantProblem(t, "broken in every text", e.wording(t, p, 0, map[string]any{
		"report_fragments": []any{value(uuid.NewString(), "total")},
		"motion_fragments": []any{computed(nil, plus(uuid.NewString(), "total"))},
		"fragments":        []any{map[string]any{"share": map[string]any{"part": 3, "whole": 2}}},
	}), 422, "", "/report_fragments/0", "/motion_fragments/0", "/fragments/0")
}

// AC-63 and AC-80 look at all three texts and at the terms of a sum.
func TestADocumentOfAnyTextStays(t *testing.T) {
	e := newPageEnv(t)
	for name, over := range map[string]func(link string) map[string]any{
		"report": func(link string) map[string]any {
			return map[string]any{"report_fragments": []any{value(link, "number")}}
		},
		"motion": func(link string) map[string]any {
			return map[string]any{"motion_fragments": []any{value(link, "number")}}
		},
		"term": func(link string) map[string]any {
			return map[string]any{"fragments": []any{computed(nil, plus(link, "total"))}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := e.twoPages(t)
			p := wantPage(t, e.link(t, e.newProtocol(t), 0, d.id), 200)
			link := p.Items[0].Documents[0].ID
			p = wantPage(t, e.wording(t, p, 0, over(link)), 200)
			wantProblem(t, "unlink", e.call(t, "head", "DELETE", fmt.Sprintf("%s/documents/%s?protocol_revision=%d", e.itemPath(p, 0), link, p.Revision), nil),
				409, "governance.document_in_text")
			e.refused(t, "split", func() caseResp { return e.split(t, d) }, 409, "governance.document_in_text")
		})
	}
}

// AC-61, AC-85: a sum of the motion, typed or computed, says what it was; the unconfirmed term blocks.
func TestChangedSumOfAnotherText(t *testing.T) {
	e := newPageEnv(t)
	doc := e.confirmedDocument(t, "a.pdf", 100)
	p := wantPage(t, e.link(t, e.newProtocol(t), 0, doc.ID), 200)
	link := p.Items[0].Documents[0].ID
	p = wantPage(t, e.wording(t, p, 0, map[string]any{
		"motion_fragments": []any{computed(nil, plus(link, "total"))}, "fragments": []any{text("Done")},
	}), 200)
	libOK(t, e.libSave(t, doc.ID, doc.Card.Revision, map[string]any{"total_kopiyky": 200}), 200)

	got := e.readProtocol(t, p.ID)
	changed := got.Items[0].Documents[0].Changed
	if len(changed) != 1 || changed[0].Amount != "total" || changed[0].Previous == nil || *changed[0].Previous != 100 {
		t.Errorf("changed = %+v", changed)
	}
	if kinds := strings.Join(got.kinds(), ","); kinds != "amounts_unconfirmed" {
		t.Errorf("before pdf = %s", kinds)
	}
}

func TestWordingProposalID(t *testing.T) {
	e := newPageEnv(t)
	p := e.addPageItem(t, e.newProtocol(t))
	if got := e.call(t, "bhead", "PUT", settingsPath(e.b), validSettings(1)); got.status != 200 {
		t.Fatalf("B's settings: %d %s", got.status, got.body)
	}
	b := wantPage(t, e.call(t, "bhead", "POST", protocolsPath(e.b), map[string]any{"meeting_date": pageDay(1, 12)}), 201)
	mine := e.proposal(t, e.a, p.Items[0].ID)

	for name, id := range map[string]string{
		"of another item":        e.proposal(t, e.a, p.Items[1].ID),
		"of another association": e.proposal(t, e.b, b.Items[0].ID),
		"unknown":                uuid.NewString(),
	} {
		wantProblem(t, name, e.wording(t, p, 0, map[string]any{"proposal_id": id}), 422, "", "/proposal_id")
	}
	wantProblem(t, "with a broken text", e.wording(t, p, 0, map[string]any{
		"proposal_id": uuid.NewString(), "fragments": []any{value(uuid.NewString(), "total")},
	}), 422, "", "/fragments/0", "/proposal_id")

	wantPage(t, e.wording(t, p, 0, map[string]any{"proposal_id": mine}), 200)
	var n int
	e.seed(t, uuid.MustParse(e.a), func(ctx context.Context, tx db.DBTX) {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM agenda_item_versions WHERE proposal_id = $1`, mine).Scan(&n); err != nil {
			t.Fatal(err)
		}
	})
	if n != 1 {
		t.Errorf("wordings of the proposal = %d", n)
	}
}

// An item made from a proposal of several questions points at another item's proposal: both deletes still work.
func TestDeleteWithProposals(t *testing.T) {
	e := newPageEnv(t)
	seeded := func() (pageProtocol, string) {
		p := e.addPageItem(t, e.newProtocol(t))
		id := e.proposal(t, e.a, p.Items[0].ID)
		e.sql(t, `UPDATE agenda_item_versions SET proposal_id = $1 WHERE agenda_item_id = ANY($2)`, id, []string{p.Items[0].ID, p.Items[1].ID})
		return p, id
	}
	p, _ := seeded()
	got := wantPage(t, e.call(t, "head", "DELETE", fmt.Sprintf("%s?protocol_revision=%d", e.itemPath(p, 0), p.Revision), nil), 200)
	if len(got.Items) != 1 || e.rows(t, "decision_proposals") != 0 {
		t.Errorf("items %d, proposals %d", len(got.Items), e.rows(t, "decision_proposals"))
	}
	p, _ = seeded()
	if r := e.call(t, "head", "DELETE", fmt.Sprintf("%s?protocol_revision=%d", e.protocolPath(p.ID), p.Revision), nil); r.status != http.StatusNoContent {
		t.Fatalf("delete draft: %d %s", r.status, r.body)
	}
	if n := e.rows(t, "decision_proposals"); n != 0 {
		t.Errorf("proposals left: %d", n)
	}
}

// AC-96 over HTTP.
func TestCounterpartyCode(t *testing.T) {
	e := newLibEnv(t)
	logs := captureLog(t)
	doc := e.libAdd(t, "a.pdf", "")
	for _, code := range []string{"9876543210", "9876543"} {
		got := e.libSave(t, doc.ID, 0, map[string]any{"counterparty_code": code})
		wantProblem(t, code, got, 422, "", "/counterparty_code")
		if strings.Contains(string(got.body), code) {
			t.Errorf("the answer repeats %s: %s", code, got.body)
		}
	}
	if strings.Contains(logs.String(), "9876543") {
		t.Errorf("the log repeats the refused number: %s", logs.String())
	}

	code := func(d libDoc) string {
		if d.Card.Code == nil || d.Card.Counterparty == nil {
			return ""
		}
		return *d.Card.Code
	}
	saved := libOK(t, e.libSave(t, doc.ID, 0, map[string]any{"counterparty": libSupplier, "counterparty_code": "12345678", "total_kopiyky": 100}), 200)
	confirmed := libOK(t, e.libConfirm(t, doc.ID, 1, "total"), 200)
	next := e.libAdd(t, "b.pdf", doc.ID)
	if code(saved) != "12345678" || code(confirmed) != "12345678" || code(e.libGet(t, next.ID)) != "12345678" {
		t.Errorf("code saved %q, confirmed %q, new version %q", code(saved), code(confirmed), code(e.libGet(t, next.ID)))
	}
}

// AC-96: a reading offers it, and each part of a split file keeps its own.
func TestReadingCounterpartyCode(t *testing.T) {
	e := newLibEnv(t)
	one := readOK(t, e.read(t, e.scan(t, "")))
	if one.Reading.Code == nil || *one.Reading.Code != "12345678" {
		t.Errorf("reading = %+v", one.Reading)
	}
	d := e.twoPages(t)
	parts := readParts(t, e.call(t, "head", "GET", libBase(e.a)+"/"+d.id, nil)).Reading.Parts
	split := splitOK(t, e.split(t, d))
	for i, want := range []string{"87654321", "12345678"} {
		if parts[i].Code == nil || *parts[i].Code != want || split[i].Reading == nil || split[i].Reading.Code == nil || *split[i].Reading.Code != want {
			t.Errorf("part %d: %+v, document %+v", i, parts[i], split[i].Reading)
		}
	}
}
