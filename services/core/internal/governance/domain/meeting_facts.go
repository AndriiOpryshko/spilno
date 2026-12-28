package domain

import (
	"math"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// MeetingFacts are the facts written on the signed paper (AC-14), as a person entered them.
type MeetingFacts struct {
	PresentMemberIDs          []uuid.UUID
	ItemVotes                 []SignedItemVotes
	HasHandwrittenCorrections bool
	CorrectionsNote           string
}

// Validate names every missing or impossible fact at once for the board and the agenda items on the paper.
// Quorum, majority, the number of votes against the members present and who signed are not checked (AC-14).
func (f MeetingFacts) Validate(board, items []uuid.UUID) error {
	var fields []FieldIssue
	invalid := func(pointer, detail string) {
		fields = append(fields, FieldIssue{Pointer: "/meeting_facts/" + pointer, Detail: detail})
	}
	seen := map[uuid.UUID]bool{}
	for _, id := range f.PresentMemberIDs {
		if seen[id] || !slices.Contains(board, id) {
			invalid("present_member_ids", "must name members of the printed board, each once")
			break
		}
		seen[id] = true
	}
	if len(f.PresentMemberIDs) == 0 {
		invalid("present_member_ids", "is required")
	}
	votes := map[uuid.UUID]int{}
	for _, v := range f.ItemVotes {
		votes[v.AgendaItemID]++
		if !slices.Contains(items, v.AgendaItemID) {
			invalid("item_votes/"+v.AgendaItemID.String(), "is not an item of this protocol")
			continue
		}
		for _, n := range []int{v.VotesFor, v.VotesAgainst, v.VotesAbstained} {
			if n < 0 || n > math.MaxInt16 {
				invalid("item_votes/"+v.AgendaItemID.String(), "needs the three vote counts, 0 to 32767 each")
				break
			}
		}
	}
	for _, id := range items {
		switch {
		case votes[id] == 0:
			invalid("item_votes/"+id.String(), "vote count is required")
		case votes[id] > 1:
			invalid("item_votes/"+id.String(), "is given more than once")
		}
	}
	factsWrong := len(fields) > 0
	note := strings.TrimSpace(f.CorrectionsNote)
	if f.HasHandwrittenCorrections && (note == "" || strings.ContainsRune(note, 0)) {
		invalid("corrections_note", "is required")
	}
	switch {
	case factsWrong:
		return &CodedFieldsError{Code: CodeFactsMissing, Fields: fields}
	case len(fields) > 0:
		return &CodedFieldsError{Code: CodeNoteRequired, Fields: fields}
	}
	return nil
}

// Signed are valid facts as a snapshot keeps them: the votes in the order of the items, a note only with corrections.
func (f MeetingFacts) Signed(items []uuid.UUID, scan SignedFile, by uuid.UUID, at time.Time) SignedFacts {
	votes := slices.Clone(f.ItemVotes)
	slices.SortFunc(votes, func(a, b SignedItemVotes) int {
		return slices.Index(items, a.AgendaItemID) - slices.Index(items, b.AgendaItemID)
	})
	out := SignedFacts{
		SignedScan: scan, PresentMemberIDs: f.PresentMemberIDs, ItemVotes: votes,
		HasHandwrittenCorrections: f.HasHandwrittenCorrections, EnteredByMemberID: by, EnteredAt: at,
	}
	if note := strings.TrimSpace(f.CorrectionsNote); f.HasHandwrittenCorrections && note != "" {
		out.CorrectionsNote = &note
	}
	return out
}

// SignWithFacts signs a protocol готовий до підпису whose paper has these facts. The revision guard and the state are
// checked first; incomplete facts change nothing. The facts live in the signed snapshot alone (ADR-0026).
func (p *Protocol) SignWithFacts(expectedRevision int, f MeetingFacts, board, items []uuid.UUID, actorID string, at time.Time,
) (Effects, error) {
	if err := p.guard(expectedRevision); err != nil {
		return Effects{}, err
	}
	if p.state == ProtocolReadyForSigning {
		if err := f.Validate(board, items); err != nil {
			return Effects{}, err
		}
	}
	return p.Sign(expectedRevision, actorID, at)
}
