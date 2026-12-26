package identity

import (
	"golang.org/x/oauth2"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/oidc"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
)

// ProviderIdentity is what the sign-in provider vouches for.
type ProviderIdentity = ports.ProviderIdentity

// SignInProvider is the OIDC provider behind sign-in.
type SignInProvider = ports.SignInProvider

// SignInConfig is what the context needs to sign people in.
type SignInConfig struct {
	Provider      SignInProvider
	OperatorEmail string // SPILNO_OPERATOR_EMAIL; compared ignoring letter case
}

// EnableSignIn turns startSignIn, completeSignIn, signOut and getSession on.
func (m *Module) EnableSignIn(cfg SignInConfig) {
	repo := postgres.NewSessions(m.pool)
	m.signIn = app.NewSignIn(cfg.Provider, repo, repo, cfg.OperatorEmail)
	m.handler.EnableSignIn(m.signIn)
}

// DevSignInProvider is the development and e2e shim; never wire it in production. callback is the
// address of the sign-in callback as a browser reaches it; empty means the API's own path.
func DevSignInProvider(email, callback string) SignInProvider {
	return oidc.Dev{Email: email, Callback: callback}
}

// PasswordSignInProvider signs the оператор in with a password from the server's configuration, until a real
// provider exists (repo ADR 0005). webOrigin is where the web app with the form is served.
func PasswordSignInProvider(email, password, webOrigin string) (SignInProvider, error) {
	return oidc.NewPassword(email, password, webOrigin+"/sign-in/password")
}

// GoogleSignInProvider signs in the one Google account allowedEmail names and refuses every other (repo ADR 0006).
// client is the OAuth client with its endpoint; webOrigin is where the web app is served; keysURL is where the
// issuer publishes its keys, empty for Google's.
func GoogleSignInProvider(client oauth2.Config, allowedEmail, webOrigin, keysURL string) (SignInProvider, error) {
	client.RedirectURL = webOrigin + "/api/identity/sign-in/callback"
	return oidc.NewGoogle(client, allowedEmail, keysURL)
}
