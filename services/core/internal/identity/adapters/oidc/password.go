package oidc

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
)

// MinPasswordLength keeps guessing over the network hopeless: nothing here counts failed attempts.
const MinPasswordLength = 20

// MaxPasswordLength is the maxLength of the password in the contract: a longer one could never be sent.
const MaxPasswordLength = 200

const passwordIssuer = "https://password.spilno.invalid"

// Password signs one configured person in with a password, until a real OIDC provider exists (repo ADR 0005).
type Password struct {
	email, password, formURL string
}

var (
	_ ports.SignInProvider   = Password{}
	_ ports.PasswordVerifier = Password{}
	_ ports.SessionKeyer     = Password{}
)

// NewPassword refuses an address that is not an email, a password of a wrong length and a form that would send
// the password over plain HTTP. formURL is the web page with the form.
func NewPassword(email, password, formURL string) (Password, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	// The session answers with this value as an email, so a plain login name would break every page.
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email {
		return Password{}, errors.New("password sign-in needs the оператор address (SPILNO_OPERATOR_EMAIL) to be an email")
	}
	if n := utf8.RuneCountInString(password); n < MinPasswordLength || n > MaxPasswordLength {
		return Password{}, fmt.Errorf("the sign-in password must have %d to %d characters", MinPasswordLength, MaxPasswordLength)
	}
	if !safeInTransit(formURL) {
		return Password{}, errors.New("password sign-in needs the web origin (SPILNO_WEB_ORIGIN) to be https, or localhost")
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

// SessionKey ties sessions to the password: changing it ends every session opened with the old one.
func (p Password) SessionKey() []byte {
	k := sha256.Sum256([]byte("spilno session key\x00" + p.password))
	return k[:]
}

// safeInTransit accepts https, and plain http only on the same machine (an SSH tunnel ends there).
func safeInTransit(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return false
	}
	return u.Scheme == "https" || onThisMachine(u)
}

// onThisMachine is an http or https address of the machine itself.
func onThisMachine(u *url.URL) bool {
	switch u.Hostname() {
	case "localhost", "127.0.0.1", "::1":
		return u.Scheme == "http" || u.Scheme == "https"
	}
	return false
}

func equal(a, b string) int {
	x, y := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(x[:], y[:])
}
