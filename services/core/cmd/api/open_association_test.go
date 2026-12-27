package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
)

func TestOpenAssociationSeatsTheOperatorAsHead(t *testing.T) {
	pool := testdb.NewApp(t)
	args := []string{"-name", "ОСББ Тест", "-edrpou", "12345678", "-address", "Test street 1", "-head", "Test User", "-term-start", "2026-01-01"}
	var out bytes.Buffer
	if err := openAssociation(t.Context(), pool, "operator@example.test", true, args, &out); err != nil {
		t.Fatal(err)
	}
	id, err := uuid.Parse(strings.TrimSpace(strings.TrimPrefix(out.String(), "opened association ")))
	if err != nil {
		t.Fatalf("output %q: %v", out.String(), err)
	}
	err = db.InAssociation(t.Context(), pool, id, "operator@example.test", func(ctx context.Context) error {
		m, ok, err := governance.New(pool, nil, nil).CurrentMember(ctx, id, "operator@example.test", kyivday.Today(time.Now()))
		if err == nil && (!ok || m.Position != "head") {
			t.Errorf("membership = %+v, %v; want the голова", m, ok)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := openAssociation(t.Context(), pool, "operator@example.test", true, args, &out); err == nil {
		t.Error("the same ЄДРПОУ code twice: no error")
	}
}

func TestOpenAssociationLeavesNothingWhenRefused(t *testing.T) {
	pool := testdb.NewApp(t)
	count := func() (n int) {
		if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM associations").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := count()
	for name, args := range map[string][]string{
		"no голова": {"-name", "A", "-edrpou", "12345678", "-address", "B", "-term-start", "2026-01-01"},
		"bad code":  {"-name", "A", "-edrpou", "1", "-address", "B", "-head", "Test User", "-term-start", "2026-01-01"},
		"no term":   {"-name", "A", "-edrpou", "12345678", "-address", "B", "-head", "Test User"},
	} {
		if err := openAssociation(t.Context(), pool, "operator@example.test", true, args, &bytes.Buffer{}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if after := count(); after != before {
		t.Errorf("associations = %d, want %d", after, before)
	}
}
