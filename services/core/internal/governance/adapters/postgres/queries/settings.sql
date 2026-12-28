-- Association settings (AC-42) as append-only revisions and the protocol register (ADR-0017).
-- Every query filters by association_id explicitly (ADR-0015).

-- name: GetCurrentSettings :one
-- The latest revision with the register's next number (the start number while the register has no row).
-- Served by idx_association_settings_association_created and uq_protocol_registers_association_id.
SELECT s.id, s.meeting_form, s.signers, s.register_start_number, s.created_by_member_id, s.created_at,
       COALESCE(r.next_number, s.register_start_number)::integer AS next_number
FROM association_settings s
LEFT JOIN protocol_registers r ON r.association_id = s.association_id
WHERE s.association_id = sqlc.arg(association_id)
ORDER BY s.created_at DESC, s.id DESC
LIMIT 1;

-- name: InsertSettings :exec
-- clock_timestamp(), not now(): the save runs under the register lock, so a revision written after a
-- concurrent save that held the lock is also the later one, whichever transaction began first.
INSERT INTO association_settings (id, association_id, meeting_form, signers, register_start_number, created_by_member_id,
                                  created_at)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(meeting_form), sqlc.arg(signers),
        sqlc.arg(register_start_number), sqlc.arg(created_by_member_id), clock_timestamp());

-- name: EnsureProtocolRegister :exec
-- Creates the register at next_number when the association has none, so that there is a row to lock.
INSERT INTO protocol_registers (id, association_id, next_number)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(next_number))
ON CONFLICT (association_id) DO NOTHING;

-- name: LockProtocolRegister :one
-- Takes the register's row lock for the rest of the transaction (ADR-0017). Served by uq_protocol_registers_association_id.
SELECT next_number FROM protocol_registers WHERE association_id = sqlc.arg(association_id) FOR UPDATE;

-- name: SetProtocolRegister :exec
INSERT INTO protocol_registers (id, association_id, next_number)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(next_number))
ON CONFLICT (association_id) DO UPDATE SET next_number = EXCLUDED.next_number;

-- name: LargestProtocolNumber :one
-- The largest number a protocol or a PDF, a void one included, of the association carries; 0 when none.
SELECT COALESCE(MAX(n.number), 0)::integer AS number FROM (
    SELECT p.number FROM protocols p WHERE p.association_id = sqlc.arg(association_id)
    UNION ALL
    SELECT c.number FROM print_copies c WHERE c.association_id = sqlc.arg(association_id)
) n;

-- name: ProtocolNumberTaken :one
-- Whether another protocol has the number or a PDF of another protocol, a void one included, carries it (AC-101).
SELECT EXISTS (
    SELECT 1 FROM protocols p
    WHERE p.association_id = sqlc.arg(association_id) AND p.number = sqlc.arg(number)::integer AND p.id <> sqlc.arg(protocol_id)
) OR EXISTS (
    SELECT 1 FROM print_copies c
    WHERE c.association_id = sqlc.arg(association_id) AND c.number = sqlc.arg(number)::integer AND c.protocol_id <> sqlc.arg(protocol_id)
);
