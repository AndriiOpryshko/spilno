package db

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestCommitError(t *testing.T) {
	server := func(severity, code string) error {
		return &pgconn.PgError{Severity: severity, SeverityUnlocalized: severity, Code: code}
	}
	for name, tc := range map[string]struct {
		err     error
		unknown bool
	}{
		"rolled back":                  {pgx.ErrTxCommitRollback, false},
		"serialization failure":        {server("ERROR", "40001"), false},
		"deferred foreign key":         {server("ERROR", "23503"), false},
		"statement completion unknown": {server("ERROR", "40003"), true},
		"admin shutdown":               {server("FATAL", "57P01"), true},
		"panic":                        {server("PANIC", "XX000"), true},
		"lost connection":              {io.ErrUnexpectedEOF, true},
		"cancelled request":            {context.Canceled, true},
	} {
		got := commitError(tc.err)
		if errors.Is(got, ErrCommitUnknown) != tc.unknown {
			t.Errorf("%s: unknown = %t, want %t (%v)", name, !tc.unknown, tc.unknown, got)
		}
		if !errors.Is(got, tc.err) {
			t.Errorf("%s: %v does not wrap the original error", name, got)
		}
	}
}
