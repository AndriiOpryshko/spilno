package domain

import (
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// Tests for T19a (docs/features/board-protocol/tasks/T19a-meeting-facts.md), one per AC.

const (
	codeFactsMissing = "governance.meeting_facts_missing"
	codeNoteRequired = "governance.correction_note_required"
)

const (
	presentPointer = "/meeting_facts/present_member_ids"
	notePointer    = "/meeting_facts/corrections_note"
)

var (
	factBoard = []uuid.UUID{{1}, {2}, {3}}
	factItems = []uuid.UUID{{0xa}, {0xb}, {0xc}}
)

func votesPointer(i int) string { return "/meeting_facts/item_votes/" + factItems[i].String() }

func completeFacts(items int) MeetingFacts {
	f := MeetingFacts{PresentMemberIDs: factBoard[:2]}
	for i := range items {
		f.ItemVotes = append(f.ItemVotes, SignedItemVotes{AgendaItemID: factItems[i], VotesFor: 4, VotesAgainst: 1})
	}
	return f
}

// codedPointers asserts err is a *CodedFieldsError with code and returns its pointers in order.
func codedPointers(t *testing.T, err error, code string) []string {
	t.Helper()
	var ce *CodedFieldsError
	if !errors.As(err, &ce) {
		t.Fatalf("error = %v (%T), want *CodedFieldsError", err, err)
	}
	if ce.Code != code {
		t.Errorf("code = %q, want %q", ce.Code, code)
	}
	return ce.Pointers()
}

// AC-1: every fact of a three-item protocol, no corrections -> nil; more votes than members present are kept as written.
func TestMeetingFacts_AC1_CompleteFactsAreValid(t *testing.T) {
	if err := completeFacts(3).Validate(factBoard, factItems); err != nil {
		t.Fatalf("Validate = %v, want nil", err)
	}
}

// AC-2: nobody present and votes for items 0 and 2 missing -> every missing fact at once, in order.
func TestMeetingFacts_AC2_NamesEveryMissingFactAtOnce(t *testing.T) {
	f := completeFacts(3)
	f.PresentMemberIDs = nil
	f.ItemVotes = f.ItemVotes[1:2]

	got := codedPointers(t, f.Validate(factBoard, factItems), codeFactsMissing)
	want := []string{presentPointer, votesPointer(0), votesPointer(2)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("pointers = %v, want %v", got, want)
	}
}

// A member off the printed board or twice, an unknown or repeated item and a negative count are refused.
func TestMeetingFacts_ImpossibleFactsAreRefused(t *testing.T) {
	unknown := uuid.UUID{0xff}
	for name, c := range map[string]struct {
		change func(*MeetingFacts)
		want   string
	}{
		"off the board": {func(f *MeetingFacts) { f.PresentMemberIDs = []uuid.UUID{unknown} }, presentPointer},
		"twice present": {func(f *MeetingFacts) { f.PresentMemberIDs = []uuid.UUID{factBoard[0], factBoard[0]} }, presentPointer},
		"unknown item": {func(f *MeetingFacts) {
			f.ItemVotes = append(f.ItemVotes, SignedItemVotes{AgendaItemID: unknown})
		}, "/meeting_facts/item_votes/" + unknown.String()},
		"item twice": {func(f *MeetingFacts) { f.ItemVotes = append(f.ItemVotes, f.ItemVotes[1]) }, votesPointer(1)},
		"negative":   {func(f *MeetingFacts) { f.ItemVotes[2].VotesAbstained = -1 }, votesPointer(2)},
	} {
		f := completeFacts(3)
		c.change(&f)
		got := codedPointers(t, f.Validate(factBoard, factItems), codeFactsMissing)
		if want := []string{c.want}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: pointers = %v, want %v", name, got, want)
		}
	}
}

// AC-3: corrections reported with an empty or blank note -> correction_note_required; with a note -> nil.
func TestMeetingFacts_AC3_CorrectionsNeedANote(t *testing.T) {
	for _, note := range []string{"", "   \t"} {
		f := completeFacts(2)
		f.HasHandwrittenCorrections = true
		f.CorrectionsNote = note
		got := codedPointers(t, f.Validate(factBoard, factItems[:2]), codeNoteRequired)
		if want := []string{notePointer}; !reflect.DeepEqual(got, want) {
			t.Errorf("note %q: pointers = %v, want %v", note, got, want)
		}
	}
	f := completeFacts(2)
	f.HasHandwrittenCorrections = true
	f.CorrectionsNote = "п. 2: сума виправлена від руки"
	if err := f.Validate(factBoard, factItems[:2]); err != nil {
		t.Errorf("with a note: Validate = %v, want nil", err)
	}
}

// AC-4: nobody present and corrections without a note -> meeting_facts_missing naming both.
func TestMeetingFacts_AC4_MissingFactsWinOverMissingNote(t *testing.T) {
	f := completeFacts(1)
	f.PresentMemberIDs = nil
	f.HasHandwrittenCorrections = true

	got := codedPointers(t, f.Validate(factBoard, factItems[:1]), codeFactsMissing)
	if want := []string{presentPointer, notePointer}; !reflect.DeepEqual(got, want) {
		t.Errorf("pointers = %v, want %v", got, want)
	}
}

func printedWithTwoItems(t *testing.T) *Protocol {
	t.Helper()
	p := draftWith(t, NewAgendaItem("case-1", "Ремонт покрівлі"), NewAgendaItem("case-2", "Заміна ліфта"))
	toSigning(t, p)
	return p
}

// AC-5: incomplete facts -> the Validate error, still ready for signing, nothing changed.
func TestProtocol_AC5_SignWithIncompleteFactsChangesNothing(t *testing.T) {
	p := printedWithTwoItems(t)
	rev, transitions := p.Revision(), p.Transitions()

	_, err := p.SignWithFacts(rev, completeFacts(1), factBoard, factItems[:2], actor, t1)

	got := codedPointers(t, err, codeFactsMissing)
	if want := []string{votesPointer(1)}; !reflect.DeepEqual(got, want) {
		t.Errorf("pointers = %v, want %v", got, want)
	}
	if p.State() != stSigning || p.Revision() != rev || !reflect.DeepEqual(p.Transitions(), transitions) {
		t.Errorf("after refusal: state %q rev %d transitions %d, want %q %d %d",
			p.State(), p.Revision(), len(p.Transitions()), stSigning, rev, len(transitions))
	}
}

// AC-6: complete facts -> signed; the guard comes first.
func TestProtocol_AC6_SignWithFactsLocks(t *testing.T) {
	p := printedWithTwoItems(t)
	if _, err := p.SignWithFacts(p.Revision(), completeFacts(2), factBoard, factItems[:2], "member-2", t1); err != nil {
		t.Fatalf("SignWithFacts = %v", err)
	}
	if p.State() != stSigned {
		t.Errorf("state = %q, want %q", p.State(), stSigned)
	}

	stale := printedWithTwoItems(t)
	if _, err := stale.SignWithFacts(stale.Revision()-1, completeFacts(2), factBoard, factItems[:2], actor, t1); domainCode(t, err) != codeConflict {
		t.Errorf("stale revision: code = %q, want %q", domainCode(t, err), codeConflict)
	}
	draft := draftWith(t, NewAgendaItem("case-1", "Ремонт покрівлі"))
	if _, err := draft.SignWithFacts(draft.Revision(), MeetingFacts{}, nil, nil, actor, t1); domainCode(t, err) != codeNotReady {
		t.Errorf("draft: code = %q, want %q", domainCode(t, err), codeNotReady)
	}
}

// The snapshot keeps the votes in the order of the items and a note only with corrections.
func TestMeetingFacts_Signed(t *testing.T) {
	f := completeFacts(2)
	f.ItemVotes[0], f.ItemVotes[1] = f.ItemVotes[1], f.ItemVotes[0]
	f.CorrectionsNote = "зайве"
	got := f.Signed(factItems[:2], SignedFile{}, factBoard[0], t1)
	if got.ItemVotes[0].AgendaItemID != factItems[0] || got.CorrectionsNote != nil {
		t.Errorf("Signed = %+v", got)
	}
}
