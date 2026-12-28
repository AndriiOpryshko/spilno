package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
)

// EnableStorageConnections turns the storage connection and move operations on.
func (h *Handler) EnableStorageConnections(s *app.StorageConnections) { h.storage = s }

func (h *Handler) storageStatus(ctx context.Context, association uuid.UUID) (gen.StorageConnection, error) {
	st, err := h.storage.Status(ctx, association)
	if err != nil {
		return gen.StorageConnection{}, err
	}
	out := gen.StorageConnection{LeftFiles: make([]gen.LeftFile, len(st.Left))}
	for i, f := range st.Left {
		out.LeftFiles[i] = gen.LeftFile{
			FileId: f.FileID, DocumentId: f.DocumentID, Name: f.Name, Reason: gen.LeftFileReason(f.Reason),
			GoogleAccountEmail: openapi_types.Email(f.Account),
		}
	}
	c := st.Connection
	if c == nil {
		return out, nil
	}
	by, err := h.storage.ConnectedBy(ctx, *c)
	if err != nil {
		return gen.StorageConnection{}, err
	}
	email := openapi_types.Email(c.AccountEmail)
	out.Connected, out.HasFiles, out.GoogleAccountEmail, out.ConnectedByMemberId, out.ConnectedAt = true, st.HasFiles, &email, by, &c.CreatedAt
	if c.MovedFrom != "" {
		from := openapi_types.Email(c.MovedFrom)
		out.MovedFromAccountEmail = &from
	}
	if m := st.Move; m != nil {
		move := gen.StorageMove{
			State: gen.StorageMoveState(m.State), GoogleAccountEmail: openapi_types.Email(m.Connection.AccountEmail),
			FilesTotal: st.FilesTotal, BytesTotal: st.BytesTotal,
			FilesCopied: st.Progress.CopiedFiles, BytesCopied: st.Progress.CopiedBytes,
			UnreadableFiles: make([]gen.UnreadableFile, len(st.Progress.Unreadable)),
		}
		if m.Problem != "" {
			problem := gen.StorageMoveProblem(m.Problem)
			move.Problem = &problem
		}
		for i, f := range st.Progress.Unreadable {
			move.UnreadableFiles[i] = gen.UnreadableFile{FileId: f.FileID, DocumentId: f.DocumentID, Name: f.Name, Reason: gen.UnreadableFileReason(f.Reason)}
		}
		out.Move = &move
	}
	return out, nil
}

func (h *Handler) GetStorageConnection(ctx context.Context, req gen.GetStorageConnectionRequestObject) (gen.GetStorageConnectionResponseObject, error) {
	if h.storage == nil {
		return nil, httpapi.ErrNotImplemented
	}
	st, err := h.storageStatus(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	return gen.GetStorageConnection200JSONResponse(st), nil
}

func (h *Handler) StartStorageConnection(ctx context.Context, req gen.StartStorageConnectionRequestObject) (gen.StartStorageConnectionResponseObject, error) {
	if h.storage == nil || h.signIn == nil {
		return nil, httpapi.ErrNotImplemented
	}
	p, err := h.signIn.Principal(ctx, tokenOf(ctx))
	if errors.Is(err, app.ErrNoSession) {
		return gen.StartStorageConnection401ApplicationProblemPlusJSONResponse{SessionRequiredApplicationProblemPlusJSONResponse: sessionRequired()}, nil
	}
	if err != nil {
		return nil, err
	}
	link, err := h.storage.Start(p.AccountID, req.AssociationId)
	if err != nil {
		return nil, err
	}
	return gen.StartStorageConnection302Response{Headers: gen.StartStorageConnection302ResponseHeaders{Location: &link}}, nil
}

func (h *Handler) CompleteStorageConnection(ctx context.Context, req gen.CompleteStorageConnectionRequestObject) (gen.CompleteStorageConnectionResponseObject, error) {
	if h.storage == nil || h.signIn == nil {
		return nil, httpapi.ErrNotImplemented
	}
	p, err := h.signIn.Principal(ctx, tokenOf(ctx))
	if errors.Is(err, app.ErrNoSession) {
		return gen.CompleteStorageConnection401ApplicationProblemPlusJSONResponse{SessionRequiredApplicationProblemPlusJSONResponse: sessionRequired()}, nil
	}
	if err != nil {
		return nil, err
	}
	err = h.storage.Complete(ctx, p.AccountID, req.AssociationId, req.Body.Code, req.Body.State)
	var ce *domain.CodedError
	switch {
	case errors.Is(err, app.ErrBadStorageState):
		return storageInvalid("/state", "unknown, expired or already used"), nil
	case errors.Is(err, ports.ErrStorageCodeRefused):
		return storageInvalid("/code", "refused by the provider"), nil
	case errors.As(err, &ce):
		return gen.CompleteStorageConnection409ApplicationProblemPlusJSONResponse(moveProblem(ce.Code)), nil
	case err != nil:
		return nil, err
	}
	st, err := h.storageStatus(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	return gen.CompleteStorageConnection201JSONResponse(st), nil
}

// The refusals of the storage operations, with their status and text.
var storageRefusals = map[string]struct {
	status int
	detail string
}{
	domain.CodeStorageAccountPersonal: {http.StatusConflict, "This Google account is a member's sign-in account; connect an association-owned account."},
	domain.CodeStorageMoveRunning:     {http.StatusConflict, "Триває перенесення файлів — підключити можна лише старий або новий акаунт"},
	domain.CodeStorageMoveChanged:     {http.StatusConflict, "Стан перенесення змінився. Перевірте й натисніть ще раз."},
	domain.CodeStorageMoveNotFound:    {http.StatusNotFound, "Зміну акаунта не розпочато"},
}

func moveProblem(code string) gen.Problem {
	r := storageRefusals[code]
	return gen.Problem{Type: "about:blank", Title: http.StatusText(r.status), Status: r.status, Detail: &r.detail, Code: &code}
}

// refusalCode is the code of a refusal of a move, "" for any other error.
func refusalCode(err error) string {
	if ce, ok := errors.AsType[*domain.CodedError](err); ok {
		return ce.Code
	}
	return ""
}

func (h *Handler) StartStorageMove(ctx context.Context, req gen.StartStorageMoveRequestObject) (gen.StartStorageMoveResponseObject, error) {
	if h.storage == nil || h.signIn == nil {
		return nil, httpapi.ErrNotImplemented
	}
	p, err := h.signIn.Principal(ctx, tokenOf(ctx))
	if errors.Is(err, app.ErrNoSession) {
		return gen.StartStorageMove401ApplicationProblemPlusJSONResponse{SessionRequiredApplicationProblemPlusJSONResponse: sessionRequired()}, nil
	}
	if err != nil {
		return nil, err
	}
	err = h.storage.StartMove(ctx, p.AccountID, req.AssociationId, req.Body.GoogleAccountEmail)
	switch code := refusalCode(err); {
	case code == domain.CodeStorageMoveNotFound:
		return gen.StartStorageMove404ApplicationProblemPlusJSONResponse(moveProblem(code)), nil
	case code != "":
		return gen.StartStorageMove409ApplicationProblemPlusJSONResponse(moveProblem(code)), nil
	case err != nil:
		return nil, err
	}
	st, err := h.storageStatus(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	return gen.StartStorageMove200JSONResponse(st), nil
}

func (h *Handler) CancelStorageMove(ctx context.Context, req gen.CancelStorageMoveRequestObject) (gen.CancelStorageMoveResponseObject, error) {
	if h.storage == nil {
		return nil, httpapi.ErrNotImplemented
	}
	err := h.storage.CancelMove(ctx, req.AssociationId)
	if code := refusalCode(err); code != "" {
		return gen.CancelStorageMove404ApplicationProblemPlusJSONResponse(moveProblem(code)), nil
	}
	if err != nil {
		return nil, err
	}
	st, err := h.storageStatus(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	return gen.CancelStorageMove200JSONResponse(st), nil
}

func (h *Handler) CompleteStorageMove(ctx context.Context, req gen.CompleteStorageMoveRequestObject) (gen.CompleteStorageMoveResponseObject, error) {
	if h.storage == nil || h.signIn == nil {
		return nil, httpapi.ErrNotImplemented
	}
	p, err := h.signIn.Principal(ctx, tokenOf(ctx))
	if errors.Is(err, app.ErrNoSession) {
		return gen.CompleteStorageMove401ApplicationProblemPlusJSONResponse{SessionRequiredApplicationProblemPlusJSONResponse: sessionRequired()}, nil
	}
	if err != nil {
		return nil, err
	}
	err = h.storage.CompleteMove(ctx, p.AccountID, req.AssociationId, req.Body.GoogleAccountEmail, req.Body.FileIds)
	switch code := refusalCode(err); {
	case code == domain.CodeStorageMoveNotFound:
		return gen.CompleteStorageMove404ApplicationProblemPlusJSONResponse(moveProblem(code)), nil
	case code != "":
		return gen.CompleteStorageMove409ApplicationProblemPlusJSONResponse(moveProblem(code)), nil
	case err != nil:
		return nil, err
	}
	st, err := h.storageStatus(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	return gen.CompleteStorageMove200JSONResponse(st), nil
}

func storageInvalid(pointer, detail string) gen.CompleteStorageConnectionResponseObject {
	errs := []gen.FieldError{{Pointer: pointer, Detail: detail}}
	return gen.CompleteStorageConnection422ApplicationProblemPlusJSONResponse{
		ValidationFailedApplicationProblemPlusJSONResponse: gen.ValidationFailedApplicationProblemPlusJSONResponse{
			Type: "about:blank", Title: "Validation failed", Status: http.StatusUnprocessableEntity, Errors: &errs,
		},
	}
}
