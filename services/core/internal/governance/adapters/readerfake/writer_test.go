package readerfake

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

func fakeRequest(comment string) ports.WriteRequest {
	day := time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	card := func(label, kind string, total int64) domain.LabelledDocument {
		return domain.LabelledDocument{Label: label, Link: "link-" + strings.ToLower(label), Card: domain.DocumentCard{
			Kind: &kind, Number: new("14"), DocumentDate: &day, Counterparty: new("ТОВ «Приклад»"),
			VAT: domain.Amount{Kopiyky: new(total / 6)}, Total: domain.Amount{Kopiyky: &total},
		}}
	}
	return ports.WriteRequest{Comment: comment, Documents: []domain.LabelledDocument{card("D1", "invoice", 600000), card("D2", "estimate", 1200000)}}
}

// checked runs the fake's answer through the ordinary checks.
func checked(t *testing.T, w *Writer, request ports.WriteRequest) (ports.Written, domain.Proposal, error) {
	t.Helper()
	written, err := w.Write(context.Background(), request)
	if err != nil {
		return written, domain.Proposal{}, err
	}
	proposal, err := domain.CheckAnswer(written.Answer, domain.ProposalSource{
		Documents: request.Documents, Templates: request.Templates, Comment: request.Comment, Rounds: request.Rounds,
	})
	return written, proposal, err
}

func kinds(p domain.Proposal) (out []domain.RemarkKind) {
	for _, q := range p.Questions {
		for _, r := range q.Remarks {
			out = append(out, r.Kind)
		}
	}
	return out
}

func TestWriterDefault(t *testing.T) {
	w := NewWriter()
	request := fakeRequest("Насос не працює")
	written, got, err := checked(t, w, request)
	if err != nil || len(kinds(got)) != 0 || len(got.Questions) != 1 || !slices.Equal(got.Clarifications, []string{whoPays}) || got.TemplateID != nil {
		t.Fatalf("%+v, %v", got, err)
	}
	if !slices.ContainsFunc(got.Questions[0].Texts.Decision, func(f domain.Fragment) bool { return f.Computed != nil && len(f.Computed.Terms) == 2 }) {
		t.Errorf("no sum of totals: %+v", got.Questions[0].Texts.Decision)
	}

	// A refinement puts the answer where «___» was.
	request.Earlier = &ports.EarlierProposal{Questions: written.Answer.Questions, Clarifications: written.Answer.Clarifications}
	request.Rounds = []domain.PersonRound{{Answers: []domain.PersonAnswer{{Question: whoPays, Answer: "з фонду"}}}}
	_, got, err = checked(t, w, request)
	if err != nil || len(got.Clarifications) != 0 {
		t.Fatalf("%+v, %v", got, err)
	}
	var text strings.Builder
	for _, f := range got.Questions[0].Texts.Decision {
		text.WriteString(f.Text)
	}
	if !strings.Contains(text.String(), "Кошти: з фонду") || strings.Contains(text.String(), "___") || w.Calls() != 2 {
		t.Errorf("decision = %q after %d calls", text.String(), w.Calls())
	}

	request = fakeRequest("Двома рішеннями окремо")
	request.Templates = []domain.LabelledTemplate{{Label: "T1", Template: domain.DecisionTemplate{ID: [16]byte{9}, SharePart: new(int64(1)), ShareWhole: new(int64(4))}}}
	_, got, err = checked(t, w, request)
	// «Двома» is the person's own number word, typed into the report.
	if err != nil || len(got.Questions) != 2 || *got.TemplateID != [16]byte{9} || len(got.Clarifications) != 0 ||
		slices.ContainsFunc(kinds(got), func(k domain.RemarkKind) bool { return k != domain.RemarkInDescription }) {
		t.Errorf("%+v, %v", got, err)
	}
}

func TestWriterScenarios(t *testing.T) {
	for scenario, want := range map[string]domain.RemarkKind{
		"typed_facts": domain.RemarkNowhere, "bad_reference": domain.RemarkBadReference, "orders": domain.RemarkBadReference,
	} {
		_, got, err := checked(t, NewWriter(), fakeRequest("spilno-fake:"+scenario))
		if err != nil || !slices.Contains(kinds(got), want) {
			t.Errorf("%s: %v %v", scenario, kinds(got), err)
		}
		for _, f := range got.Questions[0].Texts.All() {
			if strings.Contains(f.Text, "spilno-fake") {
				t.Errorf("%s: the marker is in the text", scenario)
			}
		}
	}
	if _, _, err := checked(t, NewWriter(), fakeRequest("spilno-fake:eleven_questions")); !errors.Is(err, domain.ErrMalformedAnswer) {
		t.Errorf("eleven questions: %v", err)
	}
	for scenario, class := range map[string]ports.ReadErrorClass{
		"malformed": ports.ReadMalformed, "refused": ports.ReadRefused, "limit": ports.ReadLimit, "provider": ports.ReadProvider, "slow": ports.ReadTimeout,
	} {
		request := fakeRequest("")
		request.Files = []ports.WriteFile{{Label: "D1", Data: []byte("x spilno-fake:" + scenario)}}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		_, err := NewWriter().Write(ctx, request)
		cancel()
		if failed, ok := errors.AsType[*ports.ReadError](err); !ok || failed.Class != class {
			t.Errorf("%s: %v", scenario, err)
		}
	}
	w := NewWriter()
	w.SetHook(func(context.Context, ports.Written) (ports.Written, error) { return ports.Written{InputTokens: 7}, nil })
	if got, err := w.Write(context.Background(), ports.WriteRequest{}); err != nil || got.InputTokens != 7 {
		t.Errorf("hook: %+v, %v", got, err)
	}
	// Nothing but a comment: still a proposal.
	if _, _, err := checked(t, NewWriter(), ports.WriteRequest{Comment: "Прибрати двір"}); err != nil {
		t.Error(err)
	}
}

func TestWriterInWords(t *testing.T) {
	for comment, want := range map[string]bool{"Суми Словами": true, "Насос": false} {
		_, got, err := checked(t, NewWriter(), fakeRequest(comment))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range got.Questions[0].Texts.Decision {
			sum := f.Computed != nil || f.Field == domain.FieldTotal
			if f.InWords != (want && sum) {
				t.Errorf("%q: %+v", comment, f)
			}
		}
	}
}

func TestWriterAnswersWithATable(t *testing.T) {
	table := func(p domain.Proposal) (rows []int) {
		var pieces []domain.PrintedPiece
		for _, f := range p.Questions[0].Texts.Decision {
			piece := domain.PrintedPiece{Text: f.Text}
			if f.Text == "" {
				piece = domain.PrintedPiece{Text: "v", Value: &f}
			}
			pieces = append(pieces, piece)
		}
		for _, b := range domain.SplitTables(pieces) {
			for _, r := range b.Rows {
				rows = append(rows, len(r))
			}
		}
		return rows
	}
	w := NewWriter()
	request := fakeRequest("Оплатити, додайте таблицю")
	written, got, err := checked(t, w, request)
	if err != nil || !slices.Equal(table(got), []int{2, 2, 2}) || len(kinds(got)) != 0 {
		t.Fatalf("%v %+v, %v", table(got), got, err)
	}
	// A refinement keeps the one table.
	request.Earlier = &ports.EarlierProposal{Questions: written.Answer.Questions}
	request.Rounds = []domain.PersonRound{{Change: "коротше"}}
	if _, got, err = checked(t, w, request); err != nil || !slices.Equal(table(got), []int{2, 2, 2}) {
		t.Fatalf("%v, %v", table(got), err)
	}
}

// The fake follows a sample: its words, references for the known variables, «___» for the rest and for old facts,
// which the switch puts back.
func TestWriterBySample(t *testing.T) {
	request := fakeRequest("")
	request.Templates = []domain.LabelledTemplate{{Label: "T1", Template: domain.DecisionTemplate{
		Name: "Зразок", Decision: "Оплатити {сума_рахунка} з причини {причина}, як минулого разу 7 777,00 грн.",
	}}}
	for comment, want := range map[string]string{"": "разу ___", "spilno-fake:old_facts": "разу 7 777,00"} {
		request.Comment = comment
		_, p, err := checked(t, NewWriter(), request)
		if err != nil {
			t.Fatal(err)
		}
		var text strings.Builder
		sums := 0
		for _, f := range p.Questions[0].Texts.Decision {
			text.WriteString(f.Text)
			if f.Field == domain.FieldTotal {
				sums++
			}
		}
		got := text.String()
		if sums != 1 || !strings.HasPrefix(got, "Оплатити ") || !strings.Contains(got, "з причини ___") || !strings.Contains(got, want) {
			t.Errorf("%q: %d sums, %q", comment, sums, got)
		}
	}
}
