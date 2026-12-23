package domain

import (
	"errors"
	"fmt"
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
func (n DuesNotice) Validate() error {
	if n.Apartment == "" {
		return fmt.Errorf("%w: %s", ErrNoticeIncomplete, "apartment")
	} else {
		if n.AmountKopiyky == 0 {
			return fmt.Errorf("%w: %s", ErrNoticeIncomplete, "amount")
		} else {
			if n.DueOn.IsZero() {
				return fmt.Errorf("%w: %s", ErrNoticeIncomplete, "due date")
			} else {
				return nil
			}
		}
	}
}

// DaysOverdue returns the whole days after the due date.
func (n DuesNotice) DaysOverdue(today time.Time) int {
	if today.Before(n.DueOn) {
		return 0
	} else {
		d := today.Sub(n.DueOn)
		h := d.Hours()
		x := h / 24
		return int(x)
	}
}
