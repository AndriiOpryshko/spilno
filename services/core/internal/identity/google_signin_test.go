package identity_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
)

const allowedGmail = "operator@example.test"

// fakeGoogle is the token and the keys endpoint of an issuer that signs ID tokens the way Google does.
type fakeGoogle struct {
	*httptest.Server
	key       *rsa.PrivateKey
	signWith  *rsa.PrivateKey // another key: a forged token
	claims    map[string]any  // laid over a valid token's claims
	nonce     string
	challenge string
}

func newFakeGoogle(t *testing.T) *fakeGoogle {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	g := &fakeGoogle{key: key, signWith: key}
	mux := http.NewServeMux()
	mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k", Algorithm: "RS256", Use: "sig"}}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		sum := sha256.Sum256([]byte(r.FormValue("code_verifier")))
		if r.FormValue("code") != "code-1" || base64.RawURLEncoding.EncodeToString(sum[:]) != g.challenge {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "at", "token_type": "Bearer", "expires_in": 3600, "id_token": g.idToken(t)})
	})
	g.Server = httptest.NewServer(mux)
	t.Cleanup(g.Close)
	return g
}

func (g *fakeGoogle) idToken(t *testing.T) string {
	claims := map[string]any{
		"iss": "https://accounts.google.com", "aud": "client-1", "sub": "google-sub-1", "nonce": g.nonce,
		"iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(), "email": "Operator@Example.Test", "email_verified": true,
	}
	maps.Copy(claims, g.claims)
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: g.signWith, KeyID: "k"}}, nil)
	if err != nil {
		t.Error(err)
		return ""
	}
	body, _ := json.Marshal(claims)
	sig, err := signer.Sign(body)
	if err != nil {
		t.Error(err)
		return ""
	}
	raw, _ := sig.CompactSerialize()
	return raw
}

func (g *fakeGoogle) serve(t *testing.T, pool *pgxpool.Pool, allowed string) *httptest.Server {
	t.Helper()
	p, err := identity.GoogleSignInProvider(oauth2.Config{
		ClientID: "client-1", ClientSecret: "secret-1",
		Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.example.test/auth", TokenURL: g.URL + "/token", AuthStyle: oauth2.AuthStyleInParams},
	}, allowed, "http://localhost:8082", g.URL+"/keys")
	if err != nil {
		t.Fatal(err)
	}
	return providerServerOn(t, pool, p)
}

// signIn runs start and callback the way a browser does.
func (g *fakeGoogle) signIn(t *testing.T, srv *httptest.Server) *http.Response {
	t.Helper()
	start, err := signInNoRedirect.Get(srv.URL + "/identity/sign-in")
	if err != nil {
		t.Fatal(err)
	}
	start.Body.Close()
	loc, err := url.Parse(start.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	q := loc.Query()
	if got := q.Get("redirect_uri"); got != "http://localhost:8082/api/identity/sign-in/callback" {
		t.Errorf("redirect_uri = %q", got)
	}
	if q.Get("scope") != "openid email" || q.Get("code_challenge_method") != "S256" {
		t.Errorf("scope %q, challenge method %q; want openid email, S256", q.Get("scope"), q.Get("code_challenge_method"))
	}
	g.nonce, g.challenge = q.Get("nonce"), q.Get("code_challenge")
	req, _ := http.NewRequest("GET", srv.URL+"/identity/sign-in/callback?code=code-1&state="+url.QueryEscape(q.Get("state")), nil)
	for _, c := range start.Cookies() {
		if c.Path != "/api/identity/sign-in/callback" {
			t.Errorf("pending cookie path = %q", c.Path)
		}
		req.AddCookie(c)
	}
	resp, err := signInNoRedirect.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestGoogleSignInOpensASessionForTheAllowedAccount(t *testing.T) {
	g := newFakeGoogle(t)
	srv := g.serve(t, testdb.NewApp(t), allowedGmail)
	resp := g.signIn(t, srv)
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("callback = %d, want 302", resp.StatusCode)
	}
	got, body := getSessionWith(t, srv, sessionCookieOf(resp))
	if got.StatusCode != http.StatusOK || body["email"] != allowedGmail || body["is_operator"] != true {
		t.Errorf("session = %d %v, want the оператор", got.StatusCode, body)
	}
}

func TestGoogleSignInRefusesEveryoneElse(t *testing.T) {
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*fakeGoogle){
		"another account":    func(g *fakeGoogle) { g.claims = map[string]any{"email": "stranger@example.test"} },
		"unverified address": func(g *fakeGoogle) { g.claims = map[string]any{"email_verified": false} },
		"another client":     func(g *fakeGoogle) { g.claims = map[string]any{"aud": "client-2"} },
		"another issuer":     func(g *fakeGoogle) { g.claims = map[string]any{"iss": "https://evil.example.test"} },
		"another sign-in":    func(g *fakeGoogle) { g.claims = map[string]any{"nonce": "replayed"} },
		"expired token":      func(g *fakeGoogle) { g.claims = map[string]any{"exp": time.Now().Add(-time.Hour).Unix()} },
		"forged signature":   func(g *fakeGoogle) { g.signWith = other },
	} {
		t.Run(name, func(t *testing.T) {
			g := newFakeGoogle(t)
			change(g)
			pool := testdb.NewApp(t)
			resp := g.signIn(t, g.serve(t, pool, allowedGmail))
			if resp.StatusCode != http.StatusUnauthorized || sessionCookieOf(resp) != nil {
				t.Errorf("callback = %d, cookie %v; want 401 and no session", resp.StatusCode, sessionCookieOf(resp))
			}
			var n int
			if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM accounts").Scan(&n); err != nil || n != 0 {
				t.Errorf("accounts = %d, %v; want none", n, err)
			}
		})
	}
}

// Repo ADR 0005: the account opened with the password moves to Google, so the оператор keeps one account and the
// refusal to decide one's own заявка still recognises them.
func TestGoogleSignInKeepsThePasswordAccount(t *testing.T) {
	pool := testdb.NewApp(t)
	pw := passwordServerOn(t, pool, testPassword)
	_, before := getSessionWith(t, pw, sessionCookieOf(postPassword(t, pw, `{"login":"operator@example.test","password":"`+testPassword+`"}`)))

	g := newFakeGoogle(t)
	srv := g.serve(t, pool, allowedGmail)
	for i := range 2 {
		_, after := getSessionWith(t, srv, sessionCookieOf(g.signIn(t, srv)))
		if after["account_id"] == nil || after["account_id"] != before["account_id"] {
			t.Errorf("sign-in %d: account %v, want the password account %v", i+1, after["account_id"], before["account_id"])
		}
	}
}

func TestAllowingAnotherAccountEndsGoogleSessions(t *testing.T) {
	pool := testdb.NewApp(t)
	g := newFakeGoogle(t)
	c := sessionCookieOf(g.signIn(t, g.serve(t, pool, allowedGmail)))
	if resp, _ := getSessionWith(t, g.serve(t, pool, allowedGmail), c); resp.StatusCode != http.StatusOK {
		t.Errorf("after a restart: session = %d, want 200", resp.StatusCode)
	}
	if resp, _ := getSessionWith(t, g.serve(t, pool, "new@example.test"), c); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("after the allowed account changed: session = %d, want 401", resp.StatusCode)
	}
}

func TestGoogleSignInRefusesUnsafeSettings(t *testing.T) {
	full := oauth2.Config{ClientID: "c", ClientSecret: "s", Endpoint: oauth2.Endpoint{AuthURL: "https://a.example.test", TokenURL: "https://t.example.test"}}
	for name, tc := range map[string]struct {
		client        oauth2.Config
		email, origin string
	}{
		"no allowed address": {full, "", "https://spilno.example.test"},
		"plain http":         {full, allowedGmail, "http://spilno.example.test"},
		"no client":          {oauth2.Config{}, allowedGmail, "https://spilno.example.test"},
	} {
		if _, err := identity.GoogleSignInProvider(tc.client, tc.email, tc.origin, ""); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
