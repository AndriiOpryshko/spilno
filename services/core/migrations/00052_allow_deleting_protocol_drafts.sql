-- Owner: governance. Origin: AC-44; board-protocol ADR-0007 as amended on 2026-12-27.
-- A чернетка without a number may be deleted; no other protocol ever is. The state names in the function are part of
-- the documented trigger exception of ADR-0007.

-- +goose Up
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

CREATE OR REPLACE TRIGGER protocols_no_delete
    BEFORE DELETE ON protocols
    FOR EACH ROW EXECUTE FUNCTION reject_protocol_delete();

-- +goose Down
CREATE OR REPLACE TRIGGER protocols_no_delete
    BEFORE DELETE ON protocols
    FOR EACH ROW EXECUTE FUNCTION reject_protocol_record_change();
DROP FUNCTION IF EXISTS reject_protocol_delete();
