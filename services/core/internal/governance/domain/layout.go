package domain

import (
	"regexp"
	"slices"
	"strings"
)

// A layout is the text a protocol is printed by (ADR-0025): lines with named variables, **bold**, a line between >>
// and << centred, empty lines between paragraphs. It is parsed before any value is put in, so markup and braces in a
// value are never read.

// layoutBeforeSamples is the layout of the PDF made before layouts could be chosen (T49). A round frozen then holds no
// layout and is printed with it, so this text is never edited: to change the standard layout, give StandardLayout a
// text of its own and leave this one. How the printer spaces its lines is part of the same promise.
const layoutBeforeSamples = `>>**{назва_осбб}**<<
>>{реквізити}<<

>>**ПРОТОКОЛ {номер_протоколу}**<<
>>**засідання правління**<<

Дата засідання: {дата_засідання} {форма_засідання}

**Присутні члени правління** (зайвих викреслити):
{список_присутніх}

**Головуючий:** {головуючий}
**Секретар:** ______________________________

**Порядок денний:**
{порядок_денний}

{початок_питання}
**Питання № {номер_питання}. {назва_питання}**

**Розгляд:**
{розгляд}

**Запропонував:**
{запропонував}

**Результати голосування:**
{таблиця_голосування}
Голосували: за ______, проти ______, утрималися ______. Рішення ____________________ (прийнято / не прийнято).

**Вирішили:**
**{вирішили}**
{кінець_питання}

**Підписи членів правління {назва_осбб}:**
{підписи}`

// StandardLayout is the layout that is part of the program.
const StandardLayout = layoutBeforeSamples

// LayoutOrDefault is the text to print p by.
func (p Printed) LayoutOrDefault() string {
	if p.Layout == "" {
		return layoutBeforeSamples
	}
	return p.Layout
}

// The variables of a layout.
const (
	VarAssociationName = "назва_осбб"
	VarRequisites      = "реквізити"
	VarProtocolNumber  = "номер_протоколу"
	VarMeetingDate     = "дата_засідання"
	VarMeetingForm     = "форма_засідання"
	VarAttendance      = "список_присутніх"
	VarChair           = "головуючий"
	VarAgenda          = "порядок_денний"
	VarSignatures      = "підписи"
	VarItemStart       = "початок_питання"
	VarItemEnd         = "кінець_питання"
	VarItemNumber      = "номер_питання"
	VarItemName        = "назва_питання"
	VarReport          = "розгляд"
	VarMotion          = "запропонував"
	VarVoteTable       = "таблиця_голосування"
	VarDecision        = "вирішили"
)

// LayoutVariable says where a variable of a layout may and has to stand.
type LayoutVariable struct {
	Name     string
	Item     bool // only between the markers of the item block; the others only outside it
	Alone    bool // a list, table or block: once, on a line of its own
	Required bool
}

// LayoutVariables is the closed list, in the order missing ones are named.
var LayoutVariables = []LayoutVariable{
	{Name: VarAssociationName, Required: true},
	{Name: VarRequisites},
	{Name: VarProtocolNumber, Required: true},
	{Name: VarMeetingDate, Required: true},
	{Name: VarMeetingForm},
	{Name: VarAttendance, Alone: true, Required: true},
	{Name: VarChair},
	{Name: VarAgenda, Alone: true, Required: true},
	{Name: VarItemStart, Alone: true, Required: true},
	{Name: VarItemEnd, Alone: true, Required: true},
	{Name: VarItemNumber, Item: true},
	{Name: VarItemName, Item: true, Required: true},
	{Name: VarReport, Item: true, Alone: true},
	{Name: VarMotion, Item: true, Alone: true, Required: true},
	{Name: VarVoteTable, Item: true, Alone: true, Required: true},
	{Name: VarDecision, Item: true, Alone: true, Required: true},
	{Name: VarSignatures, Alone: true, Required: true},
}

// The variables of an item's sample that name a value of a card: a field, alone or with the kind of document
// («сума_рахунка»). Any name outside SampleVariables is free.
var (
	SampleCardFields = []string{"сума", "сума_без_пдв", "пдв", "номер", "дата"}
	SampleCardKinds  = []string{"рахунка", "договору", "акта", "кошторису", "документа"}
	SampleVariables  = []string{
		"постачальник", "код_постачальника", "частка_суми", "відсоток_частки", "номер_підстави", "дата_підстави",
		"доповідач", VarMeetingDate,
	}
)

// variable is a variable in a text: Ukrainian letters, digits and _, at most 40 characters.
var variable = regexp.MustCompile(`\{([абвгґдеєжзиіїйклмнопрстуфхцчшщьюяАБВГҐДЕЄЖЗИІЇЙКЛМНОПРСТУФХЦЧШЩЬЮЯ0-9_]{1,40})\}`)

// Layout is a parsed layout: the lines before the item block, those repeated for each item and those after it. The
// markers are not among them.
type Layout struct{ Head, Item, Tail []LayoutLine }

// LayoutLine is a line that holds something.
type LayoutLine struct {
	Spans  []LayoutSpan
	Center bool
	Spaced bool // an empty line stands before it
}

// LayoutSpan is typed text, or a variable when Var is set.
type LayoutSpan struct {
	Text, Var string
	Bold      bool
	Mark      Mark
}

// Has reports whether the variable stands in the line.
func (l LayoutLine) Has(name string) bool {
	return slices.ContainsFunc(l.Spans, func(s LayoutSpan) bool { return s.Var == name })
}

// Block is the variable of a line that holds one list, table or block and nothing else.
func (l LayoutLine) Block() string {
	name := ""
	for _, s := range l.Spans {
		switch {
		case s.Var == "" && strings.TrimSpace(s.Text) == "":
		case name != "" || !alone(s.Var):
			return ""
		default:
			name = s.Var
		}
	}
	return name
}

func alone(name string) bool {
	return slices.ContainsFunc(LayoutVariables, func(v LayoutVariable) bool { return v.Alone && v.Name == name })
}

// ParseLayout reads a layout text. An error is a *CodedFieldsError governance.layout_invalid naming every broken rule
// once, at /body; the layout is then not to be printed.
func ParseLayout(text string) (Layout, error) {
	var (
		out      Layout
		issues   []FieldIssue
		seen     = map[string]bool{}
		reported = map[string]bool{}
		part     = &out.Head
		spaced   bool
	)
	broken := func(rule, name string) {
		detail := rule + " {" + name + "}"
		if !reported[detail] {
			reported[detail] = true
			issues = append(issues, FieldIssue{Pointer: "/body", Detail: detail})
		}
	}
	text = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\v", "\n", "\f", "\n", "\u2028", "\n", "\u2029", "\n").Replace(text)
	for _, raw := range strings.Split(text, "\n") {
		if strings.TrimSpace(raw) == "" {
			spaced = true
			continue
		}
		line := parseLine(raw)
		line.Spaced = spaced
		block := line.Block()
		for _, s := range line.Spans {
			if s.Var == "" {
				continue
			}
			i := slices.IndexFunc(LayoutVariables, func(v LayoutVariable) bool { return v.Name == s.Var })
			if i < 0 {
				broken("unknown", s.Var)
				continue
			}
			v := LayoutVariables[i]
			inside := part == &out.Item
			switch {
			case v.Alone && seen[v.Name]:
				broken("doubled", v.Name)
			case v.Item && !inside, !v.Item && inside && v.Name != VarItemEnd, v.Name == VarItemEnd && !inside:
				broken("misplaced", v.Name)
			}
			if v.Alone && block == "" {
				broken("shared_line", v.Name)
			}
			seen[v.Name] = true
		}
		switch {
		case line.Has(VarItemStart): // a marker that shares its line still opens or closes the block
			if part == &out.Head {
				part = &out.Item
			}
		case line.Has(VarItemEnd):
			if part == &out.Item {
				part = &out.Tail
			}
		default:
			*part, spaced = append(*part, line), false
		}
	}
	for _, v := range LayoutVariables {
		if v.Required && !seen[v.Name] {
			broken("missing", v.Name)
		}
	}
	if len(issues) > 0 {
		return out, &CodedFieldsError{Code: CodeLayoutInvalid, Fields: issues}
	}
	return out, nil
}

// parseLine reads the markup of a line; an unpaired mark is plain text.
func parseLine(raw string) (line LayoutLine) {
	s := strings.TrimSpace(raw)
	if len(s) >= 4 && strings.HasPrefix(s, ">>") && strings.HasSuffix(s, "<<") {
		s, line.Center = s[2:len(s)-2], true
	}
	parts := strings.Split(s, "**")
	if len(parts)%2 == 0 { // the last mark has no pair
		last := len(parts) - 1
		parts[last-1] += "**" + parts[last]
		parts = parts[:last]
	}
	for i, p := range parts {
		bold, at := i%2 == 1, 0
		add := func(span LayoutSpan) {
			span.Bold = bold
			if span.Text != "" || span.Var != "" {
				line.Spans = append(line.Spans, span)
			}
		}
		for _, m := range variable.FindAllStringSubmatchIndex(p, -1) {
			add(LayoutSpan{Text: p[at:m[0]]})
			add(LayoutSpan{Var: p[m[2]:m[3]]})
			at = m[1]
		}
		add(LayoutSpan{Text: p[at:]})
	}
	return line
}

// MarkFacts marks the facts and names typed in the layout, which may be old ones: the preview shows them (AC-123).
func (l Layout) MarkFacts() {
	for _, part := range [][]LayoutLine{l.Head, l.Item, l.Tail} {
		for i := range part {
			part[i].markFacts()
		}
	}
}

// markFacts cuts the typed spans where a fact or a name stands. It is looked for in the whole line, a variable
// standing as «|», so one that crosses bold is found too.
func (l *LayoutLine) markFacts() {
	var whole strings.Builder
	for _, s := range l.Spans {
		if s.Var != "" {
			whole.WriteByte('|')
		}
		whole.WriteString(s.Text)
	}
	marked := make([]bool, whole.Len())
	for _, at := range TypedPlaces(whole.String()) {
		for i := at[0]; i < at[1]; i++ {
			marked[i] = true
		}
	}
	var out []LayoutSpan
	start := 0
	for _, s := range l.Spans {
		if s.Var != "" {
			out = append(out, s)
			start++
			continue
		}
		begun := 0
		for at := 1; at <= len(s.Text); at++ {
			if at == len(s.Text) || marked[start+at] != marked[start+begun] {
				piece := s
				piece.Text = s.Text[begun:at]
				if marked[start+begun] {
					piece.Mark = MarkFact
				}
				out, begun = append(out, piece), at
			}
		}
		start += len(s.Text)
	}
	l.Spans = out
}
