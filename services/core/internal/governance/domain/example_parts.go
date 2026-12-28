package domain

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The parts of a protocol in the text of an example, found by their partHeadings.
//
// Where what has no place goes, so that the person sees it: before the questions it stays in the layout; after the
// agenda or a question heading and before a part heading it is «Розгляд»; after a vote and before the next heading it
// is «Вирішили». One «Вирішили» for two questions is that of the last one. The vote tables and tallies are left out;
// their words stay in the whole text only.

type part int

const (
	noHeading part = iota
	hTitle
	hAttendance
	hChair
	hSecretary
	hAgenda
	hPreamble
	hQuestion
	hReport
	hMotion
	hVote
	hDecision
	hSignatures
	hClosing
)

var partHeadings = []struct {
	kind part
	re   *regexp.Regexp
}{
	{hTitle, regexp.MustCompile(`^протокол(?: |$)`)},
	{hAttendance, regexp.MustCompile(`^(?:на засіданні )?(?:були )?присутн`)},
	{hChair, regexp.MustCompile(`^головуюч`)},
	{hSecretary, regexp.MustCompile(`^секретар`)},
	{hAgenda, regexp.MustCompile(`^порядок денний`)},
	{hPreamble, regexp.MustCompile(`^розгляд питань`)},
	{hQuestion, regexp.MustCompile(`^(?:питання ?№? ?\d+|(?:по )?(?:першому|другому|третьому|четвертому|п'ятому|шостому|сьомому|восьмому|\d{1,2}(?:-?му)?) (?:питанню|пункту))[.:,]?`)},
	{hReport, regexp.MustCompile(`^(?:розгляд|слухали|доповів|доповіла|доповідач)(?:[ :.,]|$)`)},
	{hMotion, regexp.MustCompile(`^(?:запропонував|запропонувала|запропонували|запропоновано|пропозиція)(?:[ :.,]|$)`)},
	{hVote, regexp.MustCompile(`^(?:результати голосування|підсумки голосування|голосування|голосували)(?:[ :.,]|$)`)},
	{hDecision, regexp.MustCompile(`^(?:вирішили|ухвалили|вирішено|ухвалено)(?:[ :.,]|$)`)},
	{hSignatures, regexp.MustCompile(`^підписи(?:[ :.,]|$)`)},
	{hClosing, regexp.MustCompile(`^засідання (?:закрит|оголош)`)},
}

var (
	motionAtEnd = regexp.MustCompile(`запропонува(?:в|ла) ?:$`)
	voteWords   = regexp.MustCompile(`(?:^|[^\p{L}])(?:за|проти|утрима\p{L}*|голос\p{L}*|рішення|прийнят\p{L}*|піб|п\.і\.б\.|член\p{L}*|підпис\p{L}*)(?:[^\p{L}]|$)`)
	agendaItem  = regexp.MustCompile(`^\d{1,2}[.)]\s*`)
	numbered    = regexp.MustCompile(`№ ?\{[^}]*\}|№ ?_*`)
)

type partLine struct {
	kind       part
	head, rest string // as typed: the heading and what follows it on its line
}

func readPart(line string) partLine {
	s := strings.Trim(plain(line), "*> <")
	lower := strings.ToLower(s)
	for _, h := range partHeadings {
		m := h.re.FindString(lower)
		if m == "" || h.kind == hTitle && utf8.RuneCountInString(s) > 80 {
			continue
		}
		cut := len(s)
		switch h.kind {
		case hTitle, hPreamble, hSignatures, hClosing:
		case hQuestion:
			cut = len(string([]rune(s)[:utf8.RuneCountInString(m)]))
		default:
			if i := strings.IndexByte(s, ':'); i >= 0 && utf8.RuneCountInString(s[:i]) <= 60 {
				cut = i + 1
			} else {
				words, n := strings.Fields(s), len(strings.Fields(m))
				cut = len(strings.Join(words[:min(n, len(words))], " "))
			}
		}
		return partLine{h.kind, s[:cut], strings.TrimSpace(s[cut:])}
	}
	if motionAtEnd.MatchString(lower) && len(strings.Fields(lower)) <= 6 {
		return partLine{hMotion, s, ""}
	}
	return partLine{noHeading, "", s}
}

type question struct {
	name     []string
	sections map[part][]string
	heads    map[part]string
	order    []part // of the parts, as they come
	numbered string // the heading «Питання № N», as typed
}

func newQuestion() *question {
	return &question{sections: map[part][]string{}, heads: map[part]string{}}
}

func (q *question) has(kinds ...part) bool {
	return slices.ContainsFunc(kinds, func(h part) bool { return slices.Contains(q.order, h) })
}

func (q *question) open(h part, head string) {
	if !q.has(h) {
		q.order, q.heads[h] = append(q.order, h), head
	}
}

func words(s string) int { return len(strings.Fields(s)) }

func person(s string) bool {
	return strings.Contains(s, "{особа") || strings.Contains(s, "{доповідач")
}

func continues(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsLower(r)
}

// voteLine reports a line of a vote table or tally.
func voteLine(s string) bool {
	lower := strings.ToLower(s)
	return strings.HasPrefix(s, "|") || words(s) <= 3 || person(s) && words(s) <= 8 || words(s) <= 16 && voteWords.MatchString(lower)
}

// voteTable reports the heading row of a vote table.
func voteTable(s string) bool {
	lower := strings.ToLower(s)
	return strings.HasPrefix(s, "|") && strings.Contains(lower, "проти") && voteWords.MatchString(lower)
}

// splitProtocol makes the layout and the questions of a text whose facts are already variables. It is false when the
// parts are not certain.
func splitProtocol(text string) (*string, []ExampleQuestion, bool) {
	var (
		head, tail []string // of the layout
		agenda     []string
		questions  []*question
		current    *question
		zone       part // where an unheaded line goes
	)
	start := func() {
		current = newQuestion()
		questions = append(questions, current)
	}
	add := func(h part, s string) {
		if s != "" {
			current.sections[h] = append(current.sections[h], s)
		}
	}
	lines := strings.Split(text, "\n")
	for _, raw := range lines {
		line := readPart(raw)
		s := strings.TrimSpace(raw)
		if zone == hSignatures {
			// Only the signatures may follow: anything else would be lost.
			if s != "" && !strings.Contains(s, "_") && !person(s) && words(s) > 5 {
				return nil, nil, false
			}
			continue
		}
		if voteTable(s) {
			line = partLine{hVote, "", s}
		}
		if s == "" {
			switch {
			case current == nil:
				head = append(head, "")
			case zone == hReport || zone == hMotion || zone == hDecision:
				add(zone, "")
			}
			continue
		}
		switch line.kind {
		case hQuestion:
			start()
			current.numbered = line.head
			rest := readPart(line.rest)
			zone = hQuestion
			if rest.kind == hReport || rest.kind == hMotion {
				current.open(rest.kind, rest.head)
				zone = rest.kind
				add(zone, rest.rest)
			} else if line.rest != "" {
				current.name = []string{line.rest}
			}
		case hReport, hMotion:
			// «Розгляд:» and then «Слухали …»: the second is a line of the first.
			if line.kind == hReport && current != nil && current.has(hReport) && !current.has(hVote, hDecision) {
				zone = hReport
				add(zone, s)
				continue
			}
			if current == nil || current.has(hVote, hDecision) || current.has(line.kind) && line.kind == hMotion {
				start()
			}
			current.open(line.kind, line.head)
			zone = line.kind
			add(zone, line.rest)
		case hVote:
			if current == nil || current.has(hVote) && zone != hVote {
				start()
			}
			current.open(hVote, line.head)
			zone = hVote
		case hDecision:
			if current == nil || current.has(hDecision) {
				return nil, nil, false
			}
			current.open(hDecision, line.head)
			zone = hDecision
			add(zone, line.rest)
		case hSignatures:
			tail = append(tail, "", "**"+line.head+"**", "{підписи}")
			zone = hSignatures
		case hClosing:
			tail = append(tail, "", s)
			zone = hClosing
		case hTitle:
			title := strings.TrimSpace(numbered.ReplaceAllString(line.head, ""))
			head = append(head, strings.TrimSpace(">>**"+title+" {номер_протоколу}**<<"))
		case hAttendance:
			head = append(head, line.head, "{список_присутніх}")
			zone = hAttendance
		case hChair:
			head = append(head, strings.TrimSuffix(line.head, ":")+": {головуючий}")
			zone = noHeading
		case hSecretary:
			head = append(head, strings.TrimSuffix(line.head, ":")+": ______________________________")
			zone = noHeading
		case hAgenda:
			head = append(head, line.head, "{порядок_денний}")
			zone = hAgenda
			if line.rest != "" {
				agenda = append(agenda, line.rest)
			}
		case hPreamble:
			head = append(head, s)
			zone = hPreamble
		default:
			switch zone {
			case hAgenda:
				switch n := len(agenda); {
				case agendaItem.MatchString(line.rest):
					agenda = append(agenda, agendaItem.ReplaceAllString(line.rest, ""))
				case n > 0 && continues(line.rest):
					agenda[n-1] += " " + line.rest
				case n == 0:
					agenda = append(agenda, line.rest)
				default: // the items are numbered and this is not one: the question has begun
					start()
					zone = hReport
					add(zone, s)
				}
			case hAttendance:
				if !person(s) && words(s) > 5 {
					head = append(head, s)
				}
			case hPreamble:
				start()
				zone = hReport
				add(zone, s)
			case hQuestion:
				if len(current.name) > 0 && continues(s) {
					current.name = append(current.name, s)
					continue
				}
				zone = hReport
				add(zone, s)
			case hReport, hMotion, hDecision:
				add(zone, s)
			case hVote:
				if !voteLine(s) {
					current.open(hDecision, "")
					zone = hDecision
					add(zone, s)
				}
			case hClosing:
				tail = append(tail, s)
			default:
				head = append(head, s)
			}
		}
	}

	// Certain: every question has a motion, a vote or a decision, something was voted or decided, and no item of the
	// agenda is left without a question.
	if len(questions) == 0 || len(questions) > maxExampleQuestions || len(agenda) > len(questions) {
		return nil, nil, false
	}
	var voted, proposed bool
	out := make([]ExampleQuestion, len(questions))
	for i, q := range questions {
		if !q.has(hMotion, hVote, hDecision) || !q.has(hReport, hMotion, hDecision) {
			return nil, nil, false
		}
		voted = voted || q.has(hVote, hDecision)
		proposed = proposed || q.has(hMotion, hReport)
		name := strings.Join(q.name, " ")
		if name == "" && i < len(agenda) {
			name = agenda[i]
		}
		out[i] = ExampleQuestion{Name: name, Report: sampleText(q, hReport), Motion: sampleText(q, hMotion), Decision: sampleText(q, hDecision)}
		if utf8.RuneCountInString(name) > maxExampleName {
			return nil, nil, false
		}
		for _, t := range []*string{out[i].Report, out[i].Motion, out[i].Decision} {
			if t != nil && utf8.RuneCountInString(*t) > maxSampleText {
				return nil, nil, false
			}
		}
	}
	if !voted || !proposed {
		return nil, nil, false
	}
	return makeLayout(head, questions, tail), out, true
}

func sampleText(q *question, h part) *string {
	s := strings.Trim(strings.Join(q.sections[h], "\n"), "\n")
	if s == "" {
		return nil
	}
	return &s
}

// makeLayout writes the layout of the example's own partHeadings, in the order of its fullest question; nil when what it
// has is not enough for a valid one.
func makeLayout(head []string, questions []*question, tail []string) *string {
	q := questions[0]
	score := func(q *question) (n int) {
		for _, h := range []part{hMotion, hVote, hDecision} {
			if q.has(h) {
				n++
			}
		}
		return n
	}
	for _, other := range questions[1:] {
		if score(other) > score(q) {
			q = other
		}
	}

	var out []string
	dated, requisites := false, false
	for _, line := range head {
		switch {
		case strings.Contains(line, "{код_") || strings.Contains(line, "{адреса") ||
			strings.Contains(line, "{податковий_номер") || strings.Contains(line, "{банківський_рахунок"):
			if !requisites {
				requisites = true
				out = append(out, ">>{реквізити}<<")
			}
			continue
		}
		out = append(out, variable.ReplaceAllStringFunc(line, func(v string) string {
			name := strings.Trim(v, "{}")
			switch {
			case !dated && strings.HasPrefix(name, "дата"):
				dated = true
				return "{" + VarMeetingDate + "}"
			case name != VarMeetingDate && slices.ContainsFunc(LayoutVariables, func(l LayoutVariable) bool { return l.Name == name }):
				return v
			}
			return "______"
		}))
	}

	title := "**Питання № {номер_питання}. {назва_питання}**"
	if strings.HasPrefix(strings.ToLower(q.numbered), "питання") {
		if at := strings.IndexFunc(q.numbered, unicode.IsDigit); at >= 0 {
			title = "**" + q.numbered[:at] + "{номер_питання}. {назва_питання}**"
		}
	}
	out = append(out, "", "{початок_питання}", title)
	for _, h := range q.order {
		if q.heads[h] != "" {
			out = append(out, "", "**"+q.heads[h]+"**")
		}
		out = append(out, map[part]string{
			hReport: "{розгляд}", hMotion: "{запропонував}", hVote: "{таблиця_голосування}", hDecision: "{вирішили}",
		}[h])
	}
	out = append(out, "{кінець_питання}")

	for _, line := range tail {
		if line != "{підписи}" {
			line = variable.ReplaceAllStringFunc(line, func(v string) string {
				if v == "{"+VarAssociationName+"}" {
					return v
				}
				return "______"
			})
		}
		out = append(out, line)
	}
	layout := strings.Trim(strings.Join(out, "\n"), "\n")
	if _, err := ParseLayout(layout); err != nil || utf8.RuneCountInString(layout) > maxExampleLayout {
		return nil
	}
	return &layout
}
