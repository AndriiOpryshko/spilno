package oidc

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
)

// MinPasswordLength keeps guessing over the network hopeless: nothing here counts failed attempts.
const MinPasswordLength = 20

const passwordIssuer = "https://password.spilno.invalid"

// Password signs one configured person in with a password, until a real OIDC provider exists (repo ADR 0005).
type Password struct {
	email, password, formURL string
}

var (
	_ ports.SignInProvider   = Password{}
	_ ports.PasswordVerifier = Password{}
)

// NewPassword refuses an empty address and a short password. formURL is the web page with the form.
func NewPassword(email, password, formURL string) (Password, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return Password{}, errors.New("password sign-in needs the оператор address")
	}
	if len(password) < MinPasswordLength {
		return Password{}, fmt.Errorf("the sign-in password must have at least %d characters", MinPasswordLength)
	}
	return Password{email: email, password: password, formURL: formURL}, nil
}

// AuthCodeURL sends the browser to the form; the form does not use the state.
func (p Password) AuthCodeURL(_, _, _ string) string { return p.formURL }

// Exchange always refuses: this provider issues no codes.
func (p Password) Exchange(context.Context, string, string, string) (ports.ProviderIdentity, error) {
	return ports.ProviderIdentity{}, errors.New("password sign-in has no authorization code")
}

// VerifyPassword compares both values every time, so the timing does not tell which one was wrong.
func (p Password) VerifyPassword(login, password string) (ports.ProviderIdentity, bool) {
	loginOK := equal(strings.ToLower(strings.TrimSpace(login)), p.email)
	passwordOK := equal(password, p.password)
	if p.password == "" || loginOK&passwordOK != 1 {
		return ports.ProviderIdentity{}, false
	}
	return ports.ProviderIdentity{Issuer: passwordIssuer, Subject: p.email, Email: p.email, EmailVerified: true}, true
}

func equal(a, b string) int {
	x, y := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(x[:], y[:])
}
