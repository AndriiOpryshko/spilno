// Package domain holds the billing rules.
package domain

import "fmt"

// Period is a billing month.
type Period struct {
	Year  int
	Month int
}

// String returns the period as YYYY-MM.
func (p Period) String() string { return fmt.Sprintf("%04d-%02d", p.Year, p.Month) }
