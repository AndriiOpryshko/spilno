package http

import (
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// The parts are read one byte past their limits, which the reader and the service then refuse.
const (
	maxDocxPart = 10<<20 + 1
	maxTextPart = 4*100_000 + 1 // the longest text in UTF-8
	maxIDPart   = 64
)

func (h *Handler) ReadExample(_ context.Context, req gen.ReadExampleRequestObject) (gen.ReadExampleResponseObject, error) {
	var (
		file []byte
		text *string
	)
	err := eachPart(req.Body, func(part *multipart.Part) (err error) {
		switch part.FormName() {
		case "file":
			file, err = io.ReadAll(io.LimitReader(part, maxDocxPart))
		case "text":
			var raw []byte
			raw, err = io.ReadAll(io.LimitReader(part, maxTextPart))
			text = ptr(string(raw))
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	out, err := h.examples.Read(file, text)
	if e, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		p := uploadProblem(&e.Code, e.Fields...)
		p.Detail = ptr("Приклад не вдалося прочитати.")
		return gen.ReadExample422ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}
	res := gen.ReadExample200JSONResponse{
		Recognised: out.Recognised, WholeText: out.WholeText, Layout: out.Layout,
		Questions: questionsToAPI(out.Questions), Facts: make([]gen.ExampleFact, len(out.Facts)),
	}
	for i, f := range out.Facts {
		res.Facts[i] = gen.ExampleFact{Variable: f.Variable, Text: f.Text}
	}
	return res, nil
}

func eachPart(body *multipart.Reader, read func(*multipart.Part) error) error {
	for {
		part, err := body.NextPart()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := read(part); err != nil {
			return err
		}
	}
}

func questionsToAPI(questions []domain.ExampleQuestion) []gen.ExampleQuestion {
	out := make([]gen.ExampleQuestion, len(questions))
	for i, q := range questions {
		out[i] = gen.ExampleQuestion{Name: q.Name, Report: q.Report, Motion: q.Motion, Decision: q.Decision}
	}
	return out
}

func compositionToAPI(c domain.Composition) gen.SampleComposition {
	return gen.SampleComposition{Layout: c.Layout, Questions: questionsToAPI(c.Questions), NewFacts: c.NewFacts}
}

func (h *Handler) ComposeSamples(ctx context.Context, req gen.ComposeSamplesRequestObject) (gen.ComposeSamplesResponseObject, error) {
	// The model is asked between the service's own transactions, as for a proposal.
	b := req.Body
	questions := make([]domain.ExampleQuestion, len(b.Questions))
	for i, q := range b.Questions {
		questions[i] = domain.ExampleQuestion{Name: q.Name, Report: q.Report, Motion: q.Motion, Decision: q.Decision}
	}
	out, err := h.examples.Compose(ctx, req.AssociationId, b.Layout, questions)
	if e, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.ComposeSamples422ApplicationProblemPlusJSONResponse{ValidationFailedApplicationProblemPlusJSONResponse: validationFailed(e.Fields...)}, nil
	}
	if p := compositionRefused(err); p != nil {
		if p.Status == http.StatusTooManyRequests {
			return gen.ComposeSamples429ApplicationProblemPlusJSONResponse(*p), nil
		}
		return gen.ComposeSamples503ApplicationProblemPlusJSONResponse(*p), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.ComposeSamples200JSONResponse(compositionToAPI(out)), nil
}

func (h *Handler) ComposeSamplesFromScan(ctx context.Context, req gen.ComposeSamplesFromScanRequestObject) (gen.ComposeSamplesFromScanResponseObject, error) {
	var (
		up        app.Upload
		confirmed string
	)
	err := eachPart(req.Body, func(part *multipart.Part) (err error) {
		switch part.FormName() {
		case "file":
			up.Name = part.FileName()
			up.Data, err = io.ReadAll(io.LimitReader(part, domain.MaxDocumentSize+1))
		case "whole_file_confirmed":
			var raw []byte
			raw, err = io.ReadAll(io.LimitReader(part, maxIDPart))
			confirmed = string(raw)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	// Nothing of the file leaves without the person's agreement of this time (AC-133).
	if confirmed != "true" {
		return gen.ComposeSamplesFromScan422ApplicationProblemPlusJSONResponse(uploadProblem(nil,
			domain.FieldIssue{Pointer: "/whole_file_confirmed", Detail: "must be true"})), nil
	}
	out, err := h.examples.ComposeScan(ctx, req.AssociationId, up)
	if e, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.ComposeSamplesFromScan422ApplicationProblemPlusJSONResponse(uploadProblem(&e.Code, e.Fields...)), nil
	}
	if p := compositionRefused(err); p != nil {
		if p.Status == http.StatusTooManyRequests {
			return gen.ComposeSamplesFromScan429ApplicationProblemPlusJSONResponse(*p), nil
		}
		return gen.ComposeSamplesFromScan503ApplicationProblemPlusJSONResponse(*p), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.ComposeSamplesFromScan200JSONResponse(compositionToAPI(out)), nil
}

// compositionRefused is the 429 or 503 of a composition; nil for any other error or none.
func compositionRefused(err error) *gen.Problem {
	de, ok := errors.AsType[*domain.DomainError](err)
	if !ok {
		return nil
	}
	status, detail := http.StatusServiceUnavailable, ""
	switch de.Code {
	case domain.CodeReadingLimitReached:
		status, detail = http.StatusTooManyRequests, "За добу вичерпано 100 запитів до моделі. Спробуйте пізніше"
	case domain.CodeReadingUnavailable:
		detail = "Зараз зразки не вдається скласти. Спробуйте пізніше"
	case domain.CodeReadingTimeout:
		detail = "Модель не встигла скласти зразки. Спробуйте ще раз"
	case domain.CodeReadingRefused:
		detail = "Модель зараз не працює, повторна спроба не допоможе"
	default:
		return nil
	}
	return &gen.Problem{Type: "about:blank", Title: http.StatusText(status), Status: status, Code: &de.Code, Detail: &detail}
}

func (h *Handler) KeepExampleFile(ctx context.Context, req gen.KeepExampleFileRequestObject) (gen.KeepExampleFileResponseObject, error) {
	var in app.KeepInput
	var bad []domain.FieldIssue
	err := eachPart(req.Body, func(part *multipart.Part) (err error) {
		name := part.FormName()
		switch name {
		case "file":
			in.Upload.Name = part.FileName()
			in.Upload.Data, err = io.ReadAll(io.LimitReader(part, domain.MaxDocumentSize+1))
		case "template_ids", "layout_id":
			raw, err := io.ReadAll(io.LimitReader(part, maxIDPart))
			if err != nil {
				return err
			}
			id, err := uuid.ParseBytes(raw)
			switch {
			case err != nil:
				bad = append(bad, domain.FieldIssue{Pointer: "/" + name, Detail: "must be a uuid"})
			case name == "layout_id":
				in.Layout = &id
			case len(in.Templates) < domain.MaxDecisionTemplates:
				in.Templates = append(in.Templates, id)
			default:
				bad = append(bad, domain.FieldIssue{Pointer: "/template_ids", Detail: "too many"})
			}
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	if len(bad) > 0 {
		return gen.KeepExampleFile422ApplicationProblemPlusJSONResponse(uploadProblem(nil, bad...)), nil
	}
	if in.StorageConnected, err = h.storage(ctx, req.AssociationId); err != nil {
		return nil, err
	}
	file, err := h.examples.Keep(ctx, req.AssociationId, in)
	if e, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		var code *string
		if e.Code != "" {
			code = &e.Code
		}
		return gen.KeepExampleFile422ApplicationProblemPlusJSONResponse(uploadProblem(code, e.Fields...)), nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		switch de.Code {
		case domain.CodeDriveNotConnected:
			return gen.KeepExampleFile409ApplicationProblemPlusJSONResponse(driveNotConnectedProblem()), nil
		case domain.CodeStorageMoving:
			return gen.KeepExampleFile409ApplicationProblemPlusJSONResponse(storageMovingProblem()), nil
		case domain.CodeStorageUnavailable:
			return gen.KeepExampleFile503ApplicationProblemPlusJSONResponse{StorageUnavailableApplicationProblemPlusJSONResponse: storageUnavailable()}, nil
		}
	}
	if err != nil {
		return nil, err
	}
	return gen.KeepExampleFile201JSONResponse(fileRefToAPI(file)), nil
}
