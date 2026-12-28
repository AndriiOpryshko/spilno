package http

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

func (h *Handler) ListDocuments(ctx context.Context, req gen.ListDocumentsRequestObject) (gen.ListDocumentsResponseObject, error) {
	refuse := func(pointer, detail string) gen.ListDocumentsResponseObject {
		return gen.ListDocuments422ApplicationProblemPlusJSONResponse{
			ValidationFailedApplicationProblemPlusJSONResponse: validationFailed(domain.FieldIssue{Pointer: pointer, Detail: detail}),
		}
	}
	p := req.Params
	var (
		filter ports.DocumentFilter
		limit  int
		cursor string
	)
	if p.Q != nil {
		// Postgres refuses both, which would be a 500.
		if !utf8.ValidString(*p.Q) || strings.ContainsRune(*p.Q, 0) {
			return refuse("/query/q", "must be text without the NUL character"), nil
		}
		filter.Query = *p.Q
	}
	if p.Kind != nil {
		filter.Kind = string(*p.Kind)
	}
	filter.Unconfirmed = p.Unconfirmed != nil && *p.Unconfirmed
	if p.Limit != nil {
		limit = *p.Limit
	}
	if p.Cursor != nil {
		cursor = *p.Cursor
	}
	page, err := h.documents.List(ctx, req.AssociationId, filter, limit, cursor)
	if errors.Is(err, app.ErrInvalidCursor) {
		return refuse("/query/cursor", "is not a cursor returned by this endpoint"), nil
	}
	if err != nil {
		return nil, err
	}
	out := gen.ListDocuments200JSONResponse{Items: make([]gen.LibraryDocument, len(page.Items))}
	for i, d := range page.Items {
		out.Items[i] = libraryDocumentToAPI(d)
	}
	if page.NextCursor != "" {
		out.NextCursor = &page.NextCursor
	}
	return out, nil
}

func (h *Handler) UploadDocument(ctx context.Context, req gen.UploadDocumentRequestObject) (gen.UploadDocumentResponseObject, error) {
	// The service opens its own transactions: the upload runs between them, outside any.
	connected, err := h.storage(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	if !connected {
		return gen.UploadDocument409ApplicationProblemPlusJSONResponse(driveNotConnectedProblem()), nil
	}
	up, issue, err := readUpload(req.Body, false)
	if err != nil {
		return nil, err
	}
	if issue != nil {
		return gen.UploadDocument422ApplicationProblemPlusJSONResponse(uploadProblem(nil, *issue)), nil
	}
	doc, err := h.documents.Upload(ctx, req.AssociationId, up)
	if errors.Is(err, domain.ErrPreviousVersionInvalid) {
		return gen.UploadDocument422ApplicationProblemPlusJSONResponse(uploadProblem(nil, domain.FieldIssue{
			Pointer: "/previous_version_id", Detail: "is not a document of this association",
		})), nil
	}
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.UploadDocument422ApplicationProblemPlusJSONResponse(uploadProblem(&fields.Code, fields.Fields...)), nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		switch de.Code {
		case domain.CodeDocumentSuperseded:
			return gen.UploadDocument409ApplicationProblemPlusJSONResponse(documentConflict(de.Code)), nil
		case domain.CodeStorageMoving:
			return gen.UploadDocument409ApplicationProblemPlusJSONResponse(storageMovingProblem()), nil
		case domain.CodeStorageUnavailable:
			return gen.UploadDocument503ApplicationProblemPlusJSONResponse{
				StorageUnavailableApplicationProblemPlusJSONResponse: storageUnavailable(),
			}, nil
		}
	}
	if err != nil {
		return nil, err
	}
	return gen.UploadDocument201JSONResponse(documentToAPI(doc)), nil
}

func (h *Handler) GetDocument(ctx context.Context, req gen.GetDocumentRequestObject) (gen.GetDocumentResponseObject, error) {
	doc, err := h.documents.Get(ctx, req.AssociationId, req.DocumentId)
	if errors.Is(err, domain.ErrDocumentNotFound) {
		return gen.GetDocument404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: documentNotFound(req.DocumentId)}, nil
	}
	if err != nil {
		return nil, err
	}
	return gen.GetDocument200JSONResponse(documentToAPI(doc)), nil
}

func (h *Handler) DeleteDocument(ctx context.Context, req gen.DeleteDocumentRequestObject) (gen.DeleteDocumentResponseObject, error) {
	err := h.documents.Delete(ctx, req.AssociationId, req.DocumentId)
	if errors.Is(err, domain.ErrDocumentNotFound) {
		return gen.DeleteDocument404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: documentNotFound(req.DocumentId)}, nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok && de.Code == domain.CodeDocumentInUse {
		return gen.DeleteDocument409ApplicationProblemPlusJSONResponse{
			Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: ptr(de.Code),
			Detail: ptr("Документ використовується в протоколі, у шаблоні рішень або в даних фонду ОСББ, тому його не можна видалити."),
		}, nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok && de.Code == domain.CodeStorageMoving {
		return gen.DeleteDocument409ApplicationProblemPlusJSONResponse(storageMovingProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.DeleteDocument204Response{}, nil
}

func (h *Handler) SaveDocumentCard(ctx context.Context, req gen.SaveDocumentCardRequestObject) (gen.SaveDocumentCardResponseObject, error) {
	b := req.Body
	in := domain.DocumentCard{
		Number: b.Number, Counterparty: b.Counterparty, CounterpartyCode: b.CounterpartyCode, Subject: b.Subject, DueText: b.DueText, Description: b.Description,
		Net: domain.Amount{Kopiyky: b.NetKopiyky}, VAT: domain.Amount{Kopiyky: b.VatKopiyky},
		Total: domain.Amount{Kopiyky: b.TotalKopiyky},
	}
	if b.ReadingId != nil {
		in.ReadingID = ptr([16]byte(*b.ReadingId))
	}
	if b.Kind != nil {
		in.Kind = ptr(string(*b.Kind))
	}
	if b.DocumentDate != nil {
		in.DocumentDate = &b.DocumentDate.Time
	}
	doc, err := h.documents.SaveCard(ctx, req.AssociationId, req.DocumentId, b.CardRevision, in)
	if errors.Is(err, domain.ErrDocumentNotFound) {
		return gen.SaveDocumentCard404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: documentNotFound(req.DocumentId)}, nil
	}
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.SaveDocumentCard422ApplicationProblemPlusJSONResponse{
			ValidationFailedApplicationProblemPlusJSONResponse: validationFailed(fields.Fields...),
		}, nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		return gen.SaveDocumentCard409ApplicationProblemPlusJSONResponse{
			DocumentCardConflictApplicationProblemPlusJSONResponse: gen.DocumentCardConflictApplicationProblemPlusJSONResponse(documentConflict(de.Code)),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return gen.SaveDocumentCard200JSONResponse(documentToAPI(doc)), nil
}

func (h *Handler) ConfirmDocumentAmount(ctx context.Context, req gen.ConfirmDocumentAmountRequestObject) (gen.ConfirmDocumentAmountResponseObject, error) {
	doc, err := h.documents.Confirm(ctx, req.AssociationId, req.DocumentId, req.Body.CardRevision, domain.AmountName(req.Body.Amount))
	if errors.Is(err, domain.ErrDocumentNotFound) {
		return gen.ConfirmDocumentAmount404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: documentNotFound(req.DocumentId)}, nil
	}
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.ConfirmDocumentAmount422ApplicationProblemPlusJSONResponse{
			ValidationFailedApplicationProblemPlusJSONResponse: validationFailed(fields.Fields...),
		}, nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		return gen.ConfirmDocumentAmount409ApplicationProblemPlusJSONResponse{
			DocumentCardConflictApplicationProblemPlusJSONResponse: gen.DocumentCardConflictApplicationProblemPlusJSONResponse(documentConflict(de.Code)),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return gen.ConfirmDocumentAmount200JSONResponse(documentToAPI(doc)), nil
}

func (h *Handler) ReadDocument(ctx context.Context, req gen.ReadDocumentRequestObject) (gen.ReadDocumentResponseObject, error) {
	// As with an upload: the file is fetched and read between the service's own transactions.
	connected, err := h.storage(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	if !connected {
		return gen.ReadDocument409ApplicationProblemPlusJSONResponse(driveNotConnectedProblem()), nil
	}
	doc, err := h.documents.Read(ctx, req.AssociationId, req.DocumentId)
	if errors.Is(err, domain.ErrDocumentNotFound) {
		return gen.ReadDocument404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: documentNotFound(req.DocumentId)}, nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		problem := func(status int, detail string) gen.Problem {
			return gen.Problem{Type: "about:blank", Title: http.StatusText(status), Status: status, Code: &de.Code, Detail: &detail}
		}
		switch de.Code {
		case domain.CodeDocumentSuperseded:
			return gen.ReadDocument409ApplicationProblemPlusJSONResponse(documentConflict(de.Code)), nil
		case domain.CodeReadingInProgress:
			return gen.ReadDocument409ApplicationProblemPlusJSONResponse(problem(http.StatusConflict, "Модель уже читає цей документ")), nil
		case domain.CodeDocumentUnreadable:
			return gen.ReadDocument422ApplicationProblemPlusJSONResponse(problem(http.StatusUnprocessableEntity,
				"У документі не вдалося нічого прочитати. Заповніть картку вручну")), nil
		case domain.CodeReadingLimitReached:
			return gen.ReadDocument429ApplicationProblemPlusJSONResponse(problem(http.StatusTooManyRequests,
				"За добу вичерпано 100 запитів до моделі. Заповніть картку вручну або спробуйте пізніше")), nil
		case domain.CodeReadingUnavailable:
			return gen.ReadDocument503ApplicationProblemPlusJSONResponse(problem(http.StatusServiceUnavailable,
				"Зараз документ не вдається прочитати. Заповніть картку вручну або спробуйте пізніше")), nil
		case domain.CodeReadingTimeout:
			return gen.ReadDocument503ApplicationProblemPlusJSONResponse(problem(http.StatusServiceUnavailable,
				"Модель не встигла прочитати документ. Спробуйте ще раз або заповніть картку вручну")), nil
		case domain.CodeReadingRefused:
			return gen.ReadDocument503ApplicationProblemPlusJSONResponse(problem(http.StatusServiceUnavailable,
				"Читання документів зараз не працює, повторна спроба не допоможе. Заповніть картку вручну")), nil
		case domain.CodeStorageUnavailable:
			return gen.ReadDocument503ApplicationProblemPlusJSONResponse(problem(http.StatusServiceUnavailable,
				"Сховище файлів недоступне, спробуйте пізніше")), nil
		}
	}
	if err != nil {
		return nil, err
	}
	return gen.ReadDocument200JSONResponse(documentToAPI(doc)), nil
}

func (h *Handler) SplitDocument(ctx context.Context, req gen.SplitDocumentRequestObject) (gen.SplitDocumentResponseObject, error) {
	// As with a reading: the file is fetched, cut and stored between the service's own transactions.
	connected, err := h.storage(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	if !connected {
		return gen.SplitDocument409ApplicationProblemPlusJSONResponse(driveNotConnectedProblem()), nil
	}
	b := req.Body
	in := app.Split{ReadingID: b.ReadingId, CardRevision: b.CardRevision, Parts: make([]domain.PageRange, len(b.Parts))}
	for i, p := range b.Parts {
		in.Parts[i] = domain.PageRange{First: p.FirstPage, Last: p.LastPage}
	}
	docs, err := h.documents.Split(ctx, req.AssociationId, req.DocumentId, in)
	if errors.Is(err, domain.ErrDocumentNotFound) {
		return gen.SplitDocument404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: documentNotFound(req.DocumentId)}, nil
	}
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.SplitDocument422ApplicationProblemPlusJSONResponse(uploadProblem(nil, fields.Fields...)), nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		conflict := func(detail string) gen.SplitDocumentResponseObject {
			return gen.SplitDocument409ApplicationProblemPlusJSONResponse{
				Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: &de.Code, Detail: &detail,
			}
		}
		switch de.Code {
		case domain.CodeDocumentSuperseded, domain.CodeDocumentCardConflict:
			return gen.SplitDocument409ApplicationProblemPlusJSONResponse(documentConflict(de.Code)), nil
		case domain.CodeStorageMoving:
			return gen.SplitDocument409ApplicationProblemPlusJSONResponse(storageMovingProblem()), nil
		case domain.CodeDocumentNotSplittable:
			return conflict("Цей файл не можна розділити. Завантажте документи окремо"), nil
		case domain.CodeDocumentInUse:
			return conflict("Документ використовується в протоколі, у шаблоні рішень або в даних фонду ОСББ, тому його не можна розділити."), nil
		case domain.CodeDocumentInText:
			return conflict(draftConflicts[de.Code]), nil
		case domain.CodeDocumentUnreadable:
			return gen.SplitDocument422ApplicationProblemPlusJSONResponse{
				Type: "about:blank", Title: http.StatusText(http.StatusUnprocessableEntity), Status: http.StatusUnprocessableEntity,
				Code: &de.Code, Detail: ptr("Файл не вдалося розділити: він пошкоджений або захищений паролем. Завантажте документи окремо"),
			}, nil
		case domain.CodeStorageUnavailable:
			return gen.SplitDocument503ApplicationProblemPlusJSONResponse{
				StorageUnavailableApplicationProblemPlusJSONResponse: storageUnavailable(),
			}, nil
		}
	}
	if err != nil {
		return nil, err
	}
	out := gen.SplitDocument201JSONResponse{Items: make([]gen.LibraryDocumentDetail, len(docs))}
	for i, d := range docs {
		out.Items[i] = documentToAPI(d)
	}
	return out, nil
}

func validationFailed(issues ...domain.FieldIssue) gen.ValidationFailedApplicationProblemPlusJSONResponse {
	return gen.ValidationFailedApplicationProblemPlusJSONResponse(uploadProblem(nil, issues...))
}

// documentConflict is the 409 of a replaced version or a stale card revision.
func documentConflict(code string) gen.Problem {
	detail := "Картку документа щойно змінили. Оновіть сторінку."
	if code == domain.CodeDocumentSuperseded {
		detail = "Цю версію документа вже замінено новішою."
	}
	return gen.Problem{Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: &code, Detail: &detail}
}

func documentNotFound(id uuid.UUID) gen.NotFoundApplicationProblemPlusJSONResponse {
	return notFound("no document with id " + id.String())
}

func libraryDocumentToAPI(d ports.LibraryDocument) gen.LibraryDocument {
	return gen.LibraryDocument{
		Id: d.ID, File: fileRefToAPI(d.File), Card: cardToAPI(d.Card), UsedIn: usedInToAPI(d.UsedIn),
		CreatedByMemberId: d.CreatedByMemberID, CreatedAt: d.CreatedAt.UTC(),
	}
}

func usedInToAPI(uses []ports.DocumentUse) []gen.DocumentUse {
	out := make([]gen.DocumentUse, len(uses))
	for i, u := range uses {
		out[i] = gen.DocumentUse{
			ProtocolId: u.ProtocolID, MeetingDate: openapi_types.Date{Time: kyivDate(u.HeldAt)}, State: gen.ProtocolState(u.State),
		}
	}
	return out
}

func documentToAPI(d app.DocumentDetail) gen.LibraryDocumentDetail {
	out := gen.LibraryDocumentDetail{
		Id: d.ID, File: fileRefToAPI(d.File), Card: cardToAPI(d.Card), CreatedByMemberId: d.CreatedByMemberID,
		CreatedAt: d.CreatedAt.UTC(), Superseded: d.Superseded, UsedIn: usedInToAPI(d.UsedIn), Versions: make([]gen.DocumentVersion, len(d.Versions)),
	}
	out.ReadingAvailable, out.Reading, out.CardReading = d.ReadingAvailable, readingToAPI(d.Reading), readingToAPI(d.CardReading)
	for i, v := range d.Versions {
		out.Versions[i] = gen.DocumentVersion{Id: v.ID, PreviousVersionId: v.PreviousVersionID, CreatedAt: v.CreatedAt.UTC()}
	}
	return out
}

func cardToAPI(c domain.DocumentCard) gen.DocumentCard {
	out := gen.DocumentCard{
		Revision: c.Revision, Number: c.Number, Counterparty: c.Counterparty, CounterpartyCode: c.CounterpartyCode, Subject: c.Subject, DueText: c.DueText,
		Description: c.Description, Currency: "UAH", AmountsState: gen.DocumentAmountsState(c.State),
		Net: amountToAPI(c.Net), Vat: amountToAPI(c.VAT), Total: amountToAPI(c.Total),
		DocumentDate: datePtr(c.DocumentDate),
	}
	if c.Kind != nil {
		out.Kind = ptr(gen.DocumentKind(*c.Kind))
	}
	if c.ReadingID != nil {
		out.ReadingId = ptr(uuid.UUID(*c.ReadingID))
	}
	return out
}

func readingToAPI(r *ports.DocumentReading) *gen.DocumentReading {
	if r == nil {
		return nil
	}
	out := &gen.DocumentReading{
		Id: r.ID, Number: r.Number, Counterparty: r.Counterparty, CounterpartyCode: r.CounterpartyCode, Subject: r.Subject, DueText: r.DueText,
		DocumentDate: datePtr(r.DocumentDate), NetKopiyky: r.NetKopiyky, VatKopiyky: r.VATKopiyky, TotalKopiyky: r.TotalKopiyky,
		Unsaved: r.Unsaved, FinishedAt: r.FinishedAt.UTC(), PageCount: r.PageCount,
		Parts: make([]gen.DocumentReadingPart, len(r.Parts)),
	}
	for i, p := range r.Parts {
		part := gen.DocumentReadingPart{
			FirstPage: p.FirstPage, LastPage: p.LastPage, Number: p.Number, Counterparty: p.Counterparty, CounterpartyCode: p.CounterpartyCode, Subject: p.Subject,
			DueText: p.DueText, DocumentDate: datePtr(p.DocumentDate),
			NetKopiyky: p.NetKopiyky, VatKopiyky: p.VATKopiyky, TotalKopiyky: p.TotalKopiyky,
		}
		if p.Kind != nil {
			part.Kind = ptr(gen.DocumentKind(*p.Kind))
		}
		if p.AmountsIssue != nil {
			part.AmountsIssue = ptr(gen.DocumentAmountsIssue(*p.AmountsIssue))
		}
		out.Parts[i] = part
	}
	if r.Kind != nil {
		out.Kind = ptr(gen.DocumentKind(*r.Kind))
	}
	if r.AmountsIssue != nil {
		out.AmountsIssue = ptr(gen.DocumentAmountsIssue(*r.AmountsIssue))
	}
	return out
}

func amountToAPI(a domain.Amount) gen.DocumentAmount {
	out := gen.DocumentAmount{AmountKopiyky: a.Kopiyky}
	if a.ConfirmedBy != nil {
		out.ConfirmedByMemberId = ptr(uuid.UUID(*a.ConfirmedBy))
	}
	if a.ConfirmedAt != nil {
		out.ConfirmedAt = ptr(a.ConfirmedAt.In(time.UTC))
	}
	return out
}
