package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// without is the standard layout with old replaced by new once.
func without(t *testing.T, old, new string) string {
	t.Helper()
	if !strings.Contains(StandardLayout, old) {
		t.Fatalf("no %q in the standard layout", old)
	}
	return strings.Replace(StandardLayout, old, new, 1)
}

func details(t *testing.T, text string) []string {
	t.Helper()
	_, err := ParseLayout(text)
	if err == nil {
		return nil
	}
	var broken *CodedFieldsError
	if !errors.As(err, &broken) || broken.Code != CodeLayoutInvalid {
		t.Fatalf("error %v", err)
	}
	var out []string
	for _, f := range broken.Fields {
		if f.Pointer != "/body" {
			t.Errorf("pointer %q", f.Pointer)
		}
		out = append(out, f.Detail)
	}
	return out
}

// AC-128: a layout without a required part, with an unknown variable or one in a wrong place is refused, every reason
// at once.
func TestParseLayoutRefuses(t *testing.T) {
	if got := details(t, StandardLayout); got != nil {
		t.Fatalf("the standard layout: %q", got)
	}
	if got := details(t, strings.ReplaceAll(StandardLayout, "\n", "\r\n")); got != nil {
		t.Fatalf("with CRLF: %q", got)
	}
	for _, v := range LayoutVariables {
		if !v.Required {
			continue
		}
		name := "{" + v.Name + "}"
		got := details(t, strings.ReplaceAll(StandardLayout, name, ""))
		if !slices.Contains(got, "missing "+name) {
			t.Errorf("without %s: %q", name, got)
		}
	}
	for _, tc := range []struct {
		name, text string
		want       []string
	}{
		{"unknown", without(t, "{форма_засідання}", "{форма} {форма}"), []string{"unknown {форма}"}},
		{"latin braces and a long name are text", without(t, "{форма_засідання}", "{form} {"+strings.Repeat("а", 41)+"} { назва }"), nil},
		{"doubled block", without(t, "{підписи}", "{підписи}\n{підписи}"), []string{"doubled {підписи}"}},
		{"value twice", without(t, "{підписи}", "{підписи}\n{назва_осбб} {головуючий}"), nil},
		{"item variable outside", without(t, "{підписи}", "{підписи}\n{назва_питання}"), []string{"misplaced {назва_питання}"}},
		{"item block outside", without(t, "{підписи}", "{підписи}\n{таблиця_голосування}"), []string{"doubled {таблиця_голосування}"}},
		{"other variable inside", without(t, "{номер_питання}.", "{номер_питання} {дата_засідання}."), []string{"misplaced {дата_засідання}"}},
		{"block shares its line", without(t, "**{вирішили}**", "**Вирішили:** {вирішили}"), []string{"shared_line {вирішили}"}},
		{"two lists on a line", without(t, "{порядок_денний}", "{порядок_денний} {підписи}"), []string{"shared_line {порядок_денний}", "shared_line {підписи}", "doubled {підписи}"}},
		{"marker shares its line", without(t, "{кінець_питання}", "{кінець_питання}."), []string{"shared_line {кінець_питання}"}},
		{"unclosed", without(t, "{кінець_питання}\n", ""), []string{"misplaced {назва_осбб}", "misplaced {підписи}", "missing {кінець_питання}"}},
		{"nested", without(t, "**{вирішили}**", "**{вирішили}**\n{початок_питання}"), []string{"doubled {початок_питання}"}},
		{"end before start", "{кінець_питання}\n" + StandardLayout, []string{"misplaced {кінець_питання}", "doubled {кінець_питання}"}},
		{"several", without(t, "{підписи}", "{печатка}"), []string{"unknown {печатка}", "missing {підписи}"}},
		{"empty", "", []string{
			"missing {назва_осбб}", "missing {номер_протоколу}", "missing {дата_засідання}", "missing {список_присутніх}",
			"missing {порядок_денний}", "missing {початок_питання}", "missing {кінець_питання}", "missing {назва_питання}",
			"missing {запропонував}", "missing {таблиця_голосування}", "missing {вирішили}", "missing {підписи}",
		}},
	} {
		if got := details(t, tc.text); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestParseLayoutMarkup(t *testing.T) {
	line := func(s string) (out string) {
		l := parseLine(s)
		if l.Center {
			out = "center "
		}
		for _, sp := range l.Spans {
			text := sp.Text
			if sp.Var != "" {
				text = "$" + sp.Var
			}
			if sp.Bold {
				text = "<b>" + text + "</b>"
			}
			out += text + "|"
		}
		return out
	}
	for in, want := range map[string]string{
		">>**{назва_осбб}**<<":         "center <b>$назва_осбб</b>|",
		">>Слово **жирне** ще<<":       "center Слово |<b>жирне</b>| ще|",
		"**Головуючий:** {головуючий}": "<b>Головуючий:</b>| |$головуючий|",
		"a **b":            "a **b|",
		"**a** b **c":      "<b>a</b>| b **c|",
		">> без пари":      ">> без пари|",
		"<<не по центру>>": "<<не по центру>>|",
	} {
		if got := line(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

// A round frozen without a layout is printed by the standard one as it was then; a new one keeps its own text.
func TestLayoutOrDefault(t *testing.T) {
	if (Printed{}).LayoutOrDefault() != layoutBeforeSamples || (Printed{Layout: "x"}).LayoutOrDefault() != "x" {
		t.Error("wrong layout")
	}
}

// AC-123: facts and names typed in a layout are marked; its variables and places to write are not.
func TestLayoutMarkFacts(t *testing.T) {
	marked := func(text string) (out []string) {
		l, _ := ParseLayout(text)
		l.MarkFacts()
		for _, part := range [][]LayoutLine{l.Head, l.Item, l.Tail} {
			for _, line := range part {
				for _, s := range line.Spans {
					if s.Mark == MarkFact {
						out = append(out, s.Text)
					}
				}
			}
		}
		return out
	}
	if got := marked(StandardLayout); got != nil {
		t.Errorf("the standard layout: %q", got)
	}
	text := without(t, "{підписи}", "{підписи}\nЗатверджено 05.03.2025, сума **1 200,00** грн, ТОВ «Приклад», Тестенко Т.Т.")
	want := []string{"05.03.2025", "1 200,00", "ТОВ «Приклад»", "Тестенко Т.Т."}
	if got := marked(text); !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}
