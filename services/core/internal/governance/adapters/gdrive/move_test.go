package gdrive

// What a move to another account needs beyond the port's contract: the causes a person acts on, and the walk up.

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"golang.org/x/oauth2"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

type refusedToken struct{ code string }

func (r refusedToken) Token() (*oauth2.Token, error) {
	return nil, &oauth2.RetrieveError{ErrorCode: r.code}
}

func TestDriveNamesTheCauseOfAnUnavailableStorage(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		break_ func(*driveFake, *Config)
		cause  error
	}{
		"quota":         {func(d *driveFake, _ *Config) { d.fill(true) }, ports.ErrStorageFull},
		"401":           {func(d *driveFake, _ *Config) { d.answerEverything(http.StatusUnauthorized) }, ports.ErrAccessLost},
		"invalid_grant": {tokenRefused("invalid_grant"), ports.ErrAccessLost},
		"other refusal": {tokenRefused("temporarily_unavailable"), nil},
		"plain 403":     {func(d *driveFake, _ *Config) { d.answerEverything(http.StatusForbidden) }, nil},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDriveFake(t)
			cfg := d.config()
			tc.break_(d, &cfg)
			_, err := New(cfg).Upload(ctx, nil, "a.pdf", "application/pdf", bytes.NewReader([]byte("a")))
			var de *domain.DomainError
			if !errors.As(err, &de) || de.Code != domain.CodeStorageUnavailable {
				t.Fatalf("error = %v, want storage_unavailable", err)
			}
			for _, cause := range []error{ports.ErrStorageFull, ports.ErrAccessLost} {
				if got := errors.Is(err, cause); got != (cause == tc.cause) {
					t.Errorf("errors.Is(%v) = %t", cause, got)
				}
			}
		})
	}
}

func tokenRefused(code string) func(*driveFake, *Config) {
	return func(_ *driveFake, cfg *Config) {
		cfg.HTTP = &http.Client{Transport: &oauth2.Transport{Source: refusedToken{code}}}
	}
}

// A file Drive will never give out is named apart; a caller of downloads still sees storage_unavailable.
func TestDriveNamesAFileItRefusesToGive(t *testing.T) {
	for reason, refused := range map[string]bool{
		"cannotDownloadAbusiveFile": true, "cannotDownloadFile": true, "userRateLimitExceeded": false,
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":{"errors":[{"reason":"` + reason + `"}]}}`))
		}))
		t.Cleanup(srv.Close)
		_, err := New(Config{HTTP: srv.Client(), APIURL: srv.URL, FolderID: "folder-1"}).Open(context.Background(), "id-1")
		var de *domain.DomainError
		if !errors.As(err, &de) || de.Code != domain.CodeStorageUnavailable || errors.Is(err, ports.ErrFileRefused) != refused {
			t.Errorf("%s: %v, want storage_unavailable, refused %t", reason, err, refused)
		}
	}
}

// A folder spilno did not make ends the path: a person moved the file there.
func TestLocateStopsAtAFolderOfAPerson(t *testing.T) {
	ctx := context.Background()
	d := newDriveFake(t)
	f := New(d.config())
	path := []ports.Folder{{Key: "cases", Name: "Справи"}, {Key: "case:1", Name: "Дах"}}
	got, err := f.Upload(ctx, path, "a.pdf", "application/pdf", bytes.NewReader([]byte("a")))
	if err != nil {
		t.Fatal(err)
	}
	stored, _ := d.file(got.ID)
	cases, _ := d.file(stored.Parents[0])
	d.mu.Lock()
	d.files[cases.Parents[0]].AppProperties = nil
	d.mu.Unlock()
	_, where, err := f.Locate(ctx, got.ID)
	if err != nil || !slices.Equal(where, path[1:]) {
		t.Errorf("Locate = %v %v, want %v", where, err, path[1:])
	}
}
