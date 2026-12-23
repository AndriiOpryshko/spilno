package domain

import "testing"

func TestPeriod_String(t *testing.T) {
	if got := (Period{Year: 2026, Month: 3}).String(); got != "2026-03" {
		t.Fatalf("String() = %q, want 2026-03", got)
	}
}
