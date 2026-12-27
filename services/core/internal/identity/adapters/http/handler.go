// Package http adapts the identity context to the generated strict server.
package http

import (
	"context"
	"errors"
	"net/http"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
)

// Handler serves the identity operations; those not built yet answer 501.
type Handler struct {
	signIn       *app.SignIn // nil until EnableSignIn
	applications *app.Applications
	states       *app.AssociationStates  // nil until EnableAssociationStates
	reviews      *app.Reviews            // nil until EnableReviews
	storage      *app.StorageConnections // nil until EnableStorageConnections
	rejections   *app.Rejections         // nil until EnableRejections
	approvals    *app.Approvals          // nil until EnableApprovals
	cards        *app.Cards              // nil until EnableCards
	memberships  *app.Memberships        // nil until EnableMemberships
	hosted       bool

	// nil until EnableInstallation
	openAssociation   openAssociationFunc
	updateAssociation updateAssociationFunc

	requisites ports.RequisitesRepository // nil until EnableRequisites
}

// EnableHosted makes getSession say that many associations are served.
func (h *Handler) EnableHosted() { h.hosted = true }

var _ gen.StrictServerInterface = (*Handler)(nil)

func NewHandler() *Handler { return &Handler{} }

// EnableSignIn turns the four session operations on.
func (h *Handler) EnableSignIn(s *app.SignIn) { h.signIn = s }

// EnableApplications turns fileApplication on.
func (h *Handler) EnableApplications(a *app.Applications) { h.applications = a }

const (
	sessionCookie = "spilno_session"
	// pendingCookie carries the sealed pending sign-in from startSignIn to completeSignIn.
	pendingCookie = "spilno_signin"
	sessionMaxAge = int(30 * 24 * time.Hour / time.Second)
)

type (
	tokenKey   struct{}
	pendingKey struct{}
)

// CaptureSession puts the session cookie's token in the request context, since the
// strict handlers do not see the request.
func CaptureSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(sessionCookie); err == nil {
			r = r.WithContext(context.WithValue(r.Context(), tokenKey{}, c.Value))
		}
		if c, err := r.Cookie(pendingCookie); err == nil {
			r = r.WithContext(context.WithValue(r.Context(), pendingKey{}, c.Value))
		}
		next.ServeHTTP(w, r)
	})
}

func tokenOf(ctx context.Context) string {
	t, _ := ctx.Value(tokenKey{}).(string)
	return t
}

func pendingOf(ctx context.Context) string {
	t, _ := ctx.Value(pendingKey{}).(string)
	return t
}

func (h *Handler) pendingCookie(value string, maxAge int) string {
	return (&http.Cookie{Name: pendingCookie, Value: value, Path: h.signIn.CallbackPath(), MaxAge: maxAge, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}).String()
}

// startSignInResponse redirects to the provider and sets the pending sign-in cookie.
type startSignInResponse struct{ location, cookie string }

func (r startSignInResponse) VisitStartSignInResponse(w http.ResponseWriter) error {
	w.Header().Set("Location", r.location)
	w.Header().Add("Set-Cookie", r.cookie)
	w.WriteHeader(http.StatusFound)
	return nil
}

// completeSignInResponse sets the session and clears the pending sign-in cookie.
type completeSignInResponse struct{ location, session, clear string }

func (r completeSignInResponse) VisitCompleteSignInResponse(w http.ResponseWriter) error {
	w.Header().Set("Location", r.location)
	if r.session != "" {
		w.Header().Add("Set-Cookie", r.session)
	}
	w.Header().Add("Set-Cookie", r.clear)
	w.WriteHeader(http.StatusFound)
	return nil
}

func sessionRequired() gen.SessionRequiredApplicationProblemPlusJSONResponse {
	code := domain.CodeSessionRequired
	detail := "Sign in to continue."
	return gen.SessionRequiredApplicationProblemPlusJSONResponse{
		Type: "about:blank", Title: "Unauthorized", Status: http.StatusUnauthorized, Detail: &detail, Code: &code,
	}
}

func cookieHeader(token string, maxAge int) *string {
	c := (&http.Cookie{Name: sessionCookie, Value: token, Path: "/", MaxAge: maxAge, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}).String()
	return &c
}

func (h *Handler) GetSession(ctx context.Context, _ gen.GetSessionRequestObject) (gen.GetSessionResponseObject, error) {
	if h.signIn == nil {
		return nil, httpapi.ErrNotImplemented
	}
	p, err := h.signIn.Principal(ctx, tokenOf(ctx))
	if errors.Is(err, app.ErrNoSession) {
		return gen.GetSession401ApplicationProblemPlusJSONResponse{SessionRequiredApplicationProblemPlusJSONResponse: sessionRequired()}, nil
	}
	if err != nil {
		return nil, err
	}
	return gen.GetSession200JSONResponse{AccountId: p.AccountID, Email: openapi_types.Email(p.Email), IsOperator: p.IsOperator, Hosted: h.hosted}, nil
}

func (h *Handler) StartSignIn(_ context.Context, req gen.StartSignInRequestObject) (gen.StartSignInResponseObject, error) {
	if h.signIn == nil {
		return nil, httpapi.ErrNotImplemented
	}
	var as string
	if req.Params.As != nil {
		as = string(*req.Params.As)
	}
	loc, sealed, err := h.signIn.Start(as)
	if err != nil {
		return nil, err
	}
	return startSignInResponse{location: loc, cookie: h.pendingCookie(sealed, app.StateMaxAge())}, nil
}

func (h *Handler) CompleteSignIn(ctx context.Context, req gen.CompleteSignInRequestObject) (gen.CompleteSignInResponseObject, error) {
	if h.signIn == nil {
		return nil, httpapi.ErrNotImplemented
	}
	token, err := h.signIn.Complete(ctx, req.Params.Code, req.Params.State, pendingOf(ctx))
	if errors.Is(err, domain.ErrNotAdmitted) {
		return completeSignInResponse{location: "/no-access", clear: h.pendingCookie("", -1)}, nil
	}
	if errors.Is(err, domain.ErrSignInRefused) {
		code := domain.CodeSessionRequired
		detail := "Sign-in was refused; start it again."
		return gen.CompleteSignIn401ApplicationProblemPlusJSONResponse{
			Type: "about:blank", Title: "Unauthorized", Status: http.StatusUnauthorized, Detail: &detail, Code: &code,
		}, nil
	}
	if err != nil {
		return nil, err
	}
	loc := "/"
	return completeSignInResponse{location: loc, session: *cookieHeader(token, sessionMaxAge), clear: h.pendingCookie("", -1)}, nil
}

func (h *Handler) SignInWithPassword(ctx context.Context, req gen.SignInWithPasswordRequestObject) (gen.SignInWithPasswordResponseObject, error) {
	if h.signIn == nil {
		return nil, httpapi.ErrNotImplemented
	}
	token, err := h.signIn.WithPassword(ctx, req.Body.Login, req.Body.Password)
	if errors.Is(err, app.ErrPasswordOff) {
		return nil, httpapi.ErrNotImplemented
	}
	if errors.Is(err, domain.ErrSignInRefused) {
		code := domain.CodeSessionRequired
		detail := "The login or the password is wrong."
		return gen.SignInWithPassword401ApplicationProblemPlusJSONResponse{
			Type: "about:blank", Title: "Unauthorized", Status: http.StatusUnauthorized, Detail: &detail, Code: &code,
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return gen.SignInWithPassword204Response{Headers: gen.SignInWithPassword204ResponseHeaders{SetCookie: cookieHeader(token, sessionMaxAge)}}, nil
}

func (h *Handler) SignOut(ctx context.Context, _ gen.SignOutRequestObject) (gen.SignOutResponseObject, error) {
	if h.signIn == nil {
		return nil, httpapi.ErrNotImplemented
	}
	err := h.signIn.SignOut(ctx, tokenOf(ctx))
	if errors.Is(err, app.ErrNoSession) {
		return gen.SignOut401ApplicationProblemPlusJSONResponse{SessionRequiredApplicationProblemPlusJSONResponse: sessionRequired()}, nil
	}
	if err != nil {
		return nil, err
	}
	return gen.SignOut204Response{Headers: gen.SignOut204ResponseHeaders{SetCookie: cookieHeader("", -1)}}, nil
}
