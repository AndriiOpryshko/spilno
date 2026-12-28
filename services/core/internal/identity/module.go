// Package identity is the identity bounded context: sign-in, sessions and the current principal.
//
// module.go is the only package other contexts and cmd/ may import from this
// context; everything below it is private to the context (enforced by depguard).
package identity

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	identityhttp "github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/http"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/app"
	identitydomain "github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
)

type Module struct {
	handler *identityhttp.Handler
	pool    *pgxpool.Pool
	google  *googleState // nil until EnableGoogle
	signIn  *app.SignIn  // nil until EnableSignIn

	applications *app.Applications
	pgApps       *postgres.Applications
	cards        *app.Cards
	memberships  *app.Memberships        // nil until EnableMemberships
	storage      *app.StorageConnections // nil until EnableStorage
	now          func() time.Time

	record RecordChange // nil until RecordChanges

	hosted bool   // many associations (SPILNO_HOSTED); false: one, run by admin
	admin  string // SignInConfig.OperatorEmail
}

// EnableHosted serves many associations: applications, the оператор's back office, no admin without a roster entry.
// Call it before Guard and Routes.
func (m *Module) EnableHosted() {
	m.hosted = true
	m.handler.EnableHosted()
}

// SetClock replaces the clock the guard, the card filing, the card, the memberships and the storage
// consent take «today» from (default time.Now). Call it before the Enable* methods.
func (m *Module) SetClock(now func() time.Time) {
	m.now = now
	m.pgApps.SetClock(now)
	m.cards.SetClock(now)
	if m.memberships != nil {
		m.memberships.SetClock(now)
	}
	if m.storage != nil {
		m.storage.SetClock(now)
	}
}

func New(pool *pgxpool.Pool) *Module {
	h := identityhttp.NewHandler()
	pgApps := postgres.NewApplications(pool)
	applications := app.NewApplications(pgApps)
	h.EnableApplications(applications)
	h.EnableAssociationStates(app.NewAssociationStates(postgres.NewAssociations(pool)))
	h.EnableReviews(app.NewReviews(postgres.NewReviews(pool)))
	h.EnableRejections(app.NewRejections(postgres.NewRejections(pool)))
	cards := app.NewCards(postgres.NewCards(pool))
	m := &Module{handler: h, pool: pool, applications: applications, pgApps: pgApps, cards: cards, now: time.Now}
	h.EnableCards(cards)
	h.EnableRequisites(recordedRequisites{m: m})
	// The browser's opening seats no голова. Where many associations are served the guard answers 404 first.
	h.EnableInstallation(func(ctx context.Context, name, edrpou, address, email string) (uuid.UUID, error) {
		id, err := OpenAssociation(ctx, pool, NewAssociation{Name: name, Edrpou: edrpou, Address: address}, email, false,
			func(context.Context, uuid.UUID) error { return nil }, m.recordChange)
		// Several associations are an association already; the command keeps the error that says what to set.
		if errors.Is(err, ErrManyAssociations) {
			err = ErrAssociationExists
		}
		return id, err
	}, m.updateAssociation)
	return m
}

// Routes attaches the context's routes to r inside their own group, validated
// against the context's tag-pruned spec.
func (m *Module) Routes(r chi.Router) error {
	spec, err := gen.GetSpec()
	if err != nil {
		return fmt.Errorf("identity: load spec: %w", err)
	}
	r.Group(func(r chi.Router) {
		r.Use(httpapi.BodyLimit(6<<20, 1<<20), httpapi.RequestValidator(spec), identityhttp.CaptureSession)
		strict := gen.NewStrictHandlerWithOptions(m.handler, nil, gen.StrictHTTPServerOptions{
			RequestErrorHandlerFunc:  httpapi.StrictRequestError,
			ResponseErrorHandlerFunc: httpapi.StrictResponseError,
		})
		gen.HandlerWithOptions(strict, gen.ChiServerOptions{BaseRouter: r, ErrorHandlerFunc: httpapi.ParamBindError})
	})
	return nil
}

// CodeAssociationDisabled is the problem code of a request refused because the association is
// вимкнене (ADR-0007); other contexts answer it through this constant.
const CodeAssociationDisabled = identitydomain.CodeAssociationDisabled

// CodeNotCurrentMember is the problem code of a request by a person who is not a current член
// правління of the association in the path; other contexts answer it through this constant.
const CodeNotCurrentMember = identitydomain.CodeNotCurrentMember

// AssociationRequisites is what a protocol prints of an association; an empty value is one that is not given.
type AssociationRequisites struct {
	Name, Edrpou, Address        string
	Phone, Email, IBAN, BankName string
}

// AssociationRequisites reads them on the transaction in ctx (db.InAssociation).
func (m *Module) AssociationRequisites(ctx context.Context, association uuid.UUID) (AssociationRequisites, error) {
	card, err := m.cards.Card(ctx, association)
	if err != nil {
		return AssociationRequisites{}, err
	}
	r, err := postgres.Requisites{}.Requisites(ctx, association)
	if err != nil {
		return AssociationRequisites{}, err
	}
	out := AssociationRequisites{Name: card.Name, Phone: r.Phone, Email: r.Email, IBAN: r.IBAN, BankName: r.BankName}
	if card.Edrpou != nil {
		out.Edrpou = *card.Edrpou
	}
	if card.Address != nil {
		out.Address = *card.Address
	}
	return out, nil
}
