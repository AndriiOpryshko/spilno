package domain

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestCompareScan(t *testing.T) {
	printed := Printed{
		Number: 14, MeetingDate: "2026-11-05", Association: PrintedAssociation{Code: "12345678"},
		Items: []PrintedItem{{Subject: "Ремонт покрівлі будинку 1"}, {Subject: "Обрання об'єднаної комісії «Дах»"}},
	}
	yes, no := true, false
	fits := func() ScannedCopy {
		return ScannedCopy{
			Number: " 14 ", MeetingDate: "2026-11-05", AssociationCode: "12345678",
			Items: []string{"Ремонт покрівлі будинку 1", "Обрання об'єднаної комісії «Дах»"}, DraftMark: &no, Signatures: &yes,
		}
	}
	s := func(v string) *string {
		if v == "" {
			return nil
		}
		return &v
	}
	diff := func(kind ScanKind, onScan, expected string) []ScanDifference {
		return []ScanDifference{{Kind: kind, OnScan: s(onScan), Expected: s(expected)}}
	}
	item := func(i int, name string) func(*ScannedCopy) {
		return func(c *ScannedCopy) { c.Items[i] = name }
	}
	first := printed.Items[0].Subject
	for name, c := range map[string]struct {
		change      func(*ScannedCopy)
		differences []ScanDifference
		unreadable  []ScanKind
	}{
		"fits":                   {func(*ScannedCopy) {}, nil, nil},
		"order of items":         {func(c *ScannedCopy) { c.Items[0], c.Items[1] = c.Items[1], c.Items[0] }, nil, nil},
		"case and punctuation":   {item(0, "РЕМОНТ ПОКРІВЛІ, будинку 1."), nil, nil},
		"line breaks and hyphen": {item(0, "Ремонт по-\nкрівлі\nбудинку 1"), nil, nil},
		"quotes and apostrophe":  {item(1, `Обрання обʼєднаної комісії "Дах"`), nil, nil},
		"two wrong letters":      {item(0, "Рсмонт покрівпі будинку 1"), nil, nil},
		"list number read":       {item(0, "1. "+first), nil, nil},
		"number with a sign":     {func(c *ScannedCopy) { c.Number = "№14" }, nil, nil},
		"another item":           {item(0, "Ремонт ліфта будинку 1"), diff(ScanItems, "Ремонт ліфта будинку 1", first), nil},
		"another building":       {item(0, "Ремонт покрівлі будинку 2"), diff(ScanItems, "Ремонт покрівлі будинку 2", first), nil},
		"item missing":           {func(c *ScannedCopy) { c.Items = c.Items[1:] }, diff(ScanItems, "", first), nil},
		"item more":              {func(c *ScannedCopy) { c.Items = append(c.Items, "Різне") }, diff(ScanItems, "Різне", ""), nil},
		"number":                 {func(c *ScannedCopy) { c.Number = "13" }, diff(ScanNumber, "13", "14"), nil},
		"date":                   {func(c *ScannedCopy) { c.MeetingDate = "2026-10-29" }, diff(ScanMeetingDate, "2026-10-29", "2026-11-05"), nil},
		"code":                   {func(c *ScannedCopy) { c.AssociationCode = "87654321" }, diff(ScanAssociation, "87654321", "12345678"), nil},
		"draft mark":             {func(c *ScannedCopy) { c.DraftMark = &yes }, diff(ScanDraftMark, "", ""), nil},
		"no signatures":          {func(c *ScannedCopy) { c.Signatures = &no }, diff(ScanSignatures, "", ""), nil},
		"nothing but one item": {func(c *ScannedCopy) { *c = ScannedCopy{Items: []string{first, printed.Items[1].Subject}} }, nil,
			[]ScanKind{ScanNumber, ScanMeetingDate, ScanAssociation, ScanSignatures}},
		"no items": {func(c *ScannedCopy) { c.Items = nil }, nil, []ScanKind{ScanItems}},
	} {
		read := fits()
		c.change(&read)
		differences, unreadable := CompareScan(printed, read)
		if len(differences) != len(c.differences) || len(differences) > 0 && !reflect.DeepEqual(differences, c.differences) {
			t.Errorf("%s: differences %+v", name, differences)
		}
		if len(unreadable) != len(c.unreadable) || len(unreadable) > 0 && !reflect.DeepEqual(unreadable, c.unreadable) {
			t.Errorf("%s: unreadable %v", name, unreadable)
		}
	}
	long := fits()
	long.Items[0] = strings.Repeat("я\x00", 600) + "\xff"
	differences, _ := CompareScan(printed, long)
	if got := *differences[0].OnScan; utf8.RuneCountInString(got) != 500 || !utf8.ValidString(got) || strings.ContainsRune(got, 0) {
		t.Errorf("on_scan of %d characters", utf8.RuneCountInString(got))
	}
	if !(ScannedCopy{DraftMark: &no, Signatures: &no}).Empty() || (ScannedCopy{Number: "1"}).Empty() {
		t.Error("Empty")
	}
}
