package oidc

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	gooidc "github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
)

const (
	googleIssuer  = "https://accounts.google.com"
	googleKeysURL = "https://www.googleapis.com/oauth2/v3/certs"
	// googleTimeout bounds each call to Google during a sign-in.
	googleTimeout = 15 * time.Second
)

// Google signs people in through OpenID Connect (repo ADR 0006); the caller's gate decides which of them get a
// session (repo ADR 0007).
type Google struct {
	oauth    oauth2.Config
	allowed  string
	verifier *gooidc.IDTokenVerifier
	client   *http.Client
}

var (
	_ ports.SignInProvider    = (*Google)(nil)
	_ ports.RedirectAddresser = (*Google)(nil)
	_ ports.SessionKeyer      = (*Google)(nil)
	_ ports.OpenProvider      = (*Google)(nil)
)

// SignsInAnyone marks that any Google account passes Exchange.
func (g *Google) SignsInAnyone() {}

// NewGoogle ties sessions to allowedEmail, the admin's address. client carries the id, the secret, the endpoint and the callback address
// as a browser reaches it. keysURL is where the issuer publishes its signing keys; empty means Google's.
func NewGoogle(client oauth2.Config, allowedEmail, keysURL string) (*Google, error) {
	email := strings.ToLower(strings.TrimSpace(allowedEmail))
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email {
		return nil, errors.New("google sign-in needs the one allowed address (SPILNO_OPERATOR_EMAIL) to be an email")
	}
	if client.ClientID == "" || client.ClientSecret == "" || client.Endpoint.AuthURL == "" || client.Endpoint.TokenURL == "" {
		return nil, errors.New("google sign-in needs the OAuth client (GOOGLE_OAUTH_CLIENT_ID, GOOGLE_OAUTH_CLIENT_SECRET)")
	}
	if !safeInTransit(client.RedirectURL) {
		return nil, errors.New("google sign-in needs the web origin (SPILNO_WEB_ORIGIN) to be https, or localhost")
	}
	if keysURL == "" {
		keysURL = googleKeysURL
	}
	client.Scopes = []string{gooidc.ScopeOpenID, "email"}
	hc := &http.Client{Timeout: googleTimeout}
	// The key set outlives any request: it caches the keys and reads them again when they rotate.
	keys := gooidc.NewRemoteKeySet(gooidc.ClientContext(context.Background(), hc), keysURL)
	return &Google{
		oauth: client, allowed: email, client: hc,
		verifier: gooidc.NewVerifier(googleIssuer, keys, &gooidc.Config{ClientID: client.ClientID}),
	}, nil
}

// RedirectURL is the callback address as the browser reaches it.
func (g *Google) RedirectURL() string { return g.oauth.RedirectURL }

func (g *Google) AuthCodeURL(state, nonce, codeChallenge string) string {
	return g.oauth.AuthCodeURL(state,
		oauth2.SetAuthURLParam("nonce", nonce),
		oauth2.SetAuthURLParam("code_challenge", codeChallenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		oauth2.SetAuthURLParam("prompt", "select_account"),
	)
}

// Exchange verifies the ID token (signature, issuer, audience, expiry, nonce) and the address. Errors never quote Google's answer: it may hold tokens.
func (g *Google) Exchange(ctx context.Context, code, verifier, nonce string) (ports.ProviderIdentity, error) {
	token, err := g.oauth.Exchange(context.WithValue(ctx, oauth2.HTTPClient, g.client), code, oauth2.VerifierOption(verifier))
	if err != nil {
		return ports.ProviderIdentity{}, errors.New("google sign-in: the code was not exchanged")
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok {
		return ports.ProviderIdentity{}, errors.New("google sign-in: no ID token")
	}
	id, err := g.verifier.Verify(ctx, raw)
	if err != nil {
		return ports.ProviderIdentity{}, errors.New("google sign-in: the ID token is not valid")
	}
	if nonce == "" || subtle.ConstantTimeCompare([]byte(id.Nonce), []byte(nonce)) != 1 {
		return ports.ProviderIdentity{}, errors.New("google sign-in: the ID token is of another sign-in")
	}
	var claims struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
	}
	if err := id.Claims(&claims); err != nil {
		return ports.ProviderIdentity{}, errors.New("google sign-in: unreadable claims")
	}
	email := strings.ToLower(strings.TrimSpace(claims.Email))
	if !claims.EmailVerified || email == "" {
		return ports.ProviderIdentity{}, errors.New("google sign-in: the address is not verified")
	}
	return ports.ProviderIdentity{
		Issuer: googleIssuer, Subject: id.Subject, Email: email, EmailVerified: true,
		// The same person signed in with the password before (repo ADR 0005): keep that account.
		FormerIssuer: passwordIssuer, FormerSubject: email,
	}, nil
}

// SessionKey ties sessions to the allowed address: allowing another one ends every open session.
func (g *Google) SessionKey() []byte {
	k := sha256.Sum256([]byte("spilno google session\x00" + g.allowed))
	return k[:]
}
