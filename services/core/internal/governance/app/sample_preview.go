package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
)

// SamplePreview is what previewSample shows: a layout, an unsaved Body or a saved Layout (both nil: the default), and
// the texts of an unsaved sample, all nil for none.
type SamplePreview struct {
	Body                     *string
	Layout                   *uuid.UUID
	Report, Motion, Decision *string
}

// The items of a sample preview: invented, so that no real protocol's words are in it.
var exampleItems = [][4]string{
	{"Про ремонт у під’їзді (приклад)", "Мешканці повідомили про несправність у під’їзді.",
		"Замовити ремонт у підрядника.", "Замовити ремонт і оплатити його з коштів ОСББ."},
	{"Про прибирання території (приклад)", "Надійшла пропозиція прибрати прибудинкову територію.",
		"Провести прибирання силами мешканців.", "Призначити прибирання та повідомити мешканців."},
}

// PreviewSample prints a whole protocol of the association with two invented items, the first one holding the
// sample's texts as typed (AC-122, AC-127). It writes nothing. A broken layout is *domain.CodedFieldsError.
func (s *PollService) PreviewSample(ctx context.Context, association uuid.UUID, in SamplePreview) ([]byte, error) {
	layout, err := s.sampleLayout(ctx, association, in)
	if err != nil {
		return nil, err
	}
	today := kyivday.Today(s.drafts.now())
	out := domain.Printed{MeetingDate: today.Format(time.DateOnly), Layout: layout, MarkLayout: true}
	settings, err := s.drafts.settings.Current(ctx, association)
	var missing *domain.CodedFieldsError
	switch {
	case err == nil:
		out.MeetingForm = settings.Settings.MeetingForm
	case !errors.As(err, &missing) || missing.Code != domain.CodeSettingsMissing: // the form is left out until given
		return nil, err
	}
	if s.requisites == nil {
		return nil, errors.New("the association's requisites are not wired")
	}
	if out.Association, err = s.requisites(ctx, association); err != nil {
		return nil, err
	}
	board, err := s.drafts.board(ctx, association, today)
	if err != nil {
		return nil, err
	}
	out.Chair = domain.PrintedMember{FullName: domain.Unknown}
	for _, e := range board {
		m := domain.PrintedMember{ID: e.ID, FullName: e.Entry.FullName}
		out.Board = append(out.Board, m)
		if e.Entry.Position == domain.PositionHead {
			out.Chair = m
		}
	}

	sample := in.Report != nil || in.Motion != nil || in.Decision != nil
	for i, example := range exampleItems {
		texts := [3]string{example[1], example[2], example[3]}
		var facts []string
		if i == 0 && sample {
			for j, text := range []*string{in.Report, in.Motion, in.Decision} {
				texts[j] = ""
				if text != nil {
					texts[j] = *text
					facts = append(facts, domain.TypedIn(*text)...)
				}
			}
		}
		item := domain.PDFItem{ID: newID(), Subject: &example[0]}
		for j, to := range []*[]domain.Fragment{&item.Texts.Report, &item.Texts.Motion, &item.Texts.Decision} {
			if texts[j] != "" {
				*to = []domain.Fragment{{Text: texts[j]}}
			}
		}
		out.Items = append(out.Items, item.Preview(today, out.Chair.FullName, slices.Clip(facts), false, false))
	}
	pdf, err := s.printer.Print(out)
	if err != nil {
		return nil, fmt.Errorf("sample preview: %w", err)
	}
	return pdf, nil
}

// sampleLayout is the text to show: the unsaved one, checked, else the saved one, else the default.
func (s *PollService) sampleLayout(ctx context.Context, association uuid.UUID, in SamplePreview) (string, error) {
	switch {
	case in.Body != nil:
		_, err := domain.ParseLayout(*in.Body)
		if broken, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
			for i := range broken.Fields {
				broken.Fields[i].Pointer = "/layout_body"
			}
		}
		return *in.Body, err
	case in.Layout != nil:
		l, ok, err := s.layouts.Get(ctx, association, *in.Layout)
		if err == nil && !ok {
			err = &domain.CodedFieldsError{Fields: []domain.FieldIssue{{Pointer: "/layout_id", Detail: "is not a layout of this association"}}}
		}
		return l.Body, err
	}
	return s.layoutOf(ctx, association, nil)
}

// layoutOf is the text a чернетка that picked the layout is printed by: that one, else the default, else the
// standard one (AC-129).
func (s *PollService) layoutOf(ctx context.Context, association uuid.UUID, picked *uuid.UUID) (string, error) {
	if picked != nil {
		// Gone between the read of the protocol and this one: the default, as after the deletion.
		if l, ok, err := s.layouts.Get(ctx, association, *picked); err != nil || ok {
			return l.Body, err
		}
	}
	l, ok, err := s.layouts.Default(ctx, association)
	if err != nil || ok {
		return l.Body, err
	}
	return domain.StandardLayout, nil
}
