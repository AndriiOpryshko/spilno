package identity_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
)

const testPassword = "correct-horse-battery-staple"

func newPasswordServer(t *testing.T) *httptest.Server {
	t.Helper()
	return passwordServerOn(t, testdb.NewApp(t), testPassword)
}

func passwordServerOn(t *testing.T, pool *pgxpool.Pool, password string) *httptest.Server {
	t.Helper()
	p, err := identity.PasswordSignInProvider("Operator@example.test", password, "http://localhost:8082")
	if err != nil {
		t.Fatal(err)
	}
	return providerServerOn(t, pool, p)
}

func providerServerOn(t *testing.T, pool *pgxpool.Pool, p identity.SignInProvider, admit ...func(context.Context, string) (bool, error)) *httptest.Server {
	t.Helper()
	m := identity.New(pool)
	cfg := identity.SignInConfig{Provider: p, OperatorEmail: "operator@example.test"}
	if len(admit) > 0 {
		cfg.Admit = admit[0]
	}
	m.EnableSignIn(cfg)
	r := httpapi.NewRouter()
	if err := m.Routes(r); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

func postPassword(t *testing.T, srv *httptest.Server, body string) *http.Response {
	t.Helper()
	resp, err := signInNoRedirect.Post(srv.URL+"/identity/sign-in/password", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestPasswordSignInOpensAnOperatorSession(t *testing.T) {
	srv := newPasswordServer(t)
	start, err := signInNoRedirect.Get(srv.URL + "/identity/sign-in")
	if err != nil {
		t.Fatal(err)
	}
	start.Body.Close()
	if got := start.Header.Get("Location"); got != "http://localhost:8082/sign-in/password" {
		t.Fatalf("sign-in leads to %q, want the form", got)
	}

	resp := postPassword(t, srv, `{"login":" OPERATOR@example.test ","password":"`+testPassword+`"}`)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", resp.StatusCode)
	}
	c := sessionCookieOf(resp)
	if c == nil || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("session cookie = %+v, want HttpOnly, Secure, SameSite=Lax", c)
	}
	got, body := getSessionWith(t, srv, c)
	if got.StatusCode != http.StatusOK || body["is_operator"] != true {
		t.Fatalf("session = %d %v, want the оператор", got.StatusCode, body)
	}
}

func TestPasswordSignInRefusesTheSameWay(t *testing.T) {
	srv := newPasswordServer(t)
	for name, body := range map[string]string{
		"wrong password": `{"login":"operator@example.test","password":"nope"}`,
		"wrong login":    `{"login":"other@example.test","password":"` + testPassword + `"}`,
	} {
		resp := postPassword(t, srv, body)
		if resp.StatusCode != http.StatusUnauthorized || sessionCookieOf(resp) != nil {
			t.Errorf("%s: status = %d, cookie = %v; want 401 and no session", name, resp.StatusCode, sessionCookieOf(resp))
		}
	}
	if resp := postPassword(t, srv, `{"login":"operator@example.test"}`); resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("missing password: status = %d, want 422", resp.StatusCode)
	}
}

// Without the password provider the operation is off, also when another provider signs people in.
func TestPasswordSignInIsOffByDefault(t *testing.T) {
	other, _ := newSignInServer(t)
	for name, srv := range map[string]*httptest.Server{"no provider": newServer(t), "another provider": other} {
		if resp := postPassword(t, srv, `{"login":"operator@example.test","password":"x"}`); resp.StatusCode != http.StatusNotImplemented {
			t.Errorf("%s: status = %d, want 501", name, resp.StatusCode)
		}
	}
}

// A leaked password is dealt with by changing it, so the sessions it opened must end with it; a restart
// with the same password keeps them.
func TestChangingThePasswordEndsItsSessions(t *testing.T) {
	pool := testdb.NewApp(t)
	c := sessionCookieOf(postPassword(t, passwordServerOn(t, pool, testPassword), `{"login":"operator@example.test","password":"`+testPassword+`"}`))
	if c == nil {
		t.Fatal("no session")
	}
	for name, tc := range map[string]struct {
		srv  *httptest.Server
		want int
	}{
		"restart, same password": {passwordServerOn(t, pool, testPassword), http.StatusOK},
		"new password":           {passwordServerOn(t, pool, testPassword+"-changed"), http.StatusUnauthorized},
		"another provider":       {providerServerOn(t, pool, &signInFake{}), http.StatusUnauthorized},
	} {
		if resp, _ := getSessionWith(t, tc.srv, c); resp.StatusCode != tc.want {
			t.Errorf("%s: session = %d, want %d", name, resp.StatusCode, tc.want)
		}
	}
}

func TestPasswordSignInProviderRefusesWeakSettings(t *testing.T) {
	for name, tc := range map[string]struct{ email, password, origin string }{
		"empty address":               {"", testPassword, "http://localhost"},
		"login that is not an email":  {"admin", testPassword, "http://localhost"},
		"address with a display name": {"Operator <operator@example.test>", testPassword, "http://localhost"},
		"short password":              {"operator@example.test", "secret", "http://localhost"},
		"short password in Cyrillic":  {"operator@example.test", "секретслов", "http://localhost"},
		"password over the contract":  {"operator@example.test", strings.Repeat("x", 201), "http://localhost"},
		"plain http":                  {"operator@example.test", testPassword, "http://spilno.example.test"},
		"plain http on an address":    {"operator@example.test", testPassword, "http://192.0.2.1:8080"},
		"localhost as a subdomain":    {"operator@example.test", testPassword, "http://localhost.example.test"},
		"no origin":                   {"operator@example.test", testPassword, ""},
	} {
		_, err := identity.PasswordSignInProvider(tc.email, tc.password, tc.origin)
		if err == nil {
			t.Errorf("%s is accepted", name)
		} else if strings.Contains(err.Error(), tc.password) {
			t.Errorf("%s: the error carries the password: %v", name, err)
		}
	}
}

func TestPasswordSignInProviderAcceptsSafeOrigins(t *testing.T) {
	for _, origin := range []string{"https://spilno.example.test", "http://localhost:8082", "http://127.0.0.1", "http://[::1]:8082"} {
		if _, err := identity.PasswordSignInProvider("operator@example.test", strings.Repeat("x", 200), origin); err != nil {
			t.Errorf("%s is refused: %v", origin, err)
		}
	}
}
