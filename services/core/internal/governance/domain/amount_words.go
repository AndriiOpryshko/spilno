package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// A sum as a protocol prints it (AC-105). The web writes the same: testdata/amounts_in_words.json.

// FormatUAH writes kopiykas, not negative, as the web's formatUah does: «12 600,00 грн», thousands apart by a
// no-break space.
func FormatUAH(kopiyky int64) string {
	digits := strconv.FormatInt(kopiyky/100, 10)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "\u00a0" + digits[i:]
	}
	return fmt.Sprintf("%s,%02d грн", digits, kopiyky%100)
}

var (
	// The first two are of the feminine, as «гривня» and «тисяча» take them; «мільйон» and above take «один», «два».
	unitWords    = [...]string{"", "одна", "дві", "три", "чотири", "п'ять", "шість", "сім", "вісім", "дев'ять", "десять", "одинадцять", "дванадцять", "тринадцять", "чотирнадцять", "п'ятнадцять", "шістнадцять", "сімнадцять", "вісімнадцять", "дев'ятнадцять"}
	tenWords     = [...]string{"", "", "двадцять", "тридцять", "сорок", "п'ятдесят", "шістдесят", "сімдесят", "вісімдесят", "дев'яносто"}
	hundredWords = [...]string{"", "сто", "двісті", "триста", "чотириста", "п'ятсот", "шістсот", "сімсот", "вісімсот", "дев'ятсот"}
	// The thousands of each group above the units, enough for any int64 of kopiykas.
	scaleWords = [...][3]string{
		{},
		{"тисяча", "тисячі", "тисяч"},
		{"мільйон", "мільйони", "мільйонів"},
		{"мільярд", "мільярди", "мільярдів"},
		{"трильйон", "трильйони", "трильйонів"},
		{"квадрильйон", "квадрильйони", "квадрильйонів"},
	}
)

// plural picks the form for n: 1 (and 21), 2 to 4 (and 22), or the rest, 11 to 14 among them.
func plural(n int64, forms [3]string) string {
	switch {
	case n%10 == 1 && n%100 != 11:
		return forms[0]
	case n%10 >= 2 && n%10 <= 4 && (n%100 < 12 || n%100 > 14):
		return forms[1]
	}
	return forms[2]
}

// AmountInWords writes kopiykas, not negative: «дванадцять тисяч шістсот гривень 00 копійок».
func AmountInWords(kopiyky int64) string {
	hryvni, rest := kopiyky/100, kopiyky%100
	var words []string
	scale := int64(1e15) // of the highest of scaleWords
	for i := len(scaleWords) - 1; i >= 0; i, scale = i-1, scale/1000 {
		n := hryvni / scale % 1000
		if n == 0 {
			continue
		}
		words = append(words, hundredWords[n/100])
		last := n % 100
		if last >= 20 {
			words = append(words, tenWords[last/10])
			last %= 10
		}
		unit := unitWords[last]
		if i >= 2 && last == 1 {
			unit = "один"
		} else if i >= 2 && last == 2 {
			unit = "два"
		}
		words = append(words, unit)
		if i > 0 {
			words = append(words, plural(n, scaleWords[i]))
		}
	}
	if hryvni == 0 {
		words = []string{"нуль"}
	}
	return fmt.Sprintf("%s %s %02d %s", strings.Join(strings.Fields(strings.Join(words, " ")), " "),
		plural(hryvni, [3]string{"гривня", "гривні", "гривень"}), rest, plural(rest, [3]string{"копійка", "копійки", "копійок"}))
}
