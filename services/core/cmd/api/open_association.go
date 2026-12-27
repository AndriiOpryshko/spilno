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
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/postgres"
)

const (
	openAssociationCommand = "open-association"
	checkCommand           = "check"
)

// runCheck is `api check`: whether this configuration can serve this database, without migrating it. The deploy
// script runs it before it replaces the containers and its output lands in public logs, so a database failure is
// reported by its SQLSTATE alone: the driver's text names the host, the user and the database.
func runCheck(ctx context.Context) error {
	cfg := config.Load()
	if err := checkDevSignIn(cfg); err != nil {
		return err
	}
	if _, err := documentReader(cfg); err != nil {
		return err
	}
	if cfg.Hosted {
		return nil
	}
	if cfg.DatabaseURL == "" {
		return errors.New("DATABASE_URL must be set")
	}
	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err == nil {
		defer pool.Close()
		_, _, err = identity.SoleAssociation(ctx, pool)
	}
	if err == nil || errors.Is(err, identity.ErrManyAssociations) {
		return err
	}
	if code := db.SQLState(err); code != "" {
		return fmt.Errorf("the database could not be read (SQLSTATE %s)", code)
	}
	return errors.New("the database could not be read: check that it runs and that DATABASE_URL is right")
}

// runOpenAssociation is `api open-association`: the оператор, on the server, opens their own association and becomes
// its голова (repo ADR 0006). Not hosted, it opens the installation's one association, and -head may be left out:
// the admin needs no roster entry (repo ADR 0007). It migrates nothing; the API must have started once.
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
	return openAssociation(ctx, pool, cfg.OperatorEmail, cfg.Hosted, args, out)
}

func openAssociation(ctx context.Context, pool *pgxpool.Pool, operatorEmail string, hosted bool, args []string, out io.Writer) error {
	var a identity.NewAssociation
	var head, start, end string
	fs := flag.NewFlagSet(openAssociationCommand, flag.ContinueOnError)
	fs.SetOutput(out)
	fs.StringVar(&a.Name, "name", "", "name of the association")
	fs.StringVar(&a.Edrpou, "edrpou", "", "ЄДРПОУ code, 8 digits")
	fs.StringVar(&a.Address, "address", "", "address of the building")
	fs.StringVar(&head, "head", "", "full name of the голова, who signs in as SPILNO_OPERATOR_EMAIL; required with SPILNO_HOSTED=true, otherwise empty seats nobody")
	fs.StringVar(&start, "term-start", "", "first day of the term, YYYY-MM-DD; with -head only")
	fs.StringVar(&end, "term-end", "", "last day of the term, YYYY-MM-DD; empty: open; with -head only")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if operatorEmail == "" {
		return errors.New("SPILNO_OPERATOR_EMAIL must be set: it is the голова's sign-in address")
	}
	seated := hosted || head != ""
	if !seated && (start != "" || end != "") {
		return errors.New("-term-start and -term-end are the голова's term: give -head or leave them out")
	}
	var term governance.Term
	var err error
	if seated {
		if term.Start, err = time.Parse(time.DateOnly, start); err != nil {
			return errors.New("-term-start must be a date like 2026-01-31")
		}
	}
	if end != "" {
		if term.End, err = time.Parse(time.DateOnly, end); err != nil {
			return errors.New("-term-end must be a date like 2026-01-31")
		}
	}
	if !hosted {
		_, found, err := identity.SoleAssociation(ctx, pool)
		if err != nil {
			return err
		}
		if found {
			return errors.New("this installation already has its association; set SPILNO_HOSTED=true to serve many; nothing was changed")
		}
	}
	gov := governance.New(pool, nil, nil)
	id, err := identity.OpenAssociation(ctx, pool, a, operatorEmail, func(ctx context.Context, association uuid.UUID) error {
		if !seated {
			return nil
		}
		_, err := gov.SeatFirstHead(ctx, association, governance.Person{FullName: head, SignInEmail: operatorEmail}, term)
		return err
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "opened association %s\n", id)
	return err
}
