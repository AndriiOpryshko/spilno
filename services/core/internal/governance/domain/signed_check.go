package domain

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ScannedCopy is what a model says is printed on a scan of a protocol (AC-142); empty or nil means not read.
type ScannedCopy struct {
	Number          string
	MeetingDate     string // YYYY-MM-DD
	AssociationCode string
	Items           []string // the names of the agenda items
	DraftMark       *bool    // the mark of the preview made for the vote
	Signatures      *bool    // handwritten signatures are seen
}

// Empty reports that nothing of a protocol was read.
func (s ScannedCopy) Empty() bool {
	return s.Number == "" && s.MeetingDate == "" && s.AssociationCode == "" && len(s.Items) == 0 &&
		(s.DraftMark == nil || !*s.DraftMark) && (s.Signatures == nil || !*s.Signatures)
}

// ScanKind is a thing the check looks at.
type ScanKind string

const (
	ScanNumber      ScanKind = "number"
	ScanMeetingDate ScanKind = "meeting_date"
	ScanAssociation ScanKind = "association"
	ScanItems       ScanKind = "items"
	ScanDraftMark   ScanKind = "draft_mark"
	ScanSignatures  ScanKind = "signatures"
)

// ScanDifference is one thing on the scan that is not as on the final PDF; nil where there is no value to show.
type ScanDifference struct {
	Kind             ScanKind
	OnScan, Expected *string
}

const (
	// maxScanValue is the longest value of the scan shown back.
	maxScanValue = 500
	maxScanItems = 100
)

// CompareScan says what on the scan differs from the printed protocol and what could not be read (AC-142, AC-143).
// The names on both sides come in NFC.
func CompareScan(printed Printed, read ScannedCopy) (differences []ScanDifference, unreadable []ScanKind) {
	differences, unreadable = []ScanDifference{}, []ScanKind{}
	differs := func(kind ScanKind, onScan, expected string) {
		d := ScanDifference{Kind: kind}
		if onScan != "" {
			d.OnScan = &onScan
		}
		if expected != "" {
			d.Expected = &expected
		}
		differences = append(differences, d)
	}
	for _, f := range []struct {
		kind                   ScanKind
		onScan, expected       string
		comparedRead, compared string
	}{
		{ScanNumber, scanValue(read.Number), strconv.Itoa(printed.Number), digits(read.Number), strconv.Itoa(printed.Number)},
		{ScanMeetingDate, scanValue(read.MeetingDate), printed.MeetingDate, strings.TrimSpace(read.MeetingDate), printed.MeetingDate},
		{ScanAssociation, scanValue(read.AssociationCode), printed.Association.Code, digits(read.AssociationCode), digits(printed.Association.Code)},
	} {
		switch {
		case f.comparedRead == "":
			unreadable = append(unreadable, f.kind)
		case f.comparedRead != f.compared:
			differs(f.kind, f.onScan, f.expected)
		}
	}
	missing, extra := unpairedItems(printed.Items, read.Items)
	switch {
	case len(read.Items) == 0:
		unreadable = append(unreadable, ScanItems)
	case len(missing) == 1 && len(extra) == 1:
		differs(ScanItems, extra[0], missing[0])
	default:
		for _, name := range missing {
			differs(ScanItems, "", name)
		}
		for _, name := range extra {
			differs(ScanItems, name, "")
		}
	}
	if read.DraftMark != nil && *read.DraftMark {
		differs(ScanDraftMark, "", "")
	}
	switch {
	case read.Signatures == nil:
		unreadable = append(unreadable, ScanSignatures)
	case !*read.Signatures:
		differs(ScanSignatures, "", "")
	}
	return differences, unreadable
}

// scanValue is a value of the scan safe to show: valid UTF-8 without NUL, at most maxScanValue characters.
func scanValue(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(s, ""), "\x00", ""))
	if utf8.RuneCountInString(s) > maxScanValue {
		s = string([]rune(s)[:maxScanValue])
	}
	return s
}

func digits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}

// unpairedItems pairs each printed name with the closest unused read one, and returns what is left of both.
func unpairedItems(printed []PrintedItem, read []string) (missing, extra []string) {
	read = read[:min(len(read), maxScanItems)]
	names, keys := make([]string, len(read)), make([]itemKey, len(read))
	for i, s := range read {
		names[i] = scanValue(s)
		keys[i] = keyOf(names[i])
	}
	used := make([]bool, len(read))
	for _, it := range printed {
		want := keyOf(it.Subject)
		best, at := 0, -1
		for i, key := range keys {
			if used[i] {
				continue
			}
			if d, same := want.near(key); same && (at < 0 || d < best) {
				best, at = d, i
			}
		}
		if at < 0 {
			missing = append(missing, it.Subject)
		} else {
			used[at] = true
		}
	}
	for i, name := range names {
		if !used[i] && name != "" {
			extra = append(extra, name)
		}
	}
	return missing, extra
}

// itemKey is a name as it is compared: its letters and digits alone, so that case, quotes, apostrophes, punctuation,
// line breaks and hyphenation do not count, and its numbers apart.
type itemKey struct {
	text    []rune
	numbers []string
}

func keyOf(name string) itemKey {
	name = strings.ToLower(name)
	// The number of the item in the list, when it was read with the name.
	if rest := strings.TrimLeft(name, "0123456789"); rest != name && (strings.HasPrefix(rest, ". ") || strings.HasPrefix(rest, ") ")) {
		name = rest
	}
	notDigit := func(r rune) bool { return !unicode.IsDigit(r) }
	return itemKey{
		numbers: strings.FieldsFunc(name, notDigit),
		text: []rune(strings.Map(func(r rune) rune {
			// ʼ is a letter to Unicode, but the same apostrophe as ' and ’.
			if r != 'ʼ' && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
				return r
			}
			return -1
		}, name)),
	}
}

// near reports whether two names are one read with small mistakes, and how many: the same numbers, and one letter in
// five wrong at most, never over two in a short name.
func (a itemKey) near(b itemKey) (int, bool) {
	if !slices.Equal(a.numbers, b.numbers) {
		return 0, false
	}
	allowed := min(len(a.text)/5, max(2, len(a.text)/50))
	if diff := len(a.text) - len(b.text); diff > allowed || -diff > allowed {
		return 0, false
	}
	d := editDistance(a.text, b.text)
	return d, d <= allowed
}

func editDistance(a, b []rune) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := range a {
		diagonal := row[0]
		row[0] = i + 1
		for j := range b {
			cost := diagonal
			if a[i] != b[j] {
				cost++
			}
			diagonal = row[j+1]
			row[j+1] = min(cost, row[j]+1, row[j+1]+1)
		}
	}
	return row[len(b)]
}
