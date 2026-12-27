package app

import (
	"testing"
	"time"
)

// AC-74: what the person waits for stays under a minute, a split included.
func TestTimeBudgets(t *testing.T) {
	for name, total := range map[string]time.Duration{
		"reading":      readTimeout + recordTimeout,
		"failed split": splitFilesTimeout + splitRecordTimeout + splitCleanupTimeout,
		"split":        splitFilesTimeout + splitRecordTimeout + splitTrashTimeout,
	} {
		if total > time.Minute {
			t.Errorf("%s: %s", name, total)
		}
	}
}
