package domain

import (
	"errors"
	"net/http"
	"strings"
)

// ErrorDef describes one governance problem code and the HTTP status the
// contract answers it with.
type ErrorDef struct {
	Code   string
	Status int
}

// Problem codes raised by the roster and settings rules; each is listed in ErrorRegistry.
const (
	CodeRosterEntryInvalid = "governance.roster_entry_invalid"
	CodeSettingsInvalid    = "governance.settings_invalid"
	CodeSettingsMissing    = "governance.settings_missing"
	// CodeRegisterStartLocked refuses a new start number while a protocol holds a number (ADR-0024).
	CodeRegisterStartLocked = "governance.register_start_locked"
)

// Problem codes raised by the protocol lifecycle; each is listed in ErrorRegistry.
const (
	CodeDraftIncomplete    = "governance.draft_incomplete"
	CodeRevisionConflict   = "governance.draft_revision_conflict"
	CodeProtocolLocked     = "governance.protocol_locked"
	CodeTransitionDenied   = "governance.transition_not_allowed"
	CodeNotReadyForSigning = "governance.not_ready_for_signing"
	CodeReasonRequired     = "governance.reason_required"
	CodePollNotOpen        = "governance.poll_not_open"
	CodeVoteOnBehalf       = "governance.vote_on_behalf"
	CodeFactsMissing       = "governance.meeting_facts_missing"
	CodeNoteRequired       = "governance.correction_note_required"
)

// Problem codes of uploads, the registry search and printing; each is listed in ErrorRegistry.
const (
	// CodeFileInvalid is answered for an upload over MaxDocumentSize or not PDF, JPEG or PNG by content.
	CodeFileInvalid = "governance.file_invalid"
	// CodeSearchInvalid is answered for a registry search the filters of which are invalid.
	CodeSearchInvalid = "governance.search_invalid"
	// CodeSlotUnconfirmed blocks printing while a слот рішення is unconfirmed or needs review (AC-21, AC-28b, AC-09).
	CodeSlotUnconfirmed = "governance.slot_unconfirmed"
)

// CodeSlotValueInvalid refuses a value that does not fit the kind of its слот рішення.
const CodeSlotValueInvalid = "governance.slot_value_invalid"

// CodeStorageUnavailable is answered when the association's file storage
// cannot be reached; the request changes nothing (sad §6 Flow 8).
const CodeStorageUnavailable = "governance.storage_unavailable"

// CodeDriveNotConnected is answered when the association has no connected
// Google Drive storage; it is listed in ErrorRegistry.
const CodeDriveNotConnected = "governance.drive_not_connected"

// CodeCaseInUse refuses to delete a справа a protocol was started from (AC-43).
const CodeCaseInUse = "governance.case_in_use"

// Problem codes of the document library (ADR-0019); each is listed in ErrorRegistry.
const (
	// CodeDocumentSuperseded refuses to change or replace a version a newer one already replaced (AC-47).
	CodeDocumentSuperseded = "governance.document_superseded"
	// CodeDocumentCardConflict refuses a card change made from a stale revision (AC-51).
	CodeDocumentCardConflict = "governance.document_card_conflict"
	// CodeDocumentInUse refuses to delete a document something rests on.
	CodeDocumentInUse = "governance.document_in_use"
	// CodeReadingInProgress refuses a second reading of a version while one runs (AC-75).
	CodeReadingInProgress = "governance.reading_in_progress"
	// CodeReadingLimitReached refuses a reading over the daily limit of the association (AC-75).
	CodeReadingLimitReached = "governance.reading_limit_reached"
	// CodeReadingUnavailable: reading is off, or the provider is over a limit or down (AC-74).
	CodeReadingUnavailable = "governance.reading_unavailable"
	// CodeReadingTimeout: the model did not answer in time (AC-74).
	CodeReadingTimeout = "governance.reading_timeout"
	// CodeReadingRefused: the provider does not accept the key, the account or the request itself, so trying again does not
	// help (AC-74).
	CodeReadingRefused = "governance.reading_refused"
	// CodeDocumentUnreadable: the model found nothing it could read in the file (AC-74).
	CodeDocumentUnreadable = "governance.document_unreadable"
	// CodeDocumentNotSplittable refuses to split a photo or a document with earlier versions (AC-80).
	CodeDocumentNotSplittable = "governance.document_not_splittable"
)

// Problem codes of a proposal of an item's texts (ADR-0023); each is listed in ErrorRegistry.
const (
	// CodeProposalInProgress refuses a second proposal of an item while one runs (AC-93).
	CodeProposalInProgress = "governance.proposal_in_progress"
	// CodeProposalOutdated refuses a proposal that is no longer offered (AC-93).
	CodeProposalOutdated = "governance.proposal_outdated"
	// CodeProposalInputInvalid refuses a request with nothing to propose from, or too many or too large files.
	CodeProposalInputInvalid = "governance.proposal_input_invalid"
)

// Problem codes of decision templates (ADR-0023); each is listed in ErrorRegistry.
const (
	// CodeTemplateConflict refuses a change or deletion made from a stale revision (AC-90).
	CodeTemplateConflict = "governance.template_conflict"
	// CodeTemplateLimitReached refuses a template over MaxDecisionTemplates (AC-90).
	CodeTemplateLimitReached = "governance.template_limit_reached"
)

// CodeProtocolNotDeletable refuses to delete a protocol that is not a чернетка, or ever had a PDF or a poll round (AC-44).
const CodeProtocolNotDeletable = "governance.protocol_not_deletable"

// CodeProtocolNumberTaken refuses a number another protocol holds (AC-101).
const CodeProtocolNumberTaken = "governance.protocol_number_taken"

// CodeRenumberingChanged refuses a renumbering that is no longer the computed one (AC-118).
const CodeRenumberingChanged = "governance.renumbering_changed"

// CodeDocumentInText refuses to unlink a document while the item's text holds a value of it (AC-63).
const CodeDocumentInText = "governance.document_in_text"

// CodeStorageMoving refuses to add or delete a stored file while the files are moved to another account.
const CodeStorageMoving = "governance.storage_moving"

// ErrAgendaItemVoted refuses to delete an agenda item a poll vote is on; the votes are kept.
var ErrAgendaItemVoted = errors.New("agenda item has poll votes")

// DomainError is a rule violation identified only by its problem code.
type DomainError struct {
	Code string
}

func (e *DomainError) Error() string { return e.Code }

// FieldIssue names one broken field by JSON pointer.
type FieldIssue struct {
	Pointer string
	Detail  string
}

// CodedFieldsError carries a problem code and every broken field at once.
type CodedFieldsError struct {
	Code   string
	Fields []FieldIssue
}

func (e *CodedFieldsError) Error() string {
	return e.Code + ": " + strings.Join(e.Pointers(), ", ")
}

// Pointers returns the pointers of the broken fields in order.
func (e *CodedFieldsError) Pointers() []string {
	out := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		out[i] = f.Pointer
	}
	return out
}

// Problem codes of the layouts and the examples of samples (ADR-0025); each is listed in ErrorRegistry.
const (
	// CodeExampleInvalid refuses an example that cannot be read (AC-126).
	CodeExampleInvalid = "governance.example_invalid"
	// CodeLayoutConflict refuses a change of a layout made from a stale revision.
	CodeLayoutConflict = "governance.layout_conflict"
	// CodeLayoutInvalid refuses a layout without its required parts (AC-128).
	CodeLayoutInvalid = "governance.layout_invalid"
	// CodeLayoutLimitReached refuses a layout over the limit.
	CodeLayoutLimitReached = "governance.layout_limit_reached"
	// CodeSampleFactsUnconfirmed asks to confirm the facts typed in a sample or a layout (AC-123).
	CodeSampleFactsUnconfirmed = "governance.sample_facts_unconfirmed"
)

// ErrorRegistry lists every governance.* problem code the API contract
// advertises, exactly once.
var ErrorRegistry = []ErrorDef{
	{CodeSettingsMissing, http.StatusConflict},
	{CodeSettingsInvalid, http.StatusUnprocessableEntity},
	{CodeRosterEntryInvalid, http.StatusUnprocessableEntity},
	{CodeSlotValueInvalid, http.StatusUnprocessableEntity},
	{CodeFileInvalid, http.StatusUnprocessableEntity},
	{CodeDraftIncomplete, http.StatusConflict},
	{CodeSlotUnconfirmed, http.StatusConflict},
	{CodeFactsMissing, http.StatusUnprocessableEntity},
	{CodeNoteRequired, http.StatusUnprocessableEntity},
	{CodeReasonRequired, http.StatusUnprocessableEntity},
	{CodeSearchInvalid, http.StatusUnprocessableEntity},
	{CodeVoteOnBehalf, http.StatusForbidden},
	{CodeRevisionConflict, http.StatusConflict},
	{CodeNotReadyForSigning, http.StatusConflict},
	{CodePollNotOpen, http.StatusConflict},
	{CodeProtocolLocked, http.StatusConflict},
	{CodeRegisterStartLocked, http.StatusConflict},
	{CodeTransitionDenied, http.StatusConflict},
	{CodeStorageUnavailable, http.StatusServiceUnavailable},
	{CodeDriveNotConnected, http.StatusConflict},
	{CodeStorageMoving, http.StatusConflict},
	{CodeCaseInUse, http.StatusConflict},
	{CodeDocumentSuperseded, http.StatusConflict},
	{CodeDocumentCardConflict, http.StatusConflict},
	{CodeDocumentInUse, http.StatusConflict},
	{CodeReadingInProgress, http.StatusConflict},
	{CodeReadingLimitReached, http.StatusTooManyRequests},
	{CodeReadingUnavailable, http.StatusServiceUnavailable},
	{CodeReadingTimeout, http.StatusServiceUnavailable},
	{CodeReadingRefused, http.StatusServiceUnavailable},
	{CodeDocumentUnreadable, http.StatusUnprocessableEntity},
	{CodeDocumentNotSplittable, http.StatusConflict},
	{CodeProtocolNotDeletable, http.StatusConflict},
	{CodeDocumentInText, http.StatusConflict},
	{CodeProtocolNumberTaken, http.StatusConflict},
	{CodeRenumberingChanged, http.StatusConflict},
	{CodeProposalInProgress, http.StatusConflict},
	{CodeProposalOutdated, http.StatusConflict},
	{CodeProposalInputInvalid, http.StatusUnprocessableEntity},
	{CodeTemplateConflict, http.StatusConflict},
	{CodeTemplateLimitReached, http.StatusConflict},
	{CodeExampleInvalid, http.StatusUnprocessableEntity},
	{CodeLayoutConflict, http.StatusConflict},
	{CodeLayoutInvalid, http.StatusUnprocessableEntity},
	{CodeLayoutLimitReached, http.StatusConflict},
	{CodeSampleFactsUnconfirmed, http.StatusConflict},
}
