package http

import (
	"bytes"
	"context"
	"errors"
	"net/http"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

func (h *Handler) ListProtocolLayouts(ctx context.Context, req gen.ListProtocolLayoutsRequestObject) (gen.ListProtocolLayoutsResponseObject, error) {
	layouts, err := h.layouts.List(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	out := gen.ListProtocolLayouts200JSONResponse{Items: make([]gen.ProtocolLayout, len(layouts)), StandardBody: domain.StandardLayout}
	for i, l := range layouts {
		out.Items[i] = layoutToAPI(l)
	}
	return out, nil
}

func (h *Handler) CreateProtocolLayout(ctx context.Context, req gen.CreateProtocolLayoutRequestObject) (gen.CreateProtocolLayoutResponseObject, error) {
	l, err := h.layouts.Create(ctx, req.AssociationId, layoutInput(*req.Body), req.Body.FactsConfirmed)
	if p := layoutInvalid(err); p != nil {
		return gen.CreateProtocolLayout422ApplicationProblemPlusJSONResponse{LayoutInvalidApplicationProblemPlusJSONResponse: *p}, nil
	}
	if p := layoutRefused(err); p != nil {
		return gen.CreateProtocolLayout409ApplicationProblemPlusJSONResponse(*p), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.CreateProtocolLayout201JSONResponse(layoutToAPI(l)), nil
}

func (h *Handler) SaveProtocolLayout(ctx context.Context, req gen.SaveProtocolLayoutRequestObject) (gen.SaveProtocolLayoutResponseObject, error) {
	l, err := h.layouts.Save(ctx, req.AssociationId, req.LayoutId, int(req.Params.Revision), layoutInput(*req.Body), req.Body.FactsConfirmed, set(req.Body.RemoveExampleFile))
	if errors.Is(err, domain.ErrLayoutNotFound) {
		return gen.SaveProtocolLayout404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no layout with id " + req.LayoutId.String()),
		}, nil
	}
	if p := layoutInvalid(err); p != nil {
		return gen.SaveProtocolLayout422ApplicationProblemPlusJSONResponse{LayoutInvalidApplicationProblemPlusJSONResponse: *p}, nil
	}
	if p := layoutRefused(err); p != nil {
		return gen.SaveProtocolLayout409ApplicationProblemPlusJSONResponse(*p), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.SaveProtocolLayout200JSONResponse(layoutToAPI(l)), nil
}

func (h *Handler) DeleteProtocolLayout(ctx context.Context, req gen.DeleteProtocolLayoutRequestObject) (gen.DeleteProtocolLayoutResponseObject, error) {
	err := h.layouts.Delete(ctx, req.AssociationId, req.LayoutId, int(req.Params.Revision))
	if errors.Is(err, domain.ErrLayoutNotFound) {
		return gen.DeleteProtocolLayout404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no layout with id " + req.LayoutId.String()),
		}, nil
	}
	if p := layoutRefused(err); p != nil {
		return gen.DeleteProtocolLayout409ApplicationProblemPlusJSONResponse(*p), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.DeleteProtocolLayout204Response{}, nil
}

func (h *Handler) SetProtocolLayout(ctx context.Context, req gen.SetProtocolLayoutRequestObject) (gen.SetProtocolLayoutResponseObject, error) {
	v, err := h.layouts.SetProtocolLayout(ctx, req.AssociationId, req.ProtocolId, req.Body.LayoutId, int(req.Body.ProtocolRevision))
	r := pageRefusalOf(err, req.ProtocolId, "")
	switch {
	case r.notFound != nil:
		return gen.SetProtocolLayout404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: *r.notFound}, nil
	case r.invalid != nil:
		return gen.SetProtocolLayout422ApplicationProblemPlusJSONResponse{ValidationFailedApplicationProblemPlusJSONResponse: *r.invalid}, nil
	case r.conflict != nil:
		return gen.SetProtocolLayout409ApplicationProblemPlusJSONResponse{ProtocolEditConflictApplicationProblemPlusJSONResponse: *r.conflict}, nil
	case err != nil:
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.SetProtocolLayout200JSONResponse(p), nil
}

func (h *Handler) PreviewSample(ctx context.Context, req gen.PreviewSampleRequestObject) (gen.PreviewSampleResponseObject, error) {
	b := req.Body
	pdf, err := h.polls.PreviewSample(ctx, req.AssociationId, app.SamplePreview{
		Body: b.LayoutBody, Layout: b.LayoutId, Report: b.Report, Motion: b.Motion, Decision: b.Decision,
	})
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.PreviewSample422ApplicationProblemPlusJSONResponse{
			LayoutInvalidApplicationProblemPlusJSONResponse: gen.LayoutInvalidApplicationProblemPlusJSONResponse(layoutProblem(fields)),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return gen.PreviewSample200ApplicationpdfResponse{
		Body: bytes.NewReader(pdf), ContentLength: int64(len(pdf)),
		Headers: gen.PreviewSample200ResponseHeaders{CacheControl: "no-store"},
	}, nil
}

// layoutProblem is the 422 of broken fields: coded when a rule of a layout is broken.
func layoutProblem(e *domain.CodedFieldsError) gen.Problem {
	p := fieldsProblem(e)
	if e.Code == domain.CodeLayoutInvalid {
		p.Detail = ptr("У тексті вигляду є помилки.")
	} else {
		p.Code = nil
	}
	return p
}

func layoutInvalid(err error) *gen.LayoutInvalidApplicationProblemPlusJSONResponse {
	fields, ok := errors.AsType[*domain.CodedFieldsError](err)
	if !ok || fields.Code == domain.CodeSampleFactsUnconfirmed {
		return nil
	}
	p := gen.LayoutInvalidApplicationProblemPlusJSONResponse(layoutProblem(fields))
	return &p
}

// layoutRefused is the 409 of a layout operation; nil for any other error or none.
func layoutRefused(err error) *gen.Problem {
	var code, detail string
	var fields *domain.CodedFieldsError
	if errors.As(err, &fields) && fields.Code == domain.CodeSampleFactsUnconfirmed {
		p := fieldsProblem(fields)
		p.Title, p.Status = "Conflict", http.StatusConflict
		p.Detail = ptr("У тексті є числа, дати, назви чи імена. Перевірте, чи мають вони бути в кожному протоколі.")
		return &p
	}
	de, ok := errors.AsType[*domain.DomainError](err)
	if !ok {
		return nil
	}
	switch code = de.Code; code {
	case domain.CodeStorageMoving:
		p := storageMovingProblem()
		return &p
	case domain.CodeLayoutConflict:
		detail = "Вигляд щойно змінили. Оновіть сторінку."
	case domain.CodeLayoutLimitReached:
		detail = "Вже є 10 виглядів. Видаліть непотрібний, щоб додати новий."
	default:
		return nil
	}
	return &gen.Problem{Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: &code, Detail: &detail}
}

func layoutInput(b gen.ProtocolLayoutInput) domain.ProtocolLayout {
	return domain.ProtocolLayout{Name: b.Name, Body: b.Body, IsDefault: b.IsDefault}
}

func layoutToAPI(l ports.Layout) gen.ProtocolLayout {
	out := gen.ProtocolLayout{
		Id: l.ID, Revision: int32(l.Revision), //nolint:gosec // the stored int4
		Name: l.Name, Body: l.Body, IsDefault: l.IsDefault,
		UsedByDrafts:      int32(l.UsedByDrafts), //nolint:gosec // a count of drafts
		ChangedByMemberId: l.ChangedByMemberID,
	}
	if l.Example != nil {
		out.ExampleFile = ptr(fileRefToAPI(*l.Example))
	}
	return out
}
