package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

func (h *Handler) SearchRegistry(ctx context.Context, req gen.SearchRegistryRequestObject) (gen.SearchRegistryResponseObject, error) {
	p := req.Params
	f := ports.RegistryFilter{
		Counterparty: p.Counterparty, Subject: p.Subject,
		Amount: p.AmountKopiyky, AmountFrom: p.AmountFromKopiyky, AmountTo: p.AmountToKopiyky,
		DateFrom: dayOf(p.DateFrom), DateTo: dayOf(p.DateTo),
	}
	var limit int
	if p.Limit != nil {
		limit = *p.Limit
	}
	var cursor string
	if p.Cursor != nil {
		cursor = *p.Cursor
	}
	page, err := h.registry.Search(ctx, req.AssociationId, f, limit, cursor)
	if errors.Is(err, app.ErrInvalidCursor) {
		return gen.SearchRegistry422ApplicationProblemPlusJSONResponse(gen.Problem{
			Type:   "about:blank",
			Title:  "Validation failed",
			Status: http.StatusUnprocessableEntity,
			Errors: &[]gen.FieldError{{Pointer: "/query/cursor", Detail: "is not a cursor returned by this endpoint"}},
		}), nil
	}
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.SearchRegistry422ApplicationProblemPlusJSONResponse(fieldsProblem(fields)), nil
	}
	if err != nil {
		return nil, err
	}
	out := gen.SearchRegistry200JSONResponse{Items: make([]gen.RegistryDecision, len(page.Items))}
	for i, d := range page.Items {
		out.Items[i] = registryDecisionToAPI(d)
	}
	if page.NextCursor != "" {
		out.NextCursor = &page.NextCursor
	}
	return out, nil
}

func (h *Handler) GetSignedProtocol(ctx context.Context, req gen.GetSignedProtocolRequestObject) (gen.GetSignedProtocolResponseObject, error) {
	snap, err := h.registry.SignedProtocol(ctx, req.AssociationId, req.ProtocolId)
	if errors.Is(err, app.ErrSignedProtocolNotFound) {
		return gen.GetSignedProtocol404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: gen.NotFoundApplicationProblemPlusJSONResponse{
				Type:   "about:blank",
				Title:  "Not Found",
				Status: http.StatusNotFound,
				Detail: ptr("no signed protocol with id " + req.ProtocolId.String()),
			},
		}, nil
	}
	if err != nil {
		return nil, err
	}
	out, err := signedToAPI(snap)
	if err != nil {
		return nil, err
	}
	return gen.GetSignedProtocol200JSONResponse(out), nil
}

// signedToAPI is the signed page: the head from the current version, the scan and the facts of every one.
func signedToAPI(p ports.SignedProtocol) (gen.SignedProtocol, error) {
	out := gen.SignedProtocol{
		ProtocolId: p.ProtocolID, Number: int32(p.Number), //nolint:gosec // the contract caps them
		Versions: make([]gen.SignedVersion, len(p.Versions)),
	}
	for i, v := range p.Versions {
		// The payload names its keys as the contract does; the Drive ids it carries have no field in gen, so
		// decoding drops them (ADR-0005).
		var payload struct {
			Printed      domain.Printed       `json:"printed"`
			Documents    []gen.SignedDocument `json:"documents"`
			PrintCopy    gen.PrintCopy        `json:"print_copy"`
			MeetingFacts gen.MeetingFacts     `json:"meeting_facts"`
			Reason       *string              `json:"reason"`
			PollHistory  []gen.PollRound      `json:"poll_history"`
		}
		if err := json.Unmarshal(v.Payload, &payload); err != nil {
			return gen.SignedProtocol{}, fmt.Errorf("decode snapshot %s of protocol %s: %w", v.ID, p.ProtocolID, err)
		}
		out.Versions[i] = gen.SignedVersion{Id: v.ID, MeetingFacts: payload.MeetingFacts, Reason: payload.Reason}
		if i > 0 {
			continue
		}
		printed := payload.Printed
		a := printed.Association
		out.PaperNumber, out.MeetingDate = int32(v.PaperNumber), openapi_types.Date{Time: v.MeetingDate} //nolint:gosec
		out.Association = gen.SignedAssociation{
			Name: a.Name, Code: a.Code, Address: a.Address,
			Phone: optional(a.Phone), Email: optional(a.Email), Iban: optional(a.IBAN), Bank: optional(a.Bank),
		}
		out.ChairMemberId = printed.Chair.ID
		out.Board = make([]gen.SignedMember, len(printed.Board))
		for n, m := range printed.Board {
			out.Board[n] = gen.SignedMember{Id: m.ID, FullName: m.FullName}
		}
		out.Items = make([]gen.SignedAgendaItem, len(printed.Items))
		for n, it := range printed.Items {
			out.Items[n] = gen.SignedAgendaItem{
				Id: it.ID, Position: int32(n + 1), Subject: it.Subject, //nolint:gosec
				Report: domain.PrintedText(it.Report), Motion: domain.PrintedText(it.Motion), Decision: domain.PrintedText(it.Decision),
			}
		}
		out.Documents, out.PrintCopy, out.PollHistory = payload.Documents, payload.PrintCopy, payload.PollHistory
	}
	return out, nil
}

// optional is null for a requisite that was not printed.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func dayOf(d *openapi_types.Date) *time.Time {
	if d == nil {
		return nil
	}
	return &d.Time
}

func registryDecisionToAPI(d ports.RegistryDecision) gen.RegistryDecision {
	out := gen.RegistryDecision{
		ProtocolId: d.ProtocolID, AgendaItemId: d.AgendaItemID,
		Number: int32(d.Number), PaperNumber: int32(d.PaperNumber), MeetingDate: openapi_types.Date{Time: d.Key.MeetingDate},
		Subject: d.Subject, Counterparty: d.Counterparty, AmountKopiyky: d.AmountKopiyky,
	}
	if d.Currency != nil {
		out.Currency = ptr(gen.Currency(*d.Currency))
	}
	return out
}
