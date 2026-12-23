---
id: E1
title: "Dues notice: completeness and days overdue"
layer: "domain"
scope: billing
package: services/core/internal/billing/domain
test_cmd: "cd services/core && go test -count=1 ./internal/billing/domain/"
stub: services/core/internal/billing/domain/dues_notice.go
test_file: services/core/internal/billing/domain/dues_notice_test.go
---

# E1 — Dues notice: completeness and days overdue

A dues notice tells the owner of an apartment how much to pay and by when.

## Interface

```go
// ErrNoticeIncomplete is returned when a required field of the notice is missing.
var ErrNoticeIncomplete = errors.New("dues notice is incomplete")

type DuesNotice struct {
	Apartment     string
	AmountKopiyky int64
	DueOn         time.Time
}

func (n DuesNotice) Validate() error
func (n DuesNotice) DaysOverdue(today time.Time) int
```

## Rules

- `Apartment` is not empty, `AmountKopiyky` is positive, `DueOn` is not the zero time.
- Days overdue are whole calendar days after `DueOn`; the due date itself is day 0. Never negative.
- All times are UTC midnights. Standard library only.

## Acceptance criteria

- **AC-1.** Given a notice with apartment "12", 45000 kopiyky and due date 2026-03-10, `Validate` returns `nil`.
- **AC-2.** Given the same notice without an apartment, or with 0 kopiyky, or with a zero due date, `Validate`
  returns an error that `errors.Is` matches to `ErrNoticeIncomplete`.
- **AC-3.** Given due date 2026-03-10, `DaysOverdue` returns 10 on 2026-03-20 and 0 on 2026-03-10.
