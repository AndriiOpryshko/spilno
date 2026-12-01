package governance_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Handler tests of the головуючий of a meeting (board-protocol T22, review finding 2; AC-28, AC-29):
// createMeeting stores chair_board_member_id, getMeeting and listMeetings return it, and an id that is
// no board member of the association is refused naming /chair_board_member_id.

type chairMeeting struct {
	ID    string  `json:"id"`
	Chair *string `json:"chair_board_member_id"`
}

func meetingsPath(assoc string) string { return "/governance/associations/" + assoc + "/meetings" }

func meetingBody(chair *string) map[string]any {
	// Noon UTC today: the same calendar day in Kyiv, so the meeting date is rosterDay(0).
	b := map[string]any{"title": "Засідання правління", "held_at": today().Add(12 * time.Hour).Format(time.RFC3339)}
	if chair != nil {
		b["chair_board_member_id"] = *chair
	}
	return b
}

func (e *rosterEnv) createMeeting(t *testing.T, as, assoc string, chair *string) (int, []byte) {
	t.Helper()
	return e.call(t, as, "POST", meetingsPath(assoc), meetingBody(chair))
}

func decodeChairMeeting(t *testing.T, raw []byte) chairMeeting {
	t.Helper()
	var m chairMeeting
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("decode meeting %s: %v", raw, err)
	}
	return m
}

func TestCreateMeetingStoresTheChair(t *testing.T) {
	e := newRosterEnv(t)
	head, ok := e.list(t, "head", e.a, "").byEmail(rosterHeadEmail)
	if !ok {
		t.Fatal("no голова on A's roster")
	}
	status, raw := e.createMeeting(t, "head", e.a, &head.ID)
	if status != http.StatusCreated {
		t.Fatalf("create: status = %d, want 201; body %s", status, raw)
	}
	created := decodeChairMeeting(t, raw)
	if created.Chair == nil || *created.Chair != head.ID {
		t.Errorf("created chair = %v, want %s", created.Chair, head.ID)
	}

	status, raw = e.call(t, "head", "GET", meetingsPath(e.a)+"/"+created.ID, nil)
	if status != http.StatusOK {
		t.Fatalf("get: status = %d; body %s", status, raw)
	}
	if got := decodeChairMeeting(t, raw); got.Chair == nil || *got.Chair != head.ID {
		t.Errorf("getMeeting chair = %v, want %s", got.Chair, head.ID)
	}

	status, raw = e.call(t, "head", "GET", meetingsPath(e.a), nil)
	if status != http.StatusOK {
		t.Fatalf("list: status = %d; body %s", status, raw)
	}
	var page struct{ Items []chairMeeting }
	if err := json.Unmarshal(raw, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) == 0 || page.Items[0].ID != created.ID || page.Items[0].Chair == nil || *page.Items[0].Chair != head.ID {
		t.Errorf("listMeetings = %+v, want the meeting with chair %s first", page.Items, head.ID)
	}
}

func TestCreateMeetingWithoutAChairReturnsNull(t *testing.T) {
	e := newRosterEnv(t)
	status, raw := e.createMeeting(t, "head", e.a, nil)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body %s", status, raw)
	}
	if got := decodeChairMeeting(t, raw); got.Chair != nil {
		t.Errorf("chair = %s, want null", *got.Chair)
	}
}

func TestCreateMeetingRefusesAChairOffTheBoard(t *testing.T) {
	e := newRosterEnv(t)
	other, ok := e.list(t, "operator", e.b, "").byEmail(rosterBOnlyEmail)
	if !ok {
		t.Fatal("no B-only member on B's roster")
	}
	prev, ok := e.list(t, "head", e.a, "").byEmail(rosterPrevEmail)
	if !ok {
		t.Fatal("no previous голова on A's roster")
	}
	for name, id := range map[string]string{
		"unknown id": uuid.NewString(), "another association's member": other.ID,
		"a member whose term ended before the meeting": prev.ID,
	} {
		status, raw := e.createMeeting(t, "head", e.a, &id)
		if status != http.StatusUnprocessableEntity {
			t.Fatalf("%s: status = %d, want 422; body %s", name, status, raw)
		}
		if got := pointers(rosterProblemOf(t, raw)); len(got) != 1 || got[0] != "/chair_board_member_id" {
			t.Errorf("%s: pointers = %v, want [/chair_board_member_id]", name, got)
		}
	}
}
