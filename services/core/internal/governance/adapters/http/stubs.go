package http

// Stubs for operations merged into the contract ahead of their implementation;
// each later task replaces its stub with a real handler and deletes it here.

import (
	"context"
	"net/http"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
)

func (h *Handler) GetJob(_ context.Context, _ gen.GetJobRequestObject) (gen.GetJobResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) RetryJob(_ context.Context, _ gen.RetryJobRequestObject) (gen.RetryJobResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) ProposeAgendaItemTexts(_ context.Context, _ gen.ProposeAgendaItemTextsRequestObject) (gen.ProposeAgendaItemTextsResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) RejectItemProposal(_ context.Context, _ gen.RejectItemProposalRequestObject) (gen.RejectItemProposalResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) ApplyItemProposal(_ context.Context, _ gen.ApplyItemProposalRequestObject) (gen.ApplyItemProposalResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) ListDecisionTemplates(_ context.Context, _ gen.ListDecisionTemplatesRequestObject) (gen.ListDecisionTemplatesResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) CreateDecisionTemplate(_ context.Context, _ gen.CreateDecisionTemplateRequestObject) (gen.CreateDecisionTemplateResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) SaveDecisionTemplate(_ context.Context, _ gen.SaveDecisionTemplateRequestObject) (gen.SaveDecisionTemplateResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) DeleteDecisionTemplate(_ context.Context, _ gen.DeleteDecisionTemplateRequestObject) (gen.DeleteDecisionTemplateResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) CopyWithdrawnProtocol(_ context.Context, _ gen.CopyWithdrawnProtocolRequestObject) (gen.CopyWithdrawnProtocolResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) StartPollRound(_ context.Context, _ gen.StartPollRoundRequestObject) (gen.StartPollRoundResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) CastPollVote(_ context.Context, _ gen.CastPollVoteRequestObject) (gen.CastPollVoteResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) MarkProtocolReadyForSigning(_ context.Context, _ gen.MarkProtocolReadyForSigningRequestObject) (gen.MarkProtocolReadyForSigningResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) ReturnProtocolToDraft(_ context.Context, _ gen.ReturnProtocolToDraftRequestObject) (gen.ReturnProtocolToDraftResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) LockProtocolWithSignedCopy(_ context.Context, _ gen.LockProtocolWithSignedCopyRequestObject) (gen.LockProtocolWithSignedCopyResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) WithdrawProtocol(_ context.Context, _ gen.WithdrawProtocolRequestObject) (gen.WithdrawProtocolResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

// driveNotConnectedProblem is the 409 for a document call while the
// association has no storage connection (AC-28).
func driveNotConnectedProblem() gen.Problem {
	return gen.Problem{
		Type:   "about:blank",
		Title:  "Conflict",
		Status: http.StatusConflict,
		Code:   ptr(domain.CodeDriveNotConnected),
		Detail: ptr("Спершу підключіть сховище документів ОСББ: це може зробити будь-який член правління."),
	}
}
