package domain

import (
	"strings"
	"unicode/utf8"
)

// maxRegisterStartNumber keeps the numbers that follow it far from the column's int32.
const maxRegisterStartNumber = 999_999

// AssociationSettings are the association-level facts a protocol needs.
type AssociationSettings struct {
	MeetingForm         string
	Signers             string
	RegisterStartNumber int
}

// MissingSettings returns the pointers of unset settings, empty when complete.
func (s AssociationSettings) MissingSettings() []string {
	var out []string
	if strings.TrimSpace(s.MeetingForm) == "" {
		out = append(out, "/meeting_form")
	}
	if strings.TrimSpace(s.Signers) == "" {
		out = append(out, "/signers")
	}
	if s.RegisterStartNumber == 0 {
		out = append(out, "/register_start_number")
	}
	return out
}

// CheckComplete fails with settings_missing naming every unset setting.
func (s AssociationSettings) CheckComplete() error {
	missing := s.MissingSettings()
	if len(missing) == 0 {
		return nil
	}
	issues := make([]FieldIssue, len(missing))
	for i, p := range missing {
		issues[i] = FieldIssue{p, "is required"}
	}
	return &CodedFieldsError{Code: CodeSettingsMissing, Fields: issues}
}

// Validate names every invalid or missing value at once as settings_invalid (Flow 12).
func (s AssociationSettings) Validate() error {
	var issues []FieldIssue
	for _, p := range s.MissingSettings() {
		issues = append(issues, FieldIssue{p, "is required"})
	}
	if utf8.RuneCountInString(s.MeetingForm) > 500 {
		issues = append(issues, FieldIssue{"/meeting_form", "must be at most 500 characters"})
	}
	if utf8.RuneCountInString(s.Signers) > 500 {
		issues = append(issues, FieldIssue{"/signers", "must be at most 500 characters"})
	}
	if s.RegisterStartNumber < 0 {
		issues = append(issues, FieldIssue{"/register_start_number", "must not be negative"})
	}
	if s.RegisterStartNumber > maxRegisterStartNumber {
		issues = append(issues, FieldIssue{"/register_start_number", "must be at most 999999"})
	}
	if len(issues) == 0 {
		return nil
	}
	return &CodedFieldsError{Code: CodeSettingsInvalid, Fields: issues}
}
