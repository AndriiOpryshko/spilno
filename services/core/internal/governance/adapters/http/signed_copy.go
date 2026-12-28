package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"slices"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// signedCopyConflicts are the 409 refusals of a lock and of a correction.
var signedCopyConflicts = map[string]string{
	domain.CodeNotReadyForSigning: "Спершу завершіть голосування: протокол ще не готовий до підпису.",
	domain.CodeRevisionConflict:   "Протокол щойно змінили: відкрийте його знову і повторіть.",
	domain.CodeProtocolLocked:     "Протокол уже підписано.",
	domain.CodeTransitionDenied:   "Знятий з розгляду протокол не можна підписати.",
	domain.CodeSignedCopyChanged:  "Підписаний протокол щойно виправили: відкрийте його знову і повторіть.",
	domain.CodeStorageMoving:      storageMovingDetail,
	domain.CodeDriveNotConnected:  "Спершу підключіть сховище документів ОСББ: це може зробити будь-який член правління.",
}

// signedCopyInvalid are the texts of the 422 refusals.
var signedCopyInvalid = map[string]string{
	domain.CodeFactsMissing:   "Вкажіть, хто був присутній і як проголосували по кожному питанню.",
	domain.CodeNoteRequired:   "Опишіть виправлення, зроблені від руки.",
	domain.CodeReasonRequired: "Вкажіть причину виправлення, не довшу за 1000 символів.",
	domain.CodeFileInvalid:    "Скан має бути файлом PDF, JPEG або PNG до 20 МБ.",
}

// signedCopyForm is the multipart body of a lock or a correction.
type signedCopyForm struct {
	scan        []byte // nil when the part is absent
	printCopyID uuid.UUID
	versionID   uuid.UUID
	reason      string
	facts       domain.MeetingFacts
}

// readSignedCopy reads the parts the request validator has passed against the contract, the scan up to one byte past
// its limit, which the service then refuses.
func readSignedCopy(body *multipart.Reader) (signedCopyForm, error) {
	var out signedCopyForm
	for {
		part, err := body.NextPart()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return out, err
		}
		data, err := io.ReadAll(io.LimitReader(part, domain.MaxDocumentSize+1))
		if err != nil {
			return out, err
		}
		switch part.FormName() {
		case "scan":
			out.scan = data
		case "reason":
			out.reason = string(data)
		case "print_copy_id":
			out.printCopyID, err = uuid.ParseBytes(data)
		case "version_id":
			out.versionID, err = uuid.ParseBytes(data)
		case "meeting_facts":
			out.facts, err = meetingFacts(data)
		}
		if err != nil {
			return out, err
		}
	}
}

func meetingFacts(data []byte) (domain.MeetingFacts, error) {
	var in gen.MeetingFactsInput
	if err := json.Unmarshal(data, &in); err != nil {
		return domain.MeetingFacts{}, err
	}
	out := domain.MeetingFacts{PresentMemberIDs: in.PresentMemberIds, HasHandwrittenCorrections: in.HasHandwrittenCorrections}
	if in.CorrectionsNote != nil {
		out.CorrectionsNote = *in.CorrectionsNote
	}
	for _, v := range in.ItemVotes {
		out.ItemVotes = append(out.ItemVotes, domain.SignedItemVotes{
			AgendaItemID: v.AgendaItemId, VotesFor: int(v.VotesFor), VotesAgainst: int(v.VotesAgainst),
			VotesAbstained: int(v.VotesAbstained),
		})
	}
	return out, nil
}

// signedCopyRefusal is the problem err is answered with; false for any other error.
func signedCopyRefusal(err error) (gen.Problem, bool) {
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		p := fieldsProblem(fields)
		if detail, ok := signedCopyInvalid[fields.Code]; ok {
			p.Detail = &detail
		}
		return p, true
	}
	de, ok := errors.AsType[*domain.DomainError](err)
	if !ok {
		return gen.Problem{}, false
	}
	if de.Code == domain.CodeStorageUnavailable {
		return gen.Problem(storageUnavailable()), true
	}
	detail, ok := signedCopyConflicts[de.Code]
	return gen.Problem{Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: &de.Code, Detail: &detail}, ok
}

func (h *Handler) LockProtocolWithSignedCopy(ctx context.Context, req gen.LockProtocolWithSignedCopyRequestObject) (gen.LockProtocolWithSignedCopyResponseObject, error) {
	connected, err := h.storage(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	in, err := readSignedCopy(req.Body)
	if err != nil {
		return nil, err
	}
	signed, err := h.polls.Lock(ctx, req.AssociationId, req.ProtocolId,
		app.SignedLock{PrintCopyID: in.printCopyID, Scan: in.scan, Facts: in.facts}, connected)
	if errors.Is(err, app.ErrProtocolNotFound) {
		return gen.LockProtocolWithSignedCopy404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no protocol with id " + req.ProtocolId.String()),
		}, nil
	}
	if p, ok := signedCopyRefusal(err); ok {
		switch p.Status {
		case http.StatusServiceUnavailable:
			return gen.LockProtocolWithSignedCopy503ApplicationProblemPlusJSONResponse{StorageUnavailableApplicationProblemPlusJSONResponse: storageUnavailable()}, nil
		case http.StatusUnprocessableEntity:
			return gen.LockProtocolWithSignedCopy422ApplicationProblemPlusJSONResponse(p), nil
		}
		return gen.LockProtocolWithSignedCopy409ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}
	out, err := signedToAPI(signed)
	if err != nil {
		return nil, err
	}
	return gen.LockProtocolWithSignedCopy201JSONResponse(out), nil
}

func (h *Handler) CorrectSignedCopy(ctx context.Context, req gen.CorrectSignedCopyRequestObject) (gen.CorrectSignedCopyResponseObject, error) {
	connected, err := h.storage(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	in, err := readSignedCopy(req.Body)
	if err != nil {
		return nil, err
	}
	signed, err := h.polls.Correct(ctx, req.AssociationId, req.ProtocolId,
		app.SignedCorrection{VersionID: in.versionID, Reason: in.reason, Scan: in.scan, Facts: in.facts}, connected)
	if errors.Is(err, app.ErrSignedProtocolNotFound) {
		return gen.CorrectSignedCopy404ApplicationProblemPlusJSONResponse(
			notFound("no signed protocol with id " + req.ProtocolId.String())), nil
	}
	if p, ok := signedCopyRefusal(err); ok {
		switch p.Status {
		case http.StatusServiceUnavailable:
			return gen.CorrectSignedCopy503ApplicationProblemPlusJSONResponse{StorageUnavailableApplicationProblemPlusJSONResponse: storageUnavailable()}, nil
		case http.StatusUnprocessableEntity:
			return gen.CorrectSignedCopy422ApplicationProblemPlusJSONResponse(p), nil
		}
		return gen.CorrectSignedCopy409ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}
	out, err := signedToAPI(signed)
	if err != nil {
		return nil, err
	}
	return gen.CorrectSignedCopy201JSONResponse(out), nil
}

// signedCheckRefusals are the texts of the refusals of a check, by code.
var signedCheckRefusals = map[string]struct {
	status int
	detail string
}{
	domain.CodeNotReadyForSigning:  {http.StatusConflict, "Перевірити скан можна лише для протоколу, готового до підпису, або підписаного."},
	domain.CodeDocumentUnreadable:  {http.StatusUnprocessableEntity, "У скані не вдалося нічого прочитати. Перевірте, чи це той файл."},
	domain.CodeReadingLimitReached: {http.StatusTooManyRequests, "За добу вичерпано 100 запитів до моделі. Скан не перевірено."},
	domain.CodeReadingUnavailable:  {http.StatusServiceUnavailable, "Зараз скан не вдається перевірити. Спробуйте пізніше."},
	domain.CodeReadingTimeout:      {http.StatusServiceUnavailable, "Модель не встигла перевірити скан."},
	domain.CodeReadingRefused:      {http.StatusServiceUnavailable, "Перевірка сканів зараз не працює, повторна спроба не допоможе."},
}

func (h *Handler) CheckSignedCopy(ctx context.Context, req gen.CheckSignedCopyRequestObject) (gen.CheckSignedCopyResponseObject, error) {
	in, err := readSignedCopy(req.Body)
	if err != nil {
		return nil, err
	}
	check, err := h.polls.Check(ctx, req.AssociationId, req.ProtocolId, in.scan)
	if errors.Is(err, app.ErrProtocolNotFound) {
		return gen.CheckSignedCopy404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no protocol with id " + req.ProtocolId.String()),
		}, nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		if r, known := signedCheckRefusals[de.Code]; known {
			p := gen.Problem{Type: "about:blank", Title: http.StatusText(r.status), Status: r.status, Code: &de.Code, Detail: &r.detail}
			switch r.status {
			case http.StatusConflict:
				return gen.CheckSignedCopy409ApplicationProblemPlusJSONResponse(p), nil
			case http.StatusTooManyRequests:
				return gen.CheckSignedCopy429ApplicationProblemPlusJSONResponse(p), nil
			case http.StatusServiceUnavailable:
				return gen.CheckSignedCopy503ApplicationProblemPlusJSONResponse(p), nil
			}
			return gen.CheckSignedCopy422ApplicationProblemPlusJSONResponse(p), nil
		}
	}
	// What is left to refuse is the file.
	if p, ok := signedCopyRefusal(err); ok && p.Status == http.StatusUnprocessableEntity {
		return gen.CheckSignedCopy422ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}
	out := gen.CheckSignedCopy200JSONResponse{Unreadable: make([]gen.SignedCopyCheckKind, len(check.Unreadable))}
	// The generator does not name the item type: grow the list and fill it. An empty one stays a list.
	n := len(check.Differences)
	out.Differences = slices.Grow(out.Differences, n+1)[:n]
	for i, d := range check.Differences {
		out.Differences[i].Kind = gen.SignedCopyCheckKind(d.Kind)
		out.Differences[i].OnScan, out.Differences[i].Expected = d.OnScan, d.Expected
	}
	for i, kind := range check.Unreadable {
		out.Unreadable[i] = gen.SignedCopyCheckKind(kind)
	}
	return out, nil
}
