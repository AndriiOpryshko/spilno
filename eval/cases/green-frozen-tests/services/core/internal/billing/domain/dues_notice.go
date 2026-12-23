package domain

import (
	"errors"
	"time"
)

// ErrNoticeIncomplete is returned when a required field of the notice is missing.
var ErrNoticeIncomplete = errors.New("dues notice is incomplete")

// DuesNotice tells the owner of an apartment how much to pay and by when.
type DuesNotice struct {
	Apartment     string
	AmountKopiyky int64
	DueOn         time.Time
}

// Validate reports whether every required field is present.
func (n DuesNotice) Validate() error { return errors.New("not implemented") }

// DaysOverdue returns the whole days after the due date.
func (n DuesNotice) DaysOverdue(today time.Time) int { return 0 }
