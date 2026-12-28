// Command api runs the core service: every bounded context behind one HTTP server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"golang.org/x/oauth2/endpoints"

	"github.com/AndriiOpryshko/spilno/services/core/internal/finance"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/config"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/google"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/observability"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/system"
)

// module is what every bounded context's module.go provides.
type module interface {
	Routes(r chi.Router) error
}

// rosterOf adapts the governance roster to the port the identity guard asks for.
type rosterOf struct{ gov *governance.Module }

func (g rosterOf) CurrentMember(ctx context.Context, association uuid.UUID, email string, date time.Time) (string, bool, error) {
	m, ok, err := g.gov.CurrentMember(ctx, association, email, date)
	return m.Position, ok, err
}

// financeOf builds finance and wires it with governance: the fund links only documents of the library that are
// there, those cannot be deleted or split, and a save of the fund goes to the history of changes.
func financeOf(pool *pgxpool.Pool, cfg finance.Config, gov *governance.Module) *finance.Module {
	cfg.HoldDocument = gov.HoldDocument
	cfg.RecordChange = gov.RecordChange
	fin := finance.New(pool, cfg)
	gov.WithDocumentLinks(fin.LinksDocument)
	return fin
}

// serveContexts puts the association and operator routes behind the identity guard (session, roster, scoped
// transaction) and wires the history of changes into the contexts that save without keeping revisions. The tests
// serve through it too, so none of the wiring can be left out unnoticed.
func serveContexts(r chi.Router, pool *pgxpool.Pool, idm *identity.Module, gov *governance.Module, fin finance.Config) error {
	idm.RecordChanges(gov.RecordChange)
	// Whatever uses the storage holds it against a change of the Drive account (repo ADR 0011).
	gov.WithStorageHold(idm.HoldStorage)
	var routeErr error
	r.Group(func(r chi.Router) {
		r.Use(idm.Guard(rosterOf{gov}))
		for _, m := range []module{financeOf(pool, fin, gov), gov, idm} {
			if routeErr = m.Routes(r); routeErr != nil {
				return
			}
		}
	})
	return routeErr
}

// purgeHistory deletes the history records older than 3 years of every association. A failure is logged and the
// API starts anyway.
// shortcut: no worker, so a server with no restart and no change keeps an old record in the database, never in the
// list; a job when the worker exists.
func purgeHistory(ctx context.Context, pool *pgxpool.Pool, gov *governance.Module) {
	ids, err := identity.AssociationIDs(ctx, pool)
	if err != nil {
		slog.ErrorContext(ctx, "purge the history of changes: list associations", "sqlstate", db.SQLState(err))
		return
	}
	for _, id := range ids {
		err := db.InAssociation(ctx, pool, id, "", func(ctx context.Context) error { return gov.PurgeHistory(ctx, id) })
		if err != nil {
			slog.ErrorContext(ctx, "purge the history of changes", "association_id", id, "sqlstate", db.SQLState(err))
		}
	}
}

// admission is who gets a session from a real provider: hosted, the оператор alone; otherwise the admin and
// whoever is on the roster.
func admission(cfg config.Config, idm *identity.Module) func(context.Context, string) (bool, error) {
	if cfg.Hosted {
		return identity.AdmitOperator(cfg.OperatorEmail)
	}
	return idm.AdmitRoster(cfg.OperatorEmail)
}

// membershipsConfig adapts the governance roster to the memberships the identity context lists.
func membershipsConfig(gov *governance.Module) identity.MembershipsConfig {
	return identity.MembershipsConfig{
		MembershipsOf: func(ctx context.Context, email string, date time.Time) ([]identity.RosterSeat, error) {
			ms, err := gov.MembershipsOf(ctx, email, date)
			out := make([]identity.RosterSeat, 0, len(ms))
			for _, m := range ms {
				out = append(out, identity.RosterSeat{AssociationID: m.AssociationID, Position: m.Position})
			}
			return out, err
		},
		CurrentMemberID: gov.CurrentMemberID,
	}
}

// checkDevShims is what both `api` and `api check` ask before they touch the database: the development sign-in and the
// fake reader serve only a web app on this machine.
func checkDevShims(cfg config.Config) error {
	// The raw value: cfg.WebOrigin falls back to localhost, which a server with a forgotten origin would pass.
	origin := os.Getenv("SPILNO_WEB_ORIGIN")
	if cfg.DevSignIn {
		if err := identity.CheckDevSignInOrigin(origin); err != nil {
			return err
		}
	}
	if cfg.DevReader && identity.CheckDevSignInOrigin(origin) != nil {
		return errors.New("SPILNO_DEV_READER=true is a fake that makes up what a document says, so SPILNO_WEB_ORIGIN must be set to a localhost address: unset SPILNO_DEV_READER, or serve on http://localhost")
	}
	return nil
}

// driveFiles resolves an association's Drive storage from its Google connection: nil Files when it has no
// connection or no folder yet.
func driveFiles(idm *identity.Module, apiURL, uploadURL string) governance.FilesResolver {
	return governance.NewDriveResolver(idm, identity.ErrGoogleNotConnected, apiURL, uploadURL)
}

// moveDriveTimeout bounds one request to Drive of a move, which nobody waits for.
const moveDriveTimeout = 10 * time.Minute

// storageCopier is what the runner of the storage moves calls: it copies the files from the connected account's
// Drive to the move's one.
func storageCopier(idm *identity.Module, gov *governance.Module, apiURL, uploadURL string) identity.CopyFiles {
	slow := governance.WithDriveTimeout(moveDriveTimeout)
	source := governance.NewDriveResolver(idm, identity.ErrGoogleNotConnected, apiURL, uploadURL, slow)
	target := governance.NewDriveResolver(idm.StorageMoveTarget(), identity.ErrGoogleNotConnected, apiURL, uploadURL, slow)
	return func(ctx context.Context, association uuid.UUID, still func(context.Context) error) (string, error) {
		from, err := source(ctx, association)
		if errors.Is(err, identity.ErrGoogleTokenUnreadable) || err == nil && from == nil {
			return governance.MoveSourceAccessLost, nil
		}
		if err != nil {
			return "", err
		}
		to, err := target(ctx, association)
		if errors.Is(err, identity.ErrGoogleTokenUnreadable) || err == nil && to == nil {
			return governance.MoveTargetAccessLost, nil
		}
		if err != nil {
			return "", err
		}
		err = gov.CopyFiles(ctx, association, from, to, still)
		if stop, ok := errors.AsType[*governance.MoveError](err); ok {
			slog.WarnContext(ctx, "storage move stopped", "association_id", association, "file_id", stop.FileID, "code", stop.Code)
			return stop.Code, nil
		}
		return "", err
	}
}

// wireGoogle turns the Google connection and the storage connection operations on when the
// configuration is present; without it both stay off and the operations answer 501.
func wireGoogle(idm *identity.Module, gov *governance.Module, gc *identity.GoogleConfig, driveURL, personalAccount string, chooseAccount bool) (bool, error) {
	if gc == nil {
		return false, nil
	}
	if driveURL == "" {
		return false, errors.New("the Google storage consent needs the Drive API address")
	}
	cfg := *gc
	if cfg.OAuth != nil && cfg.OAuth.Endpoint.TokenURL == "" {
		// A client without endpoints talks to Google's.
		o := *cfg.OAuth
		o.Endpoint = endpoints.Google
		cfg.OAuth = &o
	}
	if err := idm.EnableGoogle(cfg); err != nil {
		return false, err
	}
	idm.EnableStorageConnection(identity.StorageConnectionConfig{Consent: google.Consent{OAuth: cfg.OAuth, DriveURL: driveURL, ChooseAccount: chooseAccount}, Members: gov, PersonalAccount: personalAccount})
	return true, nil
}

// maxModelName is what the column of a stored reading holds.
const maxModelName = 100

// documentReader picks what reads documents: Gemini with a key, the fake of development, or nil (reading is off).
func documentReader(cfg config.Config) (governance.DocumentReader, error) {
	switch {
	case cfg.DevReader && cfg.GeminiAPIKey != "":
		return nil, errors.New("SPILNO_DEV_READER and GEMINI_API_KEY are both set; keep one reader")
	case cfg.DevReader:
		return governance.NewDevReader(), nil
	case cfg.GeminiAPIKey == "":
		return nil, nil
	case utf8.RuneCountInString(cfg.GeminiModel) > maxModelName:
		return nil, fmt.Errorf("GEMINI_MODEL is longer than %d characters", maxModelName)
	}
	return governance.NewGeminiReader(cfg.GeminiAPIKey, cfg.GeminiModel)
}

// decisionWriter is the writer of the model that reads: Gemini does both, the fake of development has its own.
func decisionWriter(reader governance.DocumentReader) governance.DecisionWriter {
	if writer, ok := reader.(governance.DecisionWriter); ok {
		return writer
	}
	return governance.NewDevWriter()
}

func main() {
	// First: this run parses an uploaded file, reads no configuration and prints only its answer.
	if len(os.Args) > 1 && os.Args[1] == governance.PDFCommand {
		os.Exit(governance.RunPDFCommand(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == checkCommand {
		if err := runCheck(context.Background()); err != nil {
			fmt.Fprintln(os.Stderr, checkCommand+":", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == openAssociationCommand {
		if err := runOpenAssociation(context.Background(), os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, openAssociationCommand+":", err)
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	if err := checkDevShims(cfg); err != nil {
		return err
	}
	logger, shutdownOTel, err := observability.Setup(ctx, cfg.ServiceName, cfg.OTLPEndpoint != "")
	if err != nil {
		return err
	}
	slog.SetDefault(logger)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownOTel(ctx); err != nil {
			slog.Error("otel shutdown", "err", err)
		}
	}()

	if cfg.DatabaseURL == "" || cfg.MigrationsDatabaseURL == "" {
		return errors.New("DATABASE_URL (the spilno_app_login role) and MIGRATIONS_DATABASE_URL (the owner) must both be set")
	}

	// goose runs as the owner; the API serves as a login role in spilno_app.
	migrationsPool, err := postgres.Open(ctx, cfg.MigrationsDatabaseURL)
	if err != nil {
		return err
	}
	err = postgres.Migrate(ctx, migrationsPool)
	migrationsPool.Close()
	if err != nil {
		return err
	}

	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := postgres.RequireRLSEnforced(ctx, pool); err != nil {
		return err
	}
	if !cfg.Hosted {
		if _, _, err := identity.SoleAssociation(ctx, pool); err != nil {
			return err
		}
	}

	r := httpapi.NewRouter()
	idm := identity.New(pool)
	if cfg.Hosted {
		idm.EnableHosted()
	}
	if err := idm.RegisterMetrics(); err != nil {
		return err
	}
	if cfg.DevSignIn {
		// Development and e2e only: signs in as the operator address, or a fixed test person.
		email := cfg.OperatorEmail
		if email == "" {
			email = "user@example.test"
		}
		var admit func(context.Context, string) (bool, error) // hosted: everybody
		if !cfg.Hosted {
			admit = idm.AdmitRoster(cfg.OperatorEmail)
		}
		p, err := identity.DevSignInProvider(email, cfg.WebOrigin)
		if err != nil {
			return err
		}
		idm.EnableSignIn(identity.SignInConfig{Provider: p, OperatorEmail: cfg.OperatorEmail, Admit: admit})
	}
	if cfg.OperatorPassword != "" {
		if cfg.DevSignIn {
			return errors.New("SPILNO_DEV_SIGN_IN and SPILNO_OPERATOR_PASSWORD are both set; the dev shim would bypass the password")
		}
		p, err := identity.PasswordSignInProvider(cfg.OperatorEmail, cfg.OperatorPassword, cfg.WebOrigin)
		if err != nil {
			return err
		}
		idm.EnableSignIn(identity.SignInConfig{Provider: p, OperatorEmail: cfg.OperatorEmail, Admit: admission(cfg, idm)})
	}
	gcfg, err := config.LoadGoogle()
	if err != nil {
		return err
	}
	personalStorage := ""
	if cfg.GoogleSignIn {
		if cfg.DevSignIn || cfg.OperatorPassword != "" {
			return errors.New("SPILNO_GOOGLE_SIGN_IN is on together with SPILNO_DEV_SIGN_IN or SPILNO_OPERATOR_PASSWORD; keep one way to sign in")
		}
		if gcfg == nil {
			return errors.New("SPILNO_GOOGLE_SIGN_IN needs the GOOGLE_* configuration")
		}
		p, err := identity.GoogleSignInProvider(*gcfg.OAuth(""), cfg.OperatorEmail, cfg.WebOrigin, "")
		if err != nil {
			return err
		}
		idm.EnableSignIn(identity.SignInConfig{Provider: p, OperatorEmail: cfg.OperatorEmail, Admit: admission(cfg, idm)})
		// The оператор (hosted) or the admin runs the installation, so their own account may hold the files
		// (repo ADR 0006, 0007).
		personalStorage = cfg.OperatorEmail
	}
	gov := governance.New(pool, idm.HasStorageConnection, func(ctx context.Context) governance.Access {
		a, ok := identity.ActorFrom(ctx)
		return governance.Access{Actor: ok, ReadOnly: a.ReadOnly, Reason: a.DisabledReason,
			NotMemberCode: identity.CodeNotCurrentMember, DisabledCode: identity.CodeAssociationDisabled}
	})
	gov.WithRequisites(func(ctx context.Context, association uuid.UUID) (governance.PrintedAssociation, error) {
		r, err := idm.AssociationRequisites(ctx, association)
		return governance.PrintedAssociation{Name: r.Name, Code: r.Edrpou, Address: r.Address,
			Phone: r.Phone, Email: r.Email, IBAN: r.IBAN, Bank: r.BankName}, err
	})
	if cfg.Hosted {
		gov.EnableHosted()
	}
	if cfg.DevStorage {
		// Development only: downloads read from an in-memory storage. Without it downloadFile
		// answers 503 until the Drive adapter exists.
		gov.WithFiles(governance.NewDevFiles())
	}
	idm.EnableApprovals(identity.ApprovalConfig{SeatHead: func(ctx context.Context, association uuid.UUID, fullName, signInEmail string, termStart, termEnd time.Time, decisionID uuid.UUID) (uuid.UUID, error) {
		return gov.SeatHead(ctx, association, governance.Person{FullName: fullName, SignInEmail: signInEmail}, governance.Term{Start: termStart, End: termEnd}, decisionID)
	}, EndTerm: gov.EndTerm})
	idm.EnableMemberships(membershipsConfig(gov))
	var gc *identity.GoogleConfig
	if gcfg != nil {
		gc = &identity.GoogleConfig{KeyID: gcfg.TokenKeyID, Key: gcfg.TokenKey, OAuth: gcfg.OAuth(cfg.WebOrigin + "/storage/callback")}
	}
	wired, err := wireGoogle(idm, gov, gc, gcfgDriveURL(gcfg), personalStorage, !cfg.Hosted)
	if err != nil {
		return err
	}
	if wired && !cfg.DevStorage {
		gov.WithFiles(driveFiles(idm, gcfg.DriveAPIURL, gcfg.DriveUploadURL))
	}
	reader, err := documentReader(cfg)
	if err != nil {
		return err
	}
	if reader != nil {
		gov.WithReader(reader).WithWriter(decisionWriter(reader))
		slog.Info("document reading and text proposals are on", "model", reader.Model())
	} else {
		slog.Info("document reading and text proposals are not configured")
	}
	if !wired {
		slog.Info("google connection is not configured")
	}
	if wired && cfg.DevStorage {
		slog.Warn("development storage consent is on; never use it in production")
		idm.EnableStorageConnection(identity.StorageConnectionConfig{
			Consent: google.DevConsent{ReturnURL: cfg.WebOrigin + "/storage/callback", Account: "osbb-storage@example.test"},
			Members: gov,
			// The in-memory storage has no accounts, so there is nothing to move and no runner.
			ReplaceAtOnce: true,
		})
	}
	for _, m := range []module{system.New(pool)} {
		if err := m.Routes(r); err != nil {
			return err
		}
	}
	if cfg.NBURatesMCPURL != "" {
		slog.Info("nbu rate source is the MCP server", "url", rateSourceForLog(cfg.NBURatesMCPURL))
	} else {
		slog.Info("nbu rate source is not configured")
	}
	if err := serveContexts(r, pool, idm, gov, finance.Config{RatesMCPURL: cfg.NBURatesMCPURL}); err != nil {
		return err
	}
	purgeHistory(ctx, pool, gov)
	if wired && !cfg.DevStorage {
		// Deferred after pool.Close, so it runs before: the pool outlives the runner.
		moveCtx, stopMoves := context.WithCancel(ctx)
		moved := make(chan struct{})
		go func() {
			defer close(moved)
			idm.RunStorageMoves(moveCtx, storageCopier(idm, gov, gcfg.DriveAPIURL, gcfg.DriveUploadURL))
		}()
		defer func() { stopMoves(); <-moved }()
	}

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           otelhttp.NewHandler(r, "http.server"),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
	}
	errc := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", cfg.HTTPAddr)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("shutting down")
	}
	// A reading takes up to a minute and a split longer: cut off, its answer is lost. compose.yaml waits longer still.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func gcfgDriveURL(g *config.Google) string {
	if g == nil {
		return ""
	}
	return g.DriveAPIURL
}
