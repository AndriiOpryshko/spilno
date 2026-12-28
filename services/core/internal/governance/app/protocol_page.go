package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
)

// The use cases of the protocol page (board-protocol US-15, ADR-0020). The changes are made on behalf of the
// signed-in член правління, raise the protocol's revision and refuse with the errors of the слот рішення changes.

// ErrItemDocumentNotFound is returned when the agenda item has no document link with the id.
var ErrItemDocumentNotFound = errors.New("agenda item document not found")

// The meeting of a protocol started from the page; its time of day is never asked nor shown.
const (
	pageMeetingTitle = "Засідання правління"
	pageMeetingHour  = 12
)

// CreateProtocol stores a meeting on date (midnight UTC of the calendar date) and its draft with one empty item
// (AC-55). It returns *domain.CodedFieldsError governance.settings_missing while the settings are incomplete and
// *domain.ValidationError for a головуючий off the board on the date.
func (s *DraftService) CreateProtocol(ctx context.Context, association uuid.UUID, date time.Time, chair *[16]byte) (ProtocolView, error) {
	if _, err := s.settings.Current(ctx, association); err != nil {
		return ProtocolView{}, err
	}
	y, m, d := date.Date()
	fields := domain.MeetingFields{
		Title: pageMeetingTitle, Kind: domain.MeetingKindRegular, QuorumRequired: true, ChairBoardMemberID: chair,
		HeldAt: time.Date(y, m, d, pageMeetingHour, 0, 0, 0, kyivday.Zone()),
	}
	if err := checkChair(ctx, s.roster, association, chair, fields.HeldAt); err != nil {
		return ProtocolView{}, err
	}
	by, err := s.member(ctx, association)
	if err != nil {
		return ProtocolView{}, err
	}
	meeting, err := s.meetings.Create(ctx, association, fields)
	if err != nil {
		return ProtocolView{}, err
	}
	rec, err := newDraft(meeting.ID, nil, nil, by, s.now().UTC())
	if err != nil {
		return ProtocolView{}, err
	}
	if err := s.protocols.Create(ctx, association, rec); err != nil {
		return ProtocolView{}, err
	}
	return s.Get(ctx, association, rec.ID)
}

// UpdateMeeting moves the draft's meeting to date and sets its головуючий, nil for none (AC-56).
func (s *DraftService) UpdateMeeting(ctx context.Context, association, protocolID uuid.UUID, date time.Time, chair *[16]byte, revision int) (ProtocolView, error) {
	rec, err := s.record(ctx, association, protocolID)
	if err != nil {
		return ProtocolView{}, err
	}
	// The meeting is locked before the protocol is written, as AddFromCase does.
	if err := s.protocols.LockMeeting(ctx, association, rec.MeetingID); err != nil {
		return ProtocolView{}, err
	}
	meeting, err := s.meetings.Get(ctx, association, rec.MeetingID)
	if err != nil {
		return ProtocolView{}, err
	}
	meeting = moveMeeting(meeting, date)
	meeting.ChairBoardMemberID = chair
	return s.change(ctx, association, &rec, revision,
		func(draftChange) error { return checkChair(ctx, s.roster, association, chair, meeting.HeldAt) },
		func() error { return s.meetings.Update(ctx, association, meeting) })
}

// moveMeeting puts the start of m on date and the end as many calendar days later as before, both at the same
// Europe/Kyiv wall-clock time.
func moveMeeting(m domain.Meeting, date time.Time) domain.Meeting {
	was := kyivday.Today(m.HeldAt)
	if date.Equal(was) {
		return m
	}
	y, month, d := date.Date()
	on := func(t time.Time, days int) time.Time {
		t = t.In(kyivday.Zone())
		return time.Date(y, month, d+days, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), kyivday.Zone())
	}
	held := on(m.HeldAt, 0)
	if m.EndsAt != nil {
		end := on(*m.EndsAt, int(kyivday.Today(*m.EndsAt).Sub(was).Hours()/24))
		if !end.After(held) { // the clocks skipped the hour between them
			end = held.Add(m.EndsAt.Sub(m.HeldAt))
		}
		m.EndsAt = &end
	}
	m.HeldAt = held
	return m
}

// AddAgendaItem adds an empty item after the last one (AC-57), or one per sample in the given order, with the
// sample's name and empty texts, all or none (AC-134). An id that is no sample of the association is
// *domain.CodedFieldsError on /template_ids.
func (s *DraftService) AddAgendaItem(ctx context.Context, association, protocolID uuid.UUID, templates []uuid.UUID, revision int,
) (ProtocolView, error) {
	rec, err := s.record(ctx, association, protocolID)
	if err != nil {
		return ProtocolView{}, err
	}
	return s.change(ctx, association, &rec, revision, func(c draftChange) error {
		if len(templates) == 0 {
			item, err := newItem(nil, nil, nextPosition(rec), c.revision, c.by)
			if err != nil {
				return err
			}
			rec.Items = append(rec.Items, item)
			return nil
		}
		if nextPosition(rec)+len(templates)-1 > math.MaxInt16 {
			return errOutOfDraft() // the positions are full
		}
		for _, id := range templates {
			name, ok, err := s.templates.Hold(ctx, association, id)
			if err != nil {
				return err
			}
			if !ok {
				return &domain.CodedFieldsError{Fields: []domain.FieldIssue{
					{Pointer: "/template_ids", Detail: "is not a template of this association"},
				}}
			}
			subject := domain.SampleSubject(name)
			item, err := newItem(nil, &subject, nextPosition(rec), c.revision, c.by)
			if err != nil {
				return err
			}
			item.TemplateID = &id
			rec.Items = append(rec.Items, item)
		}
		return nil
	})
}

// DeleteAgendaItem removes the item with its wordings, links and слоти рішення; the documents stay (AC-57). An
// item a poll vote is on is domain.ErrAgendaItemVoted.
func (s *DraftService) DeleteAgendaItem(ctx context.Context, association, protocolID, itemID uuid.UUID, revision int) (ProtocolView, error) {
	rec, _, err := s.item(ctx, association, protocolID, itemID)
	if err != nil {
		return ProtocolView{}, err
	}
	var by uuid.UUID
	v, err := s.change(ctx, association, &rec, revision,
		func(c draftChange) error { by = c.by; return nil },
		func() error { return s.protocols.DeleteItem(ctx, association, protocolID, itemID) })
	if err == nil {
		slog.InfoContext(ctx, "agenda item deleted", "protocol_id", protocolID, "agenda_item_id", itemID, "member_id", by)
	}
	return v, err
}

// LinkDocuments rests the item on the documents, all or none (AC-58). A document the item has in any version, or
// named twice, is skipped. An id the association does not have is *domain.CodedFieldsError at its index.
func (s *DraftService) LinkDocuments(ctx context.Context, association, protocolID, itemID uuid.UUID, documents []uuid.UUID, revision int) (ProtocolView, error) {
	rec, i, err := s.item(ctx, association, protocolID, itemID)
	if err != nil {
		return ProtocolView{}, err
	}
	return s.change(ctx, association, &rec, revision, func(c draftChange) error {
		// The rows stay locked until the links are committed, so a document cannot be deleted in between. Locking in
		// one order keeps two requests from waiting for each other.
		sorted := slices.Clone(documents)
		slices.SortFunc(sorted, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
		found := map[uuid.UUID]bool{}
		for _, id := range slices.Compact(sorted) {
			ok, err := s.documents.Lock(ctx, association, id)
			if err != nil {
				return err
			}
			found[id] = ok
		}
		var issues []domain.FieldIssue
		for n, id := range documents {
			if !found[id] {
				issues = append(issues, domain.FieldIssue{Pointer: fmt.Sprintf("/document_ids/%d", n), Detail: "is not a document of this association"})
			}
		}
		if len(issues) > 0 {
			return &domain.CodedFieldsError{Fields: issues}
		}

		item := &rec.Items[i]
		linked := map[uuid.UUID]bool{}
		for _, l := range item.Links {
			linked[l.DocumentID] = true
		}
		had := len(item.Links)
		for _, id := range documents {
			versions, err := s.documents.Versions(ctx, association, id)
			if err != nil {
				return err
			}
			if slices.ContainsFunc(versions, func(v ports.DocumentVersion) bool { return linked[v.ID] }) {
				continue
			}
			linked[id] = true
			item.Links = append(item.Links, ports.ItemDocumentRecord{ID: newID(), DocumentID: id, CreatedByMemberID: c.by})
		}
		if len(item.Links) == had {
			return errUnchanged
		}
		return nil
	})
}

// UnlinkDocument removes the link from the item; the document stays in the library. While the current text holds
// a value of it the answer is *domain.DomainError governance.document_in_text (AC-63).
func (s *DraftService) UnlinkDocument(ctx context.Context, association, protocolID, itemID, linkID uuid.UUID, revision int) (ProtocolView, error) {
	rec, i, err := s.item(ctx, association, protocolID, itemID)
	if err != nil {
		return ProtocolView{}, err
	}
	item := rec.Items[i]
	if !slices.ContainsFunc(item.Links, func(l ports.ItemDocumentRecord) bool { return l.ID == linkID }) {
		return ProtocolView{}, ErrItemDocumentNotFound
	}
	return s.change(ctx, association, &rec, revision,
		func(draftChange) error {
			_, texts, err := currentWording(item)
			if err != nil {
				return err
			}
			if domain.UsesDocument(texts.All(), linkID.String()) {
				return &domain.DomainError{Code: domain.CodeDocumentInText}
			}
			return nil
		},
		func() error { return s.protocols.Unlink(ctx, association, itemID, linkID) })
}

// Wording is a wording of an agenda item as the caller sent it.
type Wording struct {
	Subject, Description *string
	Texts                domain.Texts
	ProposalID           *uuid.UUID // the proposal of this item the person started from
}

// SaveWording stores in as the item's new current wording; the earlier ones are kept (AC-29, AC-59). Broken
// fields are all named in *domain.CodedFieldsError.
func (s *DraftService) SaveWording(ctx context.Context, association, protocolID, itemID uuid.UUID, in Wording, revision int) (ProtocolView, error) {
	rec, i, err := s.item(ctx, association, protocolID, itemID)
	if err != nil {
		return ProtocolView{}, err
	}
	return s.change(ctx, association, &rec, revision, func(c draftChange) error {
		item := &rec.Items[i]
		var links, slots []string
		for _, l := range item.Links {
			links = append(links, l.ID.String())
		}
		for _, slot := range item.Slots {
			slots = append(slots, slot.ID.String())
		}
		subject, description, texts, err := domain.CheckWording(in.Subject, in.Description, in.Texts, links, slots)
		var broken *domain.CodedFieldsError
		if err != nil && !errors.As(err, &broken) {
			return err
		}
		if in.ProposalID != nil {
			found, err := s.protocols.HasProposal(ctx, association, itemID, *in.ProposalID)
			if err != nil {
				return err
			}
			if !found {
				if broken == nil {
					broken = &domain.CodedFieldsError{}
				}
				broken.Fields = append(broken.Fields, domain.FieldIssue{Pointer: "/proposal_id", Detail: "is not a proposal of this item"})
			}
		}
		if broken != nil {
			return broken
		}
		version, err := newWording(c, subject, description, texts, in.ProposalID)
		if err != nil {
			return err
		}
		item.Versions = append(item.Versions, version)
		return nil
	})
}

// newWording is a wording the person c.by made in the change c.
func newWording(c draftChange, subject, description *string, texts domain.Texts, proposalID *uuid.UUID) (ports.AgendaItemVersionRecord, error) {
	// A zero At is Postgres now(), the clock that stamps card revisions: ChangedAmounts compares the two.
	version := ports.AgendaItemVersionRecord{
		ID: newID(), ProtocolRevision: c.revision, Subject: subject, Description: description,
		ProposalID: proposalID, AuthorMemberID: &c.by,
	}
	for _, t := range []struct {
		to        *json.RawMessage
		fragments []domain.Fragment
	}{{&version.Report, texts.Report}, {&version.Motion, texts.Motion}, {&version.Fragments, texts.Decision}} {
		var err error
		if *t.to, err = json.Marshal(append([]domain.Fragment{}, t.fragments...)); err != nil { // [] rather than null
			return version, err
		}
	}
	return version, nil
}

// currentWording is the item's latest wording and its parsed texts.
func currentWording(item ports.AgendaItemRecord) (ports.AgendaItemVersionRecord, domain.Texts, error) {
	if len(item.Versions) == 0 {
		return ports.AgendaItemVersionRecord{}, domain.Texts{}, fmt.Errorf("agenda item %s has no wording", item.ID)
	}
	cur := item.Versions[len(item.Versions)-1]
	texts, err := domain.ParseTexts(cur.Report, cur.Motion, cur.Fragments)
	return cur, texts, err
}

// ItemDocument is a document an item rests on, in its newest version, with what the text shows of it (ADR-0020).
type ItemDocument struct {
	ID       uuid.UUID // of the link
	Document ports.LibraryDocument
	Changed  []domain.ChangedAmount
}

// linkedDocument is what the page reads once per linked version.
type linkedDocument struct {
	newest ports.LibraryDocument
	chain  map[[16]byte]bool // ids of the versions
}

// pageOf fills the documents of v's items and, for a draft, «Перед PDF».
func (s *DraftService) pageOf(ctx context.Context, association uuid.UUID, v *ProtocolView) error {
	linked := map[uuid.UUID]linkedDocument{}
	var versionIDs, newestIDs []uuid.UUID
	for _, it := range v.Protocol.Items {
		for _, l := range it.Links {
			if _, ok := linked[l.DocumentID]; ok {
				continue
			}
			versions, err := s.documents.Versions(ctx, association, l.DocumentID)
			if err != nil {
				return err
			}
			d := linkedDocument{chain: map[[16]byte]bool{}}
			for _, version := range versions {
				d.chain[version.ID] = true
				versionIDs = append(versionIDs, version.ID)
			}
			// The document may have been unlinked and deleted since the protocol was read: its link is left out.
			if len(versions) == 0 {
				continue
			}
			// Oldest first: the last one is the newest, of older branches the end uploaded last.
			newest := versions[len(versions)-1].ID
			var ok bool
			if d.newest, ok, err = s.documents.Get(ctx, association, newest); err != nil {
				return err
			} else if !ok {
				continue
			}
			linked[l.DocumentID] = d
			newestIDs = append(newestIDs, newest)
		}
	}
	var (
		revisions []domain.CardRevision
		uses      map[uuid.UUID][]ports.DocumentUse
		err       error
	)
	if len(linked) > 0 {
		if revisions, err = s.documents.Cards(ctx, association, versionIDs); err != nil {
			return err
		}
		if uses, err = s.documents.Uses(ctx, association, newestIDs); err != nil {
			return err
		}
	}

	chair := v.Meeting.ChairBoardMemberID
	in := domain.PDFInput{HasChair: chair != nil && slices.ContainsFunc(v.Roster, func(e ports.RosterEntry) bool { return e.ID == uuid.UUID(*chair) })}
	v.ItemDocuments = map[uuid.UUID][]ItemDocument{}
	for _, it := range v.Protocol.Items {
		cur, texts, err := currentWording(it)
		if err != nil {
			return err
		}
		item := domain.PDFItem{ID: it.ID, Subject: cur.Subject, Texts: texts, Slots: pdfSlots(it.Slots, v.Roster)}
		fragments := texts.All()
		for _, l := range it.Links {
			d, ok := linked[l.DocumentID]
			if !ok {
				continue
			}
			var own []domain.CardRevision
			for _, r := range revisions {
				if d.chain[r.DocumentID] {
					own = append(own, r)
				}
			}
			out := ItemDocument{
				ID: l.ID, Document: d.newest,
				Changed: domain.ChangedAmounts(own, cur.At, d.newest.Card, domain.ShownAmounts(fragments, l.ID.String())),
			}
			out.Document.UsedIn = uses[d.newest.ID]
			v.ItemDocuments[it.ID] = append(v.ItemDocuments[it.ID], out)
			item.Documents = append(item.Documents, domain.PDFDocument{ID: l.ID, Card: d.newest.Card})
		}
		in.Items = append(in.Items, item)
	}
	v.BeforePDF = []domain.PDFIssue{}
	if domain.ProtocolState(v.Protocol.State) == domain.ProtocolDraft {
		v.pdfInput, v.BeforePDF = in, domain.BeforePDF(in)
	}
	return nil
}

// pdfSlots are the слоти рішення of an item as its texts show them: the confirmed value, else the newest.
func pdfSlots(slots []ports.SlotRecord, roster []ports.RosterEntry) map[string]domain.PDFSlot {
	out := make(map[string]domain.PDFSlot, len(slots))
	for _, s := range slots {
		shown := domain.PDFSlot{Confirmed: s.Status == string(domain.SlotStatusConfirmed)}
		if n := len(s.Values); n > 0 {
			value := s.Values[n-1]
			if c := len(s.Confirmations); c > 0 {
				confirmed := s.Confirmations[c-1].SlotValueID
				if i := slices.IndexFunc(s.Values, func(v ports.SlotValueRecord) bool { return v.ID == confirmed }); i >= 0 {
					value = s.Values[i]
				}
			}
			var person *string
			if id := value.PersonMemberID; id != nil {
				name := ""
				if i := slices.IndexFunc(roster, func(e ports.RosterEntry) bool { return e.ID == *id }); i >= 0 {
					name = roster[i].Entry.FullName
				}
				person = &name
			}
			shown.Words = domain.SlotWords(value.AmountKopiyky, value.Currency, value.Date, value.DateEnd, person, value.Text)
		}
		out[s.ID.String()] = shown
	}
	return out
}
