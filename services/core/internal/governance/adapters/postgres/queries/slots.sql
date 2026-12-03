-- слоти рішення, their append-only values and confirmations (AC-21, AC-22, AC-28b, AC-09).

-- name: InsertDecisionSlot :exec
INSERT INTO decision_slots (id, association_id, agenda_item_id, kind, status)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(agenda_item_id), sqlc.arg(kind), sqlc.arg(status))
ON CONFLICT (id) DO NOTHING;

-- name: SetDecisionSlotStatus :exec
UPDATE decision_slots SET status = sqlc.arg(status)
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id);

-- name: ListDecisionSlots :many
-- Served by uq_agenda_items_protocol_position and idx_decision_slots_agenda_item_id.
SELECT s.id, s.agenda_item_id, s.kind, s.status
FROM decision_slots s
JOIN agenda_items i ON i.id = s.agenda_item_id AND i.association_id = s.association_id
WHERE s.association_id = sqlc.arg(association_id) AND i.protocol_id = sqlc.arg(protocol_id)
ORDER BY s.agenda_item_id, s.created_at, s.id;

-- name: InsertSlotValue :exec
INSERT INTO slot_values (id, association_id, slot_id, origin, amount_kopiyky, currency, text_value, date_value,
                         date_end_value, person_member_id, source_document_id, source_fragment, assistant_turn_id,
                         author_member_id, created_at)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(slot_id), sqlc.arg(origin), sqlc.narg(amount_kopiyky),
        sqlc.narg(currency), sqlc.narg(text_value), sqlc.narg(date_value), sqlc.narg(date_end_value),
        sqlc.narg(person_member_id), sqlc.narg(source_document_id), sqlc.narg(source_fragment),
        sqlc.narg(assistant_turn_id), sqlc.narg(author_member_id), COALESCE(sqlc.narg(created_at)::timestamptz, now()))
ON CONFLICT (id) DO NOTHING;

-- name: ListSlotValues :many
-- Served by idx_decision_slots_agenda_item_id and idx_slot_values_slot_created.
SELECT v.id, v.slot_id, v.origin, v.amount_kopiyky, v.currency, v.text_value, v.date_value, v.date_end_value,
       v.person_member_id, v.source_document_id, v.source_fragment, v.assistant_turn_id, v.author_member_id,
       v.created_at
FROM slot_values v
JOIN decision_slots s ON s.id = v.slot_id AND s.association_id = v.association_id
JOIN agenda_items i ON i.id = s.agenda_item_id AND i.association_id = s.association_id
WHERE v.association_id = sqlc.arg(association_id) AND i.protocol_id = sqlc.arg(protocol_id)
ORDER BY v.slot_id, v.created_at, v.id;

-- name: InsertSlotConfirmation :exec
INSERT INTO slot_confirmations (id, association_id, slot_id, slot_value_id, protocol_revision,
                                confirmed_by_member_id, created_at)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(slot_id), sqlc.arg(slot_value_id),
        sqlc.arg(protocol_revision), sqlc.arg(confirmed_by_member_id),
        COALESCE(sqlc.narg(created_at)::timestamptz, now()))
ON CONFLICT (id) DO NOTHING;

-- name: ListSlotConfirmations :many
-- Served by idx_decision_slots_agenda_item_id and idx_slot_confirmations_slot_created.
SELECT c.id, c.slot_id, c.slot_value_id, c.protocol_revision, c.confirmed_by_member_id, c.created_at
FROM slot_confirmations c
JOIN decision_slots s ON s.id = c.slot_id AND s.association_id = c.association_id
JOIN agenda_items i ON i.id = s.agenda_item_id AND i.association_id = s.association_id
WHERE c.association_id = sqlc.arg(association_id) AND i.protocol_id = sqlc.arg(protocol_id)
ORDER BY c.slot_id, c.created_at, c.id;
