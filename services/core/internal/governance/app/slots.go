package app

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// ConfirmSlot confirms the value valueID of the слот рішення on behalf of the signed-in член правління and
// raises the protocol's revision (AC-21, AC-22, AC-28b). It returns ErrProtocolNotFound or
// domain.ErrSlotNotFound for what the association lacks, *domain.DomainError governance.protocol_locked,
// governance.draft_revision_conflict or governance.transition_not_allowed as AddFromCase does, and
// *domain.CodedFieldsError governance.slot_value_invalid when the slot does not hold the value.
func (s *DraftService) ConfirmSlot(ctx context.Context, association, protocolID, slotID, valueID uuid.UUID, revision int) (ProtocolView, error) {
	rec, ok, err := s.protocols.Get(ctx, association, protocolID)
	if err != nil {
		return ProtocolView{}, err
	}
	if !ok {
		return ProtocolView{}, ErrProtocolNotFound
	}
	slot := findSlot(rec, slotID)
	if slot == nil {
		return ProtocolView{}, domain.ErrSlotNotFound
	}
	by, err := s.member(ctx, association)
	if err != nil {
		return ProtocolView{}, err
	}
	at := s.now().UTC()
	p, eff, err := edit(rec, revision, by, at)
	if err != nil {
		return ProtocolView{}, err
	}
	if eff != (domain.Effects{}) {
		return ProtocolView{}, errOutOfDraft()
	}
	if !slices.ContainsFunc(slot.Values, func(v ports.SlotValueRecord) bool { return v.ID == valueID }) {
		return ProtocolView{}, &domain.CodedFieldsError{Code: domain.CodeSlotValueInvalid, Fields: []domain.FieldIssue{
			{Pointer: "/slot_value_id", Detail: "is not a value of this slot"},
		}}
	}
	rec.Revision = p.Revision()
	slot.Status = string(domain.SlotStatusConfirmed)
	slot.Confirmations = append(slot.Confirmations, ports.SlotConfirmationRecord{
		ID: newID(), SlotValueID: valueID, ProtocolRevision: rec.Revision, ConfirmedByMemberID: by, At: at,
	})
	if err := s.protocols.Save(ctx, association, rec, revision); err != nil {
		return ProtocolView{}, err
	}
	return s.Get(ctx, association, rec.ID)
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
