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

func (h *Handler) CreateAssistantTurn(ctx context.Context, req gen.CreateAssistantTurnRequestObject) (gen.CreateAssistantTurnResponseObject, error) {
	connected, err := h.storage(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	if !connected {
		return gen.CreateAssistantTurn409ApplicationProblemPlusJSONResponse(driveNotConnectedProblem()), nil
	}
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) SaveAgendaItemWording(_ context.Context, _ gen.SaveAgendaItemWordingRequestObject) (gen.SaveAgendaItemWordingResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) ListAssistantTurns(_ context.Context, _ gen.ListAssistantTurnsRequestObject) (gen.ListAssistantTurnsResponseObject, error) {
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

func (h *Handler) ListDocuments(_ context.Context, _ gen.ListDocumentsRequestObject) (gen.ListDocumentsResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) UploadDocument(ctx context.Context, req gen.UploadDocumentRequestObject) (gen.UploadDocumentResponseObject, error) {
	connected, err := h.storage(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	if !connected {
		return gen.UploadDocument409ApplicationProblemPlusJSONResponse(driveNotConnectedProblem()), nil
	}
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) GetDocument(_ context.Context, _ gen.GetDocumentRequestObject) (gen.GetDocumentResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) SaveDocumentCard(_ context.Context, _ gen.SaveDocumentCardRequestObject) (gen.SaveDocumentCardResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

func (h *Handler) ConfirmDocumentAmount(_ context.Context, _ gen.ConfirmDocumentAmountRequestObject) (gen.ConfirmDocumentAmountResponseObject, error) {
	return nil, httpapi.ErrNotImplemented
}

// driveNotConnectedProblem is the 409 for a document or assistant call while the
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
