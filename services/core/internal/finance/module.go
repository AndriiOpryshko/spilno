// Package finance is the finance bounded context: the association's contracts and money.
//
// module.go is the only package other contexts and cmd/ may import from this
// context; everything below it is private to the context (enforced by depguard).
package finance

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	financehttp "github.com/AndriiOpryshko/spilno/services/core/internal/finance/adapters/http"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/adapters/mcprates"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
)

type Module struct {
	handler *financehttp.Handler
	funds   *postgres.Funds
}

// Config carries what the context needs from outside. The zero value disables the rate source.
type Config struct {
	// Rates reads the official rate; nil means the source is not configured.
	Rates ports.RateProvider
	// RatesMCPURL is the NBU rates MCP endpoint; empty means the source is not configured.
	RatesMCPURL string
	// HoldDocument asks the document library; nil refuses every document id of the fund.
	HoldDocument func(ctx context.Context, association, id uuid.UUID) (bool, error)
	// RecordChange writes a save of the fund to the history of changes; nil (a module built alone, as tests do)
	// records nothing.
	RecordChange func(ctx context.Context, association uuid.UUID, section, action string, before, after map[string]any) error
}

func New(_ *pgxpool.Pool, cfg Config) *Module {
	var rates ports.RateProvider = mcprates.Disabled{}
	if cfg.Rates != nil {
		rates = cfg.Rates
	} else if cfg.RatesMCPURL != "" {
		if safe, err := mcprates.Check(cfg.RatesMCPURL); err != nil {
			slog.Warn("finance: nbu rate source refused", "reason", err, "url", safe)
		} else {
			rates = mcprates.New(cfg.RatesMCPURL)
		}
	}
	contracts := app.NewContractService(postgres.NewContracts(), rates)
	funds := postgres.NewFunds()
	return &Module{handler: financehttp.NewHandler(contracts, app.NewFundService(funds, cfg.HoldDocument, cfg.RecordChange)), funds: funds}
}

// LinksDocument reports whether the association's fund links any of the documents, on the transaction in ctx
// (db.InAssociation). The library asks before it deletes or splits one.
func (m *Module) LinksDocument(ctx context.Context, association uuid.UUID, documents []uuid.UUID) (bool, error) {
	return m.funds.LinksDocument(ctx, association, documents)
}

// Routes attaches the context's routes to r inside their own group, validated
// against the context's tag-pruned spec.
func (m *Module) Routes(r chi.Router) error {
	spec, err := gen.GetSpec()
	if err != nil {
		return fmt.Errorf("finance: load spec: %w", err)
	}
	r.Group(func(r chi.Router) {
		r.Use(httpapi.BodyLimit(1<<20, 1<<20), httpapi.RequestValidator(spec))
		strict := gen.NewStrictHandlerWithOptions(m.handler, nil, gen.StrictHTTPServerOptions{
			RequestErrorHandlerFunc:  httpapi.StrictRequestError,
			ResponseErrorHandlerFunc: httpapi.StrictResponseError,
		})
		gen.HandlerWithOptions(strict, gen.ChiServerOptions{BaseRouter: r, ErrorHandlerFunc: httpapi.ParamBindError})
	})
	return nil
}
