package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

func (h *Handler) CreateProtocol(ctx context.Context, req gen.CreateProtocolRequestObject) (gen.CreateProtocolResponseObject, error) {
	v, err := h.drafts.CreateProtocol(ctx, req.AssociationId, req.Body.MeetingDate.Time, chairID(req.Body.ChairBoardMemberId))
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.CreateProtocol409ApplicationProblemPlusJSONResponse(settingsMissingProblem(fields)), nil
	}
	if r := pageRefusalOf(err, uuid.Nil, ""); r.invalid != nil {
		return gen.CreateProtocol422ApplicationProblemPlusJSONResponse{ValidationFailedApplicationProblemPlusJSONResponse: *r.invalid}, nil
	}
	if err != nil {
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.CreateProtocol201JSONResponse(p), nil
}

func (h *Handler) UpdateProtocolMeeting(ctx context.Context, req gen.UpdateProtocolMeetingRequestObject) (gen.UpdateProtocolMeetingResponseObject, error) {
	b := req.Body
	v, err := h.drafts.UpdateMeeting(ctx, req.AssociationId, req.ProtocolId, b.MeetingDate.Time, chairID(b.ChairBoardMemberId), int(b.ProtocolRevision))
	r := pageRefusalOf(err, req.ProtocolId, "")
	switch {
	case r.notFound != nil:
		return gen.UpdateProtocolMeeting404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: *r.notFound}, nil
	case r.invalid != nil:
		return gen.UpdateProtocolMeeting422ApplicationProblemPlusJSONResponse{ValidationFailedApplicationProblemPlusJSONResponse: *r.invalid}, nil
	case r.conflict != nil:
		return gen.UpdateProtocolMeeting409ApplicationProblemPlusJSONResponse{ProtocolEditConflictApplicationProblemPlusJSONResponse: *r.conflict}, nil
	case err != nil:
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.UpdateProtocolMeeting200JSONResponse(p), nil
}

func (h *Handler) SetProtocolNumber(ctx context.Context, req gen.SetProtocolNumberRequestObject) (gen.SetProtocolNumberResponseObject, error) {
	v, err := h.drafts.SetNumber(ctx, req.AssociationId, req.ProtocolId, int(req.Body.Number), int(req.Body.ProtocolRevision))
	r := pageRefusalOf(err, req.ProtocolId, "")
	switch {
	case r.notFound != nil:
		return gen.SetProtocolNumber404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: *r.notFound}, nil
	case r.conflict != nil:
		return gen.SetProtocolNumber409ApplicationProblemPlusJSONResponse(*r.conflict), nil
	case err != nil:
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.SetProtocolNumber200JSONResponse(p), nil
}

func (h *Handler) AddAgendaItem(ctx context.Context, req gen.AddAgendaItemRequestObject) (gen.AddAgendaItemResponseObject, error) {
	v, err := h.drafts.AddAgendaItem(ctx, req.AssociationId, req.ProtocolId, int(req.Body.ProtocolRevision))
	r := pageRefusalOf(err, req.ProtocolId, "")
	switch {
	case r.notFound != nil:
		return gen.AddAgendaItem404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: *r.notFound}, nil
	case r.conflict != nil:
		return gen.AddAgendaItem409ApplicationProblemPlusJSONResponse{ProtocolEditConflictApplicationProblemPlusJSONResponse: *r.conflict}, nil
	case err != nil:
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.AddAgendaItem201JSONResponse(p), nil
}

func (h *Handler) DeleteAgendaItem(ctx context.Context, req gen.DeleteAgendaItemRequestObject) (gen.DeleteAgendaItemResponseObject, error) {
	v, err := h.drafts.DeleteAgendaItem(ctx, req.AssociationId, req.ProtocolId, req.AgendaItemId, int(req.Params.ProtocolRevision))
	r := pageRefusalOf(err, req.ProtocolId, "agenda item with id "+req.AgendaItemId.String())
	switch {
	case r.notFound != nil:
		return gen.DeleteAgendaItem404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: *r.notFound}, nil
	case r.conflict != nil:
		return gen.DeleteAgendaItem409ApplicationProblemPlusJSONResponse{ProtocolEditConflictApplicationProblemPlusJSONResponse: *r.conflict}, nil
	case err != nil:
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.DeleteAgendaItem200JSONResponse(p), nil
}

func (h *Handler) LinkAgendaItemDocuments(ctx context.Context, req gen.LinkAgendaItemDocumentsRequestObject) (gen.LinkAgendaItemDocumentsResponseObject, error) {
	v, err := h.drafts.LinkDocuments(ctx, req.AssociationId, req.ProtocolId, req.AgendaItemId, req.Body.DocumentIds, int(req.Body.ProtocolRevision))
	r := pageRefusalOf(err, req.ProtocolId, "agenda item with id "+req.AgendaItemId.String())
	switch {
	case r.notFound != nil:
		return gen.LinkAgendaItemDocuments404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: *r.notFound}, nil
	case r.invalid != nil:
		return gen.LinkAgendaItemDocuments422ApplicationProblemPlusJSONResponse{ValidationFailedApplicationProblemPlusJSONResponse: *r.invalid}, nil
	case r.conflict != nil:
		return gen.LinkAgendaItemDocuments409ApplicationProblemPlusJSONResponse{ProtocolEditConflictApplicationProblemPlusJSONResponse: *r.conflict}, nil
	case err != nil:
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.LinkAgendaItemDocuments200JSONResponse(p), nil
}

func (h *Handler) UnlinkAgendaItemDocument(ctx context.Context, req gen.UnlinkAgendaItemDocumentRequestObject) (gen.UnlinkAgendaItemDocumentResponseObject, error) {
	v, err := h.drafts.UnlinkDocument(ctx, req.AssociationId, req.ProtocolId, req.AgendaItemId, req.ItemDocumentId, int(req.Params.ProtocolRevision))
	// The item and the link share the answer: which of the two is missing is in the path the caller sent.
	r := pageRefusalOf(err, req.ProtocolId, "document with id "+req.ItemDocumentId.String()+" on the agenda item")
	switch {
	case r.notFound != nil:
		return gen.UnlinkAgendaItemDocument404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: *r.notFound}, nil
	case r.conflict != nil:
		return gen.UnlinkAgendaItemDocument409ApplicationProblemPlusJSONResponse{ProtocolEditConflictApplicationProblemPlusJSONResponse: *r.conflict}, nil
	case err != nil:
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.UnlinkAgendaItemDocument200JSONResponse(p), nil
}

func (h *Handler) SaveAgendaItemWording(ctx context.Context, req gen.SaveAgendaItemWordingRequestObject) (gen.SaveAgendaItemWordingResponseObject, error) {
	b := req.Body
	in := app.Wording{Subject: b.Subject, Description: b.Description, ProposalID: b.ProposalId}
	for _, t := range []struct {
		to   *[]domain.Fragment
		from []gen.TextFragment
	}{{&in.Texts.Report, b.ReportFragments}, {&in.Texts.Motion, b.MotionFragments}, {&in.Texts.Decision, b.Fragments}} {
		raw, err := json.Marshal(t.from)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, t.to); err != nil {
			return nil, err
		}
	}
	v, err := h.drafts.SaveWording(ctx, req.AssociationId, req.ProtocolId, req.AgendaItemId, in, int(b.ProtocolRevision))
	r := pageRefusalOf(err, req.ProtocolId, "agenda item with id "+req.AgendaItemId.String())
	switch {
	case r.notFound != nil:
		return gen.SaveAgendaItemWording404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: *r.notFound}, nil
	case r.invalid != nil:
		return gen.SaveAgendaItemWording422ApplicationProblemPlusJSONResponse{ValidationFailedApplicationProblemPlusJSONResponse: *r.invalid}, nil
	case r.conflict != nil:
		return gen.SaveAgendaItemWording409ApplicationProblemPlusJSONResponse{ProtocolEditConflictApplicationProblemPlusJSONResponse: *r.conflict}, nil
	case err != nil:
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.SaveAgendaItemWording200JSONResponse(p), nil
}

// pageRefusalOf maps err of a change addressed to the protocol and, within it, to target; all nil for any other
// error or none.
func pageRefusalOf(err error, protocolID openapi_types.UUID, target string) slotRefusal {
	conflict := func(code, detail string) slotRefusal {
		return slotRefusal{conflict: &gen.ProtocolEditConflictApplicationProblemPlusJSONResponse{
			Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: &code, Detail: &detail,
		}}
	}
	switch {
	case errors.Is(err, app.ErrProtocolNotFound):
		return slotRefusal{notFound: ptr(notFound("no protocol with id " + protocolID.String()))}
	case errors.Is(err, app.ErrAgendaItemNotFound), errors.Is(err, app.ErrItemDocumentNotFound):
		return slotRefusal{notFound: ptr(notFound("no " + target))}
	case errors.Is(err, domain.ErrAgendaItemVoted):
		return conflict(domain.CodeTransitionDenied, "Пункт, за який уже голосували, видалити не можна.")
	}
	if _, ok := errors.AsType[*domain.ValidationError](err); ok {
		// The only field the page's meeting can break.
		return slotRefusal{invalid: ptr(validationFailed(domain.FieldIssue{
			Pointer: bodyPointers[domain.FieldChair], Detail: domain.ErrChairNotOnBoard().Fields[0].Detail,
		}))}
	}
	if e, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return slotRefusal{invalid: ptr(validationFailed(e.Fields...))}
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		if detail, ok := draftConflicts[de.Code]; ok {
			return conflict(de.Code, detail)
		}
	}
	return slotRefusal{}
}

func chairID(v *openapi_types.UUID) *[16]byte {
	if v == nil {
		return nil
	}
	id := [16]byte(*v)
	return &id
}

func itemDocumentsToAPI(documents []app.ItemDocument) []gen.AgendaItemDocument {
	out := make([]gen.AgendaItemDocument, len(documents))
	for i, d := range documents {
		out[i] = gen.AgendaItemDocument{Id: d.ID, Document: libraryDocumentToAPI(d.Document)}
		// The generated element type is anonymous.
		changed := make([]struct {
			Amount          gen.AgendaItemDocumentChangedAmountsAmount `json:"amount"`
			PreviousKopiyky *int64                                     `json:"previous_kopiyky"`
		}, len(d.Changed))
		for n, c := range d.Changed {
			changed[n].Amount, changed[n].PreviousKopiyky = gen.AgendaItemDocumentChangedAmountsAmount(c.Amount), c.Previous
		}
		out[i].ChangedAmounts = changed
	}
	return out
}

func beforePDFToAPI(issues []domain.PDFIssue) []gen.BeforePdfIssue {
	id := func(v *[16]byte) *openapi_types.UUID {
		if v == nil {
			return nil
		}
		return ptr(openapi_types.UUID(*v))
	}
	out := make([]gen.BeforePdfIssue, len(issues))
	for i, x := range issues {
		out[i] = gen.BeforePdfIssue{
			Kind: gen.BeforePdfIssueKind(x.Kind), Blocking: x.Blocking, AgendaItemId: id(x.AgendaItemID), ItemDocumentId: id(x.ItemDocumentID),
		}
	}
	return out
}
