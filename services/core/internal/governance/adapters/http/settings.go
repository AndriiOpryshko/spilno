package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

func (h *Handler) GetAssociationSettings(ctx context.Context, req gen.GetAssociationSettingsRequestObject) (gen.GetAssociationSettingsResponseObject, error) {
	rec, err := h.settings.Current(ctx, req.AssociationId)
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.GetAssociationSettings409ApplicationProblemPlusJSONResponse(settingsMissingProblem(fields)), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.GetAssociationSettings200JSONResponse(settingsToAPI(rec)), nil
}

func (h *Handler) SaveAssociationSettings(ctx context.Context, req gen.SaveAssociationSettingsRequestObject) (gen.SaveAssociationSettingsResponseObject, error) {
	b := req.Body
	rec, err := h.settings.Save(ctx, req.AssociationId, domain.AssociationSettings{
		MeetingForm: b.MeetingForm, Signers: b.Signers, RegisterStartNumber: int(b.RegisterStartNumber),
	})
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.SaveAssociationSettings422ApplicationProblemPlusJSONResponse(fieldsProblem(fields)), nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok && de.Code == domain.CodeRegisterStartLocked {
		return gen.SaveAssociationSettings409ApplicationProblemPlusJSONResponse{
			Type:   "about:blank",
			Title:  "Conflict",
			Status: http.StatusConflict,
			Code:   ptr(de.Code),
			Detail: ptr("Номер, з якого продовжується реєстр, не змінюється, поки хоч один протокол має номер."),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return gen.SaveAssociationSettings200JSONResponse(settingsToAPI(rec)), nil
}

// settingsMissingProblem is the 409 naming every setting not saved yet (AC-42).
func settingsMissingProblem(e *domain.CodedFieldsError) gen.Problem {
	p := fieldsProblem(e)
	p.Title, p.Status = "Settings missing", http.StatusConflict
	p.Detail = ptr("Заповніть налаштування об'єднання перед першою чернеткою.")
	return p
}

func settingsToAPI(r ports.SettingsRecord) gen.AssociationSettings {
	var author *uuid.UUID
	if r.CreatedByMemberID != uuid.Nil {
		author = &r.CreatedByMemberID
	}
	return gen.AssociationSettings{
		Id:                  r.ID,
		MeetingForm:         r.Settings.MeetingForm,
		Signers:             r.Settings.Signers,
		RegisterStartNumber: int32(r.Settings.RegisterStartNumber),
		NextNumber:          int32(r.NextNumber),
		CreatedByMemberId:   author,
		CreatedAt:           r.CreatedAt,
	}
}
