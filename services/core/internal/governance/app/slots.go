package app

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// ErrAgendaItemNotFound is returned when the protocol has no agenda item with the id.
var ErrAgendaItemNotFound = errors.New("agenda item not found")

// The changes of a слот рішення below are made on behalf of the signed-in член правління and raise the
// protocol's revision. They return ErrProtocolNotFound, ErrAgendaItemNotFound or domain.ErrSlotNotFound for
// what the association lacks, *domain.DomainError governance.protocol_locked,
// governance.draft_revision_conflict or governance.transition_not_allowed as AddFromCase does, and
// *domain.CodedFieldsError governance.slot_value_invalid naming every broken field. A refused change writes
// nothing.

// ConfirmSlot confirms the value valueID of the slot (AC-21, AC-22, AC-28b).
func (s *DraftService) ConfirmSlot(ctx context.Context, association, protocolID, slotID, valueID uuid.UUID, revision int) (ProtocolView, error) {
	rec, slot, err := s.slot(ctx, association, protocolID, slotID)
	if err != nil {
		return ProtocolView{}, err
	}
	return s.change(ctx, association, &rec, revision, func(c draftChange) error {
		if !slices.ContainsFunc(slot.Values, func(v ports.SlotValueRecord) bool { return v.ID == valueID }) {
			return &domain.CodedFieldsError{Code: domain.CodeSlotValueInvalid, Fields: []domain.FieldIssue{
				{Pointer: "/slot_value_id", Detail: "is not a value of this slot"},
			}}
		}
		c.confirm(slot, valueID)
		return nil
	})
}

// CorrectSlot stores the person's own value beside the earlier ones of the slot and confirms it (AC-21).
func (s *DraftService) CorrectSlot(ctx context.Context, association, protocolID, slotID uuid.UUID, in domain.SlotValueInput, revision int) (ProtocolView, error) {
	rec, slot, err := s.slot(ctx, association, protocolID, slotID)
	if err != nil {
		return ProtocolView{}, err
	}
	return s.change(ctx, association, &rec, revision, func(c draftChange) error {
		v, err := s.humanValue(ctx, association, rec, domain.SlotKind(slot.Kind), in, c)
		if err != nil {
			return err
		}
		slot.Values = append(slot.Values, v)
		c.confirm(slot, v.ID)
		return nil
	})
}

// AddSlot adds a confirmed слот рішення with a person's value to the agenda item (AC-28).
func (s *DraftService) AddSlot(ctx context.Context, association, protocolID, itemID uuid.UUID, kind domain.SlotKind, in domain.SlotValueInput, revision int) (ProtocolView, error) {
	rec, i, err := s.item(ctx, association, protocolID, itemID)
	if err != nil {
		return ProtocolView{}, err
	}
	return s.change(ctx, association, &rec, revision, func(c draftChange) error {
		v, err := s.humanValue(ctx, association, rec, kind, in, c)
		if err != nil {
			return err
		}
		slot := ports.SlotRecord{ID: newID(), Kind: string(kind), Values: []ports.SlotValueRecord{v}}
		c.confirm(&slot, v.ID)
		rec.Items[i].Slots = append(rec.Items[i].Slots, slot)
		return nil
	})
}

// draftChange is who changes a draft, when, and the revision the change makes.
type draftChange struct {
	by       uuid.UUID
	at       time.Time
	revision int
}

// confirm records the confirmation of the value valueID of slot.
func (c draftChange) confirm(slot *ports.SlotRecord, valueID uuid.UUID) {
	slot.Status = string(domain.SlotStatusConfirmed)
	slot.Confirmations = append(slot.Confirmations, ports.SlotConfirmationRecord{
		ID: newID(), SlotValueID: valueID, ProtocolRevision: c.revision, ConfirmedByMemberID: c.by, At: c.at,
	})
}

// errUnchanged is apply's answer when there is nothing to change: the draft is read and nothing is written.
var errUnchanged = errors.New("nothing to change")

// change runs the protocol guard for a writer who read rec at revision, lets apply check and change rec and saves
// it. writes run after the save, whose guard UPDATE comes first: a writer who lost the race writes nothing.
func (s *DraftService) change(ctx context.Context, association uuid.UUID, rec *ports.ProtocolRecord, revision int,
	apply func(draftChange) error, writes ...func() error,
) (ProtocolView, error) {
	by, err := s.member(ctx, association)
	if err != nil {
		return ProtocolView{}, err
	}
	at := s.now().UTC()
	p, eff, err := edit(*rec, revision, by, at)
	if err != nil {
		return ProtocolView{}, err
	}
	if eff != (domain.Effects{}) {
		return ProtocolView{}, errOutOfDraft()
	}
	switch err := apply(draftChange{by: by, at: at, revision: p.Revision()}); {
	case errors.Is(err, errUnchanged):
		return s.Get(ctx, association, rec.ID)
	case err != nil:
		return ProtocolView{}, err
	}
	rec.Revision = p.Revision()
	if err := s.protocols.Save(ctx, association, *rec, revision); err != nil {
		return ProtocolView{}, err
	}
	for _, write := range writes {
		if err := write(); err != nil {
			return ProtocolView{}, err
		}
	}
	return s.Get(ctx, association, rec.ID)
}

// humanValue checks in against kind, its document against the protocol and its person against the roster,
// and returns the value to store.
func (s *DraftService) humanValue(ctx context.Context, association uuid.UUID, rec ports.ProtocolRecord, kind domain.SlotKind,
	in domain.SlotValueInput, c draftChange,
) (ports.SlotValueRecord, error) {
	var fields []domain.FieldIssue
	if err := domain.CheckSlotValue(kind, in); err != nil {
		invalid, ok := errors.AsType[*domain.CodedFieldsError](err)
		if !ok {
			return ports.SlotValueRecord{}, err
		}
		fields = invalid.Fields
	}
	// foreign adds the issue of an id the draft may not cite, unless the field is broken already.
	foreign := func(pointer, detail string) {
		if !slices.ContainsFunc(fields, func(f domain.FieldIssue) bool { return f.Pointer == pointer }) {
			fields = append(fields, domain.FieldIssue{Pointer: pointer, Detail: detail})
		}
	}

	v := ports.SlotValueRecord{
		ID: newID(), Origin: string(domain.SlotOriginHuman), AmountKopiyky: in.AmountKopiyky, Currency: in.Currency,
		Text: in.Text, Date: in.Date, DateEnd: in.DateEnd, AuthorMemberID: &c.by, At: c.at,
	}
	if in.SourceDocumentID != nil {
		id, ok, err := s.protocolDocument(ctx, association, rec, *in.SourceDocumentID)
		if err != nil {
			return ports.SlotValueRecord{}, err
		}
		if !ok {
			foreign("/value/source_document_id", "is not a document of this protocol")
		}
		v.SourceDocumentID = &id
	}
	if in.PersonMemberID != nil {
		id, err := uuid.Parse(*in.PersonMemberID)
		found := false
		if err == nil {
			e, ok, err := s.roster.Entry(ctx, association, id)
			if err != nil {
				return ports.SlotValueRecord{}, err
			}
			found = ok && e.Entry.Position != domain.PositionAuditor
		}
		if !found {
			foreign("/value/person_member_id", "is not on the roster of this association")
		}
		v.PersonMemberID = &id
	}
	if len(fields) > 0 {
		return ports.SlotValueRecord{}, &domain.CodedFieldsError{Code: domain.CodeSlotValueInvalid, Fields: fields}
	}
	return v, nil
}

// protocolDocument reports whether raw names a document of a справа on the protocol.
func (s *DraftService) protocolDocument(ctx context.Context, association uuid.UUID, rec ports.ProtocolRecord, raw string) (uuid.UUID, bool, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, false, nil
	}
	for _, it := range rec.Items {
		if it.CaseID == nil {
			continue
		}
		ok, err := s.cases.HasDocument(ctx, association, *it.CaseID, id)
		if err != nil {
			return id, false, err
		}
		if ok {
			// Held until the value is committed, so the document cannot be deleted in between.
			ok, err = s.documents.Lock(ctx, association, id)
			return id, ok, err
		}
	}
	return id, false, nil
}

// record is the stored protocol; ErrProtocolNotFound when the association has none with the id.
func (s *DraftService) record(ctx context.Context, association, id uuid.UUID) (ports.ProtocolRecord, error) {
	rec, ok, err := s.protocols.Get(ctx, association, id)
	if err != nil {
		return ports.ProtocolRecord{}, err
	}
	if !ok {
		return ports.ProtocolRecord{}, ErrProtocolNotFound
	}
	return rec, nil
}

// item is the stored protocol and the index of its agenda item with the id.
func (s *DraftService) item(ctx context.Context, association, protocolID, itemID uuid.UUID) (ports.ProtocolRecord, int, error) {
	rec, err := s.record(ctx, association, protocolID)
	if err != nil {
		return ports.ProtocolRecord{}, 0, err
	}
	i := slices.IndexFunc(rec.Items, func(it ports.AgendaItemRecord) bool { return it.ID == itemID })
	if i < 0 {
		return ports.ProtocolRecord{}, 0, ErrAgendaItemNotFound
	}
	return rec, i, nil
}

// slot is the stored protocol and its slot with the id, in place.
func (s *DraftService) slot(ctx context.Context, association, protocolID, slotID uuid.UUID) (ports.ProtocolRecord, *ports.SlotRecord, error) {
	rec, err := s.record(ctx, association, protocolID)
	if err != nil {
		return ports.ProtocolRecord{}, nil, err
	}
	slot := findSlot(rec, slotID)
	if slot == nil {
		return ports.ProtocolRecord{}, nil, domain.ErrSlotNotFound
	}
	return rec, slot, nil
}

// findSlot returns the slot of rec with the id, in place, or nil.
func findSlot(rec ports.ProtocolRecord, id uuid.UUID) *ports.SlotRecord {
	for _, it := range rec.Items {
		for i := range it.Slots {
			if it.Slots[i].ID == id {
				return &it.Slots[i]
			}
		}
	}
	return nil
}
