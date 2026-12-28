package domain

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// AC-87: each fact typed as text is found once, with its words and where it was given.
func TestTypedFacts(t *testing.T) {
	number, part, whole := "12-к", int64(400000), int64(5000000)
	used := &LabelledTemplate{
		Template: DecisionTemplate{
			Name: "Спільні витрати", Context: "Платить ОСББ «Приклад», вул. Вигадана, 7. Без ПДВ не буває. Двадцять днів на оплату.",
			SharePart: &part, ShareWhole: &whole,
		},
		BasisNumber: &number, BasisDate: new(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)),
	}
	src := ProposalSource{
		Comment: "Оплатити 3354,90 грн до 5 травня 2027 року, підрядник ТОВ \"Тестовий Двір\", п’ять тисяч, пя\u200bтиденний",
		Rounds: []PersonRound{
			{Answers: []PersonAnswer{{Question: "Коли? 77", Answer: "з 1 червня"}}},
			{Change: "додай про 15 квартир"},
		},
	}
	known := factSources(src, used)
	in, tm, no := RemarkInDescription, RemarkInTemplate, RemarkNowhere
	type found struct {
		kind  RemarkKind
		words string
	}
	for _, tc := range []struct {
		name, text string
		vat        bool
		want       []found
	}{
		{"sum with a space group, from the comment", "Сплатити 3 354,90 грн.", false, []found{{in, "3 354,90"}}},
		{"no-break spaces", "Сплатити 3\u00a0354,9 або 51\u202f300.00", false, []found{{in, "3 354,9"}, {no, "51 300.00"}}},
		{"number sign", "Договір № 7 і № 7/26, пункт №7", false, []found{{tm, "№ 7"}, {no, "№ 7/26"}}},
		{"number is not a part of another", "у 2027 і 354", false, []found{{no, "2027"}, {no, "354"}}},
		{"percent", "Частка 8,00% та 20 відсотків", false, []found{{no, "8,00%"}, {no, "20 відсотків"}}},
		{"number words", "сума п'ять тисяч гривень", false, []found{{in, "п'ять тисяч"}}},
		{"other apostrophe, hyphen", "п’ятьох, двадцять-три", false, []found{{no, "п'ятьох"}, {no, "двадцять-три"}}},
		{"a day and a month", "Зробити 5 травня.", false, []found{{in, "5 травня"}}},
		{"one date, three forms", "05.05.2027, тобто 2027-05-05, або «5» травня 2027 року", false, []found{{in, "05.05.2027"}}},
		{"a year the comment did not give", "5 травня 2028 року", false, []found{{no, "5 травня 2028 року"}}},
		{"a month of the comment's date", "у травні 2027 року", false, []found{{in, "травні 2027 року"}}},
		{"a year no answer gave", "з 01.06.2027", false, []found{{no, "01.06.2027"}}},
		{"the same without a year", "з 1 червня", false, []found{{in, "1 червня"}}},
		{"a wish", "щодо 15 квартир", false, []found{{in, "15"}}},
		{"a question of the model is not the person's", "77", false, []found{{no, "77"}}},
		{"company from the comment", "Підрядник: тов «тестовий двір».", false, []found{{in, "тов «тестовий двір»"}}},
		{"without the form", "Підрядник «Тестовий  Двір»", false, []found{{in, "«Тестовий Двір»"}}},
		{"one fact", "Виконавець ОСББ «Приклад»", false, []found{{tm, "ОСББ «Приклад»"}}},
		{"another form", "ПП «Приклад»", false, []found{{no, "ПП «Приклад»"}}},
		{"a legal form without quotes", "Найняти ФОП Вигаданий Іван Тестович.", false, []found{{no, "ФОП Вигаданий Іван Тестович"}}},
		{"nested quotes", "від ОСББ «Дім «Сад» 2»", false, []found{{no, "ОСББ «Дім «Сад» 2»"}}},
		{"the address from the template", "на вул. Вигаданій, 7", false, []found{{tm, "7"}}},
		{"the basis", "за актом 12-к від 01.03.2026", false, []found{{tm, "12"}, {tm, "01.03.2026"}}},
		{"an area", "площа 4 000,00 м", false, []found{{tm, "4 000,00"}}},
		{"number word from the template", "за двадцять днів", false, []found{{tm, "двадцять"}}},
		{"without VAT beside a VAT", "Рахунок без ПДВ.", true, []found{{tm, "без ПДВ"}}},
		{"without VAT beside none", "Рахунок без ПДВ.", false, nil},
		{"plain prose", "Доповідач: ||. Замінити насос, бо він вийшов з ладу. Кошти: ___. Власне ОСББ, АТ і сім'я.", true, nil},
		{"thousands after a sum of words", "тис грн, млн, млн., млрд і трлн", false, []found{{no, "тис"}, {no, "млн"}, {no, "млрд"}, {no, "трлн"}}},
		{"fractions", "половину, половина, третину, чверть", false, []found{{no, "половину"}, {no, "половина"}, {no, "третину"}, {no, "чверть"}}},
		{"one and a half", "півтора, півтори, півтораста", false, []found{{no, "півтора"}, {no, "півтори"}, {no, "півтораста"}}},
		{"multipliers", "подвійно, подвійний, удвічі, вдвічі, утричі, втричі, вдвоє, втроє", false, []found{{no, "подвійно"}, {no, "подвійний"}, {no, "удвічі"}, {no, "вдвічі"}, {no, "утричі"}, {no, "втричі"}, {no, "вдвоє"}, {no, "втроє"}}},
		{"counting nouns", "сотня, сотні, сотню, десяток і нуль", false, []found{{no, "сотня"}, {no, "сотні"}, {no, "сотню"}, {no, "десяток"}, {no, "нуль"}}},
		{"number symbols", "½ суми, 40 м² та розділ Ⅳ", false, []found{{no, "½"}, {no, "40"}, {no, "²"}, {no, "Ⅳ"}}},
		{"half a year is no number", "за пів року товариство співвласників вирішило, тиск у нормі", false, nil},
		{"twice and thrice", "двічі, тричі", false, []found{{no, "двічі"}, {no, "тричі"}}},
		{"doubled and tripled", "подвоєна, потроєний, потрійного, подвоєння", false, []found{{no, "подвоєна"}, {no, "потроєний"}, {no, "потрійного"}, {no, "подвоєння"}}},
		{"times as much", "вчетверо, учетверо, вп’ятеро, ушестеро, всемеро, увосьмеро, вдев'ятеро, удесятеро", false, []found{{no, "вчетверо"}, {no, "учетверо"}, {no, "вп'ятеро"}, {no, "ушестеро"}, {no, "всемеро"}, {no, "увосьмеро"}, {no, "вдев'ятеро"}, {no, "удесятеро"}}},
		{"half of a number word", "півмільйона, півтисячі, півсотні", false, []found{{no, "півмільйона"}, {no, "півтисячі"}, {no, "півсотні"}}},
		{"compounds of a number", "п'ятитисячний, двомільйонний, тримільярдний, стовідсотковий, десятиденний, двохтижневий, шестимісячний, двадцятип'ятирічний, трикратний, дворазовий", false, []found{{no, "п'ятитисячний"}, {no, "двомільйонний"}, {no, "тримільярдний"}, {no, "стовідсотковий"}, {no, "десятиденний"}, {no, "двохтижневий"}, {no, "шестимісячний"}, {no, "двадцятип'ятирічний"}, {no, "трикратний"}, {no, "дворазовий"}}},
		{"a compound of the comment in another case", "пятиденного", false, []found{{in, "пятиденного"}}},
		{"no apostrophe or another one", "пять, девять, п´ять, дев＇ять", false, []found{{no, "пять"}, {no, "девять"}, {no, "п'ять"}, {no, "дев'ять"}}},
		{"more legal forms", "ПАТ «Приклад», ДП Вигадка, КНП «Зразок»", false, []found{{no, "ПАТ «Приклад»"}, {no, "ДП Вигадка"}, {no, "КНП «Зразок»"}}},
		{"words that only look like numbers", "трикутник, тричлен, сторінка, піврічка, південь, щомісячний, багаторазовий, денний тариф, відсоткова ставка, сім'я, за пів року", false, nil},
		{"a number after a sum and a sign", "\uE000 / 15, \uE000 ÷ 16, \uE000 + 17, \uE000 · 18, \uE000 • 19, \uE000 = 20, \uE000 : 21, \uE000) 22", false, []found{{no, "15"}, {no, "16"}, {no, "17"}, {no, "18"}, {no, "19"}, {no, "20"}, {no, "21"}, {no, "22"}}},
		{"a number before a sign and a sum", "15 / \uE000, 16 ÷ \uE000, 17 + \uE000, 18 · \uE000, 19 • \uE000, 20 = \uE000, 21) \uE000", false, []found{{no, "15"}, {no, "16"}, {no, "17"}, {no, "18"}, {no, "19"}, {no, "20"}, {no, "21"}}},
		{"a colon before a sum", "рахунок № 15: \uE000", false, []found{{in, "№ 15"}}},
		{"a fraction glued to a sum", "\uE000,15 і \uE000.16", false, []found{{no, "15"}, {no, "16"}}},
		{"a comma after a sum", "\uE000, 15", false, []found{{in, "15"}}},
		{"ТзОВ", "ТзОВ «Вигадка» та ТзОВ Приклад", false, []found{{no, "ТзОВ «Вигадка»"}, {no, "ТзОВ Приклад"}}},
		{"a partnership without quotes", "від Товариство Ромашка", false, []found{{no, "Товариство Ромашка"}}},
		{"without VAT in words", "Рахунок без податку на додану вартість.", true, []found{{tm, "без податку на додану вартість"}}},
		{"without VAT in words beside none", "Рахунок без податку на додану вартість.", false, nil},
		{"nested quotes closed once", "ТОВ «Торговий дім «Едельвейс» і ПП «Ромашка»", false, []found{{no, "ТОВ «Торговий дім «Едельвейс»"}, {no, "ПП «Ромашка»"}}},
		{"a quote never closed", "ТОВ «Ромашка і 77 грн", false, []found{{no, "ТОВ «Ромашка"}, {no, "77"}}},
		{"an outer quote never closed", "«Дім і ПП «Ромашка»", false, []found{{no, "«Дім і ПП «Ромашка»"}}},
		{"another case of the comment's number", "п'яти тисячам і п'ятеро", false, []found{{in, "п'яти тисячам"}, {no, "п'ятеро"}}},
		{"a number that only looks alike", "три, третину, тридцять, п'ятсот, п'ятдесят", false, []found{{no, "три"}, {no, "третину"}, {no, "тридцять"}, {no, "п'ятсот"}, {no, "п'ятдесят"}}},
		{"beside an inserted value", "№ |5| грн", false, []found{{no, "5"}}},
		{"fullwidth digits", "сума \uff13\uff13\uff15\uff14,\uff19\uff10", false, []found{{in, "3354,90"}}},
		{"other scripts", "\u0665 та \U0001D7D5", false, []found{{no, "5"}, {tm, "7"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []found
			for _, r := range known.remarks(PartDecision, tc.text, tc.vat) {
				got = append(got, found{r.Kind, *r.Text})
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("facts = %q, want %q", got, tc.want)
			}
		})
	}

	long := "«" + strings.Repeat("дуже довга назва ", 100) + "»"
	got := known.remarks(PartDecision, long, false)
	if len(got) != 1 || len([]rune(*got[0].Text)) > 500 {
		t.Errorf("long name: %d remarks", len(got))
	}
}
