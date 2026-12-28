package domain

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Taking an example of an earlier protocol apart without a model (ADR-0025, AC-124, AC-126). The text may go to Google
// later, so every fact and contact the search finds gives way to a named variable.
//
// Left as typed, on purpose: the numbers of list lines («1.», «2)») and of question headings («Питання №1»), and the
// quoted vote words «За», «Проти», «Утримався».
//
// shortcut: the search goes by form. A surname alone, a name of two words with no role beside it, a company without
// quotes or a legal form, a street written without «вул.» and ordinals («другого») stay; the screen says the text has
// to be read.

// The limits of the contract's ExampleReading.
const (
	maxExampleText      = 100_000
	maxExampleLayout    = 10_000
	maxExampleQuestions = 20
	maxExampleFacts     = 1000
	maxExampleName      = 500
	maxSampleText       = 5000
	maxFactText         = 500
)

// ExampleReading is what was made of an example. Layout and Questions are empty unless Recognised.
type ExampleReading struct {
	Recognised bool
	WholeText  string
	Layout     *string
	Questions  []ExampleQuestion
	Facts      []ExampleFact
}

// ExampleQuestion is one question of an example as the texts of a sample.
type ExampleQuestion struct {
	Name                     string
	Report, Motion, Decision *string
}

// ExampleFact is what stood in the example and the variable, braces included, now in its place.
type ExampleFact struct{ Variable, Text string }

// The classes of a place to replace, the strongest first: of two that overlap the stronger names both.
const (
	classContact = iota
	classNumber
	classCompany
	classPerson
	classDate
	classSum
	classOther
)

type place struct {
	from, to int
	class    int
	base     string // the variable it asks for, without braces and number
	key      string // equal values have equal keys
	strong   bool   // base says the kind, so it wins over the bases of the other places of the key
}

const capWord = `\p{Lu}[\p{Ll}'’ʼ-]+`

// A stop after the currency is left: it may end a sentence.
const sumCurrency = `(?:грн|гривень|гривні|гривня|UAH)(?:\.?[ \t]*\d\d[ \t]*коп(?:ійок|ійки|ійка)?)?`

var (
	// The group is what is replaced.
	contacts = []struct {
		re    *regexp.Regexp
		base  string
		class int
	}{
		{regexp.MustCompile(`([^\s|«»"(),;]+@[^\s|«»"(),;]*[\p{L}\d])`), "пошта", classContact},
		{regexp.MustCompile(`((?:https?://|www\.)[^\s|«»"]+)`), "посилання", classContact},
		{regexp.MustCompile(`(UA ?\d{2}(?: ?\d){10,27})`), "банківський_рахунок", classContact},
		{regexp.MustCompile(`(?:р/р|п/р|IBAN|рахунок отримувача)[ :№]*(\d{8,29})`), "банківський_рахунок", classContact},
		{regexp.MustCompile(`((?:\+?38[ (-]{0,2})?\(?\b0\d{2}\)?[ -]?\d{3}[ -]?\d{2}[ -]?\d{2})\b`), "телефон", classContact},
		{regexp.MustCompile(`(?:ЄДРПОУ|ЕДРПОУ)[ :№]*(\d{6,10})`), "код_постачальника", classContact},
		{regexp.MustCompile(`(?:РНОКПП|ІПН|ІНН|податковий номер)[ :№]*(\d{8,12})`), "податковий_номер", classContact},
		{regexp.MustCompile(`((?:(?:\b\d{5}, ?)?(?:м\.|місто|с\.|смт) ?` + capWord + `, ?)?` +
			`(?:вул\.|вулиц[яіюе]|просп\.|проспект\p{L}*|пр-т|бул\.|бульвар\p{L}*|пров\.|провул\p{L}+|пл\.|площ[аіу]|шосе|узвіз|набережн\p{L}+) ?` +
			`[«"]?` + capWord + `(?: ` + capWord + `){0,2}[»"]?` +
			`(?:,? ?(?:буд\.|будинок|будинку|б\.)? ?\d+(?:[/-]\d+)?(?:-?\p{L})?\b)?` +
			`(?:,? ?(?:кв\.|квартира|оф\.|офіс|прим\.|приміщення) ?№? ?\d+)?)`), "адреса", classContact},
		{regexp.MustCompile(`(?i:кв\.|квартир\p{L}*|приміщенн\p{L}*) ?№? ?(\d+(?:-?[а-яіїєґ]\b)?)`), "квартира", classContact},
		{regexp.MustCompile(`№ ?([\p{L}\d]*(?:[/\\-][\p{L}\d]+)*)`), "номер", classNumber},
	}

	// Names FindNames does not take: after a role, beside a signing line, with one initial.
	people = []*regexp.Regexp{
		regexp.MustCompile(`(?i:директор\p{L}*|головуюч\p{L}*|голов[аиіу] правління|секретар\p{L}*|бухгалтер\p{L}*|інженер\p{L}*|доповідач\p{L}*|співвласни\p{L}*|громадян\p{L}*|пані|пана?|гр\.)` +
			`[ \t:—–-]+(` + capWord + `(?: ` + capWord + `){1,2})`),
		regexp.MustCompile(`_{3,}[ \t/]*(` + capWord + `(?: ` + capWord + `){1,2})`),
		regexp.MustCompile(`(` + capWord + `(?: ` + capWord + `){1,2})[ \t/]*_{3,}`),
		regexp.MustCompile(`(` + capWord + ` \p{Lu}\.(?: ?\p{Lu}\.)?)`),
		regexp.MustCompile(`(?:^|[^\p{L}])(\p{Lu}\. ?(?:\p{Lu}\. ?)?` + capWord + `)`),
	}

	listNumber     = regexp.MustCompile(`(?m)^[ \t]*\d{1,2}[.)][ \t]+[\p{L}«"{(]`)
	questionNumber = regexp.MustCompile(`(?mi)^[ \t*>]*питання[ \t]*№?[ \t]*\d{1,2}[.:]?|^[ \t*>]*по[ \t]+\d{1,2}(?:-?му)?[ \t]+питанню`)

	// What makes a sum one with the number before it: the currency, the kopiyky and the sum in words.
	afterSum = regexp.MustCompile(`^(?:[ \t]*` + sumCurrency + `)?` +
		`(?:\s*\([^()]{0,300}?(?:грн|гривен|гривн|копі|коп\.|тисяч|мільйон)[^()]{0,100}\))?(?:[ \t]*` + sumCurrency + `)?`)
	currencyNext = regexp.MustCompile(`^\s*(?:\([^()]*\)\s*)?(?:грн|гривн|гривен|UAH|коп)`)
	decimals     = regexp.MustCompile(`[.,]\d\d$`)
	sumBefore    = regexp.MustCompile(`(?i)(?:сум[аиуі]|вартіст[ью]|вартості)[ :—–-]*(?:в |у |становить )?$`)
	vatBefore    = regexp.MustCompile(`(?i)пдв(?: \d\d ?%)?[ :—–-]*$`)
	noVATNext    = regexp.MustCompile(`(?i)^[^.;|]{0,40}?без (?:урахування )?пдв`)

	// The word of a document or of the meeting; the group that matched names the kind.
	kindWord  = regexp.MustCompile(`(?i)(?:^|[^\p{L}])(?:(рахун(?:ок|к\p{L}+))|(догов[оі]р\p{L}*)|(акт(?:а|у|ом|і|и|ів)?(?:$|[^\p{L}]))|(кошторис\p{L}*)|(документ\p{L}*)|(засідання|протокол\p{L}*))`)
	kindNames = []string{"рахунка", "договору", "акта", "кошторису", "документа", "засідання"}
	noKind    = regexp.MustCompile(`(?i)(?:за|на) рахунок`)

	variableShape = regexp.MustCompile(`[{}]`)
)

// kindBefore is the kind of document named nearest before at, "" when none is.
func kindBefore(s string, at int) string {
	from := max(0, at-200)
	for from < at && !utf8.RuneStart(s[from]) {
		from++
	}
	before := noKind.ReplaceAllString(s[from:at], " ")
	found := kindWord.FindAllStringSubmatchIndex(before, -1)
	if found == nil {
		return ""
	}
	m := found[len(found)-1]
	for i, name := range kindNames {
		if m[2*i+2] >= 0 {
			return name
		}
	}
	return ""
}

func nameKey(s string) string {
	return strings.ToLower(plain(strings.NewReplacer("«", " ", "»", " ", `"`, " ").Replace(s)))
}

// placesOf are the places of s that hold a fact, a name or a contact. They may overlap.
func placesOf(s string) []place {
	var out []place
	for _, c := range contacts {
		for _, m := range c.re.FindAllStringSubmatchIndex(s, -1) {
			from, to := m[2], m[3]
			value := s[from:to]
			if !strings.ContainsFunc(value, unicode.IsDigit) && (c.class == classNumber || c.base != "пошта" && c.base != "посилання" && c.base != "адреса") {
				continue
			}
			p := place{from: from, to: to, class: c.class, base: c.base, key: c.base + ":" + nameKey(value)}
			// A code above the title of the protocol is the association's own.
			if c.base == "код_постачальника" && !strings.Contains(strings.ToLower(s[:from]), "протокол") && strings.Contains(strings.ToLower(s[from:]), "протокол") {
				p.base = "код_осбб"
			}
			if c.class == classNumber {
				if kind := kindBefore(s, from); kind != "" && kind != "засідання" {
					p.base, p.strong = "номер_"+kind, true
				}
				p.key = "номер:" + nameKey(value)
			}
			out = append(out, p)
		}
	}
	person := func(from, to int) {
		out = append(out, place{from: from, to: to, class: classPerson, base: "особа", key: "особа:" + nameKey(s[from:to])})
		near := s[max(0, from-200):from]
		line := near[strings.LastIndexByte(near, '\n')+1:]
		lower := strings.ToLower(line)
		if strings.Contains(lower, "голов") && (strings.Contains(lower, "слухали") || strings.Contains(lower, "розгляд") || strings.Contains(lower, "допов")) {
			out[len(out)-1].base, out[len(out)-1].strong = "доповідач", true
		}
	}
	for _, r := range FindNames(s) {
		person(r[0], r[1])
	}
	for _, re := range people {
		for _, m := range re.FindAllStringSubmatchIndex(s, -1) {
			person(m[2], m[3])
		}
	}

	text, from, to := plainAt(s)
	for _, f := range findFacts(text, true) {
		p := place{from: from[f.at], to: to[f.to-1], class: classOther, key: f.keys[0]}
		words := text[f.at:f.to]
		kind := kindBefore(s, p.from)
		suffix := ""
		if kind != "" {
			suffix = "_" + kind
		}
		switch head, _, _ := strings.Cut(f.keys[0], ":"); head {
		case "name":
			if voteWord(words) {
				continue
			}
			value := strings.TrimPrefix(f.keys[len(f.keys)-1], "name:")
			p.class, p.base, p.key = classCompany, "назва", value
			before := s[max(0, p.from-90):p.from]
			switch {
			case strings.HasPrefix(f.keys[0], "name:осбб ") || strings.HasPrefix(strings.ToLower(words), "осбб") || strings.Contains(strings.ToLower(before), "співвласник"):
				p.base, p.strong = "назва_осбб", true
			case len(f.keys) > 1 || legalForm(firstWord(words)) || strings.HasPrefix(strings.ToLower(words), "товариств"):
				p.base, p.strong = "постачальник", true
			}
		case "d", "m":
			p.class, p.base = classDate, "дата"+suffix
			if head == "m" {
				p.base = "місяць"
			}
			p.strong = head == "d" && suffix != ""
		case "no_vat":
			p.base = "без_пдв"
		case "n":
			digits := strings.TrimLeft(words, "№ ")
			switch {
			case strings.Contains(f.keys[0], "%"):
				p.base = "відсоток_частки"
			case strings.HasPrefix(words, "№"):
				p.from += len("№")
				for p.from < p.to && s[p.from] == ' ' {
					p.from++
				}
				p.class, p.base, p.strong, p.key = classNumber, "номер"+suffix, suffix != "", "номер:"+nameKey(digits)
				if kind == "засідання" {
					p.base, p.strong = "номер", false
				}
			case currencyNext.MatchString(s[p.to:]) || decimals.MatchString(digits) || sumBefore.MatchString(s[max(0, p.from-60):p.from]):
				p.class, p.base, p.strong, p.key = classSum, "сума", false, "сума:"+f.keys[0]
				if kind != "" && kind != "засідання" {
					p.base, p.strong = "сума"+suffix, true
				}
				switch {
				case vatBefore.MatchString(s[max(0, p.from-30):p.from]):
					p.base, p.strong = "пдв", true
				case noVATNext.MatchString(s[p.to:]):
					p.base, p.strong = "сума_без_пдв", true
				}
				p.to += len(afterSum.FindString(s[p.to:]))
			default:
				p.base = "число"
			}
		default:
			p.base = "число"
		}
		out = append(out, p)
	}
	return out
}

func firstWord(s string) string {
	w, _, _ := strings.Cut(s, " ")
	return w
}

// voteWord reports the quoted words of a vote, which are no names.
func voteWord(quoted string) bool {
	switch strings.Trim(strings.ToLower(quoted), `«»" `) {
	case "за", "проти", "утримався", "утрималась", "утрималися", "утримались", "утримуюсь":
		return true
	}
	return false
}

// knownNames are the companies and surnames found so far, by key: they are looked for without their quotes, form or
// initials too, in any case form.
type knownNames map[string]struct {
	re *regexp.Regexp
	p  place
}

// elsewhere learns the names of found and returns where the known ones stand in s.
func (k knownNames) elsewhere(s string, found []place) []place {
	for _, p := range found {
		if _, ok := k[p.key]; ok {
			continue
		}
		var re *regexp.Regexp
		switch p.class {
		case classCompany:
			if core := p.key; utf8.RuneCountInString(core) >= 5 && p.base != "назва" {
				re = regexp.MustCompile(`(?i)` + strings.ReplaceAll(regexp.QuoteMeta(core), " ", `\s+`))
			}
		case classPerson:
			surname := ""
			words := nameWord.FindAllString(s[p.from:p.to], -1)
			long := slices.DeleteFunc(slices.Clone(words), func(w string) bool { return utf8.RuneCountInString(w) < 3 })
			switch {
			case len(long) == 1 && len(words) > 1: // with initials
				surname = long[0]
			case len(long) == 3 && patronymic.MatchString(strings.ToLower(long[2])):
				surname = long[0]
			case len(long) == 3 && patronymic.MatchString(strings.ToLower(long[1])):
				surname = long[2]
			}
			if stem := strings.TrimRight(surname, "аяуюоеєиіїйь"); utf8.RuneCountInString(stem) >= 5 {
				re = regexp.MustCompile(regexp.QuoteMeta(stem) + `\p{Ll}{0,4}`)
			}
		}
		if re != nil {
			k[p.key] = struct {
				re *regexp.Regexp
				p  place
			}{re, p}
		}
	}
	var out []place
	for _, key := range slices.Sorted(maps.Keys(k)) {
		for _, m := range k[key].re.FindAllStringIndex(s, -1) {
			before, _ := utf8.DecodeLastRuneInString(s[:m[0]])
			after, _ := utf8.DecodeRuneInString(s[m[1]:])
			if !unicode.IsLetter(before) && !unicode.IsLetter(after) {
				same := k[key].p
				same.from, same.to = m[0], m[1]
				out = append(out, same)
			}
		}
	}
	return out
}

// numbering are the places of the numbers of list lines and question headings.
func numbering(s string) [][]int {
	return append(listNumber.FindAllStringIndex(s, -1), questionNumber.FindAllStringIndex(s, -1)...)
}

// mask writes «|» over every variable and keeps the length.
func mask(s string) (string, [][]int) {
	at := variable.FindAllStringIndex(s, -1)
	out := []byte(s)
	for _, m := range at {
		for i := m[0]; i < m[1]; i++ {
			out[i] = '|'
		}
	}
	return string(out), at
}

// open are the places of s still to replace: cut around the variables, joined where they overlap, without numbering.
func open(s string, names knownNames) []place {
	masked, variables := mask(s)
	found := placesOf(masked)
	found = append(found, names.elsewhere(masked, found)...)
	numbers := numbering(s)
	var kept []place
	for _, p := range found {
		if slices.ContainsFunc(numbers, func(n []int) bool { return p.from >= n[0] && p.to <= n[1] }) {
			continue
		}
		cut := func(from, to int) {
			from += len(s[from:to]) - len(strings.TrimLeftFunc(s[from:to], unicode.IsSpace))
			to = from + len(strings.TrimRightFunc(s[from:to], unicode.IsSpace))
			if from < to && strings.ContainsFunc(s[from:to], func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) {
				q := p
				q.from, q.to = from, to
				kept = append(kept, q)
			}
		}
		around := func(at, to int) {
			first, _ := slices.BinarySearchFunc(variables, at, func(v []int, at int) int { return cmp.Compare(v[1], at+1) })
			for _, v := range variables[first:] {
				if v[0] >= to {
					break
				}
				if v[1] > at && v[0] < to {
					cut(at, v[0])
					at = v[1]
				}
			}
			cut(at, to)
		}
		if p.class != classPerson {
			around(p.from, p.to)
			continue
		}
		// The search of names reads over line breaks, for wrapped text, and so takes the next line's first word: the
		// heading of a part is never a piece of a name, nor is what follows a whole name.
		at := p.from
		for i := p.from; i < p.to; i++ {
			if s[i] != '\n' || i < at {
				continue
			}
			line, _, _ := strings.Cut(s[i+1:], "\n")
			whole := len(FindNames(s[at:i])) > 0
			part := readPart(line)
			rest := s[i+1 : max(i+1, p.to)]
			after := strings.TrimLeftFunc(rest, unicode.IsSpace)
			next, _, _ := strings.Cut(after, "\n")
			// A wrapped name goes on; after a whole name the next line stands by itself.
			if part.kind == noHeading && !whole {
				continue
			}
			around(at, i)
			at = i + 1
			for _, w := range strings.Fields(part.head) {
				if found := strings.Index(s[at:], w); found >= 0 {
					at += found + len(w)
				}
			}
			if whole && part.kind == noHeading && len(FindNames(next)) == 0 {
				at = i + 1 + len(rest) - len(after) + len(next)
			}
		}
		if at < p.to {
			around(at, p.to)
		}
	}
	slices.SortStableFunc(kept, func(a, b place) int { return cmp.Or(cmp.Compare(a.from, b.from), cmp.Compare(a.class, b.class)) })
	var out []place
	for _, p := range kept {
		if n := len(out); n > 0 && p.from < out[n-1].to {
			last := &out[n-1]
			to := max(last.to, p.to)
			if p.class < last.class || p.class == last.class && p.strong && !last.strong {
				from := last.from
				*last = p
				last.from = from
			}
			last.to = to
			continue
		}
		out = append(out, p)
	}
	return out
}

// replaceFacts puts a variable in place of every fact, name and contact, the same one for the same value.
func replaceFacts(text string) (string, []ExampleFact, bool) {
	var (
		facts  []ExampleFact
		listed = map[ExampleFact]bool{}
		names  = map[string]string{} // variables by key
		others = knownNames{}
		taken  = map[string]int{} // by base
	)
	// A replacement may bring two words together into one more fact, so it is searched again.
	for range 5 {
		found := open(text, others)
		if len(found) == 0 {
			return text, facts, true
		}
		base := map[string]string{}
		strong := map[string]bool{}
		for _, p := range found {
			if _, ok := base[p.key]; !ok || p.strong && !strong[p.key] {
				base[p.key], strong[p.key] = p.base, p.strong
			}
		}
		var out strings.Builder
		at := 0
		for _, p := range found {
			name := names[p.key]
			if name == "" {
				b := base[p.key]
				taken[b]++
				name = "{" + b + "}"
				if n := taken[b]; n > 1 {
					name = "{" + b + "_" + strconv.Itoa(n) + "}"
				}
				names[p.key] = name
			}
			words := text[p.from:p.to]
			// A fact wrapped over lines keeps their number, so that the parts stay where they were.
			out.WriteString(text[at:p.from])
			out.WriteString(strings.Repeat("\n", strings.Count(words, "\n")))
			out.WriteString(name)
			at = p.to
			// Nothing is cut: a longer one is listed in pieces, each with the same variable.
			for words != "" {
				piece := cutAtWord(words, maxFactText)
				if piece == "" {
					break
				}
				if f := (ExampleFact{Variable: name, Text: piece}); !listed[f] {
					listed[f] = true
					facts = append(facts, f)
				}
				words = strings.TrimSpace(strings.TrimPrefix(words, piece))
			}
		}
		out.WriteString(text[at:])
		text = out.String()
	}
	return text, facts, len(open(text, others)) == 0
}

// ReadExample takes the text of an example apart. An error is governance.example_invalid: no text, or more of it or of
// its facts than an answer can hold.
func ReadExample(text string) (ExampleReading, error) {
	refused := func(reason string) (ExampleReading, error) {
		return ExampleReading{}, &CodedFieldsError{Code: CodeExampleInvalid, Fields: []FieldIssue{{Pointer: "/text", Detail: reason}}}
	}
	if utf8.RuneCountInString(text) > maxExampleText {
		return refused("text_too_long")
	}
	// Braces of the example would read as variables, and what they hold would not be searched.
	text = variableShape.ReplaceAllStringFunc(lineBreaks.Replace(strings.ToValidUTF8(text, "")), func(b string) string {
		if b == "{" {
			return "("
		}
		return ")"
	})
	if strings.TrimSpace(text) == "" {
		return refused("no_text")
	}
	whole, facts, clean := replaceFacts(text)
	switch {
	case !clean || len(facts) > maxExampleFacts:
		return refused("too_many_facts")
	case utf8.RuneCountInString(whole) > maxExampleText:
		return refused("text_too_long")
	}
	out := ExampleReading{WholeText: whole, Facts: facts, Questions: []ExampleQuestion{}}
	if layout, questions, ok := splitProtocol(whole); ok {
		out.Recognised, out.Layout, out.Questions = true, layout, questions
	}
	return out, nil
}

// NewFacts are the facts, names and contacts of the answer of a model that the sent texts do not hold, each once, as the
// answer words them. With nothing sent, as for a scan, every one of the answer is listed (AC-125, AC-133). Values are
// compared by their keys, so «1234,00» is «1 234,00». The list is not cut.
func NewFacts(answer, sent []string) []string {
	known := map[string]bool{}
	for _, s := range sent {
		s, _ = mask(s)
		for _, p := range placesOf(visible(s)) {
			known[bare(p.key)] = true
		}
		text, _, _ := plainAt(s)
		for _, f := range findFacts(text, true) {
			for _, key := range f.keys {
				known[bare(key)] = true
			}
		}
	}
	var out []string
	for _, s := range answer {
		for _, p := range open(s, knownNames{}) {
			if key := bare(p.key); !known[key] {
				known[key] = true
				out = append(out, cutAtWord(s[p.from:p.to], maxFactText))
			}
		}
	}
	return out
}

// bare is a key without the class of its place: a number is the same value with «№», as a sum or alone.
func bare(key string) string {
	for _, class := range []string{"сума:", "номер:"} {
		if rest, ok := strings.CutPrefix(key, class); ok {
			key = rest
		}
	}
	if rest, ok := strings.CutPrefix(key, "n:"); ok {
		if n, err := strconv.ParseInt(rest, 10, 64); err == nil && n%100 == 0 {
			return strconv.FormatInt(n/100, 10)
		}
		return rest
	}
	return key
}
