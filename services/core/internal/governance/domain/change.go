package domain

// The sections and actions of the history of changes; the contract's enums carry the same codes.
const (
	SectionDocument = "document"
	SectionTemplate = "template"
	SectionLayout   = "layout"

	ActionCreated = "created"
	ActionChanged = "changed"
	ActionDeleted = "deleted"
)

// ChangeFields are the fields an entry of the history may name, in the order they are shown: the contract's
// ChangeHistoryField. A key of a recorded change that is missing here is not shown.
var ChangeFields = []string{
	"association_name", "edrpou", "address", "phone", "email", "iban", "bank_name",
	"has_managing_company", "managing_company_name", "managing_company_edrpou", "contract_document",
	"company_manages_fund", "agreement_document", "agreement_signed_on", "service_fee_kopiyky",
	"fund_name", "fund_iban", "fund_bank_name", "contribution_kopiyky",
	"storage_account", "storage_move_to", "files_left_behind",
	"meeting_form", "signers", "register_start_number",
	"full_name", "sign_in_email", "position", "term_start", "term_end",
	"file_name", "split_into", "kind", "number", "document_date", "counterparty", "counterparty_code", "subject",
	"due_text", "description", "net_kopiyky", "net_confirmed", "vat_kopiyky", "vat_confirmed",
	"total_kopiyky", "total_confirmed",
	"template_name", "template_context", "template_report", "template_motion", "template_decision", "share_part", "share_whole", "basis_document",
	"layout_name", "layout_body", "layout_default", "example_file",
}
