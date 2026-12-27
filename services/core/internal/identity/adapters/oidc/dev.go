// Package oidc holds the sign-in providers of the identity context.
package oidc

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
)

// Dev is the development and e2e sign-in shim: it sends the browser straight back to
// the callback and treats the code as a verified email address. Only a dev or e2e
// configuration (SPILNO_DEV_SIGN_IN) may turn it on.
type Dev struct {
	// Email is the address the shim signs in.
	Email string
	// Callback is the address of the sign-in callback as a browser reaches it (behind the web app's
	// /api prefix); empty means the API's own path.
	Callback string
}

// CheckDevOrigin refuses the shim on a web app that is not served on this machine: it lets anyone be anyone.
func CheckDevOrigin(webOrigin string) error {
	// The value is not echoed: a URL can carry a name or a password.
	if u, err := url.Parse(webOrigin); err != nil || !onThisMachine(u) {
		return errors.New("SPILNO_DEV_SIGN_IN=true lets anyone sign in as anyone, so SPILNO_WEB_ORIGIN must be set to a localhost address: unset SPILNO_DEV_SIGN_IN, or serve on http://localhost")
	}
	return nil
}

var (
	_ ports.SignInProvider    = Dev{}
	_ ports.RedirectAddresser = Dev{}
	_ ports.AddressPicker     = Dev{}
)

// ForAddress is the shim signing in email instead.
func (d Dev) ForAddress(email string) ports.SignInProvider {
	d.Email = email
	return d
}

const devIssuer = "https://dev.spilno.invalid"

// RedirectURL is the callback address; empty Callback means the API's own path.
func (d Dev) RedirectURL() string {
	if d.Callback == "" {
		return "/identity/sign-in/callback"
	}
	return d.Callback
}

func (d Dev) AuthCodeURL(state, _, _ string) string {
	return d.RedirectURL() + "?" + url.Values{"code": {d.Email}, "state": {state}}.Encode()
}

func (d Dev) Exchange(_ context.Context, code, _, _ string) (ports.ProviderIdentity, error) {
	email := strings.ToLower(strings.TrimSpace(code))
	if email == "" {
		return ports.ProviderIdentity{}, errors.New("oidc dev: empty code")
	}
	return ports.ProviderIdentity{Issuer: devIssuer, Subject: email, Email: email, EmailVerified: true}, nil
}
