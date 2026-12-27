-- name: GetFund :one
-- The fee and its date live in the linked contract only.
SELECT f.has_managing_company, f.company_manages_fund, f.name, f.iban, f.bank_name, f.contribution_kopiyky, f.managing_company_name, f.managing_company_edrpou,
       f.contract_document_id, f.agreement_document_id, f.contract_id, c.amount_cents, c.signed_at
FROM association_funds f
LEFT JOIN contracts c ON c.id = f.contract_id AND c.association_id = f.association_id
WHERE f.association_id = $1;

-- name: AddFund :exec
INSERT INTO association_funds (association_id, has_managing_company, company_manages_fund)
VALUES ($1, false, false) ON CONFLICT DO NOTHING;

-- name: LockFund :one
SELECT contract_id FROM association_funds WHERE association_id = $1 FOR UPDATE;

-- name: SaveFund :exec
UPDATE association_funds
SET has_managing_company = @has_managing_company, company_manages_fund = @company_manages_fund,
    name = @name, iban = @iban, bank_name = @bank_name, contribution_kopiyky = @contribution_kopiyky,
    managing_company_name = @managing_company_name, managing_company_edrpou = @managing_company_edrpou,
    contract_document_id = @contract_document_id, agreement_document_id = @agreement_document_id,
    contract_id = @contract_id
WHERE association_id = @association_id;

-- name: FundLinksDocument :one
SELECT EXISTS (
    SELECT 1 FROM association_funds
    WHERE association_id = sqlc.arg(association_id)
      AND (contract_document_id = ANY(sqlc.arg(ids)::uuid[]) OR agreement_document_id = ANY(sqlc.arg(ids)::uuid[]))
)::bool;
