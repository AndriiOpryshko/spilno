// Package governance is the governance bounded context: board meetings and their decisions.
//
// module.go is the only package other contexts and cmd/ may import from this
// context; everything below it is private to the context (enforced by depguard).
package governance

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/docx"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/filesfake"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/gdrive"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/gemini"
	governancehttp "github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/pdf"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/pdfpages"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/readerfake"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
)

type Module struct {
	handler   *governancehttp.Handler
	roster    *app.RosterService
	files     *app.FileService
	cases     *app.CaseService
	documents *app.DocumentService
	proposals *app.ProposalService
	polls     *app.PollService
	history   *app.HistoryService
	originals *app.Originals
	linked    ports.LinkedDocuments // nil until WithDocumentLinks
}

// Membership is a person's current seat on one association's board.
type Membership = ports.Membership

// Person is who is being seated on the board.
type Person struct{ FullName, SignInEmail string }

// Access is the identity guard's view of a request, with the refusal codes; see the http adapter.
type Access = governancehttp.Access

// Term is a board membership period; a zero End means open.
type Term = domain.Term

// New builds the module. hasStorage reports whether an association has connected its storage;
// cmd/api passes it from the identity module. access reports whether the request's association is
// read-only and why, and which problem codes a refused download answers with (no actor: the download is
// refused); cmd/api passes it from the identity guard's actor and identity's codes.
func New(_ *pgxpool.Pool, hasStorage func(context.Context, uuid.UUID) (bool, error), access func(context.Context) Access) *Module {
	m := &Module{}
	linked := func(ctx context.Context, association uuid.UUID, documents []uuid.UUID) (bool, error) {
		if m.linked == nil {
			return false, nil
		}
		return m.linked(ctx, association, documents)
	}
	// Everything that can delete a document is built on these two, so none deletes past the check.
	docs, caseStore := postgres.Documents{Linked: linked}, postgres.Cases{Linked: linked}
	history := app.NewHistoryService(postgres.NewHistory())
	meetings := app.NewMeetingService(postgres.NewMeetings(), postgres.NewRoster())
	roster := app.NewRosterService(postgres.NewRoster(), postgres.NewRoster())
	files := app.NewFileService(postgres.NewFiles())
	cases := app.NewCaseService(caseStore, docs, postgres.NewRoster(), history)
	settings := app.NewSettingsService(postgres.NewSettings(), postgres.NewRoster())
	drafts := app.NewDraftService(postgres.NewProtocols(), postgres.NewMeetings(), caseStore,
		docs, postgres.NewTemplates(), settings, postgres.NewRoster(), postgres.NewRoster())
	documents := app.NewDocumentService(docs, caseStore, postgres.NewRoster(), postgres.NewFiles(), pdfpages.New(), drafts, history)
	originals := app.NewOriginals(postgres.ExampleFiles{})
	templates := app.NewTemplateService(postgres.NewTemplates(), docs, postgres.NewRoster(), history, originals)
	proposals := app.NewProposalService(drafts, templates, postgres.NewFiles())
	layoutStore := postgres.NewLayouts()
	layouts := app.NewLayoutService(drafts, layoutStore, postgres.NewRoster(), history, originals)
	examples := app.NewExampleService(drafts, docx.Reader{}, originals, history)
	polls := app.NewPollService(drafts, pdf.Printer{}, layoutStore)
	handler := governancehttp.NewHandler(governancehttp.Services{
		Meetings: meetings, Roster: roster, Registry: app.NewRegistryService(postgres.NewRegistry()), Files: files,
		Cases: cases, Settings: settings, Drafts: drafts, Documents: documents,
		Templates: templates, Layouts: layouts, Examples: examples, Proposals: proposals, Polls: polls, History: history,
	}, hasStorage, access)
	m.handler, m.roster, m.files, m.cases, m.documents, m.proposals = handler, roster, files, cases, documents, proposals
	m.polls, m.history, m.originals = polls, history, originals
	return m
}

// WithDocumentLinks wires who else links a document of the library: a linked one cannot be deleted or split. Call it
// before Routes.
func (m *Module) WithDocumentLinks(linked func(ctx context.Context, association uuid.UUID, documents []uuid.UUID) (bool, error)) *Module {
	m.linked = linked
	return m
}

// HoldDocument reports whether the association's library has the document and keeps it there until the transaction
// in ctx ends (db.InAssociation).
func (m *Module) HoldDocument(ctx context.Context, association, id uuid.UUID) (bool, error) {
	return postgres.NewDocuments().Hold(ctx, association, id)
}

// EnableHosted refuses a position in the board's roster input: positions come from approvals there.
func (m *Module) EnableHosted() { m.roster.SetHosted() }

// Files is the association-owned file storage the downloads read from.
type Files = ports.Files

// FilesResolver yields the storage of one association; nil Files means it has none.
type FilesResolver = ports.FilesResolver

// NewDevFiles is a resolver of in-memory storages, one per association, for development
// (SPILNO_DEV_STORAGE=true); they forget on restart.
func NewDevFiles() FilesResolver {
	var mu sync.Mutex
	stores := map[uuid.UUID]Files{}
	return func(_ context.Context, association uuid.UUID) (Files, error) {
		mu.Lock()
		defer mu.Unlock()
		if stores[association] == nil {
			stores[association] = filesfake.New()
		}
		return stores[association], nil
	}
}

// NewDriveFiles is the storage of one association on Google Drive: client is authorized as the
// association's Google account, every upload goes into folderID. The addresses have no trailing slash.
func NewDriveFiles(client *http.Client, folderID, apiURL, uploadURL string) Files {
	return gdrive.New(gdrive.Config{HTTP: client, APIURL: apiURL, UploadURL: uploadURL, FolderID: folderID})
}

// GoogleConnections is what the Drive resolver reads of an association's Google connection.
type GoogleConnections interface {
	// GoogleStorage returns the token source and the folder id of the connection from one read.
	GoogleStorage(ctx context.Context, association uuid.UUID) (oauth2.TokenSource, string, error)
}

// DriveOption tunes NewDriveResolver.
type DriveOption func(*driveConfig)

type driveConfig struct{ timeout time.Duration }

// defaultDriveTimeout bounds one request to Drive, including streaming the body.
const defaultDriveTimeout = 60 * time.Second

// WithDriveTimeout bounds every request to Drive.
func WithDriveTimeout(d time.Duration) DriveOption { return func(c *driveConfig) { c.timeout = d } }

// NewDriveResolver resolves an association's Drive storage from its Google connection: nil Files when
// it has no connection (the error notConnected) or no folder yet. Any other failure is returned as is.
// cmd/api and the module tests share it.
func NewDriveResolver(conns GoogleConnections, notConnected error, apiURL, uploadURL string, opts ...DriveOption) FilesResolver {
	cfg := driveConfig{timeout: defaultDriveTimeout}
	for _, o := range opts {
		o(&cfg)
	}
	return func(ctx context.Context, association uuid.UUID) (Files, error) {
		ts, folder, err := conns.GoogleStorage(ctx, association)
		if errors.Is(err, notConnected) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if folder == "" {
			return nil, nil
		}
		client := &http.Client{Transport: &oauth2.Transport{Source: ts, Base: http.DefaultTransport}, Timeout: cfg.timeout}
		return NewDriveFiles(client, folder, apiURL, uploadURL), nil
	}
}

// WithFiles wires the storage behind downloadFile, addCaseDocument, uploadDocument, startPollRound and the model
// operations; without it they answer 503 governance.storage_unavailable. Call it before Routes.
func (m *Module) WithFiles(files FilesResolver) *Module {
	m.files.SetFiles(files)
	m.cases.SetFiles(files)
	m.documents.SetFiles(files)
	m.proposals.SetFiles(files)
	m.polls.SetFiles(files)
	m.originals.SetFiles(files)
	return m
}

// PrintedAssociation is the requisites in the head of a protocol's PDF.
type PrintedAssociation = domain.PrintedAssociation

// WithRequisites wires who knows the association's requisites, read on the transaction in ctx; startPollRound needs
// it. Call it before Routes.
func (m *Module) WithRequisites(requisites func(ctx context.Context, association uuid.UUID) (PrintedAssociation, error)) *Module {
	m.polls.SetRequisites(requisites)
	return m
}

// DocumentReader asks a model what a document says.
type DocumentReader = ports.DocumentReader

// NewGeminiReader reads documents with a model of the Gemini API (ADR-0021).
func NewGeminiReader(apiKey, model string) (DocumentReader, error) {
	reader, err := gemini.New(gemini.Config{APIKey: apiKey, Model: model})
	if err != nil {
		return nil, err
	}
	return reader, nil
}

// NewDevReader is a reader that calls no model, for development (SPILNO_DEV_READER=true).
func NewDevReader() DocumentReader { return readerfake.New() }

// WithReader wires the model behind readDocument; without it, or with nil, reading is off. Call it before Routes.
func (m *Module) WithReader(reader DocumentReader) *Module {
	m.documents.SetReader(reader)
	return m
}

// DecisionWriter asks a model for the texts of an agenda item.
type DecisionWriter = ports.DecisionWriter

// NewDevWriter is a writer that calls no model, for development (SPILNO_DEV_READER=true).
func NewDevWriter() DecisionWriter { return readerfake.NewWriter() }

// WithWriter wires the model behind proposeAgendaItemTexts and the two compositions of samples; without it, or with nil, proposing is off. Call it before
// Routes.
func (m *Module) WithWriter(writer DecisionWriter) *Module {
	m.proposals.SetWriter(writer)
	return m
}

// PDFCommand is the hidden subcommand under which the module parses uploaded PDFs: a hostile file may take the whole
// process down, so the module runs this binary again for each. A main that builds the module hands the arguments after
// PDFCommand to RunPDFCommand before it does anything else, and exits with its result.
const PDFCommand = pdfpages.Command

// RunPDFCommand serves one such run over stdin and stdout; the result is the exit code.
func RunPDFCommand(args []string) int { return pdfpages.RunChild(args) }

// Routes attaches the context's routes to r inside their own group, validated
// against the context's tag-pruned spec.
func (m *Module) Routes(r chi.Router) error {
	spec, err := gen.GetSpec()
	if err != nil {
		return fmt.Errorf("governance: load spec: %w", err)
	}
	r.Group(func(r chi.Router) {
		r.Use(httpapi.BodyLimit(21<<20, 1<<20), httpapi.RequestValidator(spec))
		strict := gen.NewStrictHandlerWithOptions(m.handler, nil, gen.StrictHTTPServerOptions{
			RequestErrorHandlerFunc:  httpapi.StrictRequestError,
			ResponseErrorHandlerFunc: httpapi.StrictResponseError,
		})
		gen.HandlerWithOptions(strict, gen.ChiServerOptions{BaseRouter: r, ErrorHandlerFunc: httpapi.ParamBindError})
	})
	return nil
}

// CurrentMember reports the seat email holds on the association's board on date.
// Like the other roster methods it reads on the transaction in ctx (db.InAssociation).
func (m *Module) CurrentMember(ctx context.Context, association uuid.UUID, email string, date time.Time) (Membership, bool, error) {
	return m.roster.CurrentMember(ctx, association, email, date)
}

// MembershipsOf returns every board email sits on at date.
func (m *Module) MembershipsOf(ctx context.Context, email string, date time.Time) ([]Membership, error) {
	return m.roster.MembershipsOf(ctx, email, date)
}

// CurrentMemberID returns the board member id of the person whose sign-in address is email on date.
func (m *Module) CurrentMemberID(ctx context.Context, association uuid.UUID, email string, date time.Time) (uuid.UUID, bool, error) {
	return m.roster.CurrentMemberID(ctx, association, email, date)
}

// MemberSignInAddresses returns the sign-in addresses of the association's current members.
func (m *Module) MemberSignInAddresses(ctx context.Context, association uuid.UUID) ([]string, error) {
	return m.roster.MemberSignInAddresses(ctx, association)
}

// HasFiles reports whether the association has at least one stored file. Like the roster
// methods it reads on the transaction in ctx (db.InAssociation).
func (m *Module) HasFiles(ctx context.Context, association uuid.UUID) (bool, error) {
	return m.files.HasFiles(ctx, association)
}

// SeatHead makes person the head under the decision on the transaction in ctx and returns
// the roster entry's id: a new entry, or a new revision of the person's current one.
func (m *Module) SeatHead(ctx context.Context, association uuid.UUID, person Person, term Term, decisionID uuid.UUID) (uuid.UUID, error) {
	return m.roster.SeatHead(ctx, association, person.FullName, person.SignInEmail, term, decisionID)
}

// SeatFirstHead puts person on the roster of a new association as its голова, under no decision, on the transaction
// in ctx.
func (m *Module) SeatFirstHead(ctx context.Context, association uuid.UUID, person Person, term Term) (uuid.UUID, error) {
	return m.roster.SeatFirstHead(ctx, association, person.FullName, person.SignInEmail, term)
}

// EndTerm ends the whole roster entry on date under the decision, on the transaction in ctx.
func (m *Module) EndTerm(ctx context.Context, association, memberID uuid.UUID, date time.Time, decisionID uuid.UUID) error {
	return m.roster.EndTerm(ctx, association, memberID, date, decisionID)
}

// RecordChange writes what changed between before and after to the history, under the signed-in person, on the
// transaction in ctx. Keys are the contract's ChangeHistoryField; values are a string or *string, int64 or *int64,
// bool, time.Time or *time.Time (a date), or the id of a library document (uuid.UUID, *uuid.UUID, [16]byte), shown
// as its file name. Equal values are dropped, and nothing is written when none differ.
func (m *Module) RecordChange(ctx context.Context, association uuid.UUID, section, action string, before, after map[string]any) error {
	return m.history.Record(ctx, association, section, action, "", before, after)
}

// PurgeHistory deletes the association's history records older than 3 years, on the transaction in ctx.
func (m *Module) PurgeHistory(ctx context.Context, association uuid.UUID) error {
	return m.history.Purge(ctx, association)
}
