package identity

import (
	"context"

	"golang.org/x/oauth2"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/oidc"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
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
	// Admit says who gets a session, asked before an account is stored. Nil admits everyone the provider
	// vouches for, except with a provider that vouches for anyone's address (Google): then nobody.
	Admit func(ctx context.Context, email string) (bool, error)
}

// AdmitOperator admits the one address, ignoring letter case.
func AdmitOperator(operatorEmail string) func(context.Context, string) (bool, error) {
	return func(_ context.Context, email string) (bool, error) {
		return domain.IsOperator(email, operatorEmail), nil
	}
}

// AdmitRoster admits the admin and whoever is on a current roster; it needs EnableMemberships.
func (m *Module) AdmitRoster(adminEmail string) func(context.Context, string) (bool, error) {
	return func(ctx context.Context, email string) (bool, error) {
		if domain.IsOperator(email, adminEmail) {
			return true, nil
		}
		if m.memberships == nil {
			return false, nil
		}
		ms, err := m.memberships.List(ctx, email)
		return len(ms) > 0, err
	}
}

// EnableSignIn turns startSignIn, completeSignIn, signOut and getSession on.
func (m *Module) EnableSignIn(cfg SignInConfig) {
	repo := postgres.NewSessions(m.pool)
	m.signIn = app.NewSignIn(cfg.Provider, repo, repo, cfg.OperatorEmail)
	m.admin = cfg.OperatorEmail
	admit := cfg.Admit
	if _, open := cfg.Provider.(ports.OpenProvider); open && admit == nil {
		admit = func(context.Context, string) (bool, error) { return false, nil }
	}
	m.signIn.SetGate(admit)
	m.handler.EnableSignIn(m.signIn)
}

// CheckDevSignInOrigin says whether the development sign-in may serve the web app at webOrigin.
func CheckDevSignInOrigin(webOrigin string) error {
	return oidc.CheckDevOrigin(webOrigin)
}

// DevSignInProvider is the development and e2e shim; it serves only a web app on this machine. webOrigin is
// where that app is served; empty, for tests without one, sends the browser to the API's own callback path.
func DevSignInProvider(email, webOrigin string) (SignInProvider, error) {
	if webOrigin == "" {
		return oidc.Dev{Email: email}, nil
	}
	if err := CheckDevSignInOrigin(webOrigin); err != nil {
		return nil, err
	}
	return oidc.Dev{Email: email, Callback: webOrigin + "/api/identity/sign-in/callback"}, nil
}

// PasswordSignInProvider signs the оператор in with a password from the server's configuration, until a real
// provider exists (repo ADR 0005). webOrigin is where the web app with the form is served.
func PasswordSignInProvider(email, password, webOrigin string) (SignInProvider, error) {
	return oidc.NewPassword(email, password, webOrigin+"/sign-in/password")
}

// GoogleSignInProvider signs in Google accounts with a verified address; who of them gets a session is for
// SignInConfig.Admit to say (repo ADR 0006, 0007). allowedEmail is the admin's: sessions are tied to it.
// client is the OAuth client with its endpoint; webOrigin is where the web app is served; keysURL is where the
// issuer publishes its keys, empty for Google's.
func GoogleSignInProvider(client oauth2.Config, allowedEmail, webOrigin, keysURL string) (SignInProvider, error) {
	client.RedirectURL = webOrigin + "/api/identity/sign-in/callback"
	return oidc.NewGoogle(client, allowedEmail, keysURL)
}
