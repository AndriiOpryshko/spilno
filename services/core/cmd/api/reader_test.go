package main

import (
	"context"
	"strings"
	"testing"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/config"
)

func TestDocumentReader(t *testing.T) {
	const key = "test-key-SECRET"
	for name, tc := range map[string]struct {
		cfg    config.Config
		model  string // of the reader; "" means none
		failed bool
	}{
		"nothing":            {cfg: config.Config{GeminiModel: "gemini-x"}},
		"a key":              {cfg: config.Config{GeminiAPIKey: key, GeminiModel: "gemini-x"}, model: "gemini-x"},
		"development":        {cfg: config.Config{DevReader: true}, model: "spilno-fake"},
		"both":               {cfg: config.Config{DevReader: true, GeminiAPIKey: key, GeminiModel: "gemini-x"}, failed: true},
		"a model too long":   {cfg: config.Config{GeminiAPIKey: key, GeminiModel: strings.Repeat("m", 101)}, failed: true},
		"the longest stored": {cfg: config.Config{GeminiAPIKey: key, GeminiModel: strings.Repeat("m", 100)}, model: strings.Repeat("m", 100)},
	} {
		t.Run(name, func(t *testing.T) {
			reader, err := documentReader(tc.cfg)
			if (err != nil) != tc.failed {
				t.Fatalf("error = %v, want failed %v", err, tc.failed)
			}
			if err != nil && strings.Contains(err.Error(), key) {
				t.Error("the error shows the key")
			}
			model := ""
			if reader != nil {
				model = reader.Model()
			}
			if model != tc.model {
				t.Errorf("model = %q, want %q", model, tc.model)
			}
			// Whatever reads also writes the texts of items.
			if reader != nil && decisionWriter(reader).Model() != tc.model {
				t.Errorf("writer = %q, want %q", decisionWriter(reader).Model(), tc.model)
			}
		})
	}
}

// The fake reader makes up what a document says, so it serves only a web app on this machine.
func TestDevReaderIsRefusedOffLocalhost(t *testing.T) {
	t.Setenv("SPILNO_HOSTED", "true") // no database is read
	t.Setenv("SPILNO_DEV_SIGN_IN", "")
	t.Setenv("SPILNO_DEV_READER", "true")
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("MIGRATIONS_DATABASE_URL", "")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	for _, origin := range []string{"https://osbb.example.com", ""} {
		t.Setenv("SPILNO_WEB_ORIGIN", origin)
		for name, start := range map[string]func() error{
			"api":       run,
			"api check": func() error { return runCheck(context.Background()) },
		} {
			err := start()
			if err == nil || !strings.Contains(err.Error(), "SPILNO_DEV_READER") || !strings.Contains(err.Error(), "SPILNO_WEB_ORIGIN") {
				t.Errorf("%s, origin %q: error = %v, want a refusal naming SPILNO_DEV_READER and SPILNO_WEB_ORIGIN", name, origin, err)
			}
		}
	}
	t.Setenv("SPILNO_WEB_ORIGIN", "http://localhost:5180")
	if err := runCheck(context.Background()); err != nil {
		t.Errorf("check on localhost = %v", err)
	}
}

// `api check` refuses what the start would refuse, so a deploy does not replace a running version with one that
// will not start.
func TestCheckRefusesBadReaderSettings(t *testing.T) {
	t.Setenv("SPILNO_HOSTED", "true") // no database is read
	t.Setenv("SPILNO_DEV_SIGN_IN", "")
	t.Setenv("SPILNO_DEV_READER", "true")
	t.Setenv("SPILNO_WEB_ORIGIN", "http://localhost:5180") // the fake is refused elsewhere
	t.Setenv("GEMINI_API_KEY", "test-key")
	if err := runCheck(context.Background()); err == nil {
		t.Error("check accepted two readers")
	}
	t.Setenv("SPILNO_DEV_READER", "")
	if err := runCheck(context.Background()); err != nil {
		t.Errorf("check with a key = %v", err)
	}
}
