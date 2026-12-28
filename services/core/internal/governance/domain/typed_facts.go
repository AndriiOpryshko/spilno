package domain

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The search of facts typed as plain text (AC-87). It goes by form and leans to reporting too much: a missed
// number is worse than an extra remark.
//
// shortcut: a person's or a company's name without quotes or a legal form is not recognised, nor is a wrong word,
// an ordinal («другого»), letters typed as digits («ЗОО»), a Roman numeral in letters or a Latin «TOB»; the screen
// says the text has to be read.

type typedFact struct {
	at, to int
	words  string
	// beside is a number standing right beside an inserted sum, where it changes the sum.
	beside bool
	// keys are the normalised forms: the first is the fact itself, the rest are looser ones a source also gives.
	keys []string
}

var (
	months = wordValues(
		"січень січня січні січнем", "лютий лютого лютому лютим", "березень березня березні березнем",
		"квітень квітня квітні квітнем", "травень травня травні травнем", "червень червня червні червнем",
		"липень липня липні липнем", "серпень серпня серпні серпнем", "вересень вересня вересні вереснем",
		"жовтень жовтня жовтні жовтнем", "листопад листопада листопаді листопадом", "грудень грудня грудні груднем",
	)
	// One number a line, its case forms and short forms: a word is compared by its number.
	numberWords = func() map[string]int {
		words := []string{
			"один одна одне одно одного однієї одній одному одним одною однією одну одні одних одними",
			"два дві двох двом двома двоє", "три трьох трьом трьома троє", "чотири чотирьох чотирьом чотирма четверо",
			"шість шести шістьох шістьом шістьма шістьома шестеро", "сім семи сімох сімом сіма сьома семеро",
			"вісім восьми вісьмох вісьмом вісьма вісьмома восьмеро",
			"сорок сорока", "дев'яносто дев'яноста", "сто ста", "двісті двохсот", "триста трьохсот", "чотириста чотирьохсот",
			"п'ятсот п'ятисот", "шістсот шестисот", "сімсот семисот", "вісімсот восьмисот", "дев'ятсот дев'ятисот",
			"тисяча тисячі тисячу тисяч тисячею тисячам тисячами тисячах тис",
			"мільйон мільйона мільйону мільйоном мільйони мільйонів мільйонам мільйонами мільйонах млн",
			"мільярд мільярда мільярду мільярдом мільярди мільярдів мільярдам мільярдами мільярдах млрд",
			"трильйон трильйона трильйону трильйоном трильйони трильйонів трильйонам трильйонами трильйонах трлн",
			"нуль нуля нулю нулем нулі нулів нулям нулями",
			"половина половини половині половину половиною половин",
			"третина третини третині третину третиною третин", "чверть чверті чвертю чвертей",
			"півтора півтори", "півтораста",
			"подвійно подвійний подвійна подвійне подвійні подвійного подвійної подвійному подвійним подвійною подвійну подвійних подвійними",
			"удвічі вдвічі", "утричі втричі", "удвоє вдвоє", "утроє втроє",
			"сотня сотні сотню сотнею сотень сотням сотнями сотнях",
			"десяток десятка десятку десятком десятки десятків десяткам десятками",
			"двічі", "тричі",
		}
		// The numbers that decline as «п'ять» does; some have a collective form too.
		collective := map[string]string{"п'ят": " п'ятеро", "дев'ят": " дев'ятеро", "десят": " десятеро"}
		for _, stem := range strings.Fields("п'ят дев'ят десят одинадцят дванадцят тринадцят чотирнадцят п'ятнадцят шістнадцят сімнадцят вісімнадцят дев'ятнадцят двадцят тридцят") {
			words = append(words, stem+"ь "+stem+"и "+stem+"ьох "+stem+"ьом "+stem+"ьма "+stem+"ьома"+collective[stem])
		}
		for _, stem := range strings.Fields("п'ятдесят шістдесят сімдесят вісімдесят") {
			words = append(words, stem+" "+stem+"и "+stem+"ьох "+stem+"ьом "+stem+"ьма "+stem+"ьома")
		}
		out := wordValues(words...)
		// A model also writes them without the apostrophe.
		for w, n := range out {
			out[strings.ReplaceAll(w, "'", "")] = n
		}
		return out
	}()

	// The other words that hold a number, matched without their apostrophes: «подвоєння», «вчетверо», «п'ятиденний».
	// The group is what two forms of one word share.
	numberWord = regexp.MustCompile(`^(?:(подвоєн|потроєн|потрійн)\p{L}*|[ув]((?:четвер|пятер|шестер|семер|восьмер|девятер|десятер)о)|` +
		`((?:(?:одно|дво|двох|три|трьох|чотири|чотирьох|пяти|шести|семи|восьми|девяти|десяти|одинадцяти|дванадцяти|` +
		`тринадцяти|чотирнадцяти|пятнадцяти|шістнадцяти|сімнадцяти|вісімнадцяти|девятнадцяти|двадцяти|тридцяти|сорока|` +
		`пятдесяти|шістдесяти|сімдесяти|вісімдесяти|девяносто|сто|двохсот|трьохсот|чотирьохсот|пятисот|шестисот|` +
		`семисот|восьмисот|девятисот)+)(?:тисячн|мільйонн|мільярдн|відсотков|денн|тижнев|місячн|річн|кратн|разов))\p{L}{0,4})$`)

	numericDate  = regexp.MustCompile(`(\d{4})-(\d{2})-(\d{2})|(\d{1,2})[./](\d{1,2})[./](\d{4}|\d{2})`)
	wordedDate   = regexp.MustCompile(`[«"]?(\d{1,2})[»"]?(?:-?го)? (\p{L}+)(?: (\d{4})(?: ?(?:року|р\.))?)?`)
	monthAlone   = regexp.MustCompile(`(\p{L}+)(?: (\d{4})(?: ?(?:року|році|рік|р\.))?)?`)
	legalName    = regexp.MustCompile(`(ПрАТ|ТзОВ|ТОВ|ПП|ФОП|ОСББ|ПАТ|АТ|КНП|КП|ДП|[Тт]овариств(?:о|а|у|ом|і)) [«"]?(\p{Lu}[\p{L}'-]*(?: \p{Lu}[\p{L}'-]*){0,2})`)
	noVAT        = regexp.MustCompile(`(?i)без (?:урахування )?(?:пдв|податку на додану вартість)`)
	numberSymbol = regexp.MustCompile(`[\p{No}\p{Nl}]+`) // ½, ², Ⅳ
	number       = regexp.MustCompile(`(?:№ ?)?(\d{1,3}(?: \d{3})+(?:[.,]\d+)?|\d+(?:[.,/–-]\d+)*)( ?%| відсотк\p{L}*| процент\p{L}*)?`)
	word         = regexp.MustCompile(`\p{L}+(?:'\p{L}+)*`)
)

// wordValues maps every word of the n-th line to n, from 1.
func wordValues(lines ...string) map[string]int {
	out := map[string]int{}
	for i, line := range lines {
		for _, w := range strings.Fields(line) {
			out[w] = i + 1
		}
	}
	return out
}

// factKey is the key of a word that holds a number: a number word, half of one («півтисячі») or a numberWord.
func factKey(w string) (string, bool) {
	if n := numberWords[w]; n > 0 {
		return strconv.Itoa(n), true
	}
	bare := strings.ReplaceAll(w, "'", "")
	if half, ok := strings.CutPrefix(bare, "пів"); ok && numberWords[half] > 0 {
		return "пів " + strconv.Itoa(numberWords[half]), false
	}
	if m := numberWord.FindStringSubmatch(bare); m != nil {
		return m[1] + m[2] + m[3], false
	}
	return "", false
}

func legalForm(w string) bool {
	return slices.ContainsFunc([]string{"прат", "тзов", "тов", "пп", "фоп", "осбб", "пат", "ат", "кнп", "кп", "дп"}, func(f string) bool { return strings.EqualFold(f, w) })
}

// plain makes one kind of space, apostrophe, straight quote and digit of the many.
func plain(s string) string {
	return strings.Join(strings.Fields(strings.Map(plainRune, s)), " ")
}

func plainRune(r rune) rune {
	switch {
	case unicode.IsSpace(r):
		return ' '
	case strings.ContainsRune("’ʼ‘`′´＇", r):
		return '\''
	case strings.ContainsRune("“”„", r):
		return '"'
	case r > unicode.MaxASCII && unicode.IsDigit(r):
		return asciiDigit(r)
	}
	return r
}

// asciiDigit is the digit of another script as 0 to 9: the digits of each come ten in a row, from zero.
func asciiDigit(r rune) rune {
	for _, x := range unicode.Digit.R16 {
		if r >= rune(x.Lo) && r <= rune(x.Hi) {
			return '0' + (r-rune(x.Lo))%10
		}
	}
	for _, x := range unicode.Digit.R32 {
		if r >= rune(x.Lo) && r <= rune(x.Hi) {
			return '0' + (r-rune(x.Lo))%10
		}
	}
	return r
}

// sumMark stands in a text where an inserted sum is.
const sumMark = "\uE000"

// besideSum reports whether only spaces, a dash, an arithmetic sign or a bracket part s[from:to] from a sum, or a
// colon after the sum, or whether s[from:to] is a fraction glued to it («,50»).
func besideSum(s string, from, to int) bool {
	const between = " -‐‑‒–—―−×*xXхХ([{/÷+·•=)"
	before := s[:from]
	return strings.HasSuffix(strings.TrimRight(before, between+":"), sumMark) ||
		strings.HasSuffix(before, sumMark+",") || strings.HasSuffix(before, sumMark+".") ||
		strings.HasPrefix(strings.TrimLeft(s[to:], between), sumMark)
}

// markedText is typedText with sumMark where a sum stands.
func markedText(fragments []Fragment) string {
	var out strings.Builder
	for _, f := range fragments {
		switch {
		case f.isSum():
			out.WriteString(sumMark)
		case f.isValue():
			out.WriteByte('|')
		}
		out.WriteString(f.Text)
	}
	return out.String()
}

// findFacts lists the facts of text in their order; «без ПДВ» is one only with withVAT.
func findFacts(text string, withVAT bool) []typedFact {
	s := plain(text)
	rest := []byte(s) // what is found is masked, so that a date is not also three numbers
	var out []typedFact
	take := func(from, to int, keys ...string) {
		out = append(out, typedFact{at: from, to: to, words: cutAtWord(s[from:to], 500), keys: keys})
		for i := from; i < to; i++ {
			rest[i] = '|'
		}
	}
	each := func(re *regexp.Regexp, found func(m []int, group func(int) string)) {
		current := string(rest)
		for _, m := range re.FindAllStringSubmatchIndex(current, -1) {
			found(m, func(n int) string {
				if m[2*n] < 0 {
					return ""
				}
				return current[m[2*n]:m[2*n+1]]
			})
		}
	}
	atoi := func(v string) int { n, _ := strconv.Atoi(v); return n }
	date := func(from, to, day, month int, year string) {
		dayKey, monthKey := fmt.Sprintf("d:%02d-%02d", month, day), fmt.Sprintf("m:%02d", month)
		if year == "" {
			take(from, to, dayKey, monthKey)
			return
		}
		y := atoi(year)
		if len(year) == 2 {
			y += 2000
		}
		take(from, to, fmt.Sprintf("d:%d-%02d-%02d", y, month, day), dayKey, fmt.Sprintf("%s-%d", monthKey, y), monthKey)
	}

	each(numericDate, func(m []int, g func(int) string) {
		if g(1) != "" {
			date(m[0], m[1], atoi(g(3)), atoi(g(2)), g(1))
		} else {
			date(m[0], m[1], atoi(g(4)), atoi(g(5)), g(6))
		}
	})
	each(wordedDate, func(m []int, g func(int) string) {
		if month := months[strings.ToLower(g(2))]; month > 0 {
			date(m[0], m[1], atoi(g(1)), month, g(3))
		}
	})

	name := func(from, to int, form, value string) {
		value = strings.ToLower(plain(strings.NewReplacer("«", " ", "»", " ", `"`, " ").Replace(value)))
		if value == "" {
			return
		}
		if form == "" {
			take(from, to, "name:"+value)
		} else {
			take(from, to, "name:"+strings.ToLower(form)+" "+value, "name:"+value)
		}
	}
	for _, q := range quoted(string(rest)) {
		from, form := q[0], ""
		before := strings.TrimSuffix(s[:from], " ")
		if last := before[strings.LastIndexByte(before, ' ')+1:]; legalForm(last) {
			from, form = len(before)-len(last), last
		}
		name(from, q[1], form, s[q[0]:q[1]])
	}
	each(legalName, func(m []int, g func(int) string) {
		if r, _ := utf8.DecodeLastRuneInString(s[:m[0]]); !unicode.IsLetter(r) {
			name(m[0], m[1], g(1), g(2))
		}
	})
	each(monthAlone, func(m []int, g func(int) string) {
		month := months[strings.ToLower(g(1))]
		switch {
		case month == 0:
		case g(2) == "":
			take(m[0], m[1], fmt.Sprintf("m:%02d", month))
		default:
			take(m[0], m[1], fmt.Sprintf("m:%02d-%s", month, g(2)), fmt.Sprintf("m:%02d", month))
		}
	})
	if withVAT {
		each(noVAT, func(m []int, _ func(int) string) { take(m[0], m[1], "no_vat") })
	}
	// amount takes a number: beside a sum it changes it.
	amount := func(from, to int, key string) {
		take(from, to, key)
		out[len(out)-1].beside = besideSum(s, from, to)
	}
	each(numberSymbol, func(m []int, g func(int) string) { amount(m[0], m[1], "s:"+g(0)) })
	each(number, func(m []int, g func(int) string) {
		value := g(1)
		key := "n:" + strings.ReplaceAll(value, " ", "")
		if hundredths, ok := ParsePrintedAmount(value); ok {
			key = "n:" + strconv.FormatInt(hundredths, 10)
		}
		if g(2) != "" {
			key += "%"
		}
		amount(m[0], m[1], key)
	})

	// Number words next to each other are one number.
	current := string(rest)
	from, to := -1, -1
	var run []string
	flush := func() {
		if run != nil {
			amount(from, to, "w:"+strings.Join(run, " "))
			run = nil
		}
	}
	for _, m := range word.FindAllStringIndex(current, -1) {
		w := strings.ToLower(current[m[0]:m[1]])
		key, counts := factKey(w)
		if !counts {
			flush()
			switch {
			case key != "":
				amount(m[0], m[1], "w:"+key)
			case w == "пів" && besideSum(s, m[0], m[1]): // «пів року» is no number
				amount(m[0], m[1], "w:"+w)
			}
			continue
		}
		if run != nil && current[to:m[0]] != " " && current[to:m[0]] != "-" {
			flush()
		}
		if run == nil {
			from = m[0]
		}
		run, to = append(run, key), m[1]
	}
	flush()

	slices.SortStableFunc(out, func(a, b typedFact) int { return cmp.Compare(a.at, b.at) })
	return out
}

// quoted are the outermost spans in «» or "", as byte ranges. A « never closed is closed at the end of the first
// quote inside it, so that one missing » hides no company.
func quoted(s string) [][2]int {
	ends := map[int]int{} // where the « at a byte ends
	var open []int
	for i, r := range s {
		switch {
		case r == '«':
			open = append(open, i)
		case r == '»' && len(open) > 0:
			ends[open[len(open)-1]] = i + len("»")
			open = open[:len(open)-1]
		}
	}
	var out [][2]int
	// mark is how many spans stood before the unclosed «: what was between it and a quote inside it is dropped.
	straight, unclosed, mark, done := -1, -1, 0, 0
	for i, r := range s {
		if i < done {
			continue
		}
		switch r {
		case '«':
			end, ok := ends[i]
			switch {
			case !ok:
				unclosed, mark, straight = i, len(out), -1
				continue
			case unclosed >= 0:
				out = append(out[:mark], [2]int{unclosed, end})
			default:
				out = append(out, [2]int{i, end})
			}
			unclosed, straight, done = -1, -1, end
		case '"':
			if straight < 0 {
				straight = i
			} else {
				out, straight = append(out, [2]int{straight, i + 1}), -1
			}
		}
	}
	return out
}

type knownFacts struct {
	description, template map[string]bool
	// names are the words of the names of people in the samples sent, said the words the person typed.
	names, said []string
}

// factSources are the facts a person has given: in the comment, answers and wishes, and in the template used.
func factSources(src ProposalSource, used *LabelledTemplate) knownFacts {
	known := knownFacts{description: map[string]bool{}, template: map[string]bool{}}
	add := func(into map[string]bool, texts ...string) {
		for _, text := range texts {
			for _, f := range findFacts(visible(text), true) {
				for _, key := range f.keys {
					into[key] = true
				}
			}
		}
	}
	said := []string{src.Comment}
	for _, r := range src.Rounds {
		said = append(said, r.Change)
		for _, a := range r.Answers {
			said = append(said, a.Answer)
		}
	}
	add(known.description, said...)
	for _, text := range said {
		known.said = append(known.said, nameWord.FindAllString(plain(visible(text)), -1)...)
	}
	// The names of every sample sent: the model may have copied from one it does not name.
	for _, t := range src.Templates {
		known.names = append(known.names, nameWords(sampleTexts(t.Template)...)...)
	}
	if used == nil {
		return known
	}
	add(known.template, sampleTexts(used.Template)...)
	if used.BasisNumber != nil {
		add(known.template, *used.BasisNumber)
	}
	if used.BasisDate != nil {
		add(known.template, used.BasisDate.Format(textDate))
	}
	if share := used.share(); share != nil {
		// An area in hundredths is the same integer as a printed number read into hundredths.
		known.template["n:"+strconv.FormatInt(share.Part, 10)] = true
		known.template["n:"+strconv.FormatInt(share.Whole, 10)] = true
	}
	return known
}

// remarks are the facts of one text, each once.
func (k knownFacts) remarks(part, text string, withVAT bool) []Remark {
	var out []Remark
	seen := map[string]int{}
	for _, f := range findFacts(text, withVAT) {
		key := f.keys[0]
		if strings.HasPrefix(key, "w:") {
			key = "w:" + strings.ToLower(f.words) // each form is listed, so that each can be found on the screen
		}
		i, again := seen[key]
		if again {
			if f.beside {
				out[i].Kind, out[i].Text = RemarkNowhere, &f.words
			}
			continue
		}
		seen[key] = len(out)
		kind := RemarkNowhere
		switch {
		case f.beside:
		case k.description[f.keys[0]]:
			kind = RemarkInDescription
		case k.template[f.keys[0]]:
			kind = RemarkInTemplate
		}
		out = append(out, Remark{Part: part, Kind: kind, Text: &f.words})
	}
	return out
}
