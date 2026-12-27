-- name: GetRequisites :one
SELECT phone, email, iban, bank_name FROM association_requisites WHERE association_id = @association_id;

-- name: SaveRequisites :exec
INSERT INTO association_requisites (association_id, phone, email, iban, bank_name)
VALUES (@association_id, @phone, @email, @iban, @bank_name)
ON CONFLICT (association_id) DO UPDATE
SET phone = excluded.phone, email = excluded.email, iban = excluded.iban, bank_name = excluded.bank_name;
