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
