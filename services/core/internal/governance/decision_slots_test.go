package governance_test

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// Handler tests of confirmDecisionSlot, correctDecisionSlot, addDecisionSlot and of the order of a slot's values
// (board-protocol T23a: SL-1 to SL-6; AC-21, AC-22, AC-28b), on the draft env.

type slotsResp struct {
	Revision    int `json:"revision"`
	AgendaItems []struct {
		Slots []slotResp `json:"slots"`
	} `json:"agenda_items"`
}

type slotResp struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
	Values []struct {
		ID       string  `json:"id"`
		Origin   string  `json:"origin"`
		Amount   *int64  `json:"amount_kopiyky"`
		Currency *string `json:"currency"`
		Text     *string `json:"text_value"`
		Date     *string `json:"date_value"`
		DateEnd  *string `json:"date_end_value"`
		Person   *string `json:"person_member_id"`
		Document *string `json:"source_document_id"`
		Author   *string `json:"author_member_id"`
	} `json:"values"`
	Confirmation *struct {
		SlotValueID string `json:"slot_value_id"`
		Revision    int    `json:"protocol_revision"`
		By          string `json:"confirmed_by_member_id"`
		At          string `json:"created_at"`
	} `json:"confirmation"`
}

func (s slotResp) valueIDs() []string {
	var out []string
	for _, v := range s.Values {
		out = append(out, v.ID)
	}
	return out
}

// slotEnv is a draft of A's meeting with one unconfirmed amount slot holding an older and a newer value.
type slotEnv struct {
	*draftEnv
	protocol, item, slot string
	older, newer         string // value ids
}

func newSlotEnv(t *testing.T) *slotEnv {
	t.Helper()
	e := &slotEnv{draftEnv: newDraftEnv(t, true)}
	status, raw := e.addItem(t, e.meeting, e.roof)
	if status != http.StatusCreated {
		t.Fatalf("open draft: %d %s", status, raw)
	}
	p := decodeProtocol(t, raw)
	e.protocol, e.item = p.ID, p.AgendaItems[0].ID
	e.slot = e.seedSlot(t, e.item)
	e.older = e.seedValue(t, e.slot, 100, time.Now().Add(-2*time.Hour))
	e.newer = e.seedValue(t, e.slot, 200, time.Now().Add(-time.Hour))
	return e
}

func (e *slotEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	err := db.InAssociation(context.Background(), e.pool, uuid.MustParse(e.a), "seed@example.test", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, sql, args...)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func (e *slotEnv) seedSlot(t *testing.T, item string) string {
	t.Helper()
	id := uuid.Must(uuid.NewV7()).String()
	e.exec(t, `INSERT INTO decision_slots (id, association_id, agenda_item_id, kind, status)
		VALUES ($1, $2, $3, 'amount', 'unconfirmed')`, id, e.a, item)
	return id
}

func (e *slotEnv) seedValue(t *testing.T, slot string, kopiyky int64, at time.Time) string {
	t.Helper()
	id := uuid.Must(uuid.NewV7()).String()
	e.exec(t, `INSERT INTO slot_values (id, association_id, slot_id, origin, amount_kopiyky, currency, author_member_id,
		created_at) VALUES ($1, $2, $3, 'human', $4, 'UAH', $5, $6)`, id, e.a, slot, kopiyky, e.headID, at)
	return id
}

func confirmationPath(assoc, protocol, slot string) string {
	return protocolsPath(assoc) + "/" + protocol + "/slots/" + slot + "/confirmation"
}

func (e *slotEnv) confirm(t *testing.T, revision int, value string) (int, []byte) {
	t.Helper()
	return e.call(t, "head", "POST", confirmationPath(e.a, e.protocol, e.slot),
		map[string]any{"protocol_revision": revision, "slot_value_id": value})
}

func (e *slotEnv) read(t *testing.T) slotsResp {
	t.Helper()
	status, raw := e.call(t, "head", "GET", protocolsPath(e.a)+"/"+e.protocol, nil)
	if status != http.StatusOK {
		t.Fatalf("getProtocol: %d %s", status, raw)
	}
	return decodeSlots(t, raw)
}

func decodeSlots(t *testing.T, raw []byte) slotsResp {
	t.Helper()
	var p slotsResp
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatalf("decode protocol %s: %v", raw, err)
	}
	return p
}

// assertUntouched fails when a refused request wrote something.
func (e *slotEnv) assertUntouched(t *testing.T) {
	t.Helper()
	p := e.read(t)
	if s := p.AgendaItems[0].Slots[0]; p.Revision != 1 || s.Status != "unconfirmed" || s.Confirmation != nil {
		t.Errorf("after the refusal: revision %d, slot %+v; want revision 1 and an unconfirmed slot", p.Revision, s)
	}
}

// SL-4: values are newest first in every answer that carries a protocol.
func TestProtocolAnswersListSlotValuesNewestFirst(t *testing.T) {
	e := newSlotEnv(t)
	want := []string{e.newer, e.older}
	if got := e.read(t).AgendaItems[0].Slots[0].valueIDs(); !slices.Equal(got, want) {
		t.Errorf("getProtocol values = %v, want %v", got, want)
	}
	status, raw := e.addItem(t, e.meeting, e.lift)
	if status != http.StatusCreated {
		t.Fatalf("add: %d %s", status, raw)
	}
	if got := decodeSlots(t, raw).AgendaItems[0].Slots[0].valueIDs(); !slices.Equal(got, want) {
		t.Errorf("addAgendaItemFromCase values = %v, want %v", got, want)
	}
}

// SL-1, AC-22, AC-28b: any value the slot holds can be confirmed; the confirmation keeps the person, the time
// and the new revision.
func TestConfirmDecisionSlot(t *testing.T) {
	e := newSlotEnv(t)
	for i, value := range []string{e.older, e.newer} {
		revision := i + 2
		status, raw := e.confirm(t, revision-1, value)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200; body %s", status, raw)
		}
		for name, p := range map[string]slotsResp{"answer": decodeSlots(t, raw), "getProtocol": e.read(t)} {
			s := p.AgendaItems[0].Slots[0]
			if p.Revision != revision || s.Status != "confirmed" || s.Confirmation == nil {
				t.Fatalf("%s: revision %d, slot %+v; want revision %d and a confirmed slot", name, p.Revision, s, revision)
			}
			if c := s.Confirmation; c.SlotValueID != value || c.Revision != revision || c.By != e.headID || c.At == "" {
				t.Errorf("%s: confirmation = %+v, want value %s at revision %d by %s", name, c, value, revision, e.headID)
			}
			if got := s.valueIDs(); !slices.Equal(got, []string{e.newer, e.older}) {
				t.Errorf("%s: values = %v, want both, newest first", name, got)
			}
		}
	}
}

// SL-6: a value the slot does not hold is 422; nothing is written.
func TestConfirmDecisionSlotRefusesAForeignValue(t *testing.T) {
	e := newSlotEnv(t)
	other := e.seedValue(t, e.seedSlot(t, e.item), 300, time.Now())
	for name, value := range map[string]string{"unknown": uuid.NewString(), "another slot's": other} {
		status, raw := e.confirm(t, 1, value)
		if status != http.StatusUnprocessableEntity {
			t.Fatalf("%s: status = %d, want 422; body %s", name, status, raw)
		}
		p := rosterProblemOf(t, raw)
		if p.Code != "governance.slot_value_invalid" || !slices.Equal(pointers(p), []string{"/slot_value_id"}) {
			t.Errorf("%s: problem = %s %v, want governance.slot_value_invalid [/slot_value_id]", name, p.Code, pointers(p))
		}
	}
	if p := e.read(t); p.Revision != 1 {
		t.Errorf("revision = %d, want 1", p.Revision)
	}
}

// SL-6: a stale revision and a protocol out of чернетка are refused with their codes; nothing is written.
func TestConfirmDecisionSlotRefusals(t *testing.T) {
	for name, c := range map[string]struct {
		state    string
		revision int
		code     string
	}{
		"stale revision":    {"draft", 2, "governance.draft_revision_conflict"},
		"signed":            {"signed", 1, "governance.protocol_locked"},
		"ready_for_vote":    {"ready_for_vote", 1, "governance.transition_not_allowed"},
		"ready_for_signing": {"ready_for_signing", 1, "governance.transition_not_allowed"},
		"withdrawn":         {"withdrawn", 1, "governance.transition_not_allowed"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newSlotEnv(t)
			e.exec(t, `UPDATE protocols SET state = $3 WHERE association_id = $1 AND id = $2`, e.a, e.protocol, c.state)
			status, raw := e.confirm(t, c.revision, e.older)
			if status != http.StatusConflict {
				t.Fatalf("status = %d, want 409; body %s", status, raw)
			}
			if p := rosterProblemOf(t, raw); p.Code != c.code {
				t.Errorf("code = %s, want %s", p.Code, c.code)
			}
			e.assertUntouched(t)
		})
	}
}

// SL-6: an unknown protocol or slot, or one of another association, is 404.
func TestConfirmDecisionSlotHidesWhatTheAssociationLacks(t *testing.T) {
	e := newSlotEnv(t)
	status, raw := e.addItem(t, e.newMeeting(t, e.a, nil), e.lift)
	if status != http.StatusCreated {
		t.Fatalf("second draft: %d %s", status, raw)
	}
	second := decodeProtocol(t, raw).ID
	body := map[string]any{"protocol_revision": 1, "slot_value_id": e.older}
	for name, c := range map[string][2]string{
		"unknown protocol":        {"head", confirmationPath(e.a, uuid.NewString(), e.slot)},
		"unknown slot":            {"head", confirmationPath(e.a, e.protocol, uuid.NewString())},
		"another protocol's slot": {"head", confirmationPath(e.a, second, e.slot)},
		"another association":     {"operator", confirmationPath(e.b, e.protocol, e.slot)},
	} {
		if status, raw := e.call(t, c[0], "POST", c[1], body); status != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404; body %s", name, status, raw)
		}
	}
	e.assertUntouched(t)
}

func (e *slotEnv) correct(t *testing.T, revision int, value map[string]any) (int, []byte) {
	t.Helper()
	return e.call(t, "head", "POST", protocolsPath(e.a)+"/"+e.protocol+"/slots/"+e.slot+"/values",
		map[string]any{"protocol_revision": revision, "value": value})
}

func slotsPath(assoc, protocol, item string) string {
	return protocolsPath(assoc) + "/" + protocol + "/agenda-items/" + item + "/slots"
}

func (e *slotEnv) add(t *testing.T, revision int, kind string, value map[string]any) (int, []byte) {
	t.Helper()
	return e.call(t, "head", "POST", slotsPath(e.a, e.protocol, e.item),
		map[string]any{"protocol_revision": revision, "kind": kind, "value": value})
}

func amount(kopiyky int64) map[string]any {
	return map[string]any{"amount_kopiyky": kopiyky, "currency": "UAH"}
}

func deref(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// SL-2: a person's own value is stored beside the earlier ones and confirmed at once.
func TestCorrectDecisionSlot(t *testing.T) {
	e := newSlotEnv(t)
	doc := e.addDocument(t, e.roof)
	value := amount(300)
	value["source_document_id"] = doc
	status, raw := e.correct(t, 1, value)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body %s", status, raw)
	}
	for name, p := range map[string]slotsResp{"answer": decodeSlots(t, raw), "getProtocol": e.read(t)} {
		s := p.AgendaItems[0].Slots[0]
		if p.Revision != 2 || s.Status != "confirmed" || len(s.Values) != 3 || s.Confirmation == nil {
			t.Fatalf("%s: revision %d, slot %+v; want revision 2 and a confirmed slot with 3 values", name, p.Revision, s)
		}
		v := s.Values[0]
		if v.Origin != "human" || deref(v.Author) != e.headID || v.Amount == nil || *v.Amount != 300 ||
			deref(v.Currency) != "UAH" || deref(v.Document) != doc {
			t.Errorf("%s: new value = %+v, want 300 UAH from %s by %s", name, v, doc, e.headID)
		}
		if got := s.valueIDs()[1:]; !slices.Equal(got, []string{e.newer, e.older}) {
			t.Errorf("%s: earlier values = %v, want both kept", name, got)
		}
		if c := s.Confirmation; c.SlotValueID != v.ID || c.Revision != 2 || c.By != e.headID {
			t.Errorf("%s: confirmation = %+v, want the new value at revision 2 by %s", name, c, e.headID)
		}
	}
}

// SL-3, SL-5: a new slot of an agenda item holds the fields of its kind and is confirmed at once.
func TestAddDecisionSlot(t *testing.T) {
	e := newSlotEnv(t)
	doc := e.addDocument(t, e.roof)
	for i, c := range []struct {
		kind  string
		value map[string]any
	}{
		{"amount", amount(500)},
		{"counterparty", map[string]any{"text_value": "ТОВ Покрівля", "source_document_id": doc}},
		{"funding_source", map[string]any{"text_value": "Ремонтний фонд"}},
		{"document_ref", map[string]any{"text_value": "Договір № 1"}},
		{"votes", map[string]any{"text_value": "за — 3"}},
		{"non_participation", map[string]any{"text_value": "Конфлікт інтересів"}},
		{"date", map[string]any{"date_value": "2026-03-01"}},
		{"term", map[string]any{"date_value": "2026-03-01", "date_end_value": "2026-03-01"}},
		{"person", map[string]any{"person_member_id": e.headID}},
	} {
		status, raw := e.add(t, i+1, c.kind, c.value)
		if status != http.StatusCreated {
			t.Fatalf("%s: status = %d, want 201; body %s", c.kind, status, raw)
		}
		p := decodeSlots(t, raw)
		slots := p.AgendaItems[0].Slots
		s := slots[len(slots)-1]
		if p.Revision != i+2 || len(slots) != i+2 || s.Kind != c.kind || s.Status != "confirmed" || len(s.Values) != 1 {
			t.Fatalf("%s: revision %d, %d slots, last %+v", c.kind, p.Revision, len(slots), s)
		}
		v := s.Values[0]
		if v.Origin != "human" || deref(v.Author) != e.headID {
			t.Errorf("%s: value = %+v, want a human value by %s", c.kind, v, e.headID)
		}
		got := map[string]any{}
		for field, set := range map[string]*string{"currency": v.Currency, "text_value": v.Text, "date_value": v.Date,
			"date_end_value": v.DateEnd, "person_member_id": v.Person, "source_document_id": v.Document} {
			if set != nil {
				got[field] = *set
			}
		}
		if v.Amount != nil {
			got["amount_kopiyky"] = *v.Amount
		}
		if !maps.Equal(got, c.value) {
			t.Errorf("%s: stored fields = %v, want %v", c.kind, got, c.value)
		}
		if conf := s.Confirmation; conf == nil || conf.SlotValueID != v.ID || conf.Revision != i+2 || conf.By != e.headID {
			t.Errorf("%s: confirmation = %+v, want its value at revision %d", c.kind, conf, i+2)
		}
	}
}

// SL-5: a 422 names every broken field at once, the ids that are not the protocol's or the association's
// among them; correction checks against the slot's own kind. Nothing is written.
func TestSlotValueRefusals(t *testing.T) {
	e := newSlotEnv(t)
	// a document of a справа that is not on the protocol, and a member of another association
	offProtocol := e.addDocument(t, e.lift)
	bRoster := e.list(t, "operator", e.b, "")
	if len(bRoster.Items) == 0 {
		t.Fatal("B has no roster entry")
	}
	bMember := bRoster.Items[0].ID

	check := func(name string, status int, raw []byte, want ...string) {
		t.Helper()
		if status != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d, want 422; body %s", name, status, raw)
			return
		}
		p := rosterProblemOf(t, raw)
		if p.Code != "governance.slot_value_invalid" || !slices.Equal(pointers(p), want) {
			t.Errorf("%s: problem = %s %v, want governance.slot_value_invalid %v", name, p.Code, pointers(p), want)
		}
	}
	for name, doc := range map[string]string{"unknown document": uuid.NewString(), "another справа's document": offProtocol} {
		value := amount(1)
		value["source_document_id"] = doc
		status, raw := e.add(t, 1, "amount", value)
		check("add, "+name, status, raw, "/value/source_document_id")
		status, raw = e.correct(t, 1, value)
		check("correct, "+name, status, raw, "/value/source_document_id")
	}
	for name, member := range map[string]string{"unknown person": uuid.NewString(), "B's person": bMember} {
		status, raw := e.add(t, 1, "person", map[string]any{"person_member_id": member})
		check("add, "+name, status, raw, "/value/person_member_id")
	}
	status, raw := e.add(t, 1, "term", map[string]any{"text_value": "рік", "source_document_id": offProtocol})
	check("add, several fields", status, raw,
		"/value/date_end_value", "/value/date_value", "/value/source_document_id", "/value/text_value")
	// the slot is an amount; a person field is named once though the id is also unknown
	status, raw = e.correct(t, 1, map[string]any{"person_member_id": uuid.NewString()})
	check("correct, wrong kind", status, raw, "/value/amount_kopiyky", "/value/currency", "/value/person_member_id")

	e.assertUntouched(t)
	if s := e.read(t).AgendaItems[0].Slots; len(s) != 1 || len(s[0].Values) != 2 {
		t.Errorf("slots after the refusals = %+v, want the one slot with 2 values", s)
	}
}

// SL-6: add and correct take the refusals of confirm; nothing is written.
func TestAddAndCorrectDecisionSlotRefusals(t *testing.T) {
	for name, c := range map[string]struct {
		state    string
		revision int
		code     string
	}{
		"stale revision": {"draft", 2, "governance.draft_revision_conflict"},
		"signed":         {"signed", 1, "governance.protocol_locked"},
		"ready_for_vote": {"ready_for_vote", 1, "governance.transition_not_allowed"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newSlotEnv(t)
			e.exec(t, `UPDATE protocols SET state = $3 WHERE association_id = $1 AND id = $2`, e.a, e.protocol, c.state)
			for op, call := range map[string]func() (int, []byte){
				"add":     func() (int, []byte) { return e.add(t, c.revision, "amount", amount(1)) },
				"correct": func() (int, []byte) { return e.correct(t, c.revision, amount(1)) },
			} {
				status, raw := call()
				if status != http.StatusConflict {
					t.Fatalf("%s: status = %d, want 409; body %s", op, status, raw)
				}
				if p := rosterProblemOf(t, raw); p.Code != c.code {
					t.Errorf("%s: code = %s, want %s", op, p.Code, c.code)
				}
			}
			e.assertUntouched(t)
		})
	}
}

// SL-6: an unknown protocol, item or slot, or one of another association, is 404.
func TestAddAndCorrectDecisionSlotHideWhatTheAssociationLacks(t *testing.T) {
	e := newSlotEnv(t)
	status, raw := e.addItem(t, e.newMeeting(t, e.a, nil), e.lift)
	if status != http.StatusCreated {
		t.Fatalf("second draft: %d %s", status, raw)
	}
	second := decodeProtocol(t, raw)
	values := func(assoc, protocol, slot string) string {
		return protocolsPath(assoc) + "/" + protocol + "/slots/" + slot + "/values"
	}
	add := map[string]any{"protocol_revision": 1, "kind": "amount", "value": amount(1)}
	correct := map[string]any{"protocol_revision": 1, "value": amount(1)}
	for name, c := range map[string]struct {
		as, path string
		body     map[string]any
	}{
		"add, unknown protocol":        {"head", slotsPath(e.a, uuid.NewString(), e.item), add},
		"add, unknown item":            {"head", slotsPath(e.a, e.protocol, uuid.NewString()), add},
		"add, another protocol's item": {"head", slotsPath(e.a, e.protocol, second.AgendaItems[0].ID), add},
		"add, another association":     {"operator", slotsPath(e.b, e.protocol, e.item), add},
		"correct, unknown protocol":    {"head", values(e.a, uuid.NewString(), e.slot), correct},
		"correct, unknown slot":        {"head", values(e.a, e.protocol, uuid.NewString()), correct},
		"correct, another protocol's":  {"head", values(e.a, second.ID, e.slot), correct},
		"correct, another association": {"operator", values(e.b, e.protocol, e.slot), correct},
	} {
		if status, raw := e.call(t, c.as, "POST", c.path, c.body); status != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404; body %s", name, status, raw)
		}
	}
	e.assertUntouched(t)
}
