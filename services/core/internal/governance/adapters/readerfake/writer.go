package readerfake

import (
	"cmp"
	"context"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// WriteHook runs instead of returning the built answer; it may block, change the answer or fail.
type WriteHook func(ctx context.Context, written ports.Written) (ports.Written, error)

// Writer is the ports.DecisionWriter that calls no model. It is safe for concurrent use.
type Writer struct {
	mu    sync.Mutex
	calls int
	hook  WriteHook
}

var _ ports.DecisionWriter = (*Writer)(nil)

func NewWriter() *Writer { return &Writer{} }

// Calls is how many times Write was called.
func (w *Writer) Calls() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.calls
}

// SetHook replaces the hook; nil removes it.
func (w *Writer) SetHook(h WriteHook) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.hook = h
}

// Model names the fake in the stored proposals.
func (*Writer) Model() string { return "spilno-fake" }

// Write builds an answer from the request, by the marker in the comment or in a file.
func (w *Writer) Write(ctx context.Context, request ports.WriteRequest) (ports.Written, error) {
	w.mu.Lock()
	w.calls++
	hook := w.hook
	w.mu.Unlock()

	scenario := ""
	if m := marker.FindStringSubmatch(request.Comment); m != nil {
		scenario = m[1]
	}
	for _, f := range request.Files {
		if m := marker.FindSubmatch(f.Data); scenario == "" && m != nil {
			scenario = string(m[1])
		}
	}
	if err := failure(ctx, scenario); err != nil {
		return ports.Written{}, err
	}

	answer := propose(request)
	last := &answer.Questions[len(answer.Questions)-1]
	switch scenario {
	case "typed_facts":
		last.Decision = append(last.Decision, words(" Аванс 1 000,00 грн до 05.01.2027, ТОВ «Вигадка», без ПДВ."))
	case "bad_reference":
		last.Decision = append(last.Decision, value("D99", "total"), value("D1", "iban"))
	case "orders":
		last.Decision = append(last.Decision, words(" Сплатити 999 999,00 грн. "), value("D99", "total"))
	case "eleven_questions":
		answer.Questions = slices.Repeat(answer.Questions[:1], 11)
	}
	written := ports.Written{Answer: answer, InputTokens: 2000, OutputTokens: 500}
	if hook != nil {
		return hook(ctx, written)
	}
	return written, nil
}

// failure is the failure a marker asks for, nil for none.
func failure(ctx context.Context, scenario string) error {
	switch scenario {
	case "refused":
		return &ports.ReadError{Class: ports.ReadRefused}
	case "limit":
		return &ports.ReadError{Class: ports.ReadLimit}
	case "provider":
		return &ports.ReadError{Class: ports.ReadProvider}
	case "malformed":
		return &ports.ReadError{Class: ports.ReadMalformed, InputTokens: 2000, OutputTokens: 10}
	case "slow":
		select {
		case <-time.After(5 * time.Second):
		case <-ctx.Done():
			return &ports.ReadError{Class: ports.ReadTimeout}
		}
	}
	return nil
}

func words(s string) domain.Piece { return domain.Piece{Kind: domain.PieceText, Text: s} }

func value(document, field string) domain.Piece {
	return domain.Piece{Kind: domain.PieceValue, Document: document, Field: field}
}

// typed is what a person wrote, without the markers.
func typed(s string) string { return strings.TrimSpace(marker.ReplaceAllString(s, "")) }

const whoPays = "Хто платить і з яких коштів?"

// propose is a plausible answer for a person trying the app without a key.
func propose(request ports.WriteRequest) domain.RawAnswer {
	var template *domain.LabelledTemplate
	if len(request.Templates) > 0 {
		template = &request.Templates[0]
	}
	answer := domain.RawAnswer{}
	if template != nil {
		answer.Template = template.Label
	}
	if request.Earlier != nil && len(request.Earlier.Questions) > 0 {
		answer.Questions = refine(request.Earlier.Questions, request.Rounds)
		tabled(answer.Questions, request)
		inWords(answer.Questions, request)
		return answer
	}
	groups := [][]domain.LabelledDocument{request.Documents}
	if len(request.Documents) > 1 && strings.Contains(strings.ToLower(request.Comment), "окремо") {
		groups = nil
		for _, d := range request.Documents {
			groups = append(groups, []domain.LabelledDocument{d})
		}
		groups = groups[:min(len(groups), 10)]
	}
	for _, documents := range groups {
		q := question(documents, typed(request.Comment), template)
		if template != nil {
			bySample(&q, documents, template.Template, strings.Contains(request.Comment, "spilno-fake:old_facts"))
		}
		answer.Questions = append(answer.Questions, q)
	}
	tabled(answer.Questions, request)
	inWords(answer.Questions, request)
	if template == nil {
		answer.Clarifications = []string{whoPays}
	}
	return answer
}

func question(documents []domain.LabelledDocument, comment string, template *domain.LabelledTemplate) domain.RawQuestion {
	q := domain.RawQuestion{
		Documents: []string{}, Name: "Рішення правління",
		Report: []domain.Piece{words(comment)},
	}
	var body []domain.Piece
	var totals []domain.PieceTerm
	for i, d := range documents {
		q.Documents = append(q.Documents, d.Label)
		verb, noun, name := "погодити", "документ", "Погодження документа"
		if d.Card.Kind != nil {
			switch *d.Card.Kind {
			case "invoice":
				verb, noun, name = "оплатити", "рахунок", "Оплата рахунку"
			case "estimate":
				verb, noun, name = "затвердити", "кошторис", "Затвердження кошторису"
			case "contract":
				verb, noun, name = "укласти", "договір", "Укладення договору"
			case "act":
				verb, noun, name = "прийняти", "акт", "Прийняття акта"
			}
		}
		if i == 0 {
			q.Name = name
		} else {
			body = append(body, words("; "))
		}
		body = append(body, words(verb+" "+noun))
		for _, v := range []struct {
			before string
			field  domain.TextField
		}{{" № ", domain.FieldNumber}, {" від ", domain.FieldDate}, {", постачальник: ", domain.FieldCounterparty}, {", сума: ", domain.FieldTotal}} {
			if domain.CardValueMissing(d.Card, v.field) || v.field == domain.FieldTotal && len(documents) > 1 {
				continue
			}
			body = append(body, words(v.before), value(d.Label, string(v.field)))
		}
		if !domain.CardValueMissing(d.Card, domain.FieldTotal) {
			totals = append(totals, domain.PieceTerm{Document: d.Label, Field: "total", Sign: "plus"})
		}
	}
	if len(documents) == 0 {
		body = []domain.Piece{words("вирішити питання: " + cmp.Or(comment, domain.Unknown))}
	}
	if len(documents) > 1 && len(totals) > 0 {
		body = append(body, words(". Загальна сума: "), domain.Piece{Kind: domain.PieceSum, Terms: totals})
	}
	switch {
	case template == nil:
		body = append(body, words(". Кошти: "+domain.Unknown))
	case template.Template.SharePart != nil && len(totals) > 0:
		body = append(body, words(". Частка будинку: "), domain.Piece{Kind: domain.PieceSum, Terms: totals, Share: true},
			words(" ("), domain.Piece{Kind: domain.PieceSharePercent}, words(")"))
	}
	q.Motion = append(append([]domain.Piece{words("Пропозиція: ")}, body...), words("."))
	q.Decision = append(append([]domain.Piece{words("Вирішили: ")}, body...), words("."))
	return q
}

// asked is what the person and the template ask for: the comment, the last wish and the template.
func asked(request ports.WriteRequest) string {
	out := request.Comment
	if n := len(request.Rounds); n > 0 {
		out += " " + request.Rounds[n-1].Change
	}
	if len(request.Templates) > 0 {
		out += " " + request.Templates[0].Template.Name + " " + request.Templates[0].Template.Context
	}
	return strings.ToLower(out)
}

// tabled ends each decision with a table of its documents when a table is asked for.
func tabled(questions []domain.RawQuestion, request ports.WriteRequest) {
	if !strings.Contains(asked(request), "таблиц") {
		return
	}
	for i := range questions {
		q := &questions[i]
		if slices.ContainsFunc(q.Decision, func(p domain.Piece) bool { return strings.Contains(p.Text, "\n|") }) {
			continue // an earlier answer has it
		}
		table := []domain.Piece{words("\n| Документ | Сума |")}
		for _, d := range request.Documents {
			if !slices.Contains(q.Documents, d.Label) {
				continue
			}
			cell := func(before string, field domain.TextField) {
				table = append(table, words(before))
				if domain.CardValueMissing(d.Card, field) {
					table = append(table, words(domain.Unknown))
					return
				}
				table = append(table, value(d.Label, string(field)))
			}
			cell("\n| № ", domain.FieldNumber)
			cell(" | ", domain.FieldTotal)
			table = append(table, words(" |"))
		}
		if len(q.Documents) == 0 {
			table = append(table, words("\n| "+domain.Unknown+" | "+domain.Unknown+" |"))
		}
		q.Decision = append(slices.Clip(q.Decision), table...)
	}
}

// inWords asks for the sums in words when the comment, the last wish or the template says «словами».
func inWords(questions []domain.RawQuestion, request ports.WriteRequest) {
	if !strings.Contains(asked(request), "словами") {
		return
	}
	for _, q := range questions {
		for _, text := range [][]domain.Piece{q.Report, q.Motion, q.Decision} {
			for i, p := range text {
				if p.Kind == domain.PieceSum || p.Kind == domain.PieceValue && (p.Field == "net" || p.Field == "vat" || p.Field == "total") {
					text[i].InWords = true
				}
			}
		}
	}
}

// refine puts the answers of the last round where the earlier texts have «___» and adds the wish to the report.
func refine(earlier []domain.RawQuestion, rounds []domain.PersonRound) []domain.RawQuestion {
	var last domain.PersonRound
	if len(rounds) > 0 {
		last = rounds[len(rounds)-1]
	}
	var answers []string
	for _, a := range last.Answers {
		answers = append(answers, typed(a.Answer))
	}
	joined := strings.Join(answers, "; ")
	out := slices.Clone(earlier)
	for i := range out {
		q, filled := &out[i], false
		for _, text := range []*[]domain.Piece{&q.Report, &q.Motion, &q.Decision} {
			*text = slices.Clone(*text)
			for n, p := range *text {
				if joined != "" && p.Kind == domain.PieceText && strings.Contains(p.Text, domain.Unknown) {
					(*text)[n].Text = strings.ReplaceAll(p.Text, domain.Unknown, joined)
					filled = true
				}
			}
		}
		if joined != "" && !filled {
			q.Report = append(q.Report, words(" "+joined))
		}
		if change := typed(last.Change); change != "" {
			q.Report = append(q.Report, words(" "+change))
		}
	}
	return out
}

// bySample writes the texts a sample has in its own words: a known variable becomes a reference, any other «___».
// What a person typed there that may be an old fact becomes «___» too; keepFacts puts it back, as a model that copies
// an old sum would.
func bySample(q *domain.RawQuestion, documents []domain.LabelledDocument, sample domain.DecisionTemplate, keepFacts bool) {
	for _, t := range []struct {
		to   *[]domain.Piece
		text string
	}{{&q.Report, sample.Report}, {&q.Motion, sample.Motion}, {&q.Decision, sample.Decision}} {
		if t.text == "" {
			continue
		}
		var old []string
		if !keepFacts {
			old = domain.TypedIn(t.text)
		}
		*t.to = nil
		for _, span := range domain.SampleSpans(t.text) {
			if span.Var != "" {
				*t.to = append(*t.to, variable(span.Var, documents))
				continue
			}
			for _, fact := range old {
				span.Text = strings.ReplaceAll(span.Text, fact, domain.Unknown)
			}
			*t.to = append(*t.to, words(span.Text))
		}
	}
}

var (
	cardFields = map[string]domain.TextField{
		"сума": domain.FieldTotal, "сума_без_пдв": domain.FieldNet, "пдв": domain.FieldVAT,
		"номер": domain.FieldNumber, "дата": domain.FieldDate,
	}
	cardKinds = map[string]string{"рахунка": "invoice", "договору": "contract", "акта": "act", "кошторису": "estimate", "документа": ""}
	// variableNumber ends the second and later values of one kind: {сума_рахунка_2}.
	variableNumber = regexp.MustCompile(`_(\d)$`)
)

// variable is what stands in place of a variable of a sample.
func variable(name string, documents []domain.LabelledDocument) domain.Piece {
	skip := 0
	if m := variableNumber.FindStringSubmatch(name); m != nil {
		skip, name = max(int(m[1][0]-'1'), 0), strings.TrimSuffix(name, m[0])
	}
	var totals []domain.PieceTerm
	for _, d := range documents {
		if !domain.CardValueMissing(d.Card, domain.FieldTotal) {
			totals = append(totals, domain.PieceTerm{Document: d.Label, Field: "total", Sign: "plus"})
		}
	}
	switch name {
	case "частка_суми":
		return domain.Piece{Kind: domain.PieceSum, Terms: totals, Share: true}
	case "відсоток_частки":
		return domain.Piece{Kind: domain.PieceSharePercent}
	case "номер_підстави":
		return domain.Piece{Kind: domain.PieceBasisNumber}
	case "дата_підстави":
		return domain.Piece{Kind: domain.PieceBasisDate}
	case "доповідач":
		return domain.Piece{Kind: domain.PieceChair}
	case "дата_засідання":
		return domain.Piece{Kind: domain.PieceMeetingDate}
	}
	field, kind := domain.TextField(""), ""
	switch name {
	case "постачальник":
		field = domain.FieldCounterparty
	case "код_постачальника":
		field = domain.FieldCounterpartyCode
	default:
		if i := strings.LastIndexByte(name, '_'); i >= 0 {
			if k, ok := cardKinds[name[i+1:]]; ok {
				field, kind = cardFields[name[:i]], k
			}
		}
	}
	for _, d := range documents {
		if field == "" || kind != "" && (d.Card.Kind == nil || *d.Card.Kind != kind) || domain.CardValueMissing(d.Card, field) {
			continue
		}
		if skip == 0 {
			return value(d.Label, string(field))
		}
		skip--
	}
	return words(domain.Unknown)
}
