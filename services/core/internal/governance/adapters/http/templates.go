package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

func (h *Handler) ListDecisionTemplates(ctx context.Context, req gen.ListDecisionTemplatesRequestObject) (gen.ListDecisionTemplatesResponseObject, error) {
	templates, err := h.templates.List(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	out := gen.ListDecisionTemplates200JSONResponse{
		Items: make([]gen.DecisionTemplate, len(templates)), ComposingAvailable: h.examples.ComposingAvailable(),
	}
	for i, t := range templates {
		out.Items[i] = templateToAPI(t)
	}
	return out, nil
}

func (h *Handler) CreateDecisionTemplate(ctx context.Context, req gen.CreateDecisionTemplateRequestObject) (gen.CreateDecisionTemplateResponseObject, error) {
	t, err := h.templates.Create(ctx, req.AssociationId, templateInput(*req.Body), req.Body.FactsConfirmed)
	if p := sampleUnconfirmed(err); p != nil {
		return gen.CreateDecisionTemplate409ApplicationProblemPlusJSONResponse(*p), nil
	}
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.CreateDecisionTemplate422ApplicationProblemPlusJSONResponse{
			ValidationFailedApplicationProblemPlusJSONResponse: validationFailed(fields.Fields...),
		}, nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok && de.Code == domain.CodeTemplateLimitReached {
		return gen.CreateDecisionTemplate409ApplicationProblemPlusJSONResponse{
			Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: ptr(de.Code),
			Detail: ptr("Вже є 20 шаблонів. Видаліть непотрібний, щоб додати новий."),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return gen.CreateDecisionTemplate201JSONResponse(templateToAPI(t)), nil
}

func (h *Handler) SaveDecisionTemplate(ctx context.Context, req gen.SaveDecisionTemplateRequestObject) (gen.SaveDecisionTemplateResponseObject, error) {
	t, err := h.templates.Save(ctx, req.AssociationId, req.TemplateId, int(req.Params.Revision), templateInput(*req.Body), req.Body.FactsConfirmed, set(req.Body.RemoveExampleFile))
	if p := sampleUnconfirmed(err); p != nil {
		return gen.SaveDecisionTemplate409ApplicationProblemPlusJSONResponse(*p), nil
	}
	if errors.Is(err, domain.ErrTemplateNotFound) {
		return gen.SaveDecisionTemplate404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: templateNotFound(req.TemplateId)}, nil
	}
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.SaveDecisionTemplate422ApplicationProblemPlusJSONResponse{
			ValidationFailedApplicationProblemPlusJSONResponse: validationFailed(fields.Fields...),
		}, nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		switch de.Code {
		case domain.CodeTemplateConflict:
			return gen.SaveDecisionTemplate409ApplicationProblemPlusJSONResponse(templateConflict()), nil
		case domain.CodeStorageMoving:
			return gen.SaveDecisionTemplate409ApplicationProblemPlusJSONResponse(storageMovingProblem()), nil
		}
	}
	if err != nil {
		return nil, err
	}
	return gen.SaveDecisionTemplate200JSONResponse(templateToAPI(t)), nil
}

func (h *Handler) DeleteDecisionTemplate(ctx context.Context, req gen.DeleteDecisionTemplateRequestObject) (gen.DeleteDecisionTemplateResponseObject, error) {
	err := h.templates.Delete(ctx, req.AssociationId, req.TemplateId, int(req.Params.Revision))
	if errors.Is(err, domain.ErrTemplateNotFound) {
		return gen.DeleteDecisionTemplate404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: templateNotFound(req.TemplateId)}, nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		var refused gen.TemplateConflictApplicationProblemPlusJSONResponse
		switch de.Code {
		case domain.CodeTemplateConflict:
			refused = templateConflict()
		case domain.CodeStorageMoving:
			refused = gen.TemplateConflictApplicationProblemPlusJSONResponse(storageMovingProblem())
		}
		if refused.Status != 0 {
			return gen.DeleteDecisionTemplate409ApplicationProblemPlusJSONResponse{
				TemplateConflictApplicationProblemPlusJSONResponse: refused,
			}, nil
		}
	}
	if err != nil {
		return nil, err
	}
	return gen.DeleteDecisionTemplate204Response{}, nil
}

func templateNotFound(id uuid.UUID) gen.NotFoundApplicationProblemPlusJSONResponse {
	return notFound("no template with id " + id.String())
}

func templateConflict() gen.TemplateConflictApplicationProblemPlusJSONResponse {
	return gen.TemplateConflictApplicationProblemPlusJSONResponse{
		Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: ptr(domain.CodeTemplateConflict),
		Detail: ptr("Шаблон щойно змінили. Оновіть сторінку."),
	}
}

// sampleUnconfirmed is the 409 that asks to confirm the typed facts; nil for any other error or none.
func sampleUnconfirmed(err error) *gen.Problem {
	fields, ok := errors.AsType[*domain.CodedFieldsError](err)
	if !ok || fields.Code != domain.CodeSampleFactsUnconfirmed {
		return nil
	}
	return layoutRefused(err)
}

func templateInput(b gen.DecisionTemplateInput) domain.DecisionTemplate {
	text := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	t := domain.DecisionTemplate{
		Name: b.Name, Context: b.Context, Report: text(b.Report), Motion: text(b.Motion), Decision: text(b.Decision),
		SharePart: b.SharePart, ShareWhole: b.ShareWhole,
	}
	if b.BasisDocumentId != nil {
		t.BasisDocumentID = ptr([16]byte(*b.BasisDocumentId))
	}
	return t
}

func templateToAPI(t app.Template) gen.DecisionTemplate {
	out := gen.DecisionTemplate{
		Id: t.ID, Revision: int32(t.Revision), //nolint:gosec // the stored int4
		Name: t.Name, Context: t.Context, SharePart: t.SharePart, ShareWhole: t.ShareWhole,
		Report: textOrNil(t.Report), Motion: textOrNil(t.Motion), Decision: textOrNil(t.Decision),
		ChangedByMemberId: t.ChangedByMemberID,
	}
	if t.Basis != nil {
		out.BasisDocument = ptr(libraryDocumentToAPI(*t.Basis))
	}
	if t.Example != nil {
		out.ExampleFile = ptr(fileRefToAPI(*t.Example))
	}
	return out
}

func textOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// set reports a flag the request gave as true.
func set(flag *bool) bool { return flag != nil && *flag }
