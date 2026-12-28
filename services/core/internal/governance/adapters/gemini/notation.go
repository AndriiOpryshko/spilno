package gemini

import (
	"regexp"
	"slices"
	"strings"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// A text travels as one string with its references in braces (ADR-0023): «№ {D1.number} на {D1.total + D2.total}».
// The model's answer is parsed by parseText; the texts we send are written by formatText, its reverse.

var (
	valueReference = regexp.MustCompile(`^(D\d+)\s*\.\s*(number|date|counterparty|counterparty_code|net|vat|total)$`)
	sharedSum      = regexp.MustCompile(`^share\s*\(([^()]*)\)$`)
	sumTerm        = regexp.MustCompile(`^\s*([+-]?)\s*(D\d+)\s*\.\s*(net|vat|total)\s*`)
	referenceLike  = regexp.MustCompile(`^[A-Za-z0-9_.()]*`)
	// inWords ends the reference of a sum that is also printed in words (AC-105).
	inWords = regexp.MustCompile(`\s+in_words$`)
	// A brace a person typed must not come back as a reference.
	noBraces = strings.NewReplacer("{", "(", "}", ")")
)

// maxTextRunes is far over a real text: a longer one is refused before it is read.
const maxTextRunes = 20000

// parseText is strict: whatever stands in braces and is no reference, and a brace without its pair, is a
// domain.PieceBroken.
func parseText(s string) []domain.Piece {
	var out []domain.Piece
	text := func(t string) {
		if t != "" {
			out = append(out, domain.Piece{Kind: domain.PieceText, Text: t})
		}
	}
	for {
		i := strings.IndexAny(s, "{}")
		if i < 0 {
			text(s)
			return out
		}
		text(s[:i])
		s = s[i:]
		n := braced(s)
		out = append(out, reference(s[:n]))
		s = s[n:]
	}
}

// braced is the length of what s, which starts with a brace, is: up to the closing brace when no other brace stands
// before it, else the brace with what looks like a reference right after it, so that no part of one stays as text.
// Nothing nests, so that a long text is read once.
func braced(s string) int {
	if s[0] == '}' {
		return 1
	}
	if i := strings.IndexAny(s[1:], "{}"); i >= 0 && s[i+1] == '}' {
		return i + 2
	}
	return 1 + len(referenceLike.FindString(s[1:]))
}

func reference(s string) domain.Piece {
	broken := domain.Piece{Kind: domain.PieceBroken, Text: s}
	if len(s) < 2 || s[len(s)-1] != '}' {
		return broken
	}
	inner := strings.TrimSpace(s[1 : len(s)-1])
	words := inWords.MatchString(inner)
	inner = inWords.ReplaceAllString(inner, "")
	switch kind := domain.PieceKind(inner); kind {
	case domain.PieceSharePercent, domain.PieceBasisNumber, domain.PieceBasisDate, domain.PieceMeetingDate, domain.PieceChair:
		if words {
			return broken
		}
		return domain.Piece{Kind: kind}
	}
	if m := valueReference.FindStringSubmatch(inner); m != nil {
		if words && m[2] != "net" && m[2] != "vat" && m[2] != "total" {
			return broken
		}
		return domain.Piece{Kind: domain.PieceValue, Document: m[1], Field: m[2], InWords: words}
	}
	sum := domain.Piece{Kind: domain.PieceSum, InWords: words}
	if m := sharedSum.FindStringSubmatch(inner); m != nil {
		sum.Share, inner = true, m[1]
	}
	for inner != "" {
		m := sumTerm.FindStringSubmatch(inner)
		// The first term has no sign, every other one has.
		if m == nil || (m[1] == "") != (len(sum.Terms) == 0) {
			return broken
		}
		sign := "plus"
		if m[1] == "-" {
			sign = "minus"
		}
		sum.Terms = append(sum.Terms, domain.PieceTerm{Document: m[2], Field: m[3], Sign: sign})
		inner = inner[len(m[0]):]
	}
	if len(sum.Terms) == 0 {
		return broken
	}
	return sum
}

func formatText(pieces []domain.Piece) string {
	var b strings.Builder
	for _, p := range pieces {
		switch p.Kind {
		case domain.PieceText:
			b.WriteString(noBraces.Replace(p.Text))
		case domain.PieceBroken:
			b.WriteString(p.Text)
		case domain.PieceValue:
			b.WriteString(inBraces(p.Document+"."+p.Field, p.InWords))
		case domain.PieceSum:
			b.WriteString(formatSum(p))
		default:
			b.WriteString("{" + string(p.Kind) + "}")
		}
	}
	return b.String()
}

// formatSum starts the sum with an added term; one a person saved with nothing added has no notation.
func formatSum(p domain.Piece) string {
	first := slices.IndexFunc(p.Terms, func(t domain.PieceTerm) bool { return t.Sign == "plus" })
	if first < 0 {
		return domain.Unknown
	}
	var b strings.Builder
	b.WriteString(p.Terms[first].Document + "." + p.Terms[first].Field)
	for i, t := range p.Terms {
		if i == first {
			continue
		}
		sign := " + "
		if t.Sign == "minus" {
			sign = " - "
		}
		b.WriteString(sign + t.Document + "." + t.Field)
	}
	if p.Share {
		return inBraces("share("+b.String()+")", p.InWords)
	}
	return inBraces(b.String(), p.InWords)
}

func inBraces(reference string, words bool) string {
	if words {
		reference += " in_words"
	}
	return "{" + reference + "}"
}
