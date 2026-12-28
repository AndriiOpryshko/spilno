package domain

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// ErrLayoutNotFound is a layout the association does not have.
var ErrLayoutNotFound = errors.New("protocol layout not found")

// MaxProtocolLayouts is how many layouts an association keeps (AC-127).
const MaxProtocolLayouts = 10

// ProtocolLayout is a layout the association keeps (ADR-0025); the standard one is in the program and is not one.
type ProtocolLayout struct {
	ID                [16]byte
	Revision          int
	Name, Body        string
	IsDefault         bool
	ChangedByMemberID [16]byte
}

// Clean trims the texts and names every broken field and rule at once: a *CodedFieldsError, with the code
// governance.layout_invalid when the body breaks a rule of a layout (AC-128).
func (l ProtocolLayout) Clean() (ProtocolLayout, error) {
	var issues []FieldIssue
	l.Body = lineBreaks.Replace(l.Body)
	for _, f := range []struct {
		pointer string
		value   *string
		max     int
	}{{"/name", &l.Name, 100}, {"/body", &l.Body, 10000}} {
		*f.value = strings.TrimSpace(*f.value)
		switch n := utf8.RuneCountInString(*f.value); {
		case n == 0:
			issues = append(issues, FieldIssue{f.pointer, "is required"})
		case n > f.max:
			issues = append(issues, FieldIssue{f.pointer, fmt.Sprintf("must be at most %d characters", f.max)})
		case strings.ContainsRune(*f.value, 0):
			issues = append(issues, FieldIssue{f.pointer, "must be text without the NUL character"})
		}
	}
	code := ""
	// An empty body would only add that every required part is missing.
	if l.Body != "" {
		_, err := ParseLayout(l.Body)
		if broken, ok := errors.AsType[*CodedFieldsError](err); ok {
			code, issues = broken.Code, append(issues, broken.Fields...)
		}
	}
	if len(issues) > 0 {
		return l, &CodedFieldsError{Code: code, Fields: issues}
	}
	return l, nil
}

// TypedFacts are the facts and names typed in the layout as they stand there, each once (AC-123). They are looked for
// line by line, a variable standing as «|», so that one neither hides nor joins them.
func (l Layout) TypedFacts() []string {
	var out []string
	for _, part := range [][]LayoutLine{l.Head, l.Item, l.Tail} {
		for _, line := range part {
			whole := line.typed()
			for _, at := range TypedPlaces(whole) {
				if words := whole[at[0]:at[1]]; !slices.Contains(out, words) {
					out = append(out, words)
				}
			}
		}
	}
	return out
}

// TypedIn are the facts and names typed in a text of a sample as they stand there; its variables are not looked at.
func TypedIn(text string) []string {
	whole := variable.ReplaceAllString(text, "|")
	var out []string
	for _, at := range TypedPlaces(whole) {
		out = append(out, whole[at[0]:at[1]])
	}
	return out
}
