package gemini

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"google.golang.org/genai"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// maxProposalTokens is twice a reading's: ten questions of three texts, and the thinking counts too.
const maxProposalTokens = 32768

var _ ports.DecisionWriter = (*Reader)(nil)

// Write sends the files with their labels and the rest as one JSON text, and returns the answer unchecked. Every
// failure is a *ports.ReadError.
func (r *Reader) Write(ctx context.Context, request ports.WriteRequest) (ports.Written, error) {
	// json.Marshal escapes every value, so that no data leaves its place.
	data, err := json.Marshal(dataOf(request))
	if err != nil {
		return ports.Written{}, &ports.ReadError{Class: ports.ReadRequest}
	}
	var parts []*genai.Part
	for _, f := range request.Files {
		parts = append(parts, genai.NewPartFromText("Файл документа "+f.Label), genai.NewPartFromBytes(f.Data, f.MediaType))
	}
	parts = append(parts, genai.NewPartFromText(string(data)))

	answer, err := r.ask(ctx, parts, writerInstruction, writerSchema(), maxProposalTokens)
	if err != nil {
		return ports.Written{}, err
	}
	out := ports.Written{InputTokens: answer.in, OutputTokens: answer.out}
	if err := json.Unmarshal([]byte(answer.text), &out.Answer); err != nil {
		return ports.Written{}, answer.failed(ports.ReadMalformed)
	}
	return out, nil
}

type sentData struct {
	MeetingDate *string              `json:"meeting_date"`
	Documents   []sentDocument       `json:"documents"`
	Item        sentItem             `json:"item"`
	Templates   []sentTemplate       `json:"templates"`
	Earlier     *sentEarlier         `json:"earlier_proposal,omitempty"`
	Rounds      []domain.PersonRound `json:"rounds,omitempty"`
}

type sentDocument struct {
	Label            string  `json:"label"`
	Kind             *string `json:"kind"`
	Number           *string `json:"number"`
	Date             *string `json:"date"`
	Counterparty     *string `json:"counterparty"`
	CounterpartyCode *string `json:"counterparty_code"`
	Subject          *string `json:"subject"`
	DueText          *string `json:"due_text"`
	Description      *string `json:"description"`
	Net              *string `json:"net"`
	VAT              *string `json:"vat"`
	Total            *string `json:"total"`
}

type sentItem struct {
	Name     string         `json:"name"`
	Comment  string         `json:"comment"`
	Report   []domain.Piece `json:"report"`
	Motion   []domain.Piece `json:"motion"`
	Decision []domain.Piece `json:"decision"`
}

type sentTemplate struct {
	Label        string  `json:"label"`
	Name         string  `json:"name"`
	Context      string  `json:"context"`
	BuildingArea *string `json:"building_area_m2"`
	TotalArea    *string `json:"all_buildings_area_m2"`
	BasisNumber  *string `json:"basis_number"`
	BasisDate    *string `json:"basis_date"`
}

type sentEarlier struct {
	Template       *string              `json:"template"` // T1, null when it used none or it is not sent
	Questions      []domain.RawQuestion `json:"questions"`
	Clarifications []string             `json:"clarifications"`
}

// dataOf picks, field by field, what may leave.
func dataOf(request ports.WriteRequest) sentData {
	date := func(t *time.Time) *string {
		if t == nil {
			return nil
		}
		return new(t.Format(time.DateOnly))
	}
	// hundredths prints kopiyky as hryvnias and hundredths of m² as m².
	hundredths := func(v *int64) *string {
		if v == nil {
			return nil
		}
		return new(fmt.Sprintf("%d.%02d", *v/100, *v%100))
	}
	out := sentData{
		MeetingDate: date(request.MeetingDate),
		Documents:   []sentDocument{},
		Item: sentItem{
			Name: request.Name, Comment: request.Comment,
			Report: request.Report, Motion: request.Motion, Decision: request.Decision,
		},
		Templates: []sentTemplate{},
		Rounds:    request.Rounds,
	}
	for _, d := range request.Documents {
		c := d.Card
		out.Documents = append(out.Documents, sentDocument{
			Label: d.Label, Kind: c.Kind, Number: c.Number, Date: date(c.DocumentDate), Counterparty: c.Counterparty,
			CounterpartyCode: c.CounterpartyCode, Subject: c.Subject, DueText: c.DueText, Description: c.Description,
			Net: hundredths(c.Net.Kopiyky), VAT: hundredths(c.VAT.Kopiyky), Total: hundredths(c.Total.Kopiyky),
		})
	}
	for _, t := range request.Templates {
		out.Templates = append(out.Templates, sentTemplate{
			Label: t.Label, Name: t.Template.Name, Context: t.Template.Context,
			BuildingArea: hundredths(t.Template.SharePart), TotalArea: hundredths(t.Template.ShareWhole),
			BasisNumber: t.BasisNumber, BasisDate: date(t.BasisDate),
		})
	}
	if e := request.Earlier; e != nil {
		out.Earlier = &sentEarlier{Questions: e.Questions, Clarifications: e.Clarifications}
		if e.Template != "" {
			out.Earlier.Template = &e.Template
		}
	}
	return out
}
