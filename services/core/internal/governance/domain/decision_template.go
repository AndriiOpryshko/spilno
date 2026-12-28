package domain

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// ErrTemplateNotFound is a decision template the association does not have.
var ErrTemplateNotFound = errors.New("decision template not found")

// MaxDecisionTemplates is how many templates an association keeps (AC-90).
const MaxDecisionTemplates = 20

// DecisionTemplate is saved context for proposing the texts of an item (ADR-0023).
type DecisionTemplate struct {
	ID       [16]byte
	Revision int
	Name     string
	Context  string // the optional note
	// Report, Motion and Decision are the texts of the sample, with variables in braces; "" for none (ADR-0025).
	Report, Motion, Decision string
	// SharePart and ShareWhole are areas in hundredths of a square metre, both or none (AC-86).
	SharePart         *int64
	ShareWhole        *int64
	BasisDocumentID   *[16]byte // the document the areas come from
	ChangedByMemberID [16]byte
}

// Clean trims the texts and names every broken field at once; a note or a text of «Вирішили» is needed (AC-90).
// Whether the basis document is one of the association's is the caller's to check.
func (t DecisionTemplate) Clean() (DecisionTemplate, []FieldIssue) {
	var issues []FieldIssue
	for _, f := range []struct {
		pointer string
		value   *string
		max     int
	}{
		{"/name", &t.Name, 100}, {"/context", &t.Context, 2000}, {"/report", &t.Report, 5000},
		{"/motion", &t.Motion, 5000}, {"/decision", &t.Decision, 5000},
	} {
		*f.value = strings.TrimSpace(*f.value)
		switch n := utf8.RuneCountInString(*f.value); {
		case n == 0 && (f.pointer == "/name" || f.pointer == "/context" && strings.TrimSpace(t.Decision) == ""):
			issues = append(issues, FieldIssue{f.pointer, "is required"})
		case n > f.max:
			issues = append(issues, FieldIssue{f.pointer, fmt.Sprintf("must be at most %d characters", f.max)})
		case strings.ContainsRune(*f.value, 0):
			issues = append(issues, FieldIssue{f.pointer, "must be text without the NUL character"})
		}
	}
	switch {
	case t.SharePart == nil && t.ShareWhole == nil:
		if t.BasisDocumentID != nil {
			issues = append(issues, FieldIssue{"/basis_document_id", "is allowed only with the areas"})
		}
	case t.SharePart == nil:
		issues = append(issues, FieldIssue{"/share_part", "is required with share_whole"})
	case t.ShareWhole == nil:
		issues = append(issues, FieldIssue{"/share_whole", "is required with share_part"})
	default:
		if problem := (Share{Part: *t.SharePart, Whole: *t.ShareWhole}).broken(); problem != "" {
			issues = append(issues, FieldIssue{"/share_part", problem})
		}
	}
	return t, issues
}
