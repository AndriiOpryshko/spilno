-- governance: a number is taken when a protocol is created (ADR-0024), so a draft with a number may be deleted (AC-44).
-- One that ever had a PDF or a poll round is kept by the foreign keys of print_copies and poll_rounds.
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
