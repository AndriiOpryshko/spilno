package domain

import (
	"errors"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
)

const exampleHeader = `ОСББ «Зразкова Вулиця»
ЄДРПОУ 00000000, м. Прикладне, вул. Зразкова, 1
ПРОТОКОЛ № 17
засідання правління
Дата засідання: 13.05.2026 р.
Присутні члени правління:
Тестенко Т.Т.
Зразкова Олена Іллівна
Головуючий: Тестенко Т.Т.
Секретар: ______
`

const exampleSignatures = `Підписи членів правління ОСББ «Зразкова Вулиця»:
______ Тестенко Т.Т.
______ Зразкова О.І.`

const exampleVotes = `Результати голосування:
| ПІБ | За | Проти | Утримався |
| Тестенко Т.Т. | + | | |
| Зразкова О.І. | + | | |
Голосували: за 2, проти 0, утрималися 0. Рішення прийнято.
`

func exampleQuestion(number, about string) string {
	return "Питання №" + number + ". " + about + `
Розгляд:
Слухали голову правління Тестенко Т.Т. про рахунок № 093-АБ1 від 09 квітня 2026 року ТОВ «Приклад-Сервіс» (код ЄДРПОУ 11111111) на суму 1 234,00 грн (одна тисяча двісті тридцять чотири гривні 00 копійок).
Запропонував:
Оплатити 1234,00 грн Приклад-Сервіс за договором № К-0000/76/26.
` + exampleVotes + `Вирішили:
Оплатити рахунок на 1 234,00 грн.
`
}

func agenda(items ...string) string {
	out := "Порядок денний:\n"
	for i, s := range items {
		out += string(rune('1'+i)) + ". " + s + "\n"
	}
	return out
}

var examples = map[string]string{
	"one question": exampleHeader + agenda("Про оплату ремонту.") + exampleQuestion("1", "Про оплату ремонту.") + exampleSignatures,
	"three questions": exampleHeader + agenda("Про ремонт.", "Про ліфт.", "Про дах.") +
		exampleQuestion("1", "Про ремонт.") + exampleQuestion("2", "Про ліфт.") + exampleQuestion("3", "Про дах.") + exampleSignatures,
	"listened": exampleHeader + agenda("Про ліфт.") + `Розгляд питань порядку денного
По першому питанню слухали: директора Тестенко Марії Іванівни, тел. +38 (050) 000-00-00, test@example.test, кв. 12.
Запропонував: перерахувати 5 000 грн на UA 12 345678 9012345678901234567.
Голосували: за — 3, проти — 0, утрималися — 0.
Ухвалили: перерахувати 5 000 грн.
` + exampleSignatures,
	"two tables without headings": exampleHeader + agenda("Про ремонт.", "Про дах.") + `Запропонував:
Оплатити 100 грн.
` + exampleVotes + `Запропонував:
Оплатити 200 грн.
` + exampleVotes + `Вирішили:
Оплатити обидва рахунки.
` + exampleSignatures,
	"no decision": exampleHeader + agenda("Про ремонт.") + `Запропонував:
Оплатити 100 грн.
| ПІБ | За | Проти |
| Тестенко Т.Т. | + | |
` + exampleSignatures,
	"table in an item": exampleHeader + agenda("Про рахунки.") + `Питання №1. Про рахунки.
Розгляд:
| Рахунок | Сума |
| № 5 | 700,00 |
| № 6 | 800,00 |
Запропонував:
Оплатити.
` + exampleVotes + "Вирішили:\nОплатити.\n" + exampleSignatures,
	"odd line breaks": exampleHeader + agenda("Про оплату\nремонту покрівлі.") + `Питання №1. Про оплату
ремонту покрівлі.
Слухали:
голову правління Тестенко
Т.Т. про рахунок
№ 7 від 13
травня 2026 року на суму 1
234,00 грн.
Запропонував:
Оплатити  1 234,00   грн.
Результати голосування:
За
Проти
Утримався
Тестенко Т.Т.
Вирішили: Оплатити.
` + exampleSignatures,
	"minute text from a PDF": "  ОСББ  «Зразкова  Вулиця»\nПРОТОКОЛ  № 3\nДата  засідання: 01.02.2026\nПрисутні:\nТестенко  Т.Т.\nПорядок  денний:\n1.  Про  перевірку.\nСлухали:  Тестенка  Т.Т.,  який  повідомив,  що  площа  будинку  5000,50  м²,  внесок  5 х 4  за  ст. 10  Закону.\nЗапропонував:  затвердити.\nРезультати  голосування:\nЗа  Проти\n3  0\nВирішили:  затвердити.\nПідписи членів правління:\n______",
	"no protocol":            "Оголошення\nШановні співвласники! 13 травня 2026 року з 10:00 не буде води. Телефон 050 000 00 00, Тестенко Іван Петрович, вул. Зразкова, 1, кв. 5.",
}

var (
	anyVariable = regexp.MustCompile(`\{[^}]*\}`)
	anyName     = regexp.MustCompile(`^\{назва(_\d+)?\}$`)
)

// checkExample is the invariant of AC-124: outside variables nothing the search finds and no words of a listed fact
// remain, but for the numbers of list lines and question headings.
func checkExample(t *testing.T, got ExampleReading) {
	t.Helper()
	texts := []string{got.WholeText}
	if got.Layout != nil {
		texts = append(texts, *got.Layout)
		if _, err := ParseLayout(*got.Layout); err != nil {
			t.Errorf("layout: %v\n%s", err, *got.Layout)
		}
	}
	for _, q := range got.Questions {
		texts = append(texts, q.Name)
		for _, s := range []*string{q.Report, q.Motion, q.Decision} {
			if s != nil {
				texts = append(texts, *s)
			}
		}
	}
	voted := regexp.MustCompile(`«(?:За|Проти|Утримався)»`)
	for _, text := range texts {
		rest := anyVariable.ReplaceAllString(text, "|")
		rest = questionNumber.ReplaceAllString(listNumber.ReplaceAllString(rest, "Про"), "Питання")
		rest = voted.ReplaceAllString(rest, "|")
		for _, at := range TypedPlaces(rest) {
			if strings.ContainsFunc(rest[at[0]:at[1]], func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) {
				t.Errorf("a fact is left: %q in\n%s", rest[at[0]:at[1]], text)
			}
		}
		if i := strings.IndexFunc(rest, unicode.IsNumber); i >= 0 {
			t.Errorf("a number is left: %q", rest[i:])
		}
		for _, f := range got.Facts {
			word := regexp.MustCompile(`(^|[^\p{L}\p{N}])` + regexp.QuoteMeta(f.Text) + `($|[^\p{L}\p{N}])`)
			// «{назва}» is any quoted words: they may be ordinary words that stand elsewhere unquoted.
			if !anyName.MatchString(f.Variable) && readPart(f.Text).kind == noHeading && f.Text != "Питання" && len([]rune(f.Text)) > 3 && word.MatchString(rest) {
				t.Errorf("%s %q is left in\n%s", f.Variable, f.Text, text)
			}
		}
	}
	for _, f := range got.Facts {
		if !anyVariable.MatchString(f.Variable) || !variable.MatchString(f.Variable) || f.Text == "" {
			t.Errorf("fact %+v", f)
		}
	}
}

func read(t *testing.T, text string) ExampleReading {
	t.Helper()
	got, err := ReadExample(text)
	if err != nil {
		t.Fatal(err)
	}
	checkExample(t, got)
	return got
}

func TestReadExampleParts(t *testing.T) {
	for name, want := range map[string]struct {
		questions  int
		layout     bool
		recognised bool
	}{
		"one question": {1, true, true}, "three questions": {3, true, true}, "listened": {1, true, true},
		"two tables without headings": {2, true, true}, "no decision": {1, false, true}, "table in an item": {1, true, true},
		"odd line breaks": {1, true, true}, "minute text from a PDF": {1, true, true}, "no protocol": {0, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			got := read(t, examples[name])
			if got.Recognised != want.recognised || len(got.Questions) != want.questions || (got.Layout != nil) != want.layout {
				layout := ""
				if got.Layout != nil {
					layout = *got.Layout
				}
				t.Fatalf("recognised %v, %d questions, layout %v\n%s\n%s", got.Recognised, len(got.Questions), got.Layout != nil, layout, got.WholeText)
			}
		})
	}
}

func text(s *string) string {
	if s == nil {
		return "<nil>"
	}
	return *s
}

func TestReadExampleOne(t *testing.T) {
	got := read(t, examples["one question"])
	q := got.Questions[0]
	for name, pair := range map[string][2]string{
		"name":     {q.Name, "Про оплату ремонту."},
		"report":   {text(q.Report), "Слухали голову правління {доповідач} про рахунок № {номер_рахунка} від {дата_рахунка} {постачальник} (код ЄДРПОУ {код_постачальника}) на суму {сума_рахунка}."},
		"motion":   {text(q.Motion), "Оплатити {сума_рахунка} {постачальник} за договором № {номер_договору}."},
		"decision": {text(q.Decision), "Оплатити рахунок на {сума_рахунка}."},
		"layout": {text(got.Layout), `{назва_осбб}
>>{реквізити}<<
>>**ПРОТОКОЛ {номер_протоколу}**<<
засідання правління
Дата засідання: {дата_засідання} р.
Присутні члени правління:
{список_присутніх}
Головуючий: {головуючий}
Секретар: ______________________________
Порядок денний:
{порядок_денний}

{початок_питання}
**Питання №{номер_питання}. {назва_питання}**

**Розгляд:**
{розгляд}

**Запропонував:**
{запропонував}

**Результати голосування:**
{таблиця_голосування}

**Вирішили:**
{вирішили}
{кінець_питання}

**Підписи членів правління {назва_осбб}:**
{підписи}`},
	} {
		if pair[0] != pair[1] {
			t.Errorf("%s:\n%s\nwant\n%s", name, pair[0], pair[1])
		}
	}
	sum := ExampleFact{"{сума_рахунка}", "1 234,00 грн (одна тисяча двісті тридцять чотири гривні 00 копійок)"}
	if !slices.Contains(got.Facts, sum) {
		t.Errorf("the sum and its words are not one fact: %+v", got.Facts)
	}
}

func TestReadExampleKeeps(t *testing.T) {
	two := read(t, examples["two tables without headings"])
	if two.Questions[0].Decision != nil || text(two.Questions[1].Decision) != "Оплатити обидва рахунки." || two.Questions[1].Name != "Про дах." {
		t.Errorf("one decision for two: %+v %s", two.Questions, text(two.Questions[1].Decision))
	}
	table := read(t, examples["table in an item"])
	if want := "| Рахунок | Сума |\n| № {номер_рахунка} | {сума_рахунка} |\n| № {номер_рахунка_2} | {сума_рахунка_2} |"; text(table.Questions[0].Report) != want {
		t.Errorf("table: %s", text(table.Questions[0].Report))
	}
	listened := read(t, examples["listened"])
	for _, v := range []string{"{телефон}", "{пошта}", "{квартира}", "{банківський_рахунок}", "{особа}", "{сума}"} {
		if !strings.Contains(listened.WholeText, v) {
			t.Errorf("no %s in\n%s", v, listened.WholeText)
		}
	}
	// The words that fit no part stay in sight.
	loose := read(t, strings.Replace(examples["one question"], "Вирішили:\nОплатити рахунок на 1 234,00 грн.", "Оплату провести з резервного фонду будинку після перевірки.", 1))
	if !strings.Contains(text(loose.Questions[0].Decision), "з резервного фонду") {
		t.Errorf("lost: %+v", loose.Questions)
	}
	// What cannot be told apart is left whole.
	after := read(t, examples["one question"]+"\nДодаток до протоколу з переліком робіт які треба виконати влітку.")
	if after.Recognised || after.Layout != nil || len(after.Questions) != 0 || !strings.Contains(after.WholeText, "Додаток") {
		t.Errorf("text after the signatures: %+v", after)
	}
}

func TestReadExampleRefuses(t *testing.T) {
	facts := strings.Builder{}
	for i := range 1100 {
		facts.WriteString("сплатити " + strings.Repeat("9", 1+i/100) + string(rune('0'+i/10%10)) + string(rune('0'+i%10)) + " грн\n")
	}
	for name, in := range map[string]string{"empty": " \n ", "long": strings.Repeat("а", maxExampleText+1), "facts": facts.String()} {
		var coded *CodedFieldsError
		if _, err := ReadExample(in); !errors.As(err, &coded) || coded.Code != CodeExampleInvalid {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Braces of the source are no variables, and a long quoted passage is listed whole, in pieces.
func TestReadExampleHides(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("слово ", 150))
	got := read(t, "сплатити {2500} грн за «"+long+"»")
	if strings.Contains(got.WholeText, "2500") {
		t.Error(got.WholeText)
	}
	listed := 0
	for _, f := range got.Facts {
		listed += strings.Count(f.Text, "слово")
	}
	if listed != 150 {
		t.Errorf("%d words listed", listed)
	}
}

// pieces of real shapes, put together at random.
var shuffled = []string{
	"ОСББ «Зразкова Вулиця»", "ПРОТОКОЛ № 17", "Порядок денний:", "1. Про ремонт.", "Питання №2.", "Розгляд:", "Слухали:",
	"Запропонував:", "Вирішили:", "Результати голосування:", "| ПІБ | За | Проти |", "Підписи членів правління:", "Присутні:",
	"Тестенко Т.Т.", "Тестенко Іван Петрович", "рахунок № К-0000/76/26", "від 09 квітня 2026 року", "1 234,00 грн", "1234",
	"(одна тисяча гривень)", "ТОВ «Приклад-Сервіс»", "Приклад-Сервіс", "ФОП Тестенко Іван", "UA123456789012345678901234567",
	"+380500000000", "test@example.test", "вул. Зразкова, 5, кв. 7", "без ПДВ", "20 %", "у травні", "двічі", "½", "5 x 4",
	"«", "»", `"`, "{", "}", "|", "№", ".", ",", "\n", "\n", "\n", "____", "директор",
}

func mixed(r *rand.Rand) string {
	var b strings.Builder
	for range 1 + r.IntN(60) {
		b.WriteString(shuffled[r.IntN(len(shuffled))])
		b.WriteByte(' ') // words glued together are no text a document gives
	}
	return b.String()
}

func TestReadExampleInvariantMixed(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 1500 {
		in := mixed(r)
		got, err := ReadExample(in)
		if err != nil {
			continue
		}
		checkExample(t, got)
		if t.Failed() {
			t.Fatalf("input %q", in)
		}
	}
}

func FuzzReadExample(f *testing.F) {
	for _, s := range examples {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, in string) {
		got, err := ReadExample(in)
		if err != nil {
			return
		}
		// Arbitrary bytes: only that no digit survives outside variables and numbering.
		rest := anyVariable.ReplaceAllString(got.WholeText, "|")
		rest = questionNumber.ReplaceAllString(listNumber.ReplaceAllString(rest, "Про"), "Питання")
		if strings.ContainsFunc(rest, unicode.IsDigit) {
			t.Errorf("a digit is left in %q of %q", rest, in)
		}
	})
}

func TestNewFacts(t *testing.T) {
	sent := []string{"Оплатити {сума} ТОВ «Приклад-Сервіс» 1 234,00 грн, рахунок № 5.\n1. Про ремонт."}
	for _, tc := range []struct {
		answer string
		sent   []string
		want   []string
	}{
		{"Сплатити 1234,00 грн «Приклад-Сервіс» за рахунком № 5 {дата}.\n2. Про дах.", sent, nil},
		{"Сплатити 999 грн Тестенку Т.Т. і ТОВ «Інший» 13.05.2026", sent, []string{"999 грн", "Тестенку Т.Т.", "ТОВ «Інший»", "13.05.2026"}},
		{"{сума_рахунка} за договором {номер_договору}", nil, nil},
		{"1 234,00 грн і ще раз 1234 грн", nil, []string{"1 234,00 грн"}},
	} {
		if got := NewFacts([]string{tc.answer}, tc.sent); !slices.Equal(got, tc.want) {
			t.Errorf("%q: %q, want %q", tc.answer, got, tc.want)
		}
	}
}
