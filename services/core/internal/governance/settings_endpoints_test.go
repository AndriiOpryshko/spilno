package governance_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// Handler tests of getAssociationSettings and saveAssociationSettings (board-protocol T10: AC-42, sad Flow 12,
// ADR-0017), on the roster env: the голова signs in to A, the оператор sits on B's board.

type settingsResp struct {
	ID                  string `json:"id"`
	MeetingForm         string `json:"meeting_form"`
	Signers             string `json:"signers"`
	RegisterStartNumber int    `json:"register_start_number"`
	NextNumber          int    `json:"next_number"`
	CreatedByMemberID   string `json:"created_by_member_id"`
	CreatedAt           string `json:"created_at"`
}

func settingsPath(assoc string) string { return "/governance/associations/" + assoc + "/settings" }

func validSettings(start int) map[string]any {
	return map[string]any{
		"meeting_form":          "Засідання правління в очній формі",
		"signers":               "Головуючий і секретар засідання",
		"register_start_number": start,
	}
}

func (e *rosterEnv) saveSettings(t *testing.T, as, assoc string, body any) (int, []byte) {
	t.Helper()
	return e.call(t, as, "PUT", settingsPath(assoc), body)
}

func decodeSettings(t *testing.T, raw []byte) settingsResp {
	t.Helper()
	var s settingsResp
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("decode settings %s: %v", raw, err)
	}
	return s
}

func pointers(p rosterProblem) []string {
	var out []string
	for _, e := range p.Errors {
		out = append(out, e.Pointer)
	}
	slices.Sort(out)
	return out
}

// issueNumber gives the association a protocol holding number 31, as the end of a vote does (ADR-0024).
func (e *rosterEnv) issueNumber(t *testing.T, assoc string) {
	t.Helper()
	id := uuid.MustParse(assoc)
	err := db.InAssociation(context.Background(), e.pool, id, "seed@example.test", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		meeting := uuid.Must(uuid.NewV7())
		if _, err := tx.Exec(ctx, `INSERT INTO meetings (id, association_id, title, kind, held_at, quorum_required)
			VALUES ($1, $2, 'Засідання', 'REGULAR', now(), true)`, meeting, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO protocols (id, association_id, meeting_id, state, revision, number, created_by_member_id)
			SELECT $1, $2, $3, 'ready_for_signing', 2, 31, id FROM board_members LIMIT 1`, uuid.Must(uuid.NewV7()), id, meeting); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE protocol_registers SET next_number = 32 WHERE association_id = $1`, id)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// AC-42: before anything is saved the settings read as missing, every setting named.
func TestGetAssociationSettingsBeforeSaveIsSettingsMissing(t *testing.T) {
	e := newRosterEnv(t)
	status, raw := e.call(t, "head", "GET", settingsPath(e.a), nil)
	if status != http.StatusConflict {
		t.Fatalf("status = %d, want 409; body %s", status, raw)
	}
	p := rosterProblemOf(t, raw)
	want := []string{"/meeting_form", "/register_start_number", "/signers"}
	if p.Code != "governance.settings_missing" || !slices.Equal(pointers(p), want) {
		t.Errorf("problem = %s %v, want governance.settings_missing %v", p.Code, pointers(p), want)
	}
}

// AC-42, Flow 12: a saved revision becomes current, authored by the signed-in member; the register
// starts at the start number.
func TestSaveAssociationSettingsMakesTheRevisionCurrent(t *testing.T) {
	e := newRosterEnv(t)
	status, raw := e.saveSettings(t, "head", e.a, validSettings(31))
	if status != http.StatusOK {
		t.Fatalf("save: status = %d, want 200; body %s", status, raw)
	}
	saved := decodeSettings(t, raw)
	if saved.RegisterStartNumber != 31 || saved.NextNumber != 31 || saved.Signers != "Головуючий і секретар засідання" {
		t.Errorf("saved = %+v, want start 31, next 31 and the signers", saved)
	}
	head, ok := e.list(t, "head", e.a, "").byEmail(rosterHeadEmail)
	if !ok || saved.CreatedByMemberID != head.ID {
		t.Errorf("created_by_member_id = %s, want the голова's entry %s", saved.CreatedByMemberID, head.ID)
	}

	status, raw = e.call(t, "head", "GET", settingsPath(e.a), nil)
	if status != http.StatusOK {
		t.Fatalf("get: status = %d, want 200; body %s", status, raw)
	}
	if got := decodeSettings(t, raw); got != saved {
		t.Errorf("get = %+v, want the saved %+v", got, saved)
	}

	// While no number is issued the start may still change, and the register follows it.
	status, raw = e.saveSettings(t, "head", e.a, validSettings(40))
	if status != http.StatusOK {
		t.Fatalf("second save: status = %d, want 200; body %s", status, raw)
	}
	if got := decodeSettings(t, raw); got.RegisterStartNumber != 40 || got.NextNumber != 40 || got.ID == saved.ID {
		t.Errorf("second save = %+v, want a new revision with start 40, next 40", got)
	}
}

// AC-42, Flow 12: blank settings are refused at once with governance.settings_invalid naming every one,
// and nothing is saved.
func TestSaveAssociationSettingsNamesEveryBlankSetting(t *testing.T) {
	e := newRosterEnv(t)
	body := validSettings(31)
	body["meeting_form"], body["signers"] = "   ", "\t"
	status, raw := e.saveSettings(t, "head", e.a, body)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422; body %s", status, raw)
	}
	p := rosterProblemOf(t, raw)
	want := []string{"/meeting_form", "/signers"}
	if p.Code != "governance.settings_invalid" || !slices.Equal(pointers(p), want) {
		t.Errorf("problem = %s %v, want governance.settings_invalid %v", p.Code, pointers(p), want)
	}
	if status, _ := e.call(t, "head", "GET", settingsPath(e.a), nil); status != http.StatusConflict {
		t.Errorf("get after the refusal: status = %d, want 409 (nothing saved)", status)
	}
}

// ADR-0017: once the first number is issued the start number is locked; the other settings still change.
func TestSaveAssociationSettingsLocksTheStartAfterTheFirstNumber(t *testing.T) {
	e := newRosterEnv(t)
	if status, raw := e.saveSettings(t, "head", e.a, validSettings(31)); status != http.StatusOK {
		t.Fatalf("save: status = %d; body %s", status, raw)
	}
	e.issueNumber(t, e.a)

	status, raw := e.saveSettings(t, "head", e.a, validSettings(50))
	if status != http.StatusConflict {
		t.Fatalf("changed start: status = %d, want 409; body %s", status, raw)
	}
	if p := rosterProblemOf(t, raw); p.Code != "governance.register_start_locked" {
		t.Errorf("code = %s, want governance.register_start_locked", p.Code)
	}

	body := validSettings(31)
	body["signers"] = "Голова правління"
	status, raw = e.saveSettings(t, "head", e.a, body)
	if status != http.StatusOK {
		t.Fatalf("same start: status = %d, want 200; body %s", status, raw)
	}
	if got := decodeSettings(t, raw); got.Signers != "Голова правління" || got.RegisterStartNumber != 31 || got.NextNumber != 32 {
		t.Errorf("saved = %+v, want the new signers, start 31 and next 32 kept", got)
	}
}

// ADR-0015: one association's settings are never read for another.
func TestAssociationSettingsStayWithinTheirAssociation(t *testing.T) {
	e := newRosterEnv(t)
	if status, raw := e.saveSettings(t, "head", e.a, validSettings(31)); status != http.StatusOK {
		t.Fatalf("save on A: status = %d; body %s", status, raw)
	}
	status, raw := e.call(t, "operator", "GET", settingsPath(e.b), nil)
	if status != http.StatusConflict {
		t.Fatalf("get on B: status = %d, want 409 settings_missing; body %s", status, raw)
	}
	if status, _ := e.call(t, "head", "GET", settingsPath(e.b), nil); status != http.StatusForbidden {
		t.Errorf("A's голова reading B's settings: status = %d, want 403", status)
	}
}
