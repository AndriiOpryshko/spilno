package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/config"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/postgres"
)

const openAssociationCommand = "open-association"

// runOpenAssociation is `api open-association`: the оператор, on the server, opens their own association and becomes
// its голова (repo ADR 0006). It migrates nothing; the API must have started once.
func runOpenAssociation(ctx context.Context, args []string, out io.Writer) error {
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		return errors.New("DATABASE_URL must be set")
	}
	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	return openAssociation(ctx, pool, cfg.OperatorEmail, args, out)
}

func openAssociation(ctx context.Context, pool *pgxpool.Pool, operatorEmail string, args []string, out io.Writer) error {
	var a identity.NewAssociation
	var head, start, end string
	fs := flag.NewFlagSet(openAssociationCommand, flag.ContinueOnError)
	fs.SetOutput(out)
	fs.StringVar(&a.Name, "name", "", "name of the association")
	fs.StringVar(&a.Edrpou, "edrpou", "", "ЄДРПОУ code, 8 digits")
	fs.StringVar(&a.Address, "address", "", "address of the building")
	fs.StringVar(&head, "head", "", "full name of the голова, who signs in as SPILNO_OPERATOR_EMAIL")
	fs.StringVar(&start, "term-start", "", "first day of the term, YYYY-MM-DD")
	fs.StringVar(&end, "term-end", "", "last day of the term, YYYY-MM-DD; empty: open")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if operatorEmail == "" {
		return errors.New("SPILNO_OPERATOR_EMAIL must be set: it is the голова's sign-in address")
	}
	var term governance.Term
	var err error
	if term.Start, err = time.Parse(time.DateOnly, start); err != nil {
		return errors.New("-term-start must be a date like 2026-01-31")
	}
	if end != "" {
		if term.End, err = time.Parse(time.DateOnly, end); err != nil {
			return errors.New("-term-end must be a date like 2026-01-31")
		}
	}
	gov := governance.New(pool, nil, nil)
	id, err := identity.OpenAssociation(ctx, pool, a, operatorEmail, func(ctx context.Context, association uuid.UUID) error {
		_, err := gov.SeatFirstHead(ctx, association, governance.Person{FullName: head, SignInEmail: operatorEmail}, term)
		return err
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "opened association %s\n", id)
	return err
}
