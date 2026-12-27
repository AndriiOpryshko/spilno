-- Staged as docs/features/board-protocol/migrations/20261229100000_allow_deleting_numbered_drafts.up.sql / .down.sql.
-- Promoted with `mise run migrate:new allow_deleting_numbered_drafts`; never hand-type the number.
-- Owner: governance. Origin: AC-44, ADR-0024; board-protocol ADR-0007.
-- A number is taken when a protocol is created, so a draft with a number may be deleted. One that ever had a PDF or a
-- poll round is kept by the foreign keys of print_copies and poll_rounds.

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION reject_protocol_delete() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.state = 'draft' THEN
        RETURN OLD;
    END IF;
    RAISE EXCEPTION 'DELETE on protocols is not allowed for a protocol in state % with number % (ADR-0007)', OLD.state, OLD.number
        USING ERRCODE = 'restrict_violation';
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION reject_protocol_delete() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.state = 'draft' AND OLD.number IS NULL THEN
        RETURN OLD;
    END IF;
    RAISE EXCEPTION 'DELETE on protocols is not allowed for a protocol in state % with number % (ADR-0007)', OLD.state, OLD.number
        USING ERRCODE = 'restrict_violation';
END;
$$;
-- +goose StatementEnd
