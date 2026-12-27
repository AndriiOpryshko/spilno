package main

import (
	"context"
	"os"
	"strings"
	"testing"
)

// The development sign-in lets anyone be anyone, so neither the API nor `api check` accepts it on an origin that
// is not this machine. No database is set: the refusal comes before one is touched.
func TestDevSignInIsRefusedOffLocalhost(t *testing.T) {
	t.Setenv("SPILNO_DEV_SIGN_IN", "true")
	t.Setenv("SPILNO_WEB_ORIGIN", "https://osbb.example.com")
	t.Setenv("SPILNO_HOSTED", "true")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("MIGRATIONS_DATABASE_URL", "")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")

	refused := func(origin string) {
		for name, start := range map[string]func() error{
			"api":       run,
			"api check": func() error { return runCheck(context.Background()) },
		} {
			err := start()
			if err == nil || !strings.Contains(err.Error(), "SPILNO_DEV_SIGN_IN") || !strings.Contains(err.Error(), "SPILNO_WEB_ORIGIN") {
				t.Errorf("%s, origin %s: error = %v, want a refusal naming SPILNO_DEV_SIGN_IN and SPILNO_WEB_ORIGIN", name, origin, err)
			}
		}
	}
	refused("of another host")
	// A server that forgot the origin must not fall back to the localhost default.
	t.Setenv("SPILNO_WEB_ORIGIN", "")
	refused("empty")
	if err := os.Unsetenv("SPILNO_WEB_ORIGIN"); err != nil {
		t.Fatal(err)
	}
	refused("unset")
}
