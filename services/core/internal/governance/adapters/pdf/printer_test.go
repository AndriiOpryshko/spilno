package pdf

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"codeberg.org/go-pdf/fpdf"
	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// run is one string drawn on a page, in points from the lower left corner, and the font size it was drawn in.
type run struct {
	x, y, size float64
	s          string
}

var (
	streamRe = regexp.MustCompile(`(?s)stream\n(.*?)\nendstream`)
	textRe   = regexp.MustCompile(`(?s)([\d.]+) Tf ET|BT ([\d.-]+) ([\d.-]+) Td \(((?:\\.|[^\\)])*)\) Tj ET`)
)

// pages reads back the strings of every page from the content streams.
func pages(t *testing.T, pdf []byte) [][]run {
	t.Helper()
	unescape := strings.NewReplacer(`\\`, `\`, `\(`, `(`, `\)`, `)`, `\r`, "\r")
	var out [][]run
	for _, m := range streamRe.FindAllSubmatch(pdf, -1) {
		r, err := zlib.NewReader(bytes.NewReader(m[1]))
		if err != nil {
			continue
		}
		content, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		var page []run
		size := 0.0
		for _, tm := range textRe.FindAllSubmatch(content, -1) {
			if len(tm[1]) > 0 {
				size, _ = strconv.ParseFloat(string(tm[1]), 64)
				continue
			}
			raw := []byte(unescape.Replace(string(tm[4])))
			units := make([]uint16, len(raw)/2)
			for i := range units {
				units[i] = binary.BigEndian.Uint16(raw[2*i:])
			}
			x, _ := strconv.ParseFloat(string(tm[2]), 64)
			y, _ := strconv.ParseFloat(string(tm[3]), 64)
			page = append(page, run{x, y, size, string(utf16.Decode(units))})
		}
		if page != nil {
			out = append(out, page)
		}
	}
	return out
}

// lines joins what is drawn at one height, in drawing order; spaces are collapsed, no-break spaces kept.
func lines(page []run) []string {
	var out []string
	last := -1.0
	for _, r := range page {
		if r.y != last {
			out, last = append(out, ""), r.y
		}
		out[len(out)-1] = strings.Join(strings.FieldsFunc(out[len(out)-1]+" "+r.s, func(c rune) bool { return c == ' ' }), " ")
	}
	return out
}

func printed(t *testing.T, p domain.Printed) (all string, byPage [][]string) {
	t.Helper()
	b, err := Printer{}.Print(p)
	if err != nil {
		t.Fatal(err)
	}
	var joined []string
	for _, page := range pages(t, b) {
		byPage = append(byPage, lines(page))
		joined = append(joined, lines(page)...)
	}
	return strings.Join(joined, "\n"), byPage
}

func typed(s string) []domain.PrintedPiece { return []domain.PrintedPiece{{Text: s}} }

func members(names ...string) []domain.PrintedMember {
	out := make([]domain.PrintedMember, len(names))
	for i, n := range names {
		out[i] = domain.PrintedMember{ID: uuid.New(), FullName: n}
	}
	return out
}

// sample is the protocol of the approved mock-up, invented data only.
func sample() domain.Printed {
	board := members("Тестенко Іван Петрович", "Зразкова Олена Іванівна", "Прикладний Олег Максимович", "Умовна Марія Сергіївна")
	return domain.Printed{
		Number: 34, MeetingDate: "2026-12-28", MeetingForm: "Засідання правління в очній формі", Signers: "Усі присутні члени правління",
		Association: domain.PrintedAssociation{
			Name: "ОБ’ЄДНАННЯ СПІВВЛАСНИКІВ БАГАТОКВАРТИРНОГО БУДИНКУ «ЗРАЗКОВА 1»", Code: "00000000",
			Address: "м. Київ, вул. Зразкова, 1", Phone: "+380 00 000 00 00", Email: "osbb@example.test",
			IBAN: "UA00 0000 0000 0000 0000 0000 0000 0", Bank: "АТ «Тест Банк»",
		},
		Chair: board[0], Board: board,
		Items: []domain.PrintedItem{
			{
				ID: uuid.New(), Subject: "Про оплату матеріалів для ремонту вхідної групи",
				Report: typed("Доповідач повідомив, що для ремонту вхідної групи потрібні матеріали. Постачальник (ТОВ «Приклад Буд», код ЄДРПОУ 00000001) виставив рахунок № 15 від 20.12.2026 на суму 4\u00a0910,00\u00a0грн (без ПДВ)."),
				Motion: typed("Погодити оплату рахунка № 15 від 20.12.2026 на суму 4\u00a0910,00\u00a0грн з фонду будинку."),
				Decision: []domain.PrintedPiece{
					{Text: "Погодити оплату матеріалів для ремонту вхідної групи згідно з рахунком № 15 від 20.12.2026 на суму "},
					{Text: "4\u00a0910,00\u00a0грн", Value: &domain.Fragment{Document: uuid.NewString(), Field: domain.FieldTotal}},
					{Text: " (без ПДВ).\nОплату провести з фонду будинку."},
				},
			},
			{
				ID: uuid.New(), Subject: "Про укладення договору на обслуговування системи відеонагляду",
				Report:   typed("Доповідач представив проєкт договору № 7 від 22.12.2026 (ТОВ «Зразок Сервіс», код ЄДРПОУ 00000002). Вартість робіт становить 12\u00a0600,00\u00a0грн, у т. ч. ПДВ 2\u00a0100,00\u00a0грн."),
				Motion:   typed("Укласти договір № 7 від 22.12.2026 на умовах поданого проєкту."),
				Decision: typed("Укласти договір № 7 від 22.12.2026 на обслуговування системи відеонагляду на суму 12\u00a0600,00\u00a0грн (дванадцять тисяч шістсот гривень 00 копійок), у т. ч. ПДВ 2\u00a0100,00\u00a0грн."),
			},
		},
	}
}

// inOrder fails unless every part is in text, each after the one before it.
func inOrder(t *testing.T, text string, parts ...string) {
	t.Helper()
	rest := text
	for _, p := range parts {
		i := strings.Index(rest, p)
		if i < 0 {
			t.Fatalf("%q is missing or out of order in:\n%s", p, text)
		}
		rest = rest[i+len(p):]
	}
}

func TestLayoutHoldsEveryPartInOrder(t *testing.T) {
	text, byPage := printed(t, sample())
	inOrder(t, text,
		"ОБ’ЄДНАННЯ СПІВВЛАСНИКІВ", "«ЗРАЗКОВА\u00a01»",
		"Код ЄДРПОУ 00000000 · м. Київ, вул. Зразкова, 1",
		"тел. +380 00 000 00 00 · osbb@example.test · IBAN UA00 0000 0000 0000 0000 0000 0000 0, АТ «Тест", "Банк»",
		"ПРОТОКОЛ № 34", "засідання правління",
		"Дата засідання: 28.12.2026 Форма засідання: Засідання правління в очній формі",
		"Присутні члени правління (зайвих викреслити):", "1. Тестенко Іван Петрович", "4. Умовна Марія Сергіївна",
		"Головуючий: Тестенко Іван Петрович", "Секретар: ______",
		"Порядок денний:", "1. Про оплату матеріалів для ремонту вхідної групи.", "2. Про укладення договору",
		"Питання № 1. Про оплату матеріалів для ремонту вхідної групи",
		"Розгляд:", "Доповідач повідомив", "Запропонував:", "Погодити оплату рахунка",
		"Результати голосування:", "№ Член правління «за» / «проти» /", "«утримався»", "Підпис",
		"1 Тестенко Іван Петрович", "4 Умовна Марія Сергіївна",
		"Голосували: за ______, проти ______, утрималися ______. Рішення ____________________", "не прийнято).",
		"Вирішили:", "Погодити оплату матеріалів", "4\u00a0910,00\u00a0грн", "Оплату провести з фонду будинку.",
		"Питання № 2.", "Розгляд:", "Запропонував:", "Результати голосування:", "Вирішили:", "Укласти договір",
		"Протокол підписують: Усі присутні члени правління",
		"______________________ Тестенко Іван Петрович", "(підпис)", "______________________ Умовна Марія Сергіївна", "(підпис)",
	)
	for i, page := range byPage {
		if got, want := page[len(page)-1], fmt.Sprintf("Протокол № 34 · сторінка %d з %d", i+1, len(byPage)); got != want {
			t.Errorf("footer %q, want %q", got, want)
		}
	}
	if len(byPage) != 2 {
		t.Errorf("%d pages, the mock-up has 2", len(byPage))
	}
	if strings.Contains(text, "голосів") || strings.Count(text, "(прийнято /") != 2 {
		t.Errorf("counts lines:\n%s", text)
	}
	if path := os.Getenv("SPILNO_PDF_SAMPLE"); path != "" {
		b, _ := Printer{}.Print(sample())
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEmptyPartsAreLeftOut(t *testing.T) {
	p := sample()
	p.Signers = " "
	p.Association.Phone, p.Association.Email, p.Association.IBAN, p.Association.Bank = "", "", "", ""
	for i := range p.Items {
		p.Items[i].Report, p.Items[i].Motion = nil, typed(" \n ")
	}
	text, _ := printed(t, p)
	for _, gone := range []string{"Розгляд", "Запропонував", "Протокол підписують", "тел.", "IBAN", "·  ·"} {
		if strings.Contains(text, gone) {
			t.Errorf("%q is printed", gone)
		}
	}
	inOrder(t, text, "Вирішили:", "(підпис)")

	p.Association.Email = "osbb@example.test"
	text, _ = printed(t, p)
	inOrder(t, text, "вул. Зразкова, 1\nosbb@example.test\nПРОТОКОЛ")
}

func TestTypedTextPrintsLiterally(t *testing.T) {
	const s = "ґ Ґ є Є і І ї Ї ’ ' ʼ <b>жирний</b> & {nb} {totalPages} %d (дужки) \\ кінець"
	p := sample()
	p.Items[0].Report = typed(s)
	p.Items[0].Motion = typed("перший\r\nдругий\nтретій\tз табуляцією")
	text, _ := printed(t, p)
	inOrder(t, text, s, "Запропонував:\nперший\nдругий\nтретій з табуляцією\n")
}

func TestAnyRuneIsDrawn(t *testing.T) {
	p := sample()
	odd := "a😀b 𐍈 漢 \x00\x01\u202e\u200d\ufe0f é и\u0306 x\xffy 1\u202f000 \ue000"
	p.Association.Name, p.Association.Bank, p.MeetingForm, p.Signers = odd, odd, odd, odd
	p.Board[1].FullName, p.Chair.FullName = odd, odd
	p.Items[0].Subject = odd
	p.Items[0].Report, p.Items[0].Decision = typed(odd), typed(odd)
	text, _ := printed(t, p)
	inOrder(t, text, "Розгляд:\na\ufffdb \ufffd \ufffd é й x\ufffdy 1\u202f000 \ufffd\n")
}

func TestBadDateIsAnErrorWithoutTheText(t *testing.T) {
	p := sample()
	p.MeetingDate = "secret words"
	if _, err := (Printer{}).Print(p); err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatalf("error %v", err)
	}
}

func TestLongTextAndBigBoardRunOverPages(t *testing.T) {
	p := sample()
	var names []string
	for i := range 40 {
		names = append(names, fmt.Sprintf("Тестовий Член %02d", i+1))
	}
	p.Board = members(names...)
	var words []string
	for i := range 1500 {
		words = append(words, fmt.Sprintf("слово%d", i))
	}
	p.Items[0].Report = typed(strings.Join(words, " "))
	text, byPage := printed(t, p)
	if len(byPage) < 5 {
		t.Fatalf("%d pages", len(byPage))
	}
	var got []string
	for w := range strings.FieldsSeq(text) {
		if strings.HasPrefix(w, "слово") {
			got = append(got, w)
		}
	}
	if !slices.Equal(got, words) {
		t.Fatalf("%d words of %d, or out of order", len(got), len(words))
	}
	repeated := 0
	for _, page := range byPage {
		first := slices.IndexFunc(page, func(l string) bool {
			return strings.Contains(l, "Тестовий Член") && l[0] >= '0' && l[0] <= '9' && !strings.Contains(l, ". ")
		})
		if first < 0 || strings.HasPrefix(page[first], "1 ") {
			continue
		}
		if !slices.ContainsFunc(page[:first], func(l string) bool { return strings.HasPrefix(l, "№ Член правління") }) {
			t.Errorf("a continued table has no head: %q", page[:first+1])
		}
		repeated++
	}
	if repeated == 0 {
		t.Error("no table went over a page")
	}
	for _, n := range names {
		if c := strings.Count(text, n); c < 4 { // present, two tables, signature
			t.Errorf("%s printed %d times", n, c)
		}
	}
}

// Whatever the length before it, a heading has at least two lines, or rows, of its section under it.
func TestNoHeadingEndsAPage(t *testing.T) {
	headings := []string{"Питання №", "Розгляд:", "Запропонував:", "Результати голосування:", "Вирішили:", "Порядок денний:", "Протокол підписують:", "№ Член правління"}
	isHeading := func(l string) bool {
		return slices.ContainsFunc(headings, func(h string) bool { return strings.HasPrefix(l, h) })
	}
	for extra := range 60 {
		p := sample()
		p.Items[0].Report = typed(strings.Repeat("Рядок тексту.\n", extra) + "Кінець.\nСправді кінець.")
		_, byPage := printed(t, p)
		for n, page := range byPage {
			body := page[:len(page)-1]
			if last := body[len(body)-1]; isHeading(last) || last == "«утримався»" || strings.HasPrefix(last, "1 Тестенко") {
				t.Fatalf("%d extra lines: page %d ends with %q", extra, n+1, last)
			}
			// A signature is never cut from its note.
			if strings.HasPrefix(body[len(body)-1], "______") {
				t.Fatalf("%d extra lines: page %d ends with a signature line without its note", extra, n+1)
			}
		}
	}
}

// Every string stays between the margins, however long a word is.
func TestLongWordsStayInside(t *testing.T) {
	long := strings.Repeat("Ш", 300)
	p := sample()
	p.Association.Name, p.Association.Address, p.MeetingForm, p.Signers = long, long, long, long
	p.Board = members(long, "Друга")
	p.Chair = p.Board[0]
	p.Items[0].Subject = long
	p.Items[0].Report, p.Items[0].Decision = typed("до "+long+" після"), typed(long)
	b, err := Printer{}.Print(p)
	if err != nil {
		t.Fatal(err)
	}
	d := newDocument(t)
	const pt = 72 / 25.4
	letters := 0
	for _, page := range pages(t, b) {
		for _, r := range page {
			letters += strings.Count(r.s, "Ш")
			// The regular face is never wider than the bold one, so this cannot fail on text that fits.
			w := d.measure(regular, r.size)(r.s)
			footer := strings.HasPrefix(r.s, "Протокол № ")
			if r.x < left*pt-0.1 || r.x+w*pt > (left+width)*pt+0.1 || !footer && r.y < (297-bottom)*pt {
				t.Fatalf("outside the page: %.1f %.1f %q", r.x, r.y, r.s[:min(len(r.s), 20)])
			}
		}
	}
	// name, address, form, signers, report, decision, the subject twice, the member: list, chair, two tables, signature.
	if want := 300 * 13; letters != want {
		t.Errorf("%d letters of %d", letters, want)
	}
}

func TestShortTailsStayWithTheWordBefore(t *testing.T) {
	for in, want := range map[string]string{
		"БУДИНКУ «ЗРАЗКОВА 1»": "БУДИНКУ «ЗРАЗКОВА\u00a01»",
		"ДІМ «МИР 2020».":      "ДІМ «МИР\u00a02020».",
		"Зразкова 12 і Ко":     "Зразкова\u00a012\u00a0і\u00a0Ко",
	} {
		if got := glueTails(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestTitleHoldsOnlyTheNumber(t *testing.T) {
	b, err := Printer{}.Print(sample())
	if err != nil {
		t.Fatal(err)
	}
	title := []byte{0xfe, 0xff}
	for _, u := range utf16.Encode([]rune("Протокол № 34")) {
		title = binary.BigEndian.AppendUint16(title, u)
	}
	if !bytes.Contains(b, append(append([]byte("/Title ("), title...), ')')) || bytes.Contains(b, []byte("/Author")) || bytes.Contains(b, []byte("/Subject")) {
		t.Error("metadata is not the title alone")
	}
}

func newDocument(t *testing.T) *document {
	t.Helper()
	f := fpdf.New("P", "mm", "A4", "")
	f.AddUTF8FontFromBytes(family, regular, regularTTF)
	f.AddUTF8FontFromBytes(family, bold, boldTTF)
	f.SetFont(family, regular, bodySize)
	fonts, err := parsedFonts()
	if err != nil {
		t.Fatal(err)
	}
	return &document{pdf: f, fonts: fonts}
}
