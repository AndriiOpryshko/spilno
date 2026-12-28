package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// pdfConflicts are the 409 refusals of «Сформувати PDF і почати голосування», with their text.
var pdfConflicts = map[string]string{
	domain.CodeProtocolLocked:    "Протокол уже підписано.",
	domain.CodeTransitionDenied:  "PDF формують лише для чернетки.",
	domain.CodeRevisionConflict:  "Протокол, картку документа або реквізити щойно змінили: відкрийте протокол знову і повторіть.",
	domain.CodeDriveNotConnected: "Спершу підключіть сховище документів ОСББ: це може зробити будь-який член правління.",
}

func (h *Handler) StartPollRound(ctx context.Context, req gen.StartPollRoundRequestObject) (gen.StartPollRoundResponseObject, error) {
	// The service opens its own transactions: the upload runs between them, outside any.
	connected, err := h.storage(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	if !connected {
		return gen.StartPollRound409ApplicationProblemPlusJSONResponse(driveNotConnectedProblem()), nil
	}
	v, err := h.polls.Start(ctx, req.AssociationId, req.ProtocolId, int(req.Body.ProtocolRevision))
	conflict := func(code, detail string, errs *[]gen.FieldError) gen.StartPollRoundResponseObject {
		return gen.StartPollRound409ApplicationProblemPlusJSONResponse{
			Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: &code, Detail: &detail, Errors: errs,
		}
	}
	if errors.Is(err, app.ErrProtocolNotFound) {
		return gen.StartPollRound404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no protocol with id " + req.ProtocolId.String()),
		}, nil
	}
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		if fields.Code == domain.CodeSettingsMissing {
			return gen.StartPollRound409ApplicationProblemPlusJSONResponse(settingsMissingProblem(fields)), nil
		}
		errs := make([]gen.FieldError, len(fields.Fields))
		for i, f := range fields.Fields {
			errs[i] = gen.FieldError{Pointer: f.Pointer, Detail: f.Detail}
		}
		return conflict(fields.Code, "Протокол ще не готовий: перегляньте «Перед PDF».", &errs), nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		if de.Code == domain.CodeStorageUnavailable {
			return gen.StartPollRound503ApplicationProblemPlusJSONResponse{
				StorageUnavailableApplicationProblemPlusJSONResponse: storageUnavailable(),
			}, nil
		}
		if detail, ok := pdfConflicts[de.Code]; ok {
			return conflict(de.Code, detail, nil), nil
		}
	}
	if err != nil {
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.StartPollRound201JSONResponse(p), nil
}

func (h *Handler) CastPollVote(ctx context.Context, req gen.CastPollVoteRequestObject) (gen.CastPollVoteResponseObject, error) {
	b := req.Body
	rec, round, notVoted, err := h.polls.Vote(ctx, req.AssociationId, req.ProtocolId, int(req.RoundNumber), b.AgendaItemId,
		b.BoardMemberId, domain.VoteChoice(b.Choice))
	var missing string
	switch {
	case errors.Is(err, app.ErrProtocolNotFound):
		missing = "no protocol with id " + req.ProtocolId.String()
	case errors.Is(err, app.ErrAgendaItemNotFound):
		missing = "no agenda item with id " + b.AgendaItemId.String()
	case errors.Is(err, app.ErrPollRoundNotFound):
		missing = "no poll round with this number"
	}
	if missing != "" {
		return gen.CastPollVote404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: notFound(missing)}, nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		problem := func(status int, title, detail string) gen.Problem {
			return gen.Problem{Type: "about:blank", Title: title, Status: status, Code: ptr(de.Code), Detail: ptr(detail)}
		}
		switch de.Code {
		case domain.CodeVoteOnBehalf:
			return gen.CastPollVote403ApplicationProblemPlusJSONResponse(problem(http.StatusForbidden, "Forbidden",
				"Кожен член правління голосує лише за себе.")), nil
		case domain.CodePollNotOpen:
			return gen.CastPollVote409ApplicationProblemPlusJSONResponse(problem(http.StatusConflict, "Conflict",
				"Голосування відкрите лише поки протокол готовий до голосування.")), nil
		case domain.CodeProtocolLocked, domain.CodeTransitionDenied:
			return gen.CastPollVote409ApplicationProblemPlusJSONResponse(problem(http.StatusConflict, "Conflict",
				"Протокол уже підписано або знято з розгляду.")), nil
		}
	}
	if err != nil {
		return nil, err
	}
	return gen.CastPollVote200JSONResponse(pollRoundToAPI(round, rec.Items, notVoted, false)), nil
}

func (h *Handler) ReturnProtocolToDraft(ctx context.Context, req gen.ReturnProtocolToDraftRequestObject) (gen.ReturnProtocolToDraftResponseObject, error) {
	v, err := h.polls.Return(ctx, req.AssociationId, req.ProtocolId, int(req.Body.ProtocolRevision))
	if errors.Is(err, app.ErrProtocolNotFound) {
		return gen.ReturnProtocolToDraft404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no protocol with id " + req.ProtocolId.String()),
		}, nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		detail, known := draftConflicts[de.Code]
		if de.Code == domain.CodeTransitionDenied {
			detail = "Повернути до формування можна лише протокол, готовий до голосування або до підпису."
		}
		if known {
			return gen.ReturnProtocolToDraft409ApplicationProblemPlusJSONResponse{
				ProtocolEditConflictApplicationProblemPlusJSONResponse: gen.ProtocolEditConflictApplicationProblemPlusJSONResponse{
					Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: ptr(de.Code), Detail: ptr(detail),
				},
			}, nil
		}
	}
	if err != nil {
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.ReturnProtocolToDraft200JSONResponse(p), nil
}

// pollRoundToAPI shows the round with every agenda item: the latest vote of each member and the counts, while the
// round is open or when finished says the protocol's number came from it (AC-31, AC-05d, AC-115). notVoted is of the
// open round.
func pollRoundToAPI(r ports.PollRoundRecord, items []ports.AgendaItemRecord, notVoted *int, finished bool) gen.PollRound {
	round := domain.RestorePollRound(r.Number, r.Revision, r.ClosedAt != nil && !finished, r.Votes)
	out := gen.PollRound{
		Id: r.ID, RoundNumber: int32(r.Number), ProtocolRevision: int32(r.Revision), //nolint:gosec
		Label:            gen.PollRoundLabel(domain.PollInformalLabel),
		OpenedByMemberId: r.OpenedByMemberID, CreatedAt: r.OpenedAt,
		ClosedByMemberId: r.ClosedByMemberID, ClosedAt: r.ClosedAt,
		Items: make([]gen.PollRoundItem, len(items)),
	}
	if r.ClosedAt == nil {
		out.MembersNotVoted = int32Ptr(notVoted)
	}
	for i, it := range items {
		t := round.Tally(it.ID.String())
		item := gen.PollRoundItem{
			AgendaItemId: it.ID, Votes: make([]gen.PollVote, len(t.Votes)),
			Tally: gen.PollTally{For: int32(t.For), Against: int32(t.Against), Abstain: int32(t.Abstain)}, //nolint:gosec
		}
		for n, v := range t.Votes {
			item.Votes[n] = gen.PollVote{BoardMemberId: uuid.MustParse(v.MemberID), Choice: gen.PollChoice(v.Choice), CreatedAt: v.At}
		}
		out.Items[i] = item
	}
	return out
}
