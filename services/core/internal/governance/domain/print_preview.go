package domain

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// What the preview marks in the texts of an item (ADR-0025). A mark adds no word: the pieces are only cut where a mark
// begins or ends, so their words joined are those of Pieces.

// blank is «___» as a person or a model types it.
var blank = regexp.MustCompile(`_{3,}`)

// Preview is the item as the preview shows it: nothing is refused, and every place to look at again is marked. facts are
// the words of the typed facts that may be old ones; proposed says the texts, and newName the name, are of a proposal.
func (it PDFItem) Preview(meetingDate time.Time, chair string, facts []string, proposed, newName bool) PrintedItem {
	out := PrintedItem{ID: it.ID, Cards: []PrintedCard{}, Proposed: proposed}
	if it.Subject != nil {
		out.Subject = *it.Subject
	}
	keys, literal := factKeys(facts)
	finish := func(pieces []PrintedPiece, base Mark) []PrintedPiece {
		for i := range pieces {
			pieces[i].Mark = max(pieces[i].Mark, base)
		}
		return markTyped(pieces, keys, literal)
	}
	base := func(own bool) Mark {
		if own {
			return MarkProposal
		}
		return MarkNone
	}
	text := func(fragments []Fragment) []PrintedPiece {
		pieces, _ := it.Pieces(fragments, meetingDate, chair)
		for i, f := range fragments {
			if it.unconfirmed(f) {
				pieces[i].Mark = MarkUnsure
			}
		}
		return finish(pieces, base(proposed))
	}
	out.Report, out.Motion, out.Decision = text(it.Texts.Report), text(it.Texts.Motion), text(it.Texts.Decision)
	// An empty name or «Вирішили» has no word to colour: the mark stands in the place left for it.
	empty := []PrintedPiece{{Mark: MarkUnsure}}
	if !slices.ContainsFunc(out.Decision, func(p PrintedPiece) bool { return strings.TrimSpace(p.Text) != "" }) {
		out.Decision = empty
	}
	if strings.TrimSpace(out.Subject) == "" {
		out.SubjectPieces = empty
	} else {
		out.SubjectPieces = finish([]PrintedPiece{{Text: out.Subject}}, base(newName))
	}
	return out
}

// unconfirmed reports a value a person has not confirmed: a sum of a card to review, anything of a card nobody saved,
// or a слот рішення.
func (it PDFItem) unconfirmed(f Fragment) bool {
	if f.Slot != "" {
		return !it.Slots[f.Slot].Confirmed
	}
	return refersTo([]Fragment{f}, func(r cardRef) bool {
		return slices.ContainsFunc(it.Documents, func(d PDFDocument) bool {
			return strings.EqualFold(r.document, d.linkID()) &&
				(d.Card.State == AmountsNoCard || d.Card.State == AmountsNeedsReview && r.field.isSum())
		})
	})
}

// factKeys are what the search finds the facts by; literal are those it finds by their words only.
func factKeys(facts []string) (keys map[string]bool, literal []string) {
	keys = map[string]bool{}
	for _, words := range facts {
		found := findFacts(words, true)
		if len(found) == 0 {
			literal = append(literal, plain(words))
		}
		for _, f := range found {
			for _, k := range f.keys {
				keys[k] = true
			}
		}
	}
	return keys, literal
}

// markTyped cuts the typed pieces where «___» or one of the facts stands, and marks those places. A fact is looked for
// in the whole text, as it was when it was reported, so a number beside a value is found too.
func markTyped(pieces []PrintedPiece, keys map[string]bool, literal []string) []PrintedPiece {
	var whole strings.Builder
	starts := make([]int, len(pieces))
	for i, p := range pieces {
		starts[i] = whole.Len()
		switch {
		case p.Value == nil:
			whole.WriteString(p.Text)
		case p.Value.isSum():
			whole.WriteString(sumMark)
		default:
			whole.WriteByte('|')
		}
	}
	s := whole.String()
	marks := make([]Mark, len(s)) // by byte
	set := func(from, to int, m Mark) {
		for i := from; i < to; i++ {
			marks[i] = max(marks[i], m)
		}
	}
	for _, at := range blank.FindAllStringIndex(s, -1) {
		set(at[0], at[1], MarkUnsure)
	}
	if len(keys) > 0 || len(literal) > 0 {
		text, from, to := plainAt(s)
		for _, f := range findFacts(text, true) {
			if slices.ContainsFunc(f.keys[:1], func(k string) bool { return keys[k] }) {
				set(from[f.at], to[f.to-1], MarkFact)
			}
		}
		for _, words := range literal {
			for at := 0; words != ""; {
				i := strings.Index(text[at:], words)
				if i < 0 {
					break
				}
				at += i + len(words)
				set(from[at-len(words)], to[at-1], MarkFact)
			}
		}
	}

	var out []PrintedPiece
	for i, p := range pieces {
		if p.Value != nil {
			out = append(out, p)
			continue
		}
		start, begun := starts[i], 0
		for at := 1; at <= len(p.Text); at++ {
			if at == len(p.Text) || utf8.RuneStart(p.Text[at]) && marks[start+at] != marks[start+begun] {
				out = append(out, PrintedPiece{Text: p.Text[begun:at], Mark: max(p.Mark, marks[start+begun])})
				begun = at
			}
		}
	}
	return out
}

// plainAt is s as the search reads it (visible, then plain) with, for each of its bytes, where the character it came
// from begins and ends in s. The marks of sums, private use themselves, stay.
func plainAt(s string) (text string, from, to []int) {
	var out []byte
	space := true // drops the leading ones
	for i, r := range s {
		size := utf8.RuneLen(r)
		if r == utf8.RuneError {
			_, size = utf8.DecodeRuneInString(s[i:])
		}
		if string(r) != sumMark && unicode.In(r, unicode.Cf, unicode.Mn, unicode.Co) {
			continue
		}
		r = plainRune(r)
		if r == ' ' && space {
			continue
		}
		space = r == ' '
		for range utf8.RuneLen(r) {
			from, to = append(from, i), append(to, i+size)
		}
		out = utf8.AppendRune(out, r)
	}
	return string(out), from, to
}
