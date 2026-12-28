package identity

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
)

const (
	operatorPrefix = "/identity/operator/"
	sessionCookie  = "spilno_session"

	notMemberDetail = "You are not a current member of this association."
	disabledDetail  = "This association is disabled and read-only."
	boardOnlyDetail = "Only the board may change this."
)

// Membership is what the guard asks of the roster, on the transaction in ctx.
type Membership interface {
	// CurrentMember returns the position of the person's entry, if they have one on date.
	CurrentMember(ctx context.Context, association uuid.UUID, email string, date time.Time) (position string, ok bool, err error)
}

// onRoster is the Membership seen by the запит на передачу, which asks only whether there is an entry.
type onRoster struct{ roster Membership }

func (o onRoster) CurrentMember(ctx context.Context, association uuid.UUID, email string, date time.Time) (bool, error) {
	_, ok, err := o.roster.CurrentMember(ctx, association, email, date)
	return ok, err
}

// hostedOnly reports a route that exists only where many associations are served (SPILNO_HOSTED).
func hostedOnly(pattern string) bool {
	return pattern == "/identity/applications" || strings.HasPrefix(pattern, "/identity/applications/") ||
		strings.HasPrefix(pattern, operatorPrefix)
}

// selfHostedOnly is its twin, by method and route: getAssociationCard shares a route with updateAssociation.
func selfHostedOnly(pattern string) bool {
	switch pattern {
	case "POST /identity/associations", "PUT /identity/associations/{association_id}",
		"GET /identity/associations/{association_id}/requisites", "PUT /identity/associations/{association_id}/requisites",
		"GET /finance/associations/{association_id}/fund", "PUT /finance/associations/{association_id}/fund",
		"GET /governance/associations/{association_id}/history":
		return true
	}
	return false
}

var errHandlerRefused = errors.New("identity: handler answered 4xx or 5xx")

// Guard is the session, roster and operator middleware. An /identity/operator path needs the
// оператор; any other path with {association_id} needs a current roster entry there and runs in
// db.InAssociation; every other path passes through. Unless EnableHosted was called, the applications and the
// оператор's operations answer 404 and the admin reaches the installation's association without a roster entry;
// with it, opening and editing the association, its requisites, its fund and the history of changes answer 404.
func (m *Module) Guard(roster Membership) func(http.Handler) http.Handler {
	m.applications.UseRoster(onRoster{roster})
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !m.hosted && hostedOnly(routePattern(r)) {
				writeProblem(w, http.StatusNotFound, "Not Found", "", domain.CodeHostedOnly)
				return
			}
			if m.hosted && selfHostedOnly(r.Method+" "+routePattern(r)) {
				writeProblem(w, http.StatusNotFound, "Not Found", "", domain.CodeSelfHostedOnly)
				return
			}
			operator := strings.HasPrefix(r.URL.Path, operatorPrefix)
			rawID := chi.URLParam(r, "association_id")
			if !operator && rawID == "" {
				next.ServeHTTP(w, r)
				return
			}
			principal, err := m.principal(r)
			if errors.Is(err, app.ErrNoSession) {
				writeProblem(w, http.StatusUnauthorized, "Unauthorized", "Sign in to continue.", domain.CodeSessionRequired)
				return
			}
			if err != nil {
				writeProblem(w, http.StatusInternalServerError, "Internal Server Error", "", "")
				return
			}
			actor := Actor{AccountID: principal.AccountID.String(), Email: principal.Email, Operator: principal.IsOperator}
			if operator {
				if d := domain.Decide(actor, domain.OperatorPath, "", false); !d.Allowed {
					writeProblem(w, http.StatusForbidden, "Forbidden", "Only the operator may do this.", d.Code)
					return
				}
				next.ServeHTTP(w, r.WithContext(withActor(r.Context(), actor)))
				return
			}
			m.serveAssociation(w, r, next, roster, actor, rawID)
		})
	}
}

func (m *Module) serveAssociation(w http.ResponseWriter, r *http.Request, next http.Handler, roster Membership, actor Actor, rawID string) {
	code, detail := domain.CodeNotCurrentMember, notMemberDetail
	refuse := func() { writeProblem(w, http.StatusForbidden, "Forbidden", detail, code) }
	id, err := uuid.Parse(rawID)
	if err != nil {
		refuse()
		return
	}
	actor.AssociationID = rawID
	// The admin is the principal the sign-in names as оператор; the roster is never asked, so no edit of it
	// takes their access away. Read before the check transaction: it is scoped to another association.
	if !m.hosted && actor.Operator {
		sole, found, err := SoleAssociation(r.Context(), m.pool)
		// With several associations there is no installation's one, so no admin: the roster alone decides.
		if err != nil && !errors.Is(err, ErrManyAssociations) {
			slog.ErrorContext(r.Context(), "read the installation's association", "sqlstate", db.SQLState(err))
			writeProblem(w, http.StatusInternalServerError, "Internal Server Error", "", "")
			return
		}
		actor.Admin = found && sole == id
	}
	refused := false
	outsideIO := outsideIOOperations[r.Method+" "+routePattern(r)]
	var buf *bufferedResponse
	err = db.InAssociation(r.Context(), m.pool, id, actor.Email, func(ctx context.Context) error {
		position, ok, err := roster.CurrentMember(ctx, id, actor.Email, kyivday.Today(m.now()))
		if err != nil {
			return err
		}
		actor.Member, actor.Position = ok, position
		if ok || actor.Admin {
			disabled, reason, err := postgres.DisabledState(ctx, id)
			if err != nil {
				return err
			}
			actor.ReadOnly, actor.DisabledReason = disabled, reason
		}
		write := r.Method != http.MethodGet && r.Method != http.MethodHead
		if d := domain.Decide(actor, domain.AssociationPath, operationID(r), write); !d.Allowed {
			refused = true
			code, detail = d.Code, notMemberDetail
			if d.Code == domain.CodeBoardOnly {
				detail = boardOnlyDetail
			}
			if d.Code == domain.CodeAssociationDisabled {
				detail = d.Reason
				if detail == "" {
					detail = disabledDetail
				}
			}
			return nil
		}
		if outsideIO {
			return nil
		}
		buf = newBufferedResponse()
		next.ServeHTTP(buf, r.WithContext(withActor(ctx, actor)))
		if buf.status >= http.StatusBadRequest {
			return errHandlerRefused
		}
		return nil
	})
	switch {
	case refused:
		refuse()
	case err == nil && outsideIO:
		// The check transaction has committed and holds no connection. The handler opens its own
		// association transactions with db.InScope and writes straight to the client.
		ctx := db.WithScope(withActor(r.Context(), actor), m.pool, id, actor.Email)
		next.ServeHTTP(w, r.WithContext(ctx))
	case errors.Is(err, errHandlerRefused):
		buf.flushTo(w)
	case err != nil:
		writeProblem(w, http.StatusInternalServerError, "Internal Server Error", "", "")
	default:
		buf.flushTo(w)
	}
}

// namedOperations are the operations the decision table tells apart, by method and route: the three a disabled
// association still serves, the eleven the admin off the board may run and the POST that only reads.
var namedOperations = map[string]string{
	"POST /governance/associations/{association_id}/board-members":                    "createBoardMember",
	"PUT /governance/associations/{association_id}/board-members/{board_member_id}":   "updateBoardMember",
	"GET /identity/associations/{association_id}/storage-connection/authorization":    "startStorageConnection",
	"POST /identity/associations/{association_id}/storage-connection":                 "completeStorageConnection",
	"POST /identity/associations/{association_id}/storage-connection/move":            "startStorageMove",
	"DELETE /identity/associations/{association_id}/storage-connection/move":          "cancelStorageMove",
	"POST /identity/associations/{association_id}/storage-connection/move/completion": "completeStorageMove",
	"PUT /governance/associations/{association_id}/settings":                          "saveAssociationSettings",
	"PUT /identity/associations/{association_id}":                                     "updateAssociation",
	"PUT /identity/associations/{association_id}/requisites":                          "updateAssociationRequisites",
	"PUT /finance/associations/{association_id}/fund":                                 "updateAssociationFund",
	"GET /governance/associations/{association_id}/registry/decisions":                "searchRegistry",
	"GET /governance/associations/{association_id}/registry/protocols/{protocol_id}":  "getSignedProtocol",
	"GET /governance/associations/{association_id}/files/{file_id}":                   "downloadFile",
	"POST /governance/associations/{association_id}/sample-previews":                  "previewSample",
}

// outsideIOOperations are the operations that talk to an outside service (file storage, the Google
// code exchange, the model) or stream a large body. They run after the guard's check transaction, not inside it.
// Every association-scoped multipart/form-data operation of the contract belongs here
// (TestEveryAssociationMultipartOperationIsOutsideIO walks the contract).
var outsideIOOperations = map[string]bool{
	"POST /governance/associations/{association_id}/cases/{case_id}/documents":                                       true, // addCaseDocument
	"DELETE /governance/associations/{association_id}/cases/{case_id}":                                               true, // deleteCase
	"POST /governance/associations/{association_id}/documents":                                                       true, // uploadDocument
	"DELETE /governance/associations/{association_id}/documents/{document_id}":                                       true, // deleteDocument
	"POST /governance/associations/{association_id}/documents/{document_id}/readings":                                true, // readDocument
	"POST /governance/associations/{association_id}/documents/{document_id}/split":                                   true, // splitDocument
	"POST /governance/associations/{association_id}/protocols/{protocol_id}/agenda-items/{agenda_item_id}/proposals": true, // proposeAgendaItemTexts
	"GET /governance/associations/{association_id}/files/{file_id}":                                                  true, // downloadFile
	"POST /identity/associations/{association_id}/storage-connection":                                                true, // completeStorageConnection
	// The three open their own transactions; start and completion wake the runner after the commit.
	"POST /identity/associations/{association_id}/storage-connection/move":                                     true, // startStorageMove
	"DELETE /identity/associations/{association_id}/storage-connection/move":                                   true, // cancelStorageMove
	"POST /identity/associations/{association_id}/storage-connection/move/completion":                          true, // completeStorageMove
	"POST /governance/associations/{association_id}/protocols/{protocol_id}/poll-rounds":                       true, // startPollRound
	"POST /governance/associations/{association_id}/protocols/{protocol_id}/signed-copy":                       true, // lockProtocolWithSignedCopy
	"POST /governance/associations/{association_id}/protocols/{protocol_id}/poll-rounds/{round_number}/finish": true, // finishPollRound
	"PUT /governance/associations/{association_id}/protocols/{protocol_id}/number":                             true, // setProtocolNumber
	"PUT /governance/associations/{association_id}/protocols/{protocol_id}/date":                               true, // setProtocolDate
	"POST /governance/associations/{association_id}/protocols/renumbering":                                     true, // renumberProtocols
	"PUT /governance/associations/{association_id}/decision-templates/{template_id}":                           true, // saveDecisionTemplate
	"DELETE /governance/associations/{association_id}/decision-templates/{template_id}":                        true, // deleteDecisionTemplate
	"PUT /governance/associations/{association_id}/protocol-layouts/{layout_id}":                               true, // saveProtocolLayout
	"DELETE /governance/associations/{association_id}/protocol-layouts/{layout_id}":                            true, // deleteProtocolLayout
	"POST /governance/associations/{association_id}/example-readings":                                          true, // readExample
	"POST /governance/associations/{association_id}/sample-compositions":                                       true, // composeSamples
	"POST /governance/associations/{association_id}/scan-compositions":                                         true, // composeSamplesFromScan
	"POST /governance/associations/{association_id}/example-files":                                             true, // keepExampleFile
}

func routePattern(r *http.Request) string {
	if rc := chi.RouteContext(r.Context()); rc != nil {
		return rc.RoutePattern()
	}
	return ""
}

// operationID names the operation the request routed to when the decision table cares about it.
func operationID(r *http.Request) string {
	rc := chi.RouteContext(r.Context())
	if rc == nil {
		return ""
	}
	return namedOperations[r.Method+" "+rc.RoutePattern()]
}

func (m *Module) principal(r *http.Request) (domain.Principal, error) {
	if m.signIn == nil {
		return domain.Principal{}, app.ErrNoSession
	}
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return domain.Principal{}, app.ErrNoSession
	}
	return m.signIn.Principal(r.Context(), c.Value)
}

func writeProblem(w http.ResponseWriter, status int, title, detail, code string) {
	httpapi.WriteProblem(w, httpapi.Problem{Title: title, Status: status, Detail: detail, Code: code})
}

// bufferedResponse holds a handler's response until the association transaction has committed.
type bufferedResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func newBufferedResponse() *bufferedResponse { return &bufferedResponse{header: http.Header{}} }

func (b *bufferedResponse) Header() http.Header { return b.header }

func (b *bufferedResponse) WriteHeader(code int) {
	if b.status == 0 {
		b.status = code
	}
}

func (b *bufferedResponse) Write(p []byte) (int, error) {
	if b.status == 0 {
		b.status = http.StatusOK
	}
	return b.body.Write(p)
}

// Flush is a no-op: nothing leaves before the commit.
func (b *bufferedResponse) Flush() {}

func (b *bufferedResponse) flushTo(w http.ResponseWriter) {
	for k, v := range b.header {
		w.Header()[k] = v
	}
	if b.status == 0 {
		b.status = http.StatusOK
	}
	w.WriteHeader(b.status)
	_, _ = w.Write(b.body.Bytes())
}
