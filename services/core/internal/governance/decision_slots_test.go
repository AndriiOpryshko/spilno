package governance_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// Handler tests of confirmDecisionSlot and of the order of a slot's values (board-protocol T23a: SL-1, SL-4,
// SL-6; AC-21, AC-22, AC-28b), on the draft env.

type slotsResp struct {
	Revision    int `json:"revision"`
	AgendaItems []struct {
		Slots []slotResp `json:"slots"`
	} `json:"agenda_items"`
}

type slotResp struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Values []struct {
		ID string `json:"id"`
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
