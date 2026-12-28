package domain

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// printed shows a checked text with its values in brackets.
func printed(fragments []Fragment) string {
	var out strings.Builder
	for _, f := range fragments {
		switch {
		case f.Meeting != "":
			out.WriteString("[" + f.Meeting + "]")
		case f.Share != nil:
			out.WriteString("[percent]")
		case f.Computed != nil:
			out.WriteString("[sum]")
		case f.Document != "":
			out.WriteString("[" + string(f.Field) + "]")
		default:
			out.WriteString(f.Text)
		}
	}
	return out.String()
}

var (
	total = cardValue("D1", "total")
	docNo = cardValue("D1", "number")
	chair = Piece{Kind: "chair"}
)

// checkedDecision is the decision, or the part asked for, of one question over D1 with T1.
func checked(t *testing.T, part string, pieces ...Piece) (string, []string) {
	t.Helper()
	q := RawQuestion{Documents: []string{"D1"}, Decision: []Piece{pieceText("Так.")}}
	switch part {
	case PartReport:
		q.Report = pieces
	case PartMotion:
		q.Motion = pieces
	default:
		q.Decision = pieces
	}
	got, err := CheckAnswer(RawAnswer{Template: "T1", Questions: []RawQuestion{q}}, proposalSource())
	if err != nil {
		t.Fatal(err)
	}
	p := got.Questions[0]
	texts := map[string][]Fragment{PartReport: p.Texts.Report, PartMotion: p.Texts.Motion, PartDecision: p.Texts.Decision}
	var remarks []string
	for _, r := range p.Remarks {
		text := ""
		if r.Text != nil {
			text = " " + *r.Text
		}
		remarks = append(remarks, string(r.Kind)+text)
	}
	return printed(texts[part]), remarks
}

func TestCheckAnswerTidies(t *testing.T) {
	text := pieceText
	for name, tc := range map[string]struct {
		part    string
		pieces  []Piece
		want    string
		remarks []string
	}{
		// A currency typed after a sum.
		"грн and the stop of the sentence": {PartDecision, []Piece{total, text(" грн.")}, "[total].", nil},
		"a stop before the next sentence":  {PartDecision, []Piece{total, text("\u00a0ГРН. Далі")}, "[total]. Далі", nil},
		"the stop of the abbreviation":     {PartDecision, []Piece{total, text(" грн., згодом")}, "[total], згодом", nil},
		"every form":                       {PartDecision, []Piece{total, text("гривень і "), total, text(" UAH і "), total, text(" ₴ і "), total, text(" гривнями")}, "[total] і [total] і [total] і [total]", nil},
		"a multiplier stays":               {PartDecision, []Piece{total, text(" тис. грн")}, "[total] тис. грн", []string{"nowhere тис"}},
		"kopiyky stay":                     {PartDecision, []Piece{total, text(" грн 50 коп.")}, "[total] 50 коп.", []string{"nowhere 50"}},
		"not after a number of a document": {PartDecision, []Piece{docNo, text(" грн")}, "[number] грн", nil},
		"another word":                     {PartDecision, []Piece{total, text(" грнівка")}, "[total] грнівка", nil},
		// Joints.
		"words glued to values":       {PartDecision, []Piece{text("суму"), total, text("за"), docNo, chair}, "суму [total] за [number] [chair]", nil},
		"no space before punctuation": {PartDecision, []Piece{total, text(" , "), docNo, text(" )")}, "[total], [number])", nil},
		"doubled spaces and stops":    {PartDecision, []Piece{text("Так..  Ні... —")}, "Так. Ні... —", nil},
		"a long run of underscores":   {PartDecision, []Piece{text("від __________"), cardValue("D1", "iban"), cardValue("D1", "iban")}, "від ___", []string{"bad_reference"}},
		"Latin letters in a word":     {PartDecision, []Piece{text("Повiдомив про вхiднi Двері, Aкт, LED, XII, i, кWh")}, "Повідомив про вхідні Двері, Акт, LED, XII, i, кWh", nil},
		// Headings.
		"a heading":             {PartDecision, []Piece{text("Вирішили: затвердити.")}, "Затвердити.", nil},
		"a heading of a motion": {PartMotion, []Piece{text(" Пропозиція : оплатити.")}, "Оплатити.", nil},
		"no colon, no heading":  {PartMotion, []Piece{text("Пропозиція укласти.")}, "Пропозиція укласти.", nil},
		// The opening of a report is spilno's.
		"no opening":                  {PartReport, []Piece{text("Надійшов рахунок.")}, "Доповідач: [chair]. Надійшов рахунок.", nil},
		"an empty report":             {PartReport, nil, "Доповідач: [chair]", nil},
		"the usual one":               {PartReport, []Piece{text("Доповідач: "), chair, text(". Надійшов.")}, "Доповідач: [chair]. Надійшов.", nil},
		"a lower case rest":           {PartReport, []Piece{chair, text(" поінформував.")}, "Доповідач: [chair] поінформував.", nil},
		"a comma":                     {PartReport, []Piece{text("Доповідач: "), chair, text(", який подав.")}, "Доповідач: [chair], який подав.", nil},
		"unfillable before the chair": {PartReport, []Piece{cardValue("D1", ""), chair, text(" повідомив.")}, "Доповідач: [chair] ___ [chair] повідомив.", []string{"bad_reference"}},
		"unfillable for the chair":    {PartReport, []Piece{text("Доповідач: "), cardValue("D1", ""), text(". Надійшов.")}, "Доповідач: [chair] ___. Надійшов.", []string{"bad_reference"}},
		"a lost sum after the word":   {PartReport, []Piece{text("Доповідач: "), cardValue("D9", "total"), text(" — вартість робіт.")}, "Доповідач: [chair] ___ — вартість робіт.", []string{"bad_reference"}},
		// The percent is printed with its sign.
		"a sign after the percent":     {PartDecision, []Piece{{Kind: "share_percent"}, text("% витрат")}, "[percent] витрат", nil},
		"a word after the percent":     {PartDecision, []Piece{{Kind: "share_percent"}, text(" відсотка.")}, "[percent].", nil},
		"another word for the percent": {PartDecision, []Piece{{Kind: "share_percent"}, text(" процентів і "), {Kind: "share_percent"}, text(" відсотків")}, "[percent] і [percent]", nil},
		"not a percent":                {PartDecision, []Piece{{Kind: "share_percent"}, text(" відсоткової ставки")}, "[percent] відсоткової ставки", nil},
		"two stops between digits":     {PartDecision, []Piece{text("Поверхи 3..5..")}, "Поверхи 3..5.", []string{"in_template 3", "nowhere 5"}},
		"typed unknown for the chair":  {PartReport, []Piece{text("Доповідач: ___. Надійшов.")}, "Доповідач: [chair]. Надійшов.", nil},
		"unfillable after the chair":   {PartReport, []Piece{chair, text(" "), cardValue("D1", "iban")}, "Доповідач: [chair] ___", []string{"bad_reference"}},
		"unfillable without a chair":   {PartReport, []Piece{cardValue("D1", "iban"), text(" подав.")}, "Доповідач: [chair] ___ подав.", []string{"bad_reference"}},
		"a heading after the opening":  {PartReport, []Piece{text("Доповідач: "), chair, text(". Розгляд: надійшов.")}, "Доповідач: [chair]. Надійшов.", nil},
		"a value begins the sentence":  {PartReport, []Piece{docNo, text(" надійшов.")}, "Доповідач: [chair]. [number] надійшов.", nil},
		// Kinds that need no field.
		"the date of the meeting": {PartDecision, []Piece{{Kind: "meeting_date"}}, "[date]", nil},
		"the basis":               {PartDecision, []Piece{{Kind: "basis_number"}, text(" від "), {Kind: "basis_date"}}, "3 від 05.01.2027", []string{"in_template 3", "in_template 05.01.2027"}},
		// References that cannot be filled.
		"an unknown label":     {PartDecision, []Piece{cardValue("D9", "number")}, "___", []string{"bad_reference"}},
		"«___» beside a value": {PartDecision, []Piece{text("№ "), {Kind: PieceBroken, Text: "{214}"}, total, {Kind: PieceBroken, Text: "{}"}}, "№ ___ [total] ___", []string{"bad_reference"}},
	} {
		got, remarks := checked(t, tc.part, tc.pieces...)
		if got != tc.want || !slices.Equal(remarks, tc.remarks) {
			t.Errorf("%s: %q %q, want %q %q", name, got, remarks, tc.want, tc.remarks)
		}
	}

	got, err := CheckAnswer(RawAnswer{
		Questions:      []RawQuestion{{Name: "Ремонт вхiдних дверей", Documents: []string{"D1", "D2"}, Decision: []Piece{cardValue("", "total")}}},
		Clarifications: []string{"Хто платить зa рoботи?"},
	}, proposalSource())
	if err != nil {
		t.Fatal(err)
	}
	q := got.Questions[0]
	if *q.Name != "Ремонт вхідних дверей" || got.Clarifications[0] != "Хто платить за роботи?" || printed(q.Texts.Decision) != "___" {
		t.Errorf("name %q, clarification %q, with two documents %q", *q.Name, got.Clarifications[0], printed(q.Texts.Decision))
	}
}

// A stored report goes back to the model as it is to write one: without the opening.
func TestWithoutOpening(t *testing.T) {
	stored := []Piece{pieceText("Доповідач: "), chair, pieceText(". Надійшов.")}
	if got := WithoutOpening(stored); !reflect.DeepEqual(got, []Piece{pieceText("Надійшов.")}) {
		t.Errorf("got %+v", got)
	}
	own := []Piece{pieceText("Надійшов рахунок від "), docNo}
	if got := WithoutOpening(own); !reflect.DeepEqual(got, own) {
		t.Errorf("a text of its own: %+v", got)
	}
	if got := WithoutOpening([]Piece{pieceText("Доповідач: "), chair}); got == nil || len(got) != 0 {
		t.Errorf("an opening alone: %#v", got)
	}
}

// The value pieces of cases 02 and 08 of the run of 2026-12-28 named neither a document nor a field: every text that
// lost a reference shows «___» and says so, so that it never looks complete.
func TestCheckAnswerLostReferences(t *testing.T) {
	text := pieceText
	lost := func(s string) Piece { return Piece{Kind: PieceValue, Text: s} }
	for name, q := range map[string]RawQuestion{
		"02": {
			Report:   []Piece{text("Надійшов рахунок № "), lost("214"), text(" від "), lost("2026-12-03"), text(" за обслуговування ліфтів на суму "), total, text(", виконавець: "), lost("ТОВ «Приклад-Ліфт»"), text(".")},
			Motion:   []Piece{text("Погодити оплату рахунку № "), lost("214"), text(" за обслуговування ліфтів на суму "), total, text(" за рахунок внесків на утримання будинку.")},
			Decision: []Piece{text("Оплатити з внесків співвласників на утримання будинку рахунок № "), lost("214"), text(" від "), lost("2026-12-03"), text(" за обслуговування ліфтів на суму "), total, text(", виконавець: "), lost("ТОВ «Приклад-Ліфт»"), text(".")},
		},
		"08": {
			Report:   []Piece{text("Надійшов рахунок на оплату № "), lost(" від "), lost(" за дератизацію підвалу на суму "), total, text(", виконавець: "), lost(".")},
			Motion:   []Piece{text("Здійснити оплату послуг з дератизації підвалу згідно з рахунком № "), lost(" від "), lost(" у сумі "), total, text(".")},
			Decision: []Piece{text("Оплатити рахунок № "), lost("41"), lost(" від "), lost(" за дератизацію підвалу на суму "), total, text(" (виконавець: "), lost(").")},
		},
	} {
		q.Documents = []string{"D1"}
		got, err := CheckAnswer(RawAnswer{Questions: []RawQuestion{q}}, proposalSource())
		if err != nil {
			t.Fatal(err)
		}
		p := got.Questions[0]
		for part, fragments := range map[string][]Fragment{PartReport: p.Texts.Report, PartMotion: p.Texts.Motion, PartDecision: p.Texts.Decision} {
			shown := printed(fragments)
			reported := slices.ContainsFunc(p.Remarks, func(r Remark) bool { return r.Part == part && r.Kind == RemarkBadReference })
			if !strings.Contains(shown, "№ ___") || !reported || strings.Contains(shown, "___[") {
				t.Errorf("%s %s: %q, reported %v", name, part, shown, reported)
			}
		}
	}
}

// What no screen shows must not hide a typed fact, and must not reach the text of a model.
func TestCheckAnswerInvisibleCharacters(t *testing.T) {
	const zw = "\u200b"
	typed := "п'я" + zw + "ть ти\u00adсяч, п'я\u0301ть, двічі\u0301, удві" + zw + "чі, Т" + zw + "ОВ Приклад, \u202e\ue000№\u00a077"
	src := proposalSource()
	src.Comment = "сорок ві" + zw + "кон"
	got, err := CheckAnswer(RawAnswer{
		Questions: []RawQuestion{{
			Documents: []string{"D1"}, Name: "Мии\u0306 і\u0308х И\u0306" + zw + " І\u0308",
			Decision: []Piece{pieceText(typed + ", сорок")},
		}},
		Clarifications: []string{"Хто\u202e пла" + zw + "тить?"},
	}, src)
	if err != nil {
		t.Fatal(err)
	}
	q := got.Questions[0]
	if text := printed(q.Texts.Decision); text != "п'ять тисяч, п'ять, двічі, удвічі, ТОВ Приклад, №\u00a077, сорок" {
		t.Errorf("decision = %q", text)
	}
	if *q.Name != "Мий їх Й Ї" || got.Clarifications[0] != "Хто платить?" {
		t.Errorf("name %q, clarification %q", *q.Name, got.Clarifications[0])
	}
	var found []string
	for _, r := range q.Remarks {
		found = append(found, string(r.Kind)+" "+*r.Text)
	}
	want := []string{"nowhere п'ять тисяч", "nowhere п'ять", "nowhere двічі", "nowhere удвічі", "nowhere ТОВ Приклад", "nowhere № 77", "in_description сорок"}
	if !slices.Equal(found, want) {
		t.Errorf("remarks = %q, want %q", found, want)
	}
}

// The name and the clarifications hold no references: a braced one is «___».
func TestCheckAnswerBracesOutsideTexts(t *testing.T) {
	got, err := CheckAnswer(RawAnswer{
		Questions:      []RawQuestion{{Name: "Оплата {D1.total} і {{chair}} {", Documents: []string{"D1"}, Decision: []Piece{pieceText("Так.")}}},
		Clarifications: []string{"Чи платити {D1.total}? }"},
	}, proposalSource())
	if err != nil {
		t.Fatal(err)
	}
	q := got.Questions[0]
	if *q.Name != "Оплата ___ і ___ ___" || got.Clarifications[0] != "Чи платити ___? ___" ||
		len(q.Remarks) != 1 || q.Remarks[0] != (Remark{Part: PartSubject, Kind: RemarkBadReference}) {
		t.Errorf("name %q, clarification %q, remarks %+v", *q.Name, got.Clarifications[0], q.Remarks)
	}
}
