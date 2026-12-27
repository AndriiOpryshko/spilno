package finance_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/finance"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/governancetest"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
)

const financeGuardEmail = "member@example.test"

type financeGuardedFakeProvider struct{}

func (financeGuardedFakeProvider) AuthCodeURL(state, nonce, challenge string) string {
	return "https://accounts.example.test/auth?" + url.Values{"state": {state}}.Encode()
}

func (financeGuardedFakeProvider) Exchange(context.Context, string, string, string) (identity.ProviderIdentity, error) {
	return identity.ProviderIdentity{Issuer: "https://accounts.example.test", Subject: "sub-member", Email: financeGuardEmail, EmailVerified: true}, nil
}

type financeGuardedRoster struct{ gov *governance.Module }

func (g financeGuardedRoster) CurrentMember(ctx context.Context, association uuid.UUID, email string, date time.Time) (string, bool, error) {
	m, ok, err := g.gov.CurrentMember(ctx, association, email, date)
	return m.Position, ok, err
}

// newGuardedServer serves finance behind the identity guard, as cmd/api does. Every request
// carries the session of a person who is on the roster of both seeded associations.
func newGuardedServer(t *testing.T) (*httptest.Server, *pgxpool.Pool) {
	t.Helper()
	srv, pool, _ := newGuardedEnv(t, finance.Config{})
	return srv, pool
}

// newGuardedEnv is newGuardedServer with the finance config of the caller. It also returns the
// router itself, so a test can send a request without the session cookie. The member is also the оператор.
func newGuardedEnv(t *testing.T, cfg finance.Config) (*httptest.Server, *pgxpool.Pool, http.Handler) {
	t.Helper()
	return newGuardedEnvOn(t, testdb.NewApp(t), cfg, assocID, otherAssocID)
}

// newGuardedEnvOn serves finance on pool and puts the member on the roster of each association.
func newGuardedEnvOn(t *testing.T, pool *pgxpool.Pool, cfg finance.Config, associations ...string) (*httptest.Server, *pgxpool.Pool, http.Handler) {
	t.Helper()
	idm := identity.New(pool)
	idm.EnableHosted() // many associations, the variant behind SPILNO_HOSTED
	idm.EnableSignIn(identity.SignInConfig{Provider: financeGuardedFakeProvider{}, OperatorEmail: financeGuardEmail})
	gov := governance.New(pool, idm.HasStorageConnection, nil)
	r := httpapi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(idm.Guard(financeGuardedRoster{gov}))
		for _, err := range []error{idm.Routes(r), finance.New(pool, cfg).Routes(r)} {
			if err != nil {
				t.Fatal(err)
			}
		}
	})
	for _, a := range associations {
		id := uuid.MustParse(a)
		err := db.InAssociation(context.Background(), pool, id, "seed@example.test", func(ctx context.Context) error {
			tx, err := db.From(ctx)
			if err != nil {
				return err
			}
			governancetest.Member(t, tx, id, financeGuardEmail, "member")
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	cookie := financeGuardedSignIn(t, r)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		req.AddCookie(cookie)
		r.ServeHTTP(w, req)
	}))
	t.Cleanup(srv.Close)
	return srv, pool, r
}

func financeGuardedSignIn(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()
	start := httptest.NewRecorder()
	h.ServeHTTP(start, httptest.NewRequest("GET", "/identity/sign-in", nil))
	loc, err := url.Parse(start.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/identity/sign-in/callback?code=member&state="+url.QueryEscape(loc.Query().Get("state")), nil)
	for _, c := range start.Result().Cookies() {
		req.AddCookie(c)
	}
	cb := httptest.NewRecorder()
	h.ServeHTTP(cb, req)
	for _, c := range cb.Result().Cookies() {
		if c.Name == "spilno_session" && c.Value != "" {
			return c
		}
	}
	t.Fatal(errors.New("sign-in set no session cookie"))
	return nil
}
