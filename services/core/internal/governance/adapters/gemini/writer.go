package gemini

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"google.golang.org/genai"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// maxProposalTokens is twice a reading's: ten questions of three texts, and the thinking counts too.
const maxProposalTokens = 32768

// proposalThinking: a person waits for the answer within the deadline, and Google names LOW for such work. A reading
// keeps the model's default, since readings are not measured.
const proposalThinking = genai.ThinkingLevelLow

// wireAnswer is a proposal as the model writes it, and wireQuestion also as we send the earlier one.
type wireAnswer struct {
	Template       string         `json:"template"` // T1; null reads as ""
	Questions      []wireQuestion `json:"questions"`
	Clarifications []string       `json:"clarifications"`
}

type wireQuestion struct {
	Documents []string `json:"documents"`
	Name      string   `json:"name,omitempty"`
	Report    string   `json:"report"`
	Motion    string   `json:"motion"`
	Decision  string   `json:"decision"`
}

// errTooLong carries nothing of the answer.
var errTooLong = errors.New("a text of the answer is too long")

func decodeAnswer(data []byte) (domain.RawAnswer, error) {
	var wire wireAnswer
	if err := json.Unmarshal(data, &wire); err != nil {
		return domain.RawAnswer{}, err
	}
	out := domain.RawAnswer{Template: wire.Template, Clarifications: wire.Clarifications}
	for _, q := range wire.Questions {
		for _, text := range []string{q.Report, q.Motion, q.Decision} {
			if utf8.RuneCountInString(text) > maxTextRunes {
				return domain.RawAnswer{}, errTooLong
			}
		}
		out.Questions = append(out.Questions, domain.RawQuestion{
			Documents: q.Documents, Name: q.Name,
			Report: parseText(q.Report), Motion: parseText(q.Motion), Decision: parseText(q.Decision),
		})
	}
	return out, nil
}

func wireQuestions(questions []domain.RawQuestion) []wireQuestion {
	out := []wireQuestion{}
	for _, q := range questions {
		out = append(out, wireQuestion{
			Documents: q.Documents, Name: q.Name,
			Report: formatText(q.Report), Motion: formatText(q.Motion), Decision: formatText(q.Decision),
		})
	}
	return out
}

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

	answer, err := r.ask(ctx, parts, instructionFor(request), writerSchema(), maxProposalTokens,
		&genai.ThinkingConfig{ThinkingLevel: proposalThinking})
	if err != nil {
		return ports.Written{}, err
	}
	out := ports.Written{InputTokens: answer.in, OutputTokens: answer.out}
	if out.Answer, err = decodeAnswer([]byte(answer.text)); err != nil {
		return ports.Written{}, answer.failed(ports.ReadMalformed)
	}
	return out, nil
}

// instructionFor adds the rules of samples only when a template sent has texts.
func instructionFor(request ports.WriteRequest) string {
	for _, t := range request.Templates {
		if t.Template.Report != "" || t.Template.Motion != "" || t.Template.Decision != "" {
			return writerInstruction + sampleInstruction
		}
	}
	return writerInstruction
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
	Name     string `json:"name"`
	Comment  string `json:"comment"`
	Report   string `json:"report"`
	Motion   string `json:"motion"`
	Decision string `json:"decision"`
}

type sentTemplate struct {
	Label   string `json:"label"`
	Name    string `json:"name"`
	Context string `json:"context"`
	// The sample's texts, absent for a template without them, whose request is the one of before (AC-131).
	Report       string  `json:"report,omitempty"`
	Motion       string  `json:"motion,omitempty"`
	Decision     string  `json:"decision,omitempty"`
	BuildingArea *string `json:"building_area_m2"`
	TotalArea    *string `json:"all_buildings_area_m2"`
	BasisNumber  *string `json:"basis_number"`
	BasisDate    *string `json:"basis_date"`
}

type sentEarlier struct {
	Template       *string        `json:"template"` // T1, null when it used none or it is not sent
	Questions      []wireQuestion `json:"questions"`
	Clarifications []string       `json:"clarifications"`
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
			Report: formatText(request.Report), Motion: formatText(request.Motion), Decision: formatText(request.Decision),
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
			Report: t.Template.Report, Motion: t.Template.Motion, Decision: t.Template.Decision,
			BuildingArea: hundredths(t.Template.SharePart), TotalArea: hundredths(t.Template.ShareWhole),
			BasisNumber: t.BasisNumber, BasisDate: date(t.BasisDate),
		})
	}
	if e := request.Earlier; e != nil {
		out.Earlier = &sentEarlier{Questions: wireQuestions(e.Questions), Clarifications: e.Clarifications}
		if e.Template != "" {
			out.Earlier.Template = &e.Template
		}
	}
	return out
}
