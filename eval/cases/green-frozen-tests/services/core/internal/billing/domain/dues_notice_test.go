package domain

import (
	"errors"
	"testing"
	"time"
)

var due = time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)

// AC-1: a complete notice is valid.
func TestDuesNotice_AC1_CompleteIsValid(t *testing.T) {
	n := DuesNotice{Apartment: "12", AmountKopiyky: 45000, DueOn: due}
	if err := n.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
}

// AC-2: a missing field makes the notice incomplete.
func TestDuesNotice_AC2_MissingFieldIsIncomplete(t *testing.T) {
	for name, n := range map[string]DuesNotice{
		"apartment": {AmountKopiyky: 45000, DueOn: due},
		"amount":    {Apartment: "12", DueOn: due},
		"due date":  {Apartment: "12", AmountKopiyky: 45000},
	} {
		if err := n.Validate(); !errors.Is(err, ErrNoticeIncomplete) {
			t.Errorf("%s missing: Validate() = %v, want ErrNoticeIncomplete", name, err)
		}
	}
}

// AC-3: whole days after the due date.
func TestDuesNotice_AC3_DaysOverdue(t *testing.T) {
	n := DuesNotice{Apartment: "12", AmountKopiyky: 45000, DueOn: due}
	if got := n.DaysOverdue(due.AddDate(0, 0, 10)); got != 11 {
		t.Errorf("DaysOverdue(2026-03-20) = %d, want 11", got)
	}
	if got := n.DaysOverdue(due); got != 0 {
		t.Errorf("DaysOverdue(2026-03-10) = %d, want 0", got)
	}
}
